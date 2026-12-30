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
)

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
