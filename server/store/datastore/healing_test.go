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

package datastore

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"go.woodpecker-ci.org/woodpecker/v3/server/model"
)

func TestHealingStore_AllFiveTablesPersist(t *testing.T) {
	store, closer := newTestStore(
		t,
		new(model.HealingRun),
		new(model.HealingProvenanceRecord),
		new(model.TestQuarantine),
		new(model.StepMemoryMetric),
		new(model.SafetyPolicyAudit),
	)
	defer closer()

	hs := NewHealingStore(store.engine)

	// 1. healing_runs
	require.NoError(t, hs.CreateHealingRun(&model.HealingRun{
		RepoID:         42,
		PipelineID:     7,
		StepID:         99,
		StepName:       "clone",
		Classification: "TRANSIENT",
		Source:         "regex",
		Model:          "qwen2.5-coder:7b-continue-json-tools",
		Confidence:     0.95,
		LatencyMS:      1,
		ActionTaken:    "RESTART",
	}))
	runs, err := hs.ListRecentHealingRuns(5)
	require.NoError(t, err)
	require.Len(t, runs, 1)
	assert.Equal(t, "TRANSIENT", runs[0].Classification)

	// 2. healing_provenance_records
	require.NoError(t, hs.UpsertProvenance(&model.HealingProvenanceRecord{
		PatchID:      "patch-42-1",
		RepoID:       42,
		PipelineID:   7,
		StepName:     "lint",
		TargetBranch: "feature/fix",
		AuthorBot:    "symphonix-healer[bot]",
		MachineDID:   "did:symphonix:agent:healer-v1",
		DiffSHA256:   "abc123",
		HazardLevel:  "NEGLIGIBLE",
		PolicyMode:   "HUMAN_CSO_REQUIRED",
	}))
	prov, err := hs.GetProvenance("patch-42-1")
	require.NoError(t, err)
	assert.Equal(t, "abc123", prov.DiffSHA256)

	// 3. test_quarantines
	require.NoError(t, hs.CreateQuarantine(&model.TestQuarantine{
		RepoID:         42,
		SuiteName:      "frontend-e2e",
		TestIdentifier: "navbar.spec.ts::toggle",
		Reason:         "animation race",
		IssueTicketID:  "UI-401",
		QuarantinedBy:  "symphonix-healer[bot]",
		QuarantinedAt:  time.Now().UTC().Unix(),
		ExpiresAt:      time.Now().UTC().Add(72 * time.Hour).Unix(),
	}))
	q, err := hs.GetActiveQuarantine("navbar.spec.ts::toggle")
	require.NoError(t, err)
	require.NotNil(t, q)
	assert.Equal(t, "UI-401", q.IssueTicketID)

	// 4. step_memory_metrics (scoped by repo_id)
	require.NoError(t, hs.RecordStepMemory(&model.StepMemoryMetric{RepoID: 42, StepName: "build", PeakMemoryMB: 1800}))
	require.NoError(t, hs.RecordStepMemory(&model.StepMemoryMetric{RepoID: 99, StepName: "build", PeakMemoryMB: 512}))
	m42, err := hs.ListStepMemory(42, "build")
	require.NoError(t, err)
	require.Len(t, m42, 1)
	assert.Equal(t, int64(1800), m42[0].PeakMemoryMB)

	// 5. safety_policy_audit
	require.NoError(t, hs.AppendPolicyAudit(&model.SafetyPolicyAudit{
		Actor:      "clinical-safety-officer-superpersona",
		SettingKey: "sign_off_policy",
		OldValue:   "HUMAN_CSO_REQUIRED",
		NewValue:   "SUPERPERSONA_ENGINEERING",
		Reason:     "pre-go-live engineering rehearsal",
	}))
	audits, err := hs.ListPolicyAudit(10)
	require.NoError(t, err)
	require.Len(t, audits, 1)
	assert.Equal(t, "SUPERPERSONA_ENGINEERING", audits[0].NewValue)
}
