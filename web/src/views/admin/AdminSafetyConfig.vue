<template>
  <Settings title="Pre-Go-Live &amp; Safety">
    <div class="flex min-h-0 w-full flex-1 flex-col gap-3">
      <div class="flex flex-wrap items-center justify-between gap-2 rounded-md border border-wp-background-400 bg-wp-background-200 px-3 py-2">
        <div role="tablist" aria-label="Pre-Go-Live Configuration Sections" class="flex flex-row gap-2">
          <button
            v-for="tab in tabs"
            :key="tab.id"
            role="tab"
            type="button"
            :aria-selected="activeTab === tab.id"
            class="rounded-md px-3 py-1.5 text-sm font-medium transition-colors"
            :class="activeTab === tab.id ? 'bg-sky-700 text-white' : 'bg-wp-background-300 text-wp-text-100'"
            @click="activeTab = tab.id"
          >
            {{ tab.label }}
          </button>
        </div>
        <span
          class="rounded-md px-2.5 py-1 text-xs font-semibold"
          :class="config?.pre_golive_ready ? 'bg-emerald-700 text-white' : 'bg-amber-700 text-white'"
        >
          {{ config?.pre_golive_ready ? 'READY FOR GO-LIVE' : 'PENDING HUMAN CSO SIGN-OFF' }}
        </span>
      </div>

      <div v-if="error" class="rounded-md border border-red-500 bg-red-950/30 p-3 text-sm text-red-200">
        {{ error }}
      </div>

      <!-- Tab 1: Consolidated Self-Healing & Security Config -->
      <div v-show="activeTab === 'config'" role="tabpanel" class="grid min-h-0 w-full flex-1 grid-cols-1 gap-3 lg:grid-cols-2">
        <section class="rounded-md border border-wp-background-400 bg-wp-background-200 p-3">
          <h3 class="mb-2 text-sm font-semibold text-wp-text-100">Self-Healing &amp; Local LLM Configuration</h3>
          <table class="w-full text-left text-sm">
            <tbody>
              <tr class="border-b border-wp-background-400">
                <th class="py-1.5 font-medium text-wp-text-alt-100">Enabled</th>
                <td class="py-1.5 font-mono text-wp-text-100">{{ config?.self_healing.enabled ? 'true' : 'false' }}</td>
              </tr>
              <tr class="border-b border-wp-background-400">
                <th class="py-1.5 font-medium text-wp-text-alt-100">Default / Active Model</th>
                <td class="py-1.5 font-mono text-wp-text-100">{{ config?.self_healing.model ?? 'qwen2.5-coder:7b-continue-json-tools' }}</td>
              </tr>
              <tr class="border-b border-wp-background-400">
                <th class="py-1.5 font-medium text-wp-text-alt-100">Gateway Endpoint</th>
                <td class="py-1.5 font-mono text-wp-text-100">{{ config?.self_healing.endpoint || '(not configured — heuristics only)' }}</td>
              </tr>
              <tr class="border-b border-wp-background-400">
                <th class="py-1.5 font-medium text-wp-text-alt-100">Gateway API Key</th>
                <td class="py-1.5 font-mono text-wp-text-100">{{ config?.self_healing.api_key_configured ? 'CONFIGURED (masked)' : 'NOT SET' }}</td>
              </tr>
              <tr class="border-b border-wp-background-400">
                <th class="py-1.5 font-medium text-wp-text-alt-100">Timeout / Max Retries</th>
                <td class="py-1.5 font-mono text-wp-text-100">{{ config?.self_healing.timeout_sec ?? 30 }}s / {{ config?.self_healing.max_retries ?? 2 }}</td>
              </tr>
              <tr class="border-b border-wp-background-400">
                <th class="py-1.5 font-medium text-wp-text-alt-100">Auto-Restart Flaky</th>
                <td class="py-1.5 font-mono text-wp-text-100">{{ config?.self_healing.auto_restart_flaky ? 'true' : 'false' }}</td>
              </tr>
              <tr class="border-b border-wp-background-400">
                <th class="py-1.5 font-medium text-wp-text-alt-100">Autonomous Repair / Tier</th>
                <td class="py-1.5 font-mono text-wp-text-100">{{ config?.self_healing.autonomous_repair_scope ?? 'off' }} / {{ config?.self_healing.repair_approval_tier ?? 'dual_human_with_cso' }}</td>
              </tr>
              <tr>
                <th class="py-1.5 font-medium text-wp-text-alt-100">Async PHI Audit / Backend</th>
                <td class="py-1.5 font-mono text-wp-text-100">{{ config?.self_healing.async_phi_audit ? 'ON' : 'OFF' }} / {{ config?.observability.inference_backend ?? 'cpu' }}</td>
              </tr>
            </tbody>
          </table>
        </section>

        <section class="rounded-md border border-wp-background-400 bg-wp-background-200 p-3">
          <h3 class="mb-2 text-sm font-semibold text-wp-text-100">Security &amp; Clinical Safety Controls</h3>
          <table class="w-full text-left text-sm">
            <tbody>
              <tr class="border-b border-wp-background-400">
                <th class="py-1.5 font-medium text-wp-text-alt-100">Zero-PHI Log Redaction</th>
                <td class="py-1.5 font-mono text-emerald-400">{{ config?.security_controls.zero_phi_redaction_active ? 'ACTIVE' : 'INACTIVE' }}</td>
              </tr>
              <tr class="border-b border-wp-background-400">
                <th class="py-1.5 font-medium text-wp-text-alt-100">Secret Token Scrubbing</th>
                <td class="py-1.5 font-mono text-emerald-400">{{ config?.security_controls.secret_token_scrubbing_active ? 'ACTIVE' : 'INACTIVE' }}</td>
              </tr>
              <tr class="border-b border-wp-background-400">
                <th class="py-1.5 font-medium text-wp-text-alt-100">Local / Air-Gapped LLM Only</th>
                <td class="py-1.5 font-mono text-wp-text-100">{{ config?.security_controls.local_llm_only ? 'YES' : 'EXTERNAL' }}</td>
              </tr>
              <tr class="border-b border-wp-background-400">
                <th class="py-1.5 font-medium text-wp-text-alt-100">Protected Branch CSO Gate</th>
                <td class="py-1.5 font-mono text-emerald-400">{{ config?.security_controls.cso_protected_branch_gate_active ? 'ENFORCED' : 'OFF' }}</td>
              </tr>
              <tr>
                <th class="py-1.5 font-medium text-wp-text-alt-100">Sign-Off Policy</th>
                <td class="py-1.5 font-mono text-amber-300">{{ config?.sign_off_mode ?? 'HUMAN_CSO_REQUIRED' }}</td>
              </tr>
              <tr class="border-t border-wp-background-400">
                <th class="py-1.5 font-medium text-wp-text-alt-100">Approval Mode / Open Signup</th>
                <td class="py-1.5 font-mono text-wp-text-100">{{ config?.pipeline_guardrails.default_approval_mode || 'default' }} / {{ config?.permissions.open_registration ? 'OPEN' : 'RESTRICTED' }}</td>
              </tr>
              <tr class="border-t border-wp-background-400">
                <th class="py-1.5 font-medium text-wp-text-alt-100">Timeout (Default / Max)</th>
                <td class="py-1.5 font-mono text-wp-text-100">{{ config?.pipeline_guardrails.default_timeout_minutes ?? 0 }}m / {{ config?.pipeline_guardrails.max_timeout_minutes ?? 0 }}m</td>
              </tr>
              <tr class="border-t border-wp-background-400">
                <th class="py-1.5 font-medium text-wp-text-alt-100">Prometheus Auth Token</th>
                <td class="py-1.5 font-mono text-wp-text-100">{{ config?.observability.prometheus_auth_configured ? 'CONFIGURED (masked)' : 'NOT SET' }}</td>
              </tr>
            </tbody>
          </table>
        </section>
      </div>

      <!-- Tab 2: DCB0129 Pre-Go-Live Documentation + Side-by-Side Readiness Summary -->
      <div v-show="activeTab === 'dcb0129'" role="tabpanel" class="grid min-h-0 w-full flex-1 grid-cols-1 gap-3 lg:grid-cols-2">
        <section class="rounded-md border border-wp-background-400 bg-wp-background-200 p-3">
          <h3 class="mb-2 text-sm font-semibold text-wp-text-100">DCB0129 Pre-Go-Live Documentation Readiness</h3>
          <table class="w-full text-left text-sm">
            <thead>
              <tr class="border-b border-wp-background-400 text-wp-text-alt-100">
                <th class="py-1.5">Document</th>
                <th class="py-1.5">Path</th>
                <th class="py-1.5">Status</th>
                <th class="py-1.5">Pending</th>
              </tr>
            </thead>
            <tbody>
              <tr v-for="doc in config?.dcb0129_documents ?? []" :key="doc.path" class="border-b border-wp-background-400 last:border-b-0">
                <td class="py-2 font-medium text-wp-text-100">{{ doc.name }}</td>
                <td class="py-2 font-mono text-wp-text-alt-100">{{ doc.path }}</td>
                <td class="py-2">
                  <span
                    class="rounded px-2 py-0.5 text-xs font-semibold"
                    :class="doc.status === 'SIGNED' ? 'bg-emerald-700 text-white' : 'bg-amber-700 text-white'"
                  >
                    {{ doc.status }}
                  </span>
                </td>
                <td class="py-2 font-mono text-wp-text-100">{{ doc.pending_placeholders }}</td>
              </tr>
            </tbody>
          </table>
        </section>

        <section class="rounded-md border border-wp-background-400 bg-wp-background-200 p-3">
          <h3 class="mb-2 text-sm font-semibold text-wp-text-100">Sign-Off Policy &amp; Readiness Summary</h3>
          <table class="w-full text-left text-sm">
            <tbody>
              <tr class="border-b border-wp-background-400">
                <th class="py-1.5 font-medium text-wp-text-alt-100">Active Sign-Off Policy</th>
                <td class="py-1.5 font-mono text-wp-text-100">{{ config?.sign_off_mode ?? 'HUMAN_CSO_REQUIRED' }}</td>
              </tr>
              <tr class="border-b border-wp-background-400">
                <th class="py-1.5 font-medium text-wp-text-alt-100">Go-Live Gate Status</th>
                <td class="py-1.5 font-mono text-wp-text-100">{{ config?.pre_golive_ready ? 'READY' : 'BLOCKED_PENDING_HUMAN_CSO' }}</td>
              </tr>
              <tr class="border-b border-wp-background-400">
                <th class="py-1.5 font-medium text-wp-text-alt-100">Repair Scope / Approval Tier</th>
                <td class="py-1.5 font-mono text-wp-text-100">{{ config?.self_healing.autonomous_repair_scope ?? 'off' }} / {{ config?.self_healing.repair_approval_tier ?? 'dual_human_with_cso' }}</td>
              </tr>
              <tr>
                <th class="py-1.5 font-medium text-wp-text-alt-100">Persistence Store</th>
                <td class="py-1.5 font-mono text-emerald-400">PostgreSQL / xorm (5 healing tables)</td>
              </tr>
            </tbody>
          </table>
        </section>
      </div>

      <!-- Tab 3: CSO SuperPersona Pre-Go-Live Rehearsal + Live Telemetry Panel -->
      <div v-show="activeTab === 'rehearsal'" role="tabpanel" class="grid min-h-0 w-full flex-1 grid-cols-1 gap-3 lg:grid-cols-2">
        <section class="flex flex-col gap-3 rounded-md border border-wp-background-400 bg-wp-background-200 p-3">
          <div class="flex flex-wrap items-center justify-between gap-2">
            <div>
              <h3 class="text-sm font-semibold text-wp-text-100">CSO SuperPersona Rehearsal (Dry-Run Only)</h3>
              <p class="text-xs text-wp-text-alt-100">
                Rehearses all pre-go-live checks as <code>clinical-safety-officer-superpersona</code>. Never records an official human CSO sign-off.
              </p>
            </div>
            <Button
              text="Run CSO Rehearsal (Dry-Run)"
              :is-loading="rehearsing"
              @click="runRehearsal"
            />
          </div>

          <table v-if="rehearsal" class="w-full text-left text-sm">
            <thead>
              <tr class="border-b border-wp-background-400 text-wp-text-alt-100">
                <th class="py-1.5">Check ID</th>
                <th class="py-1.5">Control</th>
                <th class="py-1.5">Outcome</th>
              </tr>
            </thead>
            <tbody>
              <tr v-for="chk in rehearsal.checks" :key="chk.id" class="border-b border-wp-background-400 last:border-b-0">
                <td class="py-1.5 font-mono text-wp-text-alt-100">{{ chk.id }}</td>
                <td class="py-1.5 font-medium text-wp-text-100">{{ chk.title }}</td>
                <td class="py-1.5">
                  <span
                    class="rounded px-2 py-0.5 text-xs font-semibold"
                    :class="chk.outcome === 'PASS' ? 'bg-emerald-700 text-white' : 'bg-amber-700 text-white'"
                  >
                    {{ chk.outcome }}
                  </span>
                </td>
              </tr>
            </tbody>
          </table>
          <p v-if="rehearsal" class="text-xs text-wp-text-alt-100">
            Actor: <code>{{ rehearsal.actor_persona }}</code> · Rehearsal only: <code>{{ rehearsal.rehearsal_only }}</code> ·
            Official sign-off recorded: <code>{{ rehearsal.official_sign_off_applied }}</code> · Overall: <strong>{{ rehearsal.overall_status }}</strong>
          </p>
        </section>

        <section class="rounded-md border border-wp-background-400 bg-wp-background-200 p-3">
          <h3 class="mb-2 text-sm font-semibold text-wp-text-100">Live Healing &amp; Prometheus Telemetry</h3>
          <table class="w-full text-left text-sm">
            <tbody>
              <tr class="border-b border-wp-background-400">
                <th class="py-1.5 font-medium text-wp-text-alt-100">Total Diagnoses</th>
                <td class="py-1.5 font-mono text-wp-text-100">{{ telemetry?.telemetry.diagnoses_total ?? 0 }}</td>
              </tr>
              <tr class="border-b border-wp-background-400">
                <th class="py-1.5 font-medium text-wp-text-alt-100">Restarts Triggered / Skipped</th>
                <td class="py-1.5 font-mono text-wp-text-100">{{ telemetry?.telemetry.restarts_total ?? 0 }}</td>
              </tr>
              <tr class="border-b border-wp-background-400">
                <th class="py-1.5 font-medium text-wp-text-alt-100">PHI &amp; Secret Redactions</th>
                <td class="py-1.5 font-mono text-emerald-400">{{ telemetry?.telemetry.redactions_total ?? 0 }}</td>
              </tr>
              <tr class="border-b border-wp-background-400">
                <th class="py-1.5 font-medium text-wp-text-alt-100">LLM Errors</th>
                <td class="py-1.5 font-mono text-wp-text-100">{{ telemetry?.telemetry.llm_errors_total ?? 0 }}</td>
              </tr>
              <tr>
                <th class="py-1.5 font-medium text-wp-text-alt-100">Inference Backend</th>
                <td class="py-1.5 font-mono text-wp-text-100">{{ telemetry?.inference_backend ?? config?.observability.inference_backend ?? 'cpu' }}</td>
              </tr>
            </tbody>
          </table>
        </section>
      </div>
    </div>
  </Settings>
</template>

<script lang="ts" setup>
import { computed, onMounted, ref } from 'vue';

import Button from '~/components/atomic/Button.vue';
import Settings from '~/components/layout/Settings.vue';
import useApiClient from '~/compositions/useApiClient';
import { useWPTitle } from '~/compositions/useWPTitle';

interface SafetyConfig {
  self_healing: {
    enabled: boolean;
    endpoint: string;
    api_key_configured: boolean;
    model: string;
    timeout_sec: number;
    auto_restart_flaky: boolean;
    max_retries: number;
    autonomous_repair_scope: string;
    repair_approval_tier: string;
    async_phi_audit: boolean;
    sign_off_policy: string;
  };
  security_controls: {
    zero_phi_redaction_active: boolean;
    secret_token_scrubbing_active: boolean;
    cso_protected_branch_gate_active: boolean;
    local_llm_only: boolean;
  };
  pipeline_guardrails: {
    default_approval_mode: string;
    default_timeout_minutes: number;
    max_timeout_minutes: number;
    privileged_plugins: string[];
    authenticate_public_repos: boolean;
  };
  permissions: {
    open_registration: boolean;
  };
  observability: {
    prometheus_auth_configured: boolean;
    inference_backend: string;
  };
  dcb0129_documents: {
    name: string;
    path: string;
    exists: boolean;
    status: string;
    pending_placeholders: number;
  }[];
  pre_golive_ready: boolean;
  sign_off_mode: string;
}

interface CSORehearsal {
  actor_persona: string;
  rehearsal_only: boolean;
  official_sign_off_applied: boolean;
  executed_at: string;
  overall_status: string;
  checks: {
    id: string;
    title: string;
    outcome: string;
    detail: string;
  }[];
}

const apiClient = useApiClient();
const tabs = [
  { id: 'config', label: 'Self-Healing & Security' },
  { id: 'dcb0129', label: 'DCB0129 Docs' },
  { id: 'rehearsal', label: 'CSO Rehearsal' },
] as const;

const activeTab = ref<'config' | 'dcb0129' | 'rehearsal'>('config');
const config = ref<SafetyConfig>();
const telemetry = ref<{
  telemetry: {
    diagnoses_total: number;
    restarts_total: number;
    llm_errors_total: number;
    redactions_total: number;
  };
  inference_backend: string;
}>();
const rehearsal = ref<CSORehearsal>();
const rehearsing = ref(false);
const error = ref('');

useWPTitle(computed(() => ['Pre-Go-Live & Safety', 'Admin Settings']));

async function loadConfig() {
  error.value = '';
  try {
    const [cfg, tel] = await Promise.all([
      apiClient.getAdminSafetyConfig() as Promise<SafetyConfig>,
      apiClient.getAdminSafetyTelemetry() as Promise<typeof telemetry.value>,
    ]);
    config.value = cfg;
    telemetry.value = tel;
  } catch (e) {
    error.value = `Failed to load safety configuration: ${String(e)}`;
  }
}

async function runRehearsal() {
  rehearsing.value = true;
  error.value = '';
  try {
    rehearsal.value = (await apiClient.postAdminSafetyRehearsal()) as CSORehearsal;
  } catch (e) {
    error.value = `Failed to run CSO rehearsal: ${String(e)}`;
  } finally {
    rehearsing.value = false;
  }
}

onMounted(loadConfig);
</script>
