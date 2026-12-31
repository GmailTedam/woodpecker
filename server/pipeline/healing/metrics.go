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
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promauto"
	dto "github.com/prometheus/client_model/go"
)

// TelemetrySnapshot holds live counter values read from the in-process Prometheus metrics.
type TelemetrySnapshot struct {
	DiagnosesTotal  float64            `json:"diagnoses_total"`
	DiagnosesByType map[string]float64 `json:"diagnoses_by_classification"`
	RestartsTotal   float64            `json:"restarts_total"`
	LLMErrorsTotal  float64            `json:"llm_errors_total"`
	RedactionsTotal float64            `json:"redactions_total"`
}

func readCounterValue(c prometheus.Counter) float64 {
	var m dto.Metric
	if err := c.Write(&m); err != nil || m.Counter == nil {
		return 0
	}
	return m.Counter.GetValue()
}

// SnapshotTelemetry reads live values from the healing Prometheus collectors for /api/admin/safety-config/telemetry.
func SnapshotTelemetry() TelemetrySnapshot {
	byClass := map[string]float64{}
	var diagSum float64
	for _, cls := range []string{string(ClassTransient), string(ClassCodeDefect), string(ClassConfigDrift), string(ClassUnknown)} {
		var clsSum float64
		for _, src := range []string{"regex", "llm", "exit_137", "fallback"} {
			clsSum += readCounterValue(diagnosesTotal.WithLabelValues(cls, src))
		}
		if clsSum > 0 {
			byClass[cls] = clsSum
		}
		diagSum += clsSum
	}

	var restarts float64
	for _, outcome := range []string{"triggered", "skipped_max_retries", "failed"} {
		restarts += readCounterValue(restartsTotal.WithLabelValues(outcome))
	}

	return TelemetrySnapshot{
		DiagnosesTotal:  diagSum,
		DiagnosesByType: byClass,
		RestartsTotal:   restarts,
		LLMErrorsTotal:  readCounterValue(llmErrorsTotal),
		RedactionsTotal: readCounterValue(redactionsTotal),
	}
}

var (
	diagnosesTotal = promauto.NewCounterVec(
		prometheus.CounterOpts{
			Namespace: "woodpecker",
			Subsystem: "healing",
			Name:      "diagnoses_total",
			Help:      "Total number of self-healing failure diagnoses by classification and source.",
		},
		[]string{"classification", "source"},
	)

	restartsTotal = promauto.NewCounterVec(
		prometheus.CounterOpts{
			Namespace: "woodpecker",
			Subsystem: "healing",
			Name:      "restarts_total",
			Help:      "Total number of self-healing restart decisions by outcome.",
		},
		[]string{"outcome"},
	)

	llmDurationSeconds = promauto.NewHistogram(
		prometheus.HistogramOpts{
			Namespace: "woodpecker",
			Subsystem: "healing",
			Name:      "llm_duration_seconds",
			Help:      "Latency of local LLM diagnostic requests in seconds.",
			Buckets:   []float64{0.5, 1, 2, 5, 10, 15, 25, 30, 60},
		},
	)

	llmErrorsTotal = promauto.NewCounter(
		prometheus.CounterOpts{
			Namespace: "woodpecker",
			Subsystem: "healing",
			Name:      "llm_errors_total",
			Help:      "Total number of failed or unparseable local LLM diagnostic calls.",
		},
	)

	redactionsTotal = promauto.NewCounter(
		prometheus.CounterOpts{
			Namespace: "woodpecker",
			Subsystem: "healing",
			Name:      "redactions_total",
			Help:      "Total number of PHI or secret redactions applied before LLM prompts.",
		},
	)
)
