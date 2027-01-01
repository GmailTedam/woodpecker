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
	"encoding/json"
	"os"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestCAIDComplianceArtefactGate fails CI closed unless a passing caid_review JSON artefact
// exists in docs/verification/caid_review_healthci.json covering DCB0129, OWASP-2021, HIPAA, and GDPR.
func TestCAIDComplianceArtefactGate(t *testing.T) {
	paths := []string{
		"../../../docs/verification/caid_review_healthci.json",
		"docs/verification/caid_review_healthci.json",
		"/workspace/docs/verification/caid_review_healthci.json",
	}

	var raw []byte
	var err error
	for _, p := range paths {
		raw, err = os.ReadFile(p)
		if err == nil {
			break
		}
	}
	require.NoError(t, err, "CAID compliance gate failed: docs/verification/caid_review_healthci.json is missing; run caid_review with output_file")

	var report struct {
		Passed     bool     `json:"passed"`
		Frameworks []string `json:"frameworks"`
		Findings   []any    `json:"findings"`
		Files      int      `json:"files_scanned"`
	}
	require.NoError(t, json.Unmarshal(raw, &report))
	assert.True(t, report.Passed, "CAID compliance gate failed: caid_review report did not pass")
	assert.Empty(t, report.Findings, "CAID compliance gate failed: unresolved findings present")
	assert.GreaterOrEqual(t, report.Files, 10)
	for _, fw := range []string{"DCB0129", "OWASP-2021", "HIPAA", "GDPR"} {
		assert.Contains(t, report.Frameworks, fw, "CAID compliance gate requires framework %s", fw)
	}
}
