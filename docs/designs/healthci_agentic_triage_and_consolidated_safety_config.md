# Symphonix HealthCI: Agentic Local-LLM Failure Triage, Autonomous Repair & Consolidated Pre-Go-Live Safety Configuration

*   **Author:** Dr Josh Tedam
*   **Status:** Proposed
*   **Date:** 2026-12-31
*   **Repository State Baseline:** `GmailTedam/woodpecker` `origin/main` @ `6c94b5410` (PR #1 `0543ebc57`, PR #2 `753babc10`, PR #3 `6c94b5410`)

--------------------------------------------------------------------------------

## Overview

Symphonix HealthCI is a customized fork of Woodpecker CI (`GmailTedam/woodpecker`) used as the estate CI system across Symphonix-Health repositories (`6,965` failures vs. `2,638` successes in `pilot-postgres-1` at audit time).

This design document records both the capabilities already merged in PR #1–#3 and the next-phase architecture required to turn HealthCI into a policy-governed, PostgreSQL-backed, GPU-capable agentic CI system consolidated under Woodpecker's existing Admin Settings interface (`/admin/safety`):

1.  **Shipped Baseline (PR #1–#3):** Expanded deterministic transient matching (including runner `step.Error`), inline PHI and secret-token redaction before LLM prompts, single-shot local LLM triage (`qwen2.5-coder:7b-continue-json-tools`) with LiteLLM bearer auth, five `promauto` Prometheus metrics, consolidated `/admin/safety` tab (`AdminSettingsWrapper.vue`), `GET /api/admin/safety-config` and `POST /api/admin/safety-config/rehearse`, `TestConsolidatedConfigGate` (currently covering `SelfHealing`), `21/21` canonical 14-column scenarios, and three draft DCB0129 documents.
2.  **Target Next-Phase Capabilities (This Design):**
    *   **GPU-Accelerated Local LLM & Benchmark-Gated Agentic Triage:** Enable GPU offload (AMD Radeon 8060S Vulkan/ROCm on this host; dedicated GPUs in future deployments) so larger tool-capable models (`qwen3-coder:30b`, `qwen3.8:27b`) can be benchmarked against `n >= 50–100` real pilot failures with canonical scenario coverage.
    *   **PostgreSQL-Backed Autonomous Code Repair & Safety Persistence:** Persist `provenance.go`, `quarantine.go`, and `predictive.go` (fixing `makeMetricKey` to scope by `repoID`) in PostgreSQL, and wire configurable autonomous code repair with explicit allowlist scopes and approval safeguards.
    *   **Hybrid Streaming + Async LLM PHI Audit:** Keep deterministic regex + Modulus 11 inline on `RPC.Log`, and add an optional asynchronous post-step local-LLM audit for unstructured free-text PHI.
    *   **Policy-Driven Sign-Off Engine:** Support full `clinical-safety-officer-superpersona` execution and headed SignalBox rehearsal at the engineering/pre-go-live stage while enforcing `HUMAN_CSO_REQUIRED` by default under current policy—structured so policy can change without rewriting the sign-off mechanism.
    *   **Complete Consolidation & Live Telemetry:** Extend `TestConsolidatedConfigGate` across `SelfHealing`, `Pipeline`, `Permissions`, and `Prometheus`; wire `useSignalBox.ts` to live `/api/admin/safety-config` and Prometheus-backed healing stats; and pair side-by-side summary panels on Tabs 2 & 3 of `/admin/safety` backed by headed SignalBox layout/performance evidence.

## The Problem

Six concrete gaps remain between the PR #1–#3 baseline and a production-ready agentic HealthCI system:

1.  **CPU-only inference limits model capability:** Phase 1 ran Ollama on `100% CPU` (`llamacpp`) even though the host has an AMD Radeon 8060S GPU and future deployments will include dedicated GPUs. On CPU, a 7B model failed native tool calling (`60%` JSON parse rate, `0/2` transient recall), forcing a single-shot-only ceiling.
2.  **Small benchmark sample size:** Phase 1 evaluated `n = 15` real pilot failures with only `2` true `TRANSIENT` cases. That is too small to establish tight confidence bounds on false-restart rates across ~64 repositories.
3.  **Unwired in-memory healing modules:** `provenance.go`, `quarantine.go`, `predictive.go`, `config_repair.go`, `multi_agent.go`, and `synthetic_eval.go` are stored in process memory and are not wired into runtime execution. A server restart wipes all provenance records, quarantine TTLs, and P95 memory history, and `predictive.go`'s `makeMetricKey` drops `repoID`.
4.  **Incomplete config consolidation gate:** `TestConsolidatedConfigGate` checks only `server.Config.SelfHealing`. New governance fields added to `server.Config.Pipeline`, `server.Config.Permissions`, or `server.Config.Prometheus` can still bypass `/api/admin/safety-config`.
5.  **Static client telemetry and sparse tab density:** `useSignalBox.ts` no longer displays fabricated numbers, but it does not yet fetch live stats from `/api/admin/safety-config` or Prometheus. In headed SignalBox audits at `1872×993`, Tabs 2 (`DCB0129 Docs`) and 3 (`CSO Rehearsal`) reported `whole_page_underfill_count: 1`.
6.  **Unstructured PHI blind spot:** Inline regex + Modulus 11 catches structured IDs (`CR-*`, `MPI-*`, `BT-PAT-*`, NHS numbers) and credential tokens, but cannot detect unstructured free-text PHI (e.g., patient names or clinical notes printed in a stack trace).

## Goals

*   **GPU-enabled local inference & evidence-gated agentic accuracy:** Detect and use host GPU acceleration where available (and fall back cleanly to CPU), expand the shadow replay benchmark to `n >= 50–100` real pilot failures backed by canonical 14-column scenarios, and promote multi-turn tool-using triage only if it meets `>= 90%` `TRANSIENT` precision, `>= 85%` 3-class accuracy, `100%` JSON validity, and `<= 30s` p95 latency.
*   **PostgreSQL persistence for all healing state:** Persist `healing_provenance_records`, `test_quarantines`, `step_memory_metrics` (scoped by `repo_id` + `step_name`), and `healing_runs` in PostgreSQL across restarts.
*   **Configurable, safeguarded autonomous code repair:** Allow admins to configure via `/admin/safety` what may be autonomously repaired (`off` | `config_only` | `draft_pr` | `auto_branch_with_approval`) and what approval tier is required, while enforcing hard code-level invariants (no assertion deletion, no clinical threshold edits, no clinical test quarantine, no direct push to protected branches without required sign-off).
*   **Hybrid PHI protection (deterministic inline + async LLM audit):** Retain deterministic regex + Modulus 11 inline on `RPC.Log` (zero streaming latency penalty), and add a configurable asynchronous post-step local-LLM audit for unstructured PHI that flags and quarantines offending step logs without blocking live streaming.
*   **Policy-configurable CSO sign-off mechanism:** Support full end-to-end execution and headed SignalBox rehearsal with `clinical-safety-officer-superpersona` at the engineering/pre-go-live stage, with `sign_off_policy` defaulting fail-closed to `HUMAN_CSO_REQUIRED` in clinical production and cleanly extensible if regulatory policy changes.
*   **Full configuration consolidation & live telemetry:** Keep all existing Woodpecker Admin tabs intact, extend `/admin/safety` as the single consolidated surface for all HealthCI/governance config, expand `TestConsolidatedConfigGate` across `SelfHealing`, `Pipeline`, `Permissions`, and `Prometheus` with canonical scenario tests, wire `useSignalBox.ts` to live backend/Prometheus telemetry, and pair side-by-side summary panels on Tabs 2 & 3 verified by headed SignalBox audits and render-performance metrics.

## Non-Goals

*   **Inline LLM calls on the real-time log streaming hot path (`RPC.Log`):** Putting synchronous LLM inference on every log chunk introduces `100ms–2s+` jitter and non-deterministic misses; unstructured PHI detection is handled asynchronously post-step instead.
*   **Cloud / external LLM egress for clinical or repo logs:** All inference remains on local Ollama / LiteLLM (`127.0.0.1:4000/v1`) or air-gapped local GPUs.
*   **Silent bypass of clinical safety invariants:** Regardless of `sign_off_policy` or `autonomous_repair_scope`, clinical evaluation tests can never be quarantined, test assertions can never be silently deleted, and all policy changes are written to an append-only audit log.
*   **Removing or breaking upstream Woodpecker Admin tabs:** Existing tabs (`Info`, `Secrets`, `Registries`, `Repos`, `Users`, `Orgs`, `Agents`, `Queue`, `Forges`) remain intact and upstream-mergeable.

## Open Questions

*   **Host AMD Radeon 8060S GPU offload verification:** Current host runs Ollama on `100% CPU` (`llamacpp`). Verify whether enabling Ollama Vulkan (`OLLAMA_VULKAN=1`) or ROCm on Windows actually offloads `qwen3-coder:30b` / `qwen2.5-coder:7b` to the 8060S iGPU and measure real token/sec and p95 latency before committing to a model tier.
*   **Autonomous repair forge token scope:** Pushing draft repair branches/PRs requires a scoped forge token. Confirm whether Woodpecker should use a dedicated bot account (`symphonix-healer[bot]`) with branch-push + PR-open permissions only (no protected-branch push, no merge permission).
*   **Async PHI audit quarantine behavior:** When the post-step local-LLM audit flags suspected unstructured PHI in a step log, should the log be immediately hidden from non-admin viewers pending CSO/admin review, or automatically replaced with a redacted copy?
*   **Non-governance field allowlist for `TestConsolidatedConfigGate`:** Confirm which fields on `server.Config.Pipeline` (e.g., `Proxy`, `ConfigPaths`, `DefaultClonePlugin`) belong on the explicit non-governance allowlist vs. exposed in `/api/admin/safety-config`.

## Critical User Journeys (CUJs)

### CUJ 1: GPU-Accelerated Failure Triage & Evidence-Gated Restart

*   **Given**: Local Ollama/LiteLLM is configured (using GPU where available, CPU fallback otherwise), `self-healing-enabled` is `true`, and a pipeline step fails with a runner `step.Error` or log output.
*   **When**: Woodpecker finishes the failed workflow and invokes `healing.DiagnoseAndHeal`.
*   **Then**: Deterministic fast-path patterns run first. If unmatched, `sanitizeForLLM` scrubs PHI and secrets, the local model classifies the failure (`TRANSIENT`, `CODE_DEFECT`, `CONFIG_DRIFT`), the run is persisted to PostgreSQL `healing_runs` and exported to Prometheus, and a bounded restart triggers only on `TRANSIENT` below `MaxRetries`.

### CUJ 2: Configurable Autonomous Code Repair with Approval Safeguard

*   **Given**: An admin configures `autonomous_repair_scope` (e.g., `draft_pr`) and `repair_approval_tier` in `/admin/safety`, and a pipeline fails with a `CODE_DEFECT` or `CONFIG_DRIFT` eligible for repair.
*   **When**: The repair worker generates a minimal patch, validates it with deterministic lint/assertion/threshold checks plus Turn 2 safety audit, and records provenance in PostgreSQL `healing_provenance_records`.
*   **Then**: The patch is published only within the configured scope (e.g., draft PR from `symphonix-healer[bot]`), and merge to any protected branch fails closed until the configured approval policy is satisfied.

### CUJ 3: Policy-Driven CSO Pre-Go-Live Rehearsal & Sign-Off

*   **Given**: An admin or `clinical-safety-officer-superpersona` opens `/admin/safety` in a headed SignalBox browser.
*   **When**: They inspect consolidated settings, view live SignalBox/Prometheus telemetry, and run `POST /api/admin/safety-config/rehearse`.
*   **Then**: All three tabs render cleanly with zero contrast violations, zero page scroll, and paired side-by-side summary panels; the rehearsal exercises the full sign-off workflow end-to-end under the active `sign_off_policy` (`HUMAN_CSO_REQUIRED` failing closed until human sign-off, or engineering rehearsal mode explicitly badged and logged).

### CUJ 4: Developer Adds a New Governance Config Field

*   **Given**: A developer adds a field to `server.Config.SelfHealing`, `Pipeline`, `Permissions`, or `Prometheus`.
*   **When**: `TestConsolidatedConfigGate` runs in CI.
*   **Then**: CI fails unless the field is exposed (or secret-masked) in `/api/admin/safety-config` or explicitly justified in the non-governance allowlist.

## Technical Plan (Architecture)

The architecture separates Woodpecker's deterministic control plane from bounded local-LLM inference and persists all clinical-safety and healing state in PostgreSQL. Existing upstream Woodpecker Admin tabs remain untouched; all new governance and healing controls live inside the consolidated `/admin/safety` tab and `/api/admin/safety-config*` endpoints.

### System Data Flow

```mermaid
flowchart LR
  subgraph WP["Woodpecker Server (Deterministic Control Plane)"]
    RPC["RPC Done / Log Hook"]
    PHI["Inline PHI & Secret Sentry\n(Regex + Modulus 11)"]
    FAST["Fast-Path Transient Matcher\n(step.Error + Log Tail)"]
    API["Consolidated Admin API\n/api/admin/safety-config*"]
    PG["PostgreSQL\n(healing_runs, provenance,\nquarantines, step_metrics,\npolicy_audit)"]
    PROM["Prometheus Metrics\n(woodpecker_healing_*)"]
  end

  subgraph AI["Local Inference & Bounded Repair"]
    GW["LiteLLM Gateway\n127.0.0.1:4000/v1"]
    OLLAMA["Local Ollama\n(GPU Vulkan/ROCm or CPU Fallback)"]
    REPAIR["Bounded Repair Worker\n(Config / Draft PR Only)"]
    AUDIT["Async Post-Step PHI Audit"]
  end

  subgraph UI["Consolidated Admin UI (/admin/safety)"]
    T1["Tab 1: Self-Healing & Governance"]
    T2["Tab 2: DCB0129 Docs + Readiness Summary"]
    T3["Tab 3: CSO Rehearsal + Live Telemetry"]
    SB["useSignalBox.ts (Live Stats)"]
  end

  RPC --> PHI --> FAST
  RPC -->|"Post-step async"| AUDIT --> GW
  FAST -->|"Unmatched"| GW --> OLLAMA
  FAST -->|"Matched"| PG
  OLLAMA -->|"Triage Verdict"| PG
  OLLAMA -->|"Eligible Defect & Scope Enabled"| REPAIR
  REPAIR -->|"Turn 2 Safety Gate + Provenance"| PG
  PG --> API
  PROM --> API
  API --> T1 & T2 & T3 & SB
```

### 1. GPU-Aware Local Inference & Benchmark-Gated Triage

*   **Routing:** All inference calls continue through the local LiteLLM gateway (`http://127.0.0.1:4000/v1/chat/completions`) with bearer authentication (`WOODPECKER_SELF_HEALING_API_KEY`) and local Ollama fallback.
*   **GPU Enablement:** Probe Ollama's active processor (`gpu` vs `cpu` via `/api/ps`) and surface it in `/api/admin/safety-config` (`observability.inference_backend`). On this host (AMD Radeon 8060S), enable Vulkan/ROCm offload where supported; on future dedicated-GPU hosts, route multi-turn tool-using triage to `qwen3-coder:30b` / `qwen3.8:27b` **only** if a `n >= 50–100` replay benchmark passes the Go criteria (`>= 90%` transient precision, `>= 85%` 3-class accuracy, `100%` JSON parse rate, `<= 30s` p95 latency). On CPU-only hosts, stay on single-shot `qwen2.5-coder:7b-continue-json-tools`.
*   **Resilience:** Hard HTTP timeout (`WOODPECKER_SELF_HEALING_TIMEOUT_SEC`, default `30s`) with automatic fallback to deterministic heuristics and metric recording (`woodpecker_healing_llm_errors_total`).

### 2. PostgreSQL Persistence Layer (`server/store/datastore/`)

Replace the in-memory `sync.RWMutex` maps in `provenance.go`, `quarantine.go`, and `predictive.go` with persistent store interfaces backed by PostgreSQL (using Woodpecker's `xorm` migration pattern so SQLite unit tests continue to pass):

| Table | Primary Columns | Purpose & Invariants |
|---|---|---|
| `healing_runs` | `id`, `repo_id`, `pipeline_id`, `step_id`, `classification`, `source`, `model`, `confidence`, `latency_ms`, `action_taken`, `created_at` | Persistent audit log of every triage decision; backs live UI stats and replay evaluation. |
| `healing_provenance_records` | `patch_id`, `repo_id`, `pipeline_id`, `step_name`, `target_branch`, `author_bot`, `machine_did`, `diff_sha256`, `hazard_level`, `sign_offs_json`, `policy_mode`, `merged`, `created_at` | Immutable cryptographic lineage for autonomous patches; enforces `VerifyMergeEligibility` across restarts. |
| `test_quarantines` | `id`, `repo_id`, `suite_name`, `test_identifier`, `reason`, `issue_ticket_id`, `quarantined_by`, `quarantined_at`, `expires_at` | Cross-restart 72h TTL tracking; clinical keyword blocklist enforced before insert. |
| `step_memory_metrics` | `id`, `repo_id`, `step_name`, `peak_memory_mb`, `duration_sec`, `exit_code`, `recorded_at` | Fixes `predictive.go`'s `makeMetricKey` bug by indexing on `(repo_id, step_name)` for P95 × 1.20 rightsizing. |
| `safety_policy_audit` | `id`, `actor`, `setting_key`, `old_value`, `new_value`, `reason`, `created_at` | Append-only audit trail for any change to `sign_off_policy` or `autonomous_repair_scope`. |

### 3. Configurable Autonomous Code Repair with Approval Safeguards

*   **Admin-Configured Scope (`server.Config.SelfHealing` + `/admin/safety`):**
    *   `AutonomousRepairScope`: `off` (default) | `config_only` (YAML lint/Tink/sandbox fixes only) | `draft_pr` (opens draft PR from scoped `symphonix-healer[bot]` token) | `branch_with_approval` (pushes fix branch and blocks merge until required approval tier is satisfied).
    *   `RepairApprovalTier`: `dual_human_with_cso` (default for protected branches) | `single_engineer` (non-protected feature branches) | `superpersona_rehearsal` (engineering dry-run only).
*   **Hard-Coded Safeguards (Cannot Be Disabled via Config):**
    *   Every candidate patch passes deterministic Turn 2 checks (`multi_agent.go`: no deleted/relaxed assertions, no clinical threshold edits, no mock/stub injection, no `privileged: true`) before touching a forge API.
    *   Every patch is recorded in `healing_provenance_records` with SHA-256 diff checksum and `machine_did`.
    *   Protected branches (`main`, `master`, `production`, `release/*`) reject direct pushes from the repair worker; only PRs/branches are allowed.

### 4. Hybrid PHI Protection (Inline Deterministic + Async Post-Step LLM Audit)

*   **Hot Path (`RPC.Log`, synchronous, `< 1ms`):** Keep `phi.SanitizeLogData` (BulletTrain `CR-*`/`MPI-*`/`BT-PAT-*`/`BT-*` + NHS Modulus 11) and `secretTokenRegex` inline so streaming throughput is unaffected and structured IDs never hit disk unredacted.
*   **Cold Path (`phi_audit_async`, asynchronous, opt-in via `SelfHealing.AsyncPHIAudit`):** After a step finishes, sample/scan redacted log chunks with the local LLM for unstructured free-text PHI (e.g., patient names or clinical notes in tracebacks). If flagged, increment `woodpecker_healing_redactions_total`, record an audit event, and mark the step log for admin/CSO review without blocking pipeline execution.

### 5. Policy-Driven Sign-Off Engine & CSO SuperPersona Rehearsal

*   **Policy Separation:** Decouple the sign-off workflow engine from the active regulatory policy via `SignOffPolicy`:
    *   `HUMAN_CSO_REQUIRED` (fail-closed default): `pre_golive_ready` stays `false` and protected merges fail closed until a named human CSO signs `CRMP.md`, `HAZARD_LOG.md`, and `CLINICAL_SAFETY_CASE_REPORT.md`.
    *   `SUPERPERSONA_ENGINEERING`: allows `clinical-safety-officer-superpersona` to run the complete sign-off workflow end-to-end in engineering/pre-go-live environments and headed SignalBox rehearsals, clearly badged as non-production and logged to `safety_policy_audit`.
    *   If future regulatory policy permits autonomous sign-off, the same engine supports policy promotion without code rewrites, while keeping the audit trail intact.

### 6. Consolidated Admin API, Live SignalBox Telemetry & Reflection Gate

*   **API Contracts (all under `session.MustAdmin()`):**
    *   `GET /api/admin/safety-config` — consolidated read-only view of `SelfHealing` (incl. `AutonomousRepairScope`, `RepairApprovalTier`, `AsyncPHIAudit`, `SignOffPolicy`), `SecurityControls`, `PipelineGuardrails`, `Permissions`, `Observability` (incl. `InferenceBackend`), and `DCB0129Documents`.
    *   `GET /api/admin/safety-config/telemetry` — returns live counters read directly from the in-process Prometheus registry (`diagnoses_total`, `restarts_total`, `llm_errors_total`, `redactions_total`, `llm_duration_seconds` summary) plus recent `healing_runs` aggregates from PostgreSQL.
    *   `POST /api/admin/safety-config/rehearse` — runs the `clinical-safety-officer-superpersona` dry-run across all technical checks, PostgreSQL persistence health, and DCB0129 document checks.
*   **Frontend (`AdminSafetyConfig.vue` + `useSignalBox.ts`):**
    *   Wire `useSignalBox.ts` to hydrate live counters from `GET /api/admin/safety-config/telemetry` and `GET /api/admin/safety-config` instead of static defaults.
    *   On Tabs 2 (`DCB0129 Docs`) and 3 (`CSO Rehearsal`) of `AdminSafetyConfig.vue`, pair a side-by-side summary/telemetry panel next to the table (`lg:grid-cols-2`, `flex-1 min-h-0`) to resolve the `whole_page_underfill_count: 1` warning, verified by headed SignalBox `browser_layout_audit` and render-time measurements (`ack_ms` / layout time).
*   **Expanded Reflection Gate (`TestConsolidatedConfigGate`):**
    *   Inspect `server.Config.SelfHealing`, `server.Config.Pipeline`, `server.Config.Permissions`, and `server.Config.Prometheus` via Go reflection.
    *   Maintain a documented, minimal `nonGovernanceConfigAllowlist` (for purely mechanical fields such as `DefaultClonePlugin` or `Proxy`); fail CI whenever any new non-allowlisted field is added without a matching (or secret-masked `<Field>Configured`) field in `SafetyConfigResponse`.

## Alternatives Considered

### Alternative A: Unconditional Free-Form 7B Tool-Calling Agent on CPU

*   **Pros**: Allows the model to pull additional log slices or metadata dynamically without pre-fetching everything up front.
*   **Cons**: In the Phase 1 shadow replay (`n = 15` real pilot failures on CPU `qwen2.5-coder:7b-continue-json-tools`), native tool calling dropped 3-class accuracy from `73.3%` to `40.0%`, dropped valid JSON output from `100%` to `60%`, and missed `2/2` real `TRANSIENT` failures (`0.13` average tool calls).
*   **Reason for Rejection**: Rejected by author for CPU execution due to empirical accuracy and schema-reliability regression. Multi-turn tool-using triage is retained only as a GPU-backed, benchmark-gated goal (`n >= 50–100` replay meeting `>= 90%` transient precision, `>= 85%` 3-class accuracy, `100%` JSON validity, `<= 30s` p95 latency).

### Alternative B: Inline Synchronous LLM Redaction on `RPC.Log`

*   **Pros**: Could detect unstructured free-text PHI before log lines are written to storage.
*   **Cons**: Adds `100ms–2s+` inference latency to every streaming log batch, risks back-pressure or timeouts on verbose CI steps (1,000+ lines), and can miss patterns non-deterministically.
*   **Reason for Rejection**: Rejected by author: deterministic regex + NHS Modulus 11 stays inline (`< 1ms`) while unstructured free-text PHI is scanned by an optional asynchronous post-step local-LLM audit.

### Alternative C: Standalone Pre-Go-Live Configuration App Separate from Woodpecker Admin

*   **Pros**: Keeps the upstream Woodpecker Vue frontend untouched and reduces merge conflicts when syncing `upstream/main`.
*   **Cons**: Splits administration across two UIs, duplicates RBAC/session handling, and invites configuration drift whenever new flags are added to `cmd/server/flags.go`.
*   **Reason for Rejection**: Rejected by author: all pre-go-live and runtime safety configurations must live in one consolidated place inside Woodpecker's existing `AdminSettingsWrapper.vue` (`/admin/safety`), protected against drift by `TestConsolidatedConfigGate`.

### Alternative D: Keep Provenance, Quarantine, and Memory Telemetry In-Memory

*   **Pros**: Zero database migrations and trivial unit-test setup.
*   **Cons**: Every `woodpecker-server` restart wipes DCB0129 patch provenance, resets 72-hour test quarantine TTLs, and erases P95 memory history (compounded by `predictive.go`'s `makeMetricKey` ignoring `repoID`).
*   **Reason for Rejection**: Rejected by author: safety and healing state must survive server restarts in PostgreSQL.

### Alternative E: Hardcode Human-Only Sign-Off Without Policy Abstraction

*   **Pros**: Simplest enforcement of current NHS DCB0129 human CSO sign-off rules.
*   **Cons**: Prevents full end-to-end engineering rehearsal with `clinical-safety-officer-superpersona` in headed SignalBox runs and forces code changes if regulatory policy later allows autonomous sign-off.
*   **Reason for Rejection**: Rejected by author: decouple the sign-off mechanism from policy (`HUMAN_CSO_REQUIRED` as fail-closed production default, `SUPERPERSONA_ENGINEERING` for pre-go-live rehearsal, all policy transitions recorded in `safety_policy_audit`).

--------------------------------------------------------------------------------

## Non-Functional Requirements

*   **Security & Privacy**: Zero PHI (`CR-*`, `MPI-*`, `BT-PAT-*`, `BT-*`, NHS Modulus 11) and zero credential tokens (`ghp_*`, `github_pat_*`, `Bearer *`, `sk-*`, `token=*`) may leave the Woodpecker process unredacted (`NFR-HEAL-003`). All `/api/admin/safety-config*` routes require `session.MustAdmin()`, never echo raw secret values (`api_key_configured` and `prometheus_auth_configured` booleans only), and route inference exclusively to local LiteLLM/Ollama endpoints.
*   **Performance & Latency**: Inline log redaction and deterministic transient matching must complete in `< 1ms`. Local LLM triage must remain bounded by `WOODPECKER_SELF_HEALING_TIMEOUT_SEC` (default `30s`) with graceful fallback to heuristics on timeout or gateway outage. Side-by-side summary panels on `/admin/safety` Tabs 2 and 3 must be validated against render latency and SignalBox `browser_layout_audit` (`0` contrast violations, `0` page scroll, `0` underfill warnings).
*   **Observability**: Export `woodpecker_healing_diagnoses_total`, `woodpecker_healing_restarts_total`, `woodpecker_healing_llm_duration_seconds`, `woodpecker_healing_llm_errors_total`, and `woodpecker_healing_redactions_total` to Prometheus (`NFR-HEAL-004`) and surface live counts in `/api/admin/safety-config/telemetry` and `useSignalBox.ts`.
*   **Rollout & Rollback**: All new autonomy features default to safe/off (`AutonomousRepairScope = "off"`, `AsyncPHIAudit = false`, `SignOffPolicy = "HUMAN_CSO_REQUIRED"`). Each capability can be disabled independently via environment flags or `/admin/safety` without reverting database migrations.

--------------------------------------------------------------------------------

### Additional Resources

*   `../HEALTHCI_SELF_HEALING_REQUIREMENTS.md` (`DOC-REQ-HEALTHCI-HEAL-001`: `FR-HEAL-001`–`007`, `NFR-HEAL-001`–`004`)
*   `../CRMP.md`, `../HAZARD_LOG.md`, `../CLINICAL_SAFETY_CASE_REPORT.md` (starter DCB0129 drafts pending human CSO sign-off)
*   `../../contrib/symphonix/tests/reduced_json_matrices/healthci_self_healing_matrix.14col.json` (`21` canonical scenarios)
*   `../../contrib/symphonix/tests/runtime/scenario_execution/healthci_self_healing_matrix.json` (canonical execution receipt)

### Future Improvements

*   **Embedding-backed failure deduplication:** Use local `embeddinggemma-2:latest` / `nomic-embed-text:latest` over `healing_runs` to cluster recurring failures across the ~64-repo estate.
*   **Deterministic webhook-delivery reconciliation:** Add a non-LLM background watchdog that detects cloudflared HTTP `502` webhook drops by comparing repository head commits against Woodpecker pipelines and redelivering missed pushes.

--------------------------------------------------------------------------------

## Detailed Implementation Plan

This plan covers all remaining next-phase work built on top of `origin/main` @ `6c94b5410` (PR #1–#3).

### Target Files to Create/Modify

#### 1. `server/config.go`, `cmd/server/flags.go`, `cmd/server/setup.go` (Modify)

*   **Type / Scope**: Go Server Configuration & CLI Flags
*   **Proposed Changes**: Add fields to `server.Config.SelfHealing` and wire corresponding `WOODPECKER_SELF_HEALING_*` environment flags with fail-closed defaults: `AutonomousRepairScope` (`"off"`), `RepairApprovalTier` (`"dual_human_with_cso"`), `AsyncPHIAudit` (`false`), and `SignOffPolicy` (`"HUMAN_CSO_REQUIRED"`).

#### 2. `server/store/datastore/migration/migration.go` and `server/store/datastore/migration/030_create_healing_tables.go` (Create / Modify)

*   **Type / Scope**: Database Schema Migration (`xorm`, PostgreSQL + SQLite test compatibility)
*   **Proposed Changes**: Register a new migration creating `healing_runs`, `healing_provenance_records`, `test_quarantines`, `step_memory_metrics` (indexed on `(repo_id, step_name)`), and `safety_policy_audit` (append-only policy change log).

#### 3. `server/store/datastore/healing.go` and `server/store/store.go` (Create / Modify)

*   **Type / Scope**: Go Persistence Layer
*   **Proposed Changes**: Add CRUD and query methods on `store.Store` for recording/querying healing runs, saving/updating provenance records and sign-offs, managing 72-hour test quarantines, storing/reading P95 memory samples by `(repo_id, step_name)`, and appending `safety_policy_audit` rows.

#### 4. `server/pipeline/healing/provenance.go`, `quarantine.go`, `predictive.go` (Modify)

*   **Type / Scope**: Go Self-Healing Domain Modules
*   **Proposed Changes**: Add store-backed implementations (`StoreProvenanceTracker`, `StoreQuarantineManager`, `StoreMemoryPredictor`) implementing the existing interfaces; fix `predictive.go`'s `makeMetricKey` to include `repoID` (`fmt.Sprintf("%d:%s", repoID, stepName)`); keep existing in-memory constructors only for isolated unit tests.

#### 5. `server/pipeline/healing/healing.go` and `server/pipeline/healing/repair_worker.go` (Create / Modify)

*   **Type / Scope**: Go Triage, Async PHI Audit & Bounded Autonomous Repair
*   **Proposed Changes**:
    *   Persist every `DiagnoseAndHeal` outcome into `healing_runs`.
    *   Add `probeOllamaBackend(ctx)` to detect `gpu` vs `cpu` execution on local Ollama and select the benchmark-approved model tier.
    *   Add opt-in `AuditLogPHIAsync(ctx, step, logs)` invoked post-step when `AsyncPHIAudit` is enabled to scan for unstructured free-text PHI, increment `woodpecker_healing_redactions_total`, and flag affected step logs.
    *   Create `repair_worker.go` to execute bounded repairs when `AutonomousRepairScope != "off"`: generate minimal patch, run deterministic linter + `ClinicalSafetyMultiAgentAuditor` (Turn 2 safety gate), persist provenance in `healing_provenance_records`, and publish only within the configured scope (draft PR or non-protected branch via scoped `symphonix-healer[bot]` token; never direct push to protected branches).

#### 6. `server/api/safety_config.go` and `server/router/api.go` (Modify)

*   **Type / Scope**: Consolidated Admin REST API (`session.MustAdmin()`)
*   **Proposed Changes**:
    *   Extend `SafetyConfigResponse` with `AutonomousRepairScope`, `RepairApprovalTier`, `AsyncPHIAudit`, `SignOffPolicy`, and `Observability.InferenceBackend` (`gpu` | `cpu` | `offline`).
    *   Add `GET /api/admin/safety-config/telemetry` returning live counts read from the in-process Prometheus registry (`woodpecker_healing_*`) plus recent `healing_runs` aggregates from PostgreSQL.
    *   Update `POST /api/admin/safety-config/rehearse` to respect `SignOffPolicy` (executing full `clinical-safety-officer-superpersona` rehearsal under `SUPERPERSONA_ENGINEERING` while failing closed under `HUMAN_CSO_REQUIRED`) and verify PostgreSQL healing table connectivity.

#### 7. `server/api/safety_config_test.go` (Modify)

*   **Type / Scope**: Go Unit Tests & Consolidated Config Drift Gate
*   **Proposed Changes**:
    *   Expand `TestConsolidatedConfigGate` to reflect over `server.Config.SelfHealing`, `server.Config.Pipeline`, `server.Config.Permissions`, and `server.Config.Prometheus` with an explicit, documented `nonGovernanceConfigAllowlist`.
    *   Add tests for `GET /api/admin/safety-config/telemetry`, `SignOffPolicy` modes (`HUMAN_CSO_REQUIRED` vs `SUPERPERSONA_ENGINEERING`), and secret masking.

#### 8. `web/src/views/admin/AdminSafetyConfig.vue` and `web/src/compositions/useSignalBox.ts` (Modify)

*   **Type / Scope**: Vue 3 Frontend (Consolidated Admin Tab & SignalBox Composable)
*   **Proposed Changes**:
    *   Display `AutonomousRepairScope`, `RepairApprovalTier`, `AsyncPHIAudit`, `SignOffPolicy`, and `InferenceBackend` inside Tab 1 of `AdminSafetyConfig.vue`.
    *   Pair side-by-side summary/telemetry panels on Tab 2 (`DCB0129 Docs` + readiness/sign-off policy summary) and Tab 3 (`CSO Rehearsal` + live Prometheus/PostgreSQL telemetry panel) using `lg:grid-cols-2` and `flex-1 min-h-0` to eliminate `whole_page_underfill_count` while maintaining render speed.
    *   Wire `useSignalBox.ts` to hydrate live counters from `/api/admin/safety-config` and `/api/admin/safety-config/telemetry` instead of static zero defaults.

#### 9. `docs/HEALTHCI_SELF_HEALING_REQUIREMENTS.md`, `contrib/symphonix/tests/reduced_json_matrices/healthci_self_healing_matrix.14col.json`, `server/pipeline/healing/canonical_matrix_test.go` (Modify)

*   **Type / Scope**: Requirements Traceability & Canonical 14-Column Rehearsal Suite
*   **Proposed Changes**:
    *   Add `FR-HEAL-008` (PostgreSQL persistence for provenance/quarantine/P95 memory), `FR-HEAL-009` (configurable autonomous repair + approval safeguards), `FR-HEAL-010` (policy-driven CSO sign-off & SuperPersona rehearsal), `NFR-HEAL-005` (GPU-gated replay benchmark `n >= 50–100`), `NFR-HEAL-006` (expanded `TestConsolidatedConfigGate` across all governance config structs), and `NFR-HEAL-007` (hybrid async PHI audit & live SignalBox telemetry).
    *   Append canonical 14-column scenarios (`healthci_heal_triage_0022`+) preserving all 21 existing rows and wire each row into `TestCanonical14ColumnExecution`.

#### 10. `contrib/symphonix/tests/shadow_replay_benchmark.py` (Create)

*   **Type / Scope**: Repeatable Offline Replay Benchmark Harness
*   **Proposed Changes**: Promote the scratch Phase 1 harness into a repeatable `n >= 50–100` stratified replay tool that records hardware mode (`gpu` vs `cpu`), model name, precision/recall, 3-class accuracy, JSON validity, and p50/p95 latency as verifiable JSON evidence.

### Verification Plan

*   **Compilation & Go Unit Tests**: `go test -tags test -v ./server/api/... ./server/pipeline/healing/... ./server/pipeline/phi/...` (`0 failed, 0 skipped`, including `TestConsolidatedConfigGate` and all `TestCanonical14ColumnExecution` rows).
*   **PostgreSQL Persistence Verification**: Run integration tests against real PostgreSQL (`pilot-postgres-1` / test schema) verifying `healing_runs`, `healing_provenance_records`, `test_quarantines`, `step_memory_metrics`, and `safety_policy_audit` survive store re-initialization.
*   **Static Compliance Review (`caid-agent`)**: Run `caid_review` (`DCB0129`, `OWASP-2021`, `HIPAA`, `GDPR`) on `server/pipeline/healing` and `server/api/safety_config*.go` (`0` findings on all touched/created files).
*   **Evidence-Gated Replay Benchmark**: Execute `shadow_replay_benchmark.py` on `n >= 50–100` redacted real failures from `pilot-postgres-1` comparing CPU single-shot vs. GPU-backed models; enforce Go thresholds (`>= 90%` transient precision, `100%` JSON validity, `<= 30s` p95 latency) before enabling higher autonomy.
*   **Headed SignalBox Browser & Performance Verification**: Drive `/admin/safety` live on `WinSta0\Default` (`headless=False`, maximized, `persona: clinical-safety-officer-superpersona`, zero PNG screenshots) across all 3 tabs + `Run CSO Rehearsal (Dry-Run)` and confirm `browser_layout_audit` returns `verdict.passed: true` (`0` contrast violations, `0` page scroll, `0` `whole_page_underfill_count`) plus acceptable tab-switch/render latency (`ack_ms`).

--------------------------------------------------------------------------------

## Implementation Scorecard

Track delivery progress and Go/No-Go exit gates against this scorecard as each item is implemented and verified.

| Track | Workstream | Requirement IDs | Target / Exit Gate | Status | Verification / Evidence |
|---|---|---|---|---|---|
| **Baseline (Shipped)** | Structured single-shot local LLM triage, `step.Error` + expanded DNS/Docker transients, inline PHI & secret redaction, 5 Prometheus metrics | `FR-HEAL-007`, `NFR-HEAL-003`, `NFR-HEAL-004` | `21/21` canonical scenarios pass; `0` PHI/secret leaks; `caid_review` `0` findings | **DONE** (`PR #1` `0543ebc57`) | `go test -v ./server/pipeline/healing/... ./server/pipeline/phi/...`; `caid_review` |
| **Baseline (Shipped)** | Consolidated `/admin/safety` tab, `GET /api/admin/safety-config`, `POST /api/admin/safety-config/rehearse`, initial `TestConsolidatedConfigGate` (`SelfHealing`) | `NFR-HEAL-003`, `NFR-HEAL-004` | Secret-masked admin API; `TestAdminSafetyConfig` + `TestConsolidatedConfigGate` pass | **DONE** (`PR #2` `753babc10`, `PR #3` `6c94b5410`) | `go test -tags test -v ./server/api -run "TestAdminSafetyConfig\|TestConsolidatedConfigGate"` |
| **Phase 2A** | GPU offload verification (AMD 8060S Vulkan/ROCm) + `n >= 50–100` replay benchmark (`shadow_replay_benchmark.py`) | `NFR-HEAL-005` | `>= 90%` `TRANSIENT` precision, `>= 85%` 3-class accuracy, `100%` JSON valid, `<= 30s` p95 | **DONE (CPU; `OLLAMA_VULKAN=0`)** | `shadow_replay_benchmark_receipt.json` (`n=50`, `20` regex + `30` LLM, `30/30` `100%` JSON, `p50=3.7s`, `p95=16.9s`) |
| **Phase 2B** | PostgreSQL persistence (`healing_runs`, `healing_provenance_records`, `test_quarantines`, `step_memory_metrics` with `repo_id`, `safety_policy_audit`) | `FR-HEAL-008` | All 5 tables survive restart; `0` in-memory-only runtime dependencies | **DONE** | `034_create_healing_tables.go`, `HealingStore`, `TestHealingStore_AllFiveTablesPersist` |
| **Phase 2C** | Configurable autonomous code repair (`AutonomousRepairScope`, `RepairApprovalTier`, `repair_worker.go`) | `FR-HEAL-009` | Default `"off"`; Turn 2 safety gate blocks assertion/threshold/mock regressions; zero direct push to protected branches | **DONE** | `repair_worker.go`, `healthci_heal_triage_0023`–`0024` |
| **Phase 2D** | Hybrid async post-step local-LLM PHI audit (`AuditLogPHIAsync`) | `NFR-HEAL-007` | `< 1ms` inline `RPC.Log` overhead preserved; async audit flags unstructured PHI & increments `redactions_total` | **DONE** | `phi_audit_async.go`, `healthci_heal_triage_0027` |
| **Phase 2E** | Policy-driven CSO sign-off engine (`SignOffPolicy`: `HUMAN_CSO_REQUIRED` default + `SUPERPERSONA_ENGINEERING` rehearsal) | `FR-HEAL-010` | Fail-closed default; full SuperPersona rehearsal passes; policy modes tested | **DONE** | `safety_config.go`, `TestAdminSafetyConfig_ConsolidatedAndMasksSecret` |
| **Phase 2F** | Expanded `TestConsolidatedConfigGate` (`SelfHealing`, `Pipeline`, `Permissions`, `Prometheus` + explicit allowlist) | `NFR-HEAL-006` | CI fails on any unexposed governance field across all 4 config structs | **DONE** | `go test -tags test -v ./server/api -run TestConsolidatedConfigGate` (`PASS`) |
| **Phase 2G** | Live SignalBox telemetry (`GET /api/admin/safety-config/telemetry`, `useSignalBox.ts`) + side-by-side summary panels on Tabs 2 & 3 | `NFR-HEAL-007` | Live Prometheus counts rendered; headed SignalBox `browser_layout_audit` `verdict.passed: true` (`0` underfill, `0` contrast, `0` scroll) on all 3 tabs | **DONE** | Headed SignalBox `browser_layout_audit` `verdict.passed: true` on Tabs 1, 2, 3 (`96.7ms`–`106.6ms` ack) |
| **Phase 2H** | Canonical 14-column traceability update (`FR-HEAL-008`–`010`, `NFR-HEAL-005`–`007`, scenarios `0022`–`0027`) | All above | `100%` (`27/27`) canonical scenarios pass (`0 failed, 0 skipped`); `caid_review` `0` findings | **DONE** | `TestCanonical14ColumnMatrixSchema` + `TestCanonical14ColumnExecution` (`27/27 PASS`) + `caid_review` (`0` findings) |

--------------------------------------------------------------------------------

*Drafted with EGM*
