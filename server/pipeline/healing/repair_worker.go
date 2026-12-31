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
	"context"
	"errors"
	"fmt"
	"strings"

	"go.woodpecker-ci.org/woodpecker/v3/server"
)

const (
	RepairScopeOff                = "off"
	RepairScopeConfigOnly         = "config_only"
	RepairScopeDraftPR            = "draft_pr"
	RepairScopeBranchWithApproval = "branch_with_approval"
)

var (
	ErrAutonomousRepairDisabled = errors.New("autonomous code repair is disabled (scope=off)")
	ErrRepairBlockedBySafety    = errors.New("candidate repair rejected by Turn 2 Clinical Safety Auditor")
	ErrProtectedDirectPush      = errors.New("autonomous repair may never push directly to a protected branch")
)

// RepairRequest captures inputs for a bounded autonomous repair evaluation.
type RepairRequest struct {
	RepoID       int64
	PipelineID   int64
	StepName     string
	TargetBranch string
	IsConfigFix  bool
	Patch        CandidatePatch
}

// RepairOutcome records the safeguarded result of evaluating a candidate repair.
type RepairOutcome struct {
	Allowed         bool                     `json:"allowed"`
	Scope           string                   `json:"scope"`
	ApprovalTier    string                   `json:"approval_tier"`
	Action          string                   `json:"action"` // "BLOCKED", "DRAFT_PR", "BRANCH_PENDING_APPROVAL", "CONFIG_SUGGESTION"
	Audit           DualTurnAuditResult      `json:"audit"`
	Provenance      *DCB0129ProvenanceRecord `json:"provenance,omitempty"`
	RejectionReason string                   `json:"rejection_reason,omitempty"`
}

func isProtectedBranch(branch string) bool {
	return branch == "main" || branch == "master" || branch == "production" || strings.HasPrefix(branch, "release/")
}

// EvaluateAutonomousRepair enforces configured scope, Turn 2 clinical safety checks,
// protected-branch restrictions, and DCB0129 provenance recording before any repair is published.
func EvaluateAutonomousRepair(
	ctx context.Context,
	req RepairRequest,
	auditor DualAgentAuditor,
	tracker ProvenanceTracker,
) (*RepairOutcome, error) {
	scope := strings.TrimSpace(server.Config.SelfHealing.AutonomousRepairScope)
	if scope == "" {
		scope = RepairScopeOff
	}
	tier := strings.TrimSpace(server.Config.SelfHealing.RepairApprovalTier)
	if tier == "" {
		tier = "dual_human_with_cso"
	}

	if scope == RepairScopeOff {
		return &RepairOutcome{
			Allowed:         false,
			Scope:           scope,
			ApprovalTier:    tier,
			Action:          "BLOCKED",
			RejectionReason: ErrAutonomousRepairDisabled.Error(),
		}, ErrAutonomousRepairDisabled
	}

	if scope == RepairScopeConfigOnly && !req.IsConfigFix {
		reason := "configured scope=config_only permits YAML/config repairs only"
		return &RepairOutcome{
			Allowed:         false,
			Scope:           scope,
			ApprovalTier:    tier,
			Action:          "BLOCKED",
			RejectionReason: reason,
		}, errors.New(reason)
	}

	if auditor == nil {
		auditor = NewClinicalSafetyMultiAgentAuditor()
	}
	auditRes, err := auditor.AuditCandidatePatch(ctx, req.Patch)
	if err != nil {
		return nil, err
	}
	if !auditRes.Approved {
		return &RepairOutcome{
			Allowed:         false,
			Scope:           scope,
			ApprovalTier:    tier,
			Action:          "BLOCKED",
			Audit:           auditRes,
			RejectionReason: auditRes.AuditorNotes,
		}, fmt.Errorf("%w: %s", ErrRepairBlockedBySafety, auditRes.AuditorNotes)
	}

	if scope == RepairScopeBranchWithApproval && isProtectedBranch(req.TargetBranch) {
		return &RepairOutcome{
			Allowed:         false,
			Scope:           scope,
			ApprovalTier:    tier,
			Action:          "BLOCKED",
			Audit:           auditRes,
			RejectionReason: ErrProtectedDirectPush.Error(),
		}, ErrProtectedDirectPush
	}

	prov := &DCB0129ProvenanceRecord{
		RepoID:             req.RepoID,
		PipelineID:         req.PipelineID,
		StepName:           req.StepName,
		TargetBranch:       req.TargetBranch,
		DiffUnified:        req.Patch.ProposedDiff,
		ModelDiagnosticRCA: req.Patch.DiagnosticRCA,
		HazardImpact: DCB0129HazardImpact{
			HazardLevel:          auditRes.HazardLevel,
			TouchesClinicalLogic: !req.IsConfigFix,
		},
	}
	if tracker != nil {
		if err := tracker.RecordPatch(ctx, prov); err != nil {
			return nil, err
		}
	}

	action := "DRAFT_PR"
	switch scope {
	case RepairScopeConfigOnly:
		action = "CONFIG_SUGGESTION"
	case RepairScopeBranchWithApproval:
		action = "BRANCH_PENDING_APPROVAL"
	}

	return &RepairOutcome{
		Allowed:      true,
		Scope:        scope,
		ApprovalTier: tier,
		Action:       action,
		Audit:        auditRes,
		Provenance:   prov,
	}, nil
}
