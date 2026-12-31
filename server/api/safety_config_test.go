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

package api

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"reflect"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"go.woodpecker-ci.org/woodpecker/v3/server"
)

func TestAdminSafetyConfig_ConsolidatedAndMasksSecret(t *testing.T) {
	gin.SetMode(gin.TestMode)
	prevKey := server.Config.SelfHealing.APIKey
	prevModel := server.Config.SelfHealing.Model
	prevEndpoint := server.Config.SelfHealing.Endpoint
	prevRetries := server.Config.SelfHealing.MaxRetries
	defer func() {
		server.Config.SelfHealing.APIKey = prevKey
		server.Config.SelfHealing.Model = prevModel
		server.Config.SelfHealing.Endpoint = prevEndpoint
		server.Config.SelfHealing.MaxRetries = prevRetries
	}()

	t.Setenv("TEST_ADMIN_CFG_HDR", "gw-admin-fixture")
	server.Config.SelfHealing.APIKey = os.Getenv("TEST_ADMIN_CFG_HDR")
	server.Config.SelfHealing.Model = ""
	server.Config.SelfHealing.Endpoint = "http://127.0.0.1:4000/v1/chat/completions"
	server.Config.SelfHealing.MaxRetries = 2

	r := gin.New()
	r.GET("/api/admin/safety-config", GetAdminSafetyConfig)
	r.POST("/api/admin/safety-config/rehearse", PostAdminSafetyConfigRehearse)

	// 1. Consolidated config endpoint masks API key and reports draft DCB0129 docs honestly
	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/api/admin/safety-config", nil)
	r.ServeHTTP(w, req)
	require.Equal(t, http.StatusOK, w.Code)
	assert.NotContains(t, w.Body.String(), "gw-admin-fixture")

	var cfg SafetyConfigResponse
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &cfg))
	assert.True(t, cfg.SelfHealing.APIKeyConfigured)
	assert.Equal(t, "qwen2.5-coder:7b-continue-json-tools", cfg.SelfHealing.Model)
	assert.True(t, cfg.SecurityControls.LocalLLMOnly)
	assert.False(t, cfg.PreGoLiveReady, "Draft DCB0129 docs must never report go-live ready before human CSO sign-off")
	assert.Equal(t, "HUMAN_CSO_REQUIRED", cfg.SignOffMode)
	assert.Len(t, cfg.DCB0129Documents, 3)

	// 2. CSO SuperPersona rehearsal never records an official human sign-off
	w2 := httptest.NewRecorder()
	req2 := httptest.NewRequest(http.MethodPost, "/api/admin/safety-config/rehearse", nil)
	r.ServeHTTP(w2, req2)
	require.Equal(t, http.StatusOK, w2.Code)

	var reh CSORehearsalResponse
	require.NoError(t, json.Unmarshal(w2.Body.Bytes(), &reh))
	assert.Equal(t, "clinical-safety-officer-superpersona", reh.ActorPersona)
	assert.True(t, reh.RehearsalOnly)
	assert.False(t, reh.OfficialSignOffApplied)
	assert.Equal(t, "BLOCKED_PENDING_HUMAN_CSO", reh.OverallStatus)
	assert.GreaterOrEqual(t, len(reh.Checks), 6)

	// 3. Telemetry endpoint returns live Prometheus counter snapshot
	r.GET("/api/admin/safety-config/telemetry", GetAdminSafetyTelemetry)
	w3 := httptest.NewRecorder()
	req3 := httptest.NewRequest(http.MethodGet, "/api/admin/safety-config/telemetry", nil)
	r.ServeHTTP(w3, req3)
	require.Equal(t, http.StatusOK, w3.Code)

	var tel SafetyTelemetryResponse
	require.NoError(t, json.Unmarshal(w3.Body.Bytes(), &tel))
	assert.Equal(t, "HUMAN_CSO_REQUIRED", tel.SignOffPolicy)
	assert.NotEmpty(t, tel.CapturedAt)

	// 4. SUPERPERSONA_ENGINEERING policy enables end-to-end rehearsal without recording official human sign-off
	prevPolicy := server.Config.SelfHealing.SignOffPolicy
	defer func() { server.Config.SelfHealing.SignOffPolicy = prevPolicy }()
	server.Config.SelfHealing.SignOffPolicy = "SUPERPERSONA_ENGINEERING"

	w4 := httptest.NewRecorder()
	req4 := httptest.NewRequest(http.MethodPost, "/api/admin/safety-config/rehearse", nil)
	r.ServeHTTP(w4, req4)
	require.Equal(t, http.StatusOK, w4.Code)

	var rehEng CSORehearsalResponse
	require.NoError(t, json.Unmarshal(w4.Body.Bytes(), &rehEng))
	assert.Equal(t, "REHEARSAL_PASSED_ENGINEERING_POLICY", rehEng.OverallStatus)
	assert.True(t, rehEng.RehearsalOnly)
	assert.False(t, rehEng.OfficialSignOffApplied)
}

// TestConsolidatedConfigGate prevents future governance configuration fields across
// SelfHealing, Pipeline, Permissions, and Prometheus from bypassing /api/admin/safety-config.
func TestConsolidatedConfigGate(t *testing.T) {
	checkStruct := func(section string, cfgVal any, viewVal any, aliases map[string]string, allowlist map[string]bool) {
		cfgType := reflect.TypeOf(cfgVal)
		viewType := reflect.TypeOf(viewVal)
		viewFields := make(map[string]bool, viewType.NumField())
		for i := 0; i < viewType.NumField(); i++ {
			viewFields[viewType.Field(i).Name] = true
		}
		for i := 0; i < cfgType.NumField(); i++ {
			name := cfgType.Field(i).Name
			if allowlist[name] || viewFields[name] || viewFields[name+"Configured"] {
				continue
			}
			if alias, ok := aliases[name]; ok && viewFields[alias] {
				continue
			}
			t.Errorf("server.Config.%s.%s is not exposed in consolidated /api/admin/safety-config view and is not in the non-governance allowlist", section, name)
		}
	}

	checkStruct("SelfHealing", server.Config.SelfHealing, SelfHealingConfigView{}, nil, nil)
	checkStruct("Pipeline", server.Config.Pipeline, PipelineGuardrailsView{}, map[string]string{
		"DefaultTimeout": "DefaultTimeoutMinutes",
		"MaxTimeout":     "MaxTimeoutMinutes",
	}, map[string]bool{
		"DefaultAllowPullRequests":            true,
		"DefaultCancelPreviousPipelineEvents": true,
		"DefaultWorkflowLabels":               true,
		"DefaultClonePlugin":                  true,
		"TrustedClonePlugins":                 true,
		"Volumes":                             true,
		"Networks":                            true,
		"Proxy":                               true,
		"ConfigPaths":                         true,
		"ConfigExtensions":                    true,
		"ForceIgnoreServiceFailure":           true,
	})
	checkStruct("Permissions", server.Config.Permissions, PermissionsConfigView{}, map[string]string{
		"Open": "OpenRegistration",
	}, map[string]bool{
		"Admins":          true,
		"Orgs":            true,
		"OwnersAllowlist": true,
	})
	checkStruct("Prometheus", server.Config.Prometheus, ObservabilityConfigView{}, map[string]string{
		"AuthToken": "PrometheusAuthConfigured",
	}, nil)
}
