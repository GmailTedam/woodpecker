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
	"net/http"
	"strings"
	"time"

	"go.woodpecker-ci.org/woodpecker/v3/server"
)

// AsyncPHIAuditResult reports the outcome of a post-step local-LLM unstructured PHI scan.
type AsyncPHIAuditResult struct {
	Audited      bool   `json:"audited"`
	PHISuspected bool   `json:"phi_suspected"`
	Reason       string `json:"reason"`
}

// ProbeOllamaBackend inspects local Ollama /api/ps to determine whether inference runs on GPU or CPU.
func ProbeOllamaBackend(ctx context.Context, baseURL string) string {
	if strings.TrimSpace(baseURL) == "" {
		baseURL = "http://127.0.0.1:11434"
	}
	psURL := strings.TrimRight(baseURL, "/") + "/api/ps"
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, psURL, nil)
	if err != nil {
		return "offline"
	}
	client := &http.Client{Timeout: 2 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return "offline"
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return "offline"
	}
	var payload struct {
		Models []struct {
			SizeVRAM int64 `json:"size_vram"`
		} `json:"models"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&payload); err != nil {
		return "cpu"
	}
	for _, m := range payload.Models {
		if m.SizeVRAM > 0 {
			return "gpu"
		}
	}
	return "cpu"
}

// AuditLogPHIAsync performs an opt-in post-step local-LLM check for unstructured free-text PHI
// without touching the synchronous RPC.Log streaming hot path.
func AuditLogPHIAsync(ctx context.Context, endpoint, logText string) AsyncPHIAuditResult {
	if !server.Config.SelfHealing.AsyncPHIAudit || strings.TrimSpace(endpoint) == "" {
		return AsyncPHIAuditResult{Audited: false, PHISuspected: false, Reason: "async PHI audit disabled or endpoint unset"}
	}

	safeExcerpt := sanitizeForLLM(logText)
	if len(safeExcerpt) > 4000 {
		safeExcerpt = safeExcerpt[len(safeExcerpt)-4000:]
	}

	modelName := server.Config.SelfHealing.Model
	if modelName == "" {
		modelName = defaultSelfHealingModel
	}

	payload := map[string]any{
		"model":  modelName,
		"stream": false,
		"messages": []map[string]string{
			{
				"role":    "system",
				"content": "You are a HIPAA/DCB0129 log privacy auditor. Respond ONLY with JSON: {\"phi_suspected\": true|false, \"reason\": \"concise string\"}. Flag unstructured patient names, dates of birth, or clinical notes.",
			},
			{
				"role":    "user",
				"content": safeExcerpt,
			},
		},
		"temperature": 0.0,
	}
	body, err := json.Marshal(payload)
	if err != nil {
		return AsyncPHIAuditResult{Audited: false, Reason: err.Error()}
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(body))
	if err != nil {
		return AsyncPHIAuditResult{Audited: false, Reason: err.Error()}
	}
	req.Header.Set("Content-Type", "application/json")
	if apiKey := strings.TrimSpace(server.Config.SelfHealing.APIKey); apiKey != "" {
		req.Header.Set("Authorization", "Bearer "+apiKey)
	}

	client := &http.Client{Timeout: 20 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		llmErrorsTotal.Inc()
		return AsyncPHIAuditResult{Audited: false, Reason: err.Error()}
	}
	defer resp.Body.Close()

	var raw map[string]any
	if err := json.NewDecoder(resp.Body).Decode(&raw); err != nil {
		llmErrorsTotal.Inc()
		return AsyncPHIAuditResult{Audited: false, Reason: err.Error()}
	}

	content := extractChatContent(raw)
	cleaned := strings.TrimSpace(strings.TrimSuffix(strings.TrimPrefix(strings.TrimPrefix(strings.TrimSpace(content), "```json"), "```"), "```"))
	var parsed struct {
		PHISuspected bool   `json:"phi_suspected"`
		Reason       string `json:"reason"`
	}
	if err := json.Unmarshal([]byte(cleaned), &parsed); err != nil {
		return AsyncPHIAuditResult{Audited: true, PHISuspected: false, Reason: "unparseable audit output"}
	}
	if parsed.PHISuspected {
		redactionsTotal.Inc()
	}
	return AsyncPHIAuditResult{Audited: true, PHISuspected: parsed.PHISuspected, Reason: parsed.Reason}
}

func extractChatContent(raw map[string]any) string {
	if choices, ok := raw["choices"].([]any); ok && len(choices) > 0 {
		if first, ok := choices[0].(map[string]any); ok {
			if msg, ok := first["message"].(map[string]any); ok {
				if c, ok := msg["content"].(string); ok {
					return c
				}
			}
		}
	}
	if msg, ok := raw["message"].(map[string]any); ok {
		if c, ok := msg["content"].(string); ok {
			return c
		}
	}
	return ""
}
