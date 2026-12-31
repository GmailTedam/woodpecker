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
	"fmt"
	"time"

	"xorm.io/xorm"

	"go.woodpecker-ci.org/woodpecker/v3/server/model"
)

// HealingStore persists self-healing runs, provenance, quarantines, P95 memory metrics, and policy audit logs.
type HealingStore struct {
	engine *xorm.Engine
}

// NewHealingStore wraps an xorm.Engine (PostgreSQL or SQLite) for healing persistence.
func NewHealingStore(engine *xorm.Engine) *HealingStore {
	return &HealingStore{engine: engine}
}

func (s *HealingStore) CreateHealingRun(run *model.HealingRun) error {
	_, err := s.engine.Insert(run)
	return err
}

func (s *HealingStore) ListRecentHealingRuns(limit int) ([]*model.HealingRun, error) {
	if limit <= 0 {
		limit = 20
	}
	var runs []*model.HealingRun
	err := s.engine.Desc("id").Limit(limit).Find(&runs)
	return runs, err
}

func (s *HealingStore) UpsertProvenance(rec *model.HealingProvenanceRecord) error {
	exists, err := s.engine.Where("patch_id = ?", rec.PatchID).Exist(new(model.HealingProvenanceRecord))
	if err != nil {
		return err
	}
	if exists {
		_, err = s.engine.Where("patch_id = ?", rec.PatchID).AllCols().Update(rec)
		return err
	}
	_, err = s.engine.Insert(rec)
	return err
}

func (s *HealingStore) GetProvenance(patchID string) (*model.HealingProvenanceRecord, error) {
	rec := new(model.HealingProvenanceRecord)
	has, err := s.engine.Where("patch_id = ?", patchID).Get(rec)
	if err != nil {
		return nil, err
	}
	if !has {
		return nil, fmt.Errorf("provenance record %q not found", patchID)
	}
	return rec, nil
}

func (s *HealingStore) CreateQuarantine(q *model.TestQuarantine) error {
	_, err := s.engine.Insert(q)
	return err
}

func (s *HealingStore) GetActiveQuarantine(testIdentifier string) (*model.TestQuarantine, error) {
	q := new(model.TestQuarantine)
	has, err := s.engine.Where("test_identifier = ? AND expires_at > ?", testIdentifier, time.Now().UTC().Unix()).Get(q)
	if err != nil {
		return nil, err
	}
	if !has {
		return nil, nil
	}
	return q, nil
}

func (s *HealingStore) RecordStepMemory(m *model.StepMemoryMetric) error {
	_, err := s.engine.Insert(m)
	return err
}

func (s *HealingStore) ListStepMemory(repoID int64, stepName string) ([]*model.StepMemoryMetric, error) {
	var list []*model.StepMemoryMetric
	err := s.engine.Where("repo_id = ? AND step_name = ?", repoID, stepName).OrderBy("peak_memory_mb ASC").Find(&list)
	return list, err
}

func (s *HealingStore) AppendPolicyAudit(a *model.SafetyPolicyAudit) error {
	_, err := s.engine.Insert(a)
	return err
}

func (s *HealingStore) ListPolicyAudit(limit int) ([]*model.SafetyPolicyAudit, error) {
	if limit <= 0 {
		limit = 50
	}
	var list []*model.SafetyPolicyAudit
	err := s.engine.Desc("id").Limit(limit).Find(&list)
	return list, err
}
