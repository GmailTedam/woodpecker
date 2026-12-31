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

package model

// HealingRun persists each self-healing triage verdict in PostgreSQL/SQLite.
type HealingRun struct {
	ID             int64   `json:"id" xorm:"pk autoincr 'id'"`
	RepoID         int64   `json:"repo_id" xorm:"INDEX 'repo_id'"`
	PipelineID     int64   `json:"pipeline_id" xorm:"INDEX 'pipeline_id'"`
	StepID         int64   `json:"step_id" xorm:"'step_id'"`
	StepName       string  `json:"step_name" xorm:"VARCHAR(255) 'step_name'"`
	Classification string  `json:"classification" xorm:"VARCHAR(64) 'classification'"`
	Source         string  `json:"source" xorm:"VARCHAR(32) 'source'"`
	Model          string  `json:"model" xorm:"VARCHAR(128) 'model'"`
	Confidence     float64 `json:"confidence" xorm:"'confidence'"`
	LatencyMS      int64   `json:"latency_ms" xorm:"'latency_ms'"`
	ActionTaken    string  `json:"action_taken" xorm:"VARCHAR(64) 'action_taken'"`
	CreatedAt      int64   `json:"created_at" xorm:"created 'created_at'"`
}

func (HealingRun) TableName() string { return "healing_runs" }

// HealingProvenanceRecord persists DCB0129 cryptographic patch lineage across restarts.
type HealingProvenanceRecord struct {
	PatchID      string `json:"patch_id" xorm:"pk VARCHAR(128) 'patch_id'"`
	RepoID       int64  `json:"repo_id" xorm:"INDEX 'repo_id'"`
	PipelineID   int64  `json:"pipeline_id" xorm:"'pipeline_id'"`
	StepName     string `json:"step_name" xorm:"VARCHAR(255) 'step_name'"`
	TargetBranch string `json:"target_branch" xorm:"VARCHAR(255) 'target_branch'"`
	AuthorBot    string `json:"author_bot" xorm:"VARCHAR(128) 'author_bot'"`
	MachineDID   string `json:"machine_did" xorm:"VARCHAR(255) 'machine_did'"`
	DiffUnified  string `json:"diff_unified" xorm:"TEXT 'diff_unified'"`
	DiffSHA256   string `json:"diff_sha256" xorm:"VARCHAR(64) 'diff_sha256'"`
	HazardLevel  string `json:"hazard_level" xorm:"VARCHAR(32) 'hazard_level'"`
	SignOffsJSON string `json:"sign_offs_json" xorm:"TEXT 'sign_offs_json'"`
	PolicyMode   string `json:"policy_mode" xorm:"VARCHAR(64) 'policy_mode'"`
	Merged       bool   `json:"merged" xorm:"'merged'"`
	CreatedAt    int64  `json:"created_at" xorm:"created 'created_at'"`
}

func (HealingProvenanceRecord) TableName() string { return "healing_provenance_records" }

// TestQuarantine persists non-clinical flaky test quarantines with 72h TTL.
type TestQuarantine struct {
	ID             int64  `json:"id" xorm:"pk autoincr 'id'"`
	RepoID         int64  `json:"repo_id" xorm:"INDEX 'repo_id'"`
	SuiteName      string `json:"suite_name" xorm:"VARCHAR(255) 'suite_name'"`
	TestIdentifier string `json:"test_identifier" xorm:"UNIQUE VARCHAR(512) 'test_identifier'"`
	Reason         string `json:"reason" xorm:"TEXT 'reason'"`
	IssueTicketID  string `json:"issue_ticket_id" xorm:"VARCHAR(128) 'issue_ticket_id'"`
	QuarantinedBy  string `json:"quarantined_by" xorm:"VARCHAR(128) 'quarantined_by'"`
	QuarantinedAt  int64  `json:"quarantined_at" xorm:"'quarantined_at'"`
	ExpiresAt      int64  `json:"expires_at" xorm:"INDEX 'expires_at'"`
}

func (TestQuarantine) TableName() string { return "test_quarantines" }

// StepMemoryMetric persists historical peak memory scoped by (repo_id, step_name).
type StepMemoryMetric struct {
	ID           int64   `json:"id" xorm:"pk autoincr 'id'"`
	RepoID       int64   `json:"repo_id" xorm:"INDEX(idx_repo_step) 'repo_id'"`
	StepName     string  `json:"step_name" xorm:"INDEX(idx_repo_step) VARCHAR(255) 'step_name'"`
	PeakMemoryMB int64   `json:"peak_memory_mb" xorm:"'peak_memory_mb'"`
	DurationSec  float64 `json:"duration_sec" xorm:"'duration_sec'"`
	ExitCode     int     `json:"exit_code" xorm:"'exit_code'"`
	RecordedAt   int64   `json:"recorded_at" xorm:"created 'recorded_at'"`
}

func (StepMemoryMetric) TableName() string { return "step_memory_metrics" }

// SafetyPolicyAudit is an append-only audit log for governance policy transitions.
type SafetyPolicyAudit struct {
	ID         int64  `json:"id" xorm:"pk autoincr 'id'"`
	Actor      string `json:"actor" xorm:"VARCHAR(128) 'actor'"`
	SettingKey string `json:"setting_key" xorm:"VARCHAR(128) 'setting_key'"`
	OldValue   string `json:"old_value" xorm:"VARCHAR(255) 'old_value'"`
	NewValue   string `json:"new_value" xorm:"VARCHAR(255) 'new_value'"`
	Reason     string `json:"reason" xorm:"TEXT 'reason'"`
	CreatedAt  int64  `json:"created_at" xorm:"created 'created_at'"`
}

func (SafetyPolicyAudit) TableName() string { return "safety_policy_audit" }
