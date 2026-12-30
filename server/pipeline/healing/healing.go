// Copyright 2026 Woodpecker Authors
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package healing

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"regexp"
	"strings"
	"time"

	"github.com/rs/zerolog/log"

	"go.woodpecker-ci.org/woodpecker/v3/server"
	"go.woodpecker-ci.org/woodpecker/v3/server/model"
	"go.woodpecker-ci.org/woodpecker/v3/server/pipeline"
	"go.woodpecker-ci.org/woodpecker/v3/server/pipeline/phi"
	"go.woodpecker-ci.org/woodpecker/v3/server/store"
)

const (
	defaultSelfHealingModel      = "qwen2.5-coder:7b-continue-json-tools"
	defaultSelfHealingTimeoutSec = 30
)

var secretTokenRegex = regexp.MustCompile(`(?i)(?:ghp_[A-Za-z0-9]{20,}|github_pat_[A-Za-z0-9_]{20,}|Bearer\s+[A-Za-z0-9._\-]{20,}|sk-[A-Za-z0-9]{20,}|token=[A-Za-z0-9._\-]{16,})`)

// sanitizeForLLM redacts PHI (BulletTrain/NHS IDs) and common credential tokens before text reaches any LLM prompt.
func sanitizeForLLM(input string) string {
	redacted, phiDetected := phi.SanitizeLogData([]byte(input))
	if phiDetected {
		redactionsTotal.Inc()
	}
	sanitized := secretTokenRegex.ReplaceAllStringFunc(string(redacted), func(_ string) string {
		redactionsTotal.Inc()
		return "[REDACTED_SECRET]"
	})
	return sanitized
}

// Classification represents the diagnosed category of a pipeline failure.
type Classification string

const (
	ClassTransient   Classification = "TRANSIENT"
	ClassCodeDefect  Classification = "CODE_DEFECT"
	ClassConfigDrift Classification = "CONFIG_DRIFT"
	ClassUnknown     Classification = "UNKNOWN"
)

// Diagnosis stores the result of an automated root-cause analysis.
type Diagnosis struct {
	Classification    Classification `json:"classification"`
	RootCause         string         `json:"root_cause"`
	Confidence        float64        `json:"confidence"`
	RecommendedAction string         `json:"recommended_action"`
}

// DiagnoseAndHeal is the main entry point called asynchronously upon pipeline failure.
func DiagnoseAndHeal(ctx context.Context, _store store.Store, repo *model.Repo, failedPipeline *model.Pipeline) {
	if !server.Config.SelfHealing.Enabled {
		return
	}

	logger := log.With().
		Str("repo", repo.FullName).
		Int64("pipeline", failedPipeline.Number).
		Int64("rerun_count", failedPipeline.RerunCount).
		Logger()

	if failedPipeline.RerunCount >= int64(server.Config.SelfHealing.MaxRetries) {
		restartsTotal.WithLabelValues("skipped_max_retries").Inc()
		logger.Warn().Msg("Self-healing: max retry limit reached, skipping auto-remediation")
		return
	}

	// 1. Locate the failed workflow and step
	failedStep, logExcerpt := findFailedStepAndLogs(ctx, _store, failedPipeline)
	if failedStep == nil {
		logger.Debug().Msg("Self-healing: could not identify specific failed step")
		return
	}

	logger.Info().
		Str("failed_step", failedStep.Name).
		Int("exit_code", failedStep.ExitCode).
		Msg("Self-healing: initiating automated root cause analysis")

	// 2. Perform diagnosis (fast pattern match + optional AI deep path)
	diagnosis := analyzeFailure(ctx, failedStep, logExcerpt)
	logger.Info().
		Str("classification", string(diagnosis.Classification)).
		Str("root_cause", diagnosis.RootCause).
		Float64("confidence", diagnosis.Confidence).
		Msg("Self-healing: diagnostic classification complete")

	// 3. Dispatch remediation action
	if diagnosis.Classification == ClassTransient && server.Config.SelfHealing.AutoRestartFlaky {
		repoUser, err := _store.GetUser(repo.UserID)
		if err != nil {
			logger.Error().Err(err).Msg("Self-healing: failed to retrieve repo owner for restart")
			return
		}

		logger.Warn().
			Str("root_cause", diagnosis.RootCause).
			Msg("Self-healing: transient failure detected, autonomously restarting pipeline")

		if failedPipeline.AdditionalVariables == nil {
			failedPipeline.AdditionalVariables = make(map[string]string)
		}
		failedPipeline.AdditionalVariables["CI_SELF_HEALED"] = "true"
		failedPipeline.AdditionalVariables["CI_SELF_HEALED_REASON"] = diagnosis.RootCause
		failedPipeline.AdditionalVariables["CI_SELF_HEALED_TIMESTAMP"] = fmt.Sprint(time.Now().Unix())

		restarted, err := pipeline.Restart(ctx, _store, failedPipeline, repoUser, repo)
		if err != nil {
			restartsTotal.WithLabelValues("failed").Inc()
			logger.Error().Err(err).Msg("Self-healing: failed to trigger automated pipeline restart")
			return
		}
		restartsTotal.WithLabelValues("triggered").Inc()

		logger.Info().
			Int64("new_pipeline_number", restarted.Number).
			Msg("Self-healing: pipeline successfully restarted with healing context")
	}
}

// findFailedStepAndLogs scans pipeline steps to find the step that failed and extracts its tail log.
func findFailedStepAndLogs(ctx context.Context, _store store.Store, p *model.Pipeline) (*model.Step, string) {
	steps, err := _store.StepList(p.ID)
	if err != nil || len(steps) == 0 {
		return nil, ""
	}

	var targetStep *model.Step
	for _, step := range steps {
		if step.State == model.StatusFailure {
			targetStep = step
			break
		}
	}

	if targetStep == nil {
		return nil, ""
	}

	// Fetch log entries
	logEntries, err := server.Config.Services.LogStore.LogFind(ctx, targetStep)
	if err != nil || len(logEntries) == 0 {
		return targetStep, ""
	}

	// Capture last 50 lines
	startIdx := 0
	if len(logEntries) > 50 {
		startIdx = len(logEntries) - 50
	}

	var sb strings.Builder
	for _, entry := range logEntries[startIdx:] {
		sb.Write(entry.Data)
		sb.WriteString("\n")
	}

	return targetStep, sb.String()
}

// analyzeFailure combines deterministic heuristics with the optional AI diagnostic endpoint.
func analyzeFailure(ctx context.Context, step *model.Step, logs string) Diagnosis {
	combined := logs
	if step != nil && step.Error != "" {
		combined = step.Error + "\n" + logs
	}

	// Fast Path: Deterministic pattern matching on runner error + logs
	if diag, found := matchTransientPatterns(combined); found {
		diagnosesTotal.WithLabelValues(string(diag.Classification), "regex").Inc()
		return diag
	}

	// Deep Path: AI Endpoint if configured (always PHI/secret-redacted before leaving process)
	endpoint := server.Config.SelfHealing.Endpoint
	if endpoint != "" {
		sanitizedLogs := sanitizeForLLM(logs)
		sanitizedStep := *step
		if step != nil {
			sanitizedStep.Error = sanitizeForLLM(step.Error)
		}
		start := time.Now()
		if diag, err := queryAIDiagnostic(ctx, endpoint, &sanitizedStep, sanitizedLogs); err == nil {
			llmDurationSeconds.Observe(time.Since(start).Seconds())
			diagnosesTotal.WithLabelValues(string(diag.Classification), "llm").Inc()
			return diag
		} else {
			llmDurationSeconds.Observe(time.Since(start).Seconds())
			llmErrorsTotal.Inc()
			log.Warn().Err(err).Msg("Self-healing: AI diagnostic query failed, falling back to heuristic")
		}
	}

	// Exit code 137 typically corresponds to external kill / OOM
	if step.ExitCode == 137 {
		diag := Diagnosis{
			Classification:    ClassTransient,
			RootCause:         "Container killed by host/runtime (Exit 137 / potential OOM)",
			Confidence:        0.85,
			RecommendedAction: "RESTART",
		}
		diagnosesTotal.WithLabelValues(string(diag.Classification), "exit_137").Inc()
		return diag
	}

	diag := Diagnosis{
		Classification:    ClassCodeDefect,
		RootCause:         fmt.Sprintf("Step %s exited with non-zero status %d", step.Name, step.ExitCode),
		Confidence:        0.70,
		RecommendedAction: "MANUAL_INSPECTION",
	}
	diagnosesTotal.WithLabelValues(string(diag.Classification), "fallback").Inc()
	return diag
}

// matchTransientPatterns detects common infrastructure, network, and lock transients.
func matchTransientPatterns(logContent string) (Diagnosis, bool) {
	lower := strings.ToLower(logContent)

	transientKeywords := []struct {
		substr string
		cause  string
	}{
		{"connection refused", "Network connection refused"},
		{"i/o timeout", "I/O timeout during network transfer"},
		{"tls handshake timeout", "TLS handshake timeout"},
		{"temporary failure in name resolution", "DNS resolution transient"},
		{"could not resolve host", "DNS host resolution transient"},
		{"dns server returned general failure", "DNS server transient failure"},
		{"network is unreachable", "Network temporarily unreachable"},
		{"context deadline exceeded", "Context deadline exceeded"},
		{"server misbehaving", "Upstream server misbehaving"},
		{"broken pipe", "Transient socket broken pipe"},
		{"docker.proxy.sock", "Transient Docker daemon proxy disconnect"},
		{"502 bad gateway", "Upstream HTTP 502 Bad Gateway"},
		{"503 service unavailable", "Upstream HTTP 503 Service Unavailable"},
		{"504 gateway timeout", "Upstream HTTP 504 Gateway Timeout"},
		{"database is locked", "SQLite/Database temporary lock contention"},
		{"deadlock detected", "Database deadlock detected"},
		{"too many open files", "System file descriptor exhaustion"},
	}

	for _, item := range transientKeywords {
		if strings.Contains(lower, item.substr) {
			return Diagnosis{
				Classification:    ClassTransient,
				RootCause:         item.cause,
				Confidence:        0.95,
				RecommendedAction: "RESTART",
			}, true
		}
	}

	return Diagnosis{}, false
}

// queryAIDiagnostic sends a structured single-shot request to a local LLM (LiteLLM/Ollama/vLLM) or CAID service.
func queryAIDiagnostic(ctx context.Context, endpoint string, step *model.Step, logExcerpt string) (Diagnosis, error) {
	modelName := server.Config.SelfHealing.Model
	if modelName == "" {
		modelName = defaultSelfHealingModel
	}

	safeLogs := sanitizeForLLM(logExcerpt)
	safeStepError := sanitizeForLLM(step.Error)

	var reqBody []byte
	var err error

	// If endpoint points to an OpenAI / LiteLLM / Ollama compatible chat API
	if strings.Contains(endpoint, "chat/completions") || strings.Contains(endpoint, "api/chat") {
		prompt := fmt.Sprintf("Analyze this CI step failure:\nStep Name: %s\nExit Code: %d\n", step.Name, step.ExitCode)
		if safeStepError != "" {
			prompt += fmt.Sprintf("Runner Error: %s\n", safeStepError)
		}
		prompt += fmt.Sprintf("Log Excerpt:\n%s\n\nClassify root cause into TRANSIENT, CODE_DEFECT, or CONFIG_DRIFT.", safeLogs)

		payload := map[string]any{
			"model": modelName,
			"messages": []map[string]string{
				{
					"role":    "system",
					"content": "You are Symphonix HealthCI Diagnostic Agent. Respond ONLY with valid JSON having exact keys: classification (TRANSIENT, CODE_DEFECT, or CONFIG_DRIFT), root_cause (concise string), confidence (float 0..1), recommended_action (RESTART, MANUAL_INSPECTION, or AUTO_FIX). Definitions: TRANSIENT = network/DNS/docker socket/infra hiccup safe to retry. CONFIG_DRIFT = stale review/CVE lockfile/missing CI checkout/config load failure. CODE_DEFECT = lint error, test crash, policy violation, committed secret.",
				},
				{
					"role":    "user",
					"content": prompt,
				},
			},
			"temperature": 0.1,
			"stream":      false,
		}
		reqBody, err = json.Marshal(payload)
	} else {
		// Native direct diagnostic endpoint payload
		payload := map[string]any{
			"model":       modelName,
			"step_name":   step.Name,
			"exit_code":   step.ExitCode,
			"step_error":  safeStepError,
			"log_excerpt": safeLogs,
		}
		reqBody, err = json.Marshal(payload)
	}

	if err != nil {
		return Diagnosis{}, err
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(reqBody))
	if err != nil {
		return Diagnosis{}, err
	}
	req.Header.Set("Content-Type", "application/json")
	if apiKey := strings.TrimSpace(server.Config.SelfHealing.APIKey); apiKey != "" {
		req.Header.Set("Authorization", "Bearer "+apiKey)
	}

	timeoutSec := server.Config.SelfHealing.TimeoutSec
	if timeoutSec <= 0 {
		timeoutSec = defaultSelfHealingTimeoutSec
	}
	client := &http.Client{Timeout: time.Duration(timeoutSec) * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return Diagnosis{}, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return Diagnosis{}, fmt.Errorf("ai diagnostic endpoint returned status %d", resp.StatusCode)
	}

	var rawResp map[string]any
	if err := json.NewDecoder(resp.Body).Decode(&rawResp); err != nil {
		return Diagnosis{}, err
	}

	// Case A: OpenAI / LiteLLM chat completion format (choices[0].message.content)
	if choices, ok := rawResp["choices"].([]any); ok && len(choices) > 0 {
		if firstChoice, ok := choices[0].(map[string]any); ok {
			if msg, ok := firstChoice["message"].(map[string]any); ok {
				if content, ok := msg["content"].(string); ok {
					if diag, ok := parseDiagnosisJSON(content); ok {
						return diag, nil
					}
				}
			}
		}
	}

	// Case B: Ollama native /api/chat format (message.content)
	if msg, ok := rawResp["message"].(map[string]any); ok {
		if content, ok := msg["content"].(string); ok {
			if diag, ok := parseDiagnosisJSON(content); ok {
				return diag, nil
			}
		}
	}

	// Case C: Direct diagnosis object
	rawBytes, _ := json.Marshal(rawResp)
	var diag Diagnosis
	if err := json.Unmarshal(rawBytes, &diag); err == nil && diag.Classification != "" {
		return diag, nil
	}

	return Diagnosis{
		Classification:    ClassUnknown,
		RootCause:         "AI diagnostic returned unparseable response structure",
		Confidence:        0.50,
		RecommendedAction: "MANUAL_INSPECTION",
	}, nil
}

func parseDiagnosisJSON(content string) (Diagnosis, bool) {
	cleaned := strings.TrimSpace(content)
	cleaned = strings.TrimPrefix(cleaned, "```json")
	cleaned = strings.TrimPrefix(cleaned, "```")
	cleaned = strings.TrimSuffix(cleaned, "```")
	cleaned = strings.TrimSpace(cleaned)

	var diag Diagnosis
	if err := json.Unmarshal([]byte(cleaned), &diag); err == nil && diag.Classification != "" {
		return diag, true
	}
	return Diagnosis{}, false
}
