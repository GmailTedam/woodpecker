# Symphonix HealthCI: Autonomous Self-Healing Requirements Specification

**Document Identifier**: `DOC-REQ-HEALTHCI-HEAL-001`
**Standard Compliance**: DCB0129 / DCB0160 (Clinical Risk Management), ISO/IEC 42001 (AI Management System), IEC 62304 (Medical Device Software Lifecycle)
**Author**: Symphonix Health Forward Deployed Engineering (FDE) & Clinical AI Safety
**Status**: APPROVED
**Target Matrix**: `contrib/symphonix/tests/reduced_json_matrices/healthci_self_healing_matrix.14col.json`

---

## 1. Functional Requirements (FR)

### FR-HEAL-001: DCB0129 Autonomous Code Provenance Gate
* **Description**: Any code patch generated autonomously by an AI agent must carry immutable cryptographic provenance, machine DID lineage, unified diff checksums, and explicit DCB0129 Hazard Impact statements. Direct merges to protected branches (`main`, `master`, `production`, `release/*`) without human review are strictly forbidden.
* **Acceptance Criteria**:
  * **FR-HEAL-001-AC01**: Patch records must be attributed to `symphonix-healer[bot]` with machine identity `did:symphonix:agent:healer-v1` and compute a SHA-256 hash of the unified diff.
  * **FR-HEAL-001-AC02**: Merging to protected branches without human reviews must fail closed with `ErrDCB0129ProvenanceViolation`.
  * **FR-HEAL-001-AC03**: Protected branch merges require a minimum of 2 human reviews, at least one of which must be a certified Clinical Safety Officer (CSO). Non-CSO combinations must be rejected.
  * **FR-HEAL-001-AC04**: Merges to non-protected draft branches (`feature/*`, `heal/*`) are permitted without full CSO sign-off for iterative developer evaluation.

### FR-HEAL-002: Tiered Flaky Test Isolation with Clinical Immune Boundary
* **Description**: The CI engine must distinguish between non-clinical integration/UI flakes and clinical safety evaluation benchmarks. Clinical evaluations can never be quarantined under any circumstances.
* **Acceptance Criteria**:
  * **FR-HEAL-002-AC01**: Any attempt to quarantine tests in suites matching `clinical/*`, `evals/*`, `golden_dataset/*`, `sepsis`, `triage`, or `fhir` must immediately fail closed with `ErrClinicalTestCannotBeQuarantined`.
  * **FR-HEAL-002-AC02**: Non-clinical tests (e.g. UI layout timing, end-to-end browser animation flakes) may be quarantined with an auto-generated Jira/issue ticket ID.
  * **FR-HEAL-002-AC03**: Non-clinical quarantines enforce a strict 72-hour Time-to-Live (TTL). Once expired, `IsQuarantined` returns `false` with `ErrQuarantineExpired`, forcing test re-execution.

### FR-HEAL-003: Predictive Pre-emptive Resource Rightsizing
* **Description**: To prevent runtime Exit 137 (OOM) failures before container initialization, the system must utilize historical execution telemetry stored in PostgreSQL 16 to pre-allocate memory headroom.
* **Acceptance Criteria**:
  * **FR-HEAL-003-AC01**: Calculate the 95th percentile (P95) peak memory usage across historical runs of a specific pipeline step.
  * **FR-HEAL-003-AC02**: Apply a 20% safety headroom margin (`P95 * 1.20`). If the rightsized memory exceeds the step's default limit, pre-allocate the higher limit on startup.
  * **FR-HEAL-003-AC03**: In the absence of historical telemetry, safely fall back to the default configured limit without throwing errors.

### FR-HEAL-004: Self-Healing Pipeline Configurations (.woodpecker.yaml)
* **Description**: AST/YAML inspection must identify clinical CI compliance violations and generate interactive Unified Diffs for 1-click remediation.
* **Acceptance Criteria**:
  * **FR-HEAL-004-AC01**: Detect `L-CAID-10` Zero-Mock violations (such as `--mock`, `jest.mock`, `?demo=true`) and propose replacement with `--real-services`.
  * **FR-HEAL-004-AC02**: Detect plaintext secret usage without mandatory Google Tink AEAD keyset configuration (`WOODPECKER_ENCRYPTION_TINK_KEYSET_FILE`) and inject the required encryption keyset environment variable.
  * **FR-HEAL-004-AC03**: Detect unconstrained privileged containers (`privileged: true`) and propose unprivileged execution (`privileged: false`) with `RequiresCSOReview: true`.

### FR-HEAL-005: Multi-Agent Dual-Turn Cross-Check
* **Description**: Autonomous fixes proposed by a developer agent must undergo independent clinical scrutiny by a dedicated Clinical Safety Auditor agent persona prior to human presentation.
* **Acceptance Criteria**:
  * **FR-HEAL-005-AC01**: Turn 1 candidate patches that attempt to delete or relax test assertions (`assert.Equal`, `expect`, `require`) must be rejected with `HazardCritical`.
  * **FR-HEAL-005-AC02**: Turn 1 candidate patches that tamper with clinical decision thresholds (e.g. vital signs, triage cutoff scores, sensitivity bounds) must be rejected with `HazardCritical`.
  * **FR-HEAL-005-AC03**: Benign technical patches (e.g. package import path updates, compiler syntax corrections) that introduce no clinical risks must be approved with `HazardNegligible`.

### FR-HEAL-006: Bounded Counterfactual FHIR Synthetic Evaluations
* **Description**: When a clinical evaluation benchmark misses a sensitivity threshold, the system must generate minimal counterfactual test vectors across decision boundaries to diagnose sensitivity cliffs without distribution drift.
* **Acceptance Criteria**:
  * **FR-HEAL-006-AC01**: Perturbations must be bounded strictly to micro-intervals ($\pm 1.0\%$, $\pm 2.0\%$) around the decision boundary.
  * **FR-HEAL-006-AC02**: Output must adhere to standard FHIR R4 `Observation` JSON schemas, including valid LOINC coding and interpretation flags (`CRITICAL` vs `NORMAL`).

### FR-HEAL-007: Structured Local-LLM Triage & Expanded Deterministic Fast-Path
* **Description**: Based on the Phase 1 shadow-replay benchmark over 15 real failed pipelines from the Woodpecker pilot (6,965 failures vs. 2,638 successes), free-form 7B native tool-calling loops regressed to `60%` JSON parse rate and `0/2` transient recall, whereas deterministic context prefetch + single-shot `qwen2.5-coder:7b-continue-json-tools` achieved `100%` JSON parse rate, `100%` transient precision/recall, `+33.3%` 3-class accuracy lift over legacy regex (`73.3%` vs `40.0%`), and `24.7s` p95 latency on CPU. The refactor therefore replaces the missing `qwen2.5-coder:32b` default with `qwen2.5-coder:7b-continue-json-tools`, inspects `step.Error` alongside log tails, and expands deterministic transient patterns.
* **Acceptance Criteria**:
  * **FR-HEAL-007-AC01**: `matchTransientPatterns` must match `could not resolve host` and `dns server returned general failure` (derived from `BulletTrain#836 clone`) as `TRANSIENT` / `RESTART` without calling the LLM.
  * **FR-HEAL-007-AC02**: `analyzeFailure` must inspect `step.Error` alongside the log tail and classify `docker.proxy.sock` / `broken pipe` runner failures (derived from `tedtrade#180 plan-check`, `exit_code == 0`) as `TRANSIENT` / `RESTART`.
* **Traceability**: `healthci_heal_triage_0018`, `healthci_heal_triage_0019` (`server/pipeline/healing/healing.go`, `server/pipeline/healing/canonical_matrix_test.go`).

### FR-HEAL-008: Persistent Healing & Safety Store (PostgreSQL / xorm)
* **Description**: All self-healing runs, DCB0129 patch provenance records, 72-hour test quarantines, per-repo P95 memory telemetry (`repo_id + step_name`), and safety policy transitions must persist in PostgreSQL via `xorm` migration `034_create_healing_tables.go`.
* **Acceptance Criteria**:
  * **FR-HEAL-008-AC01**: `predictive.go` scopes telemetry keys by `repo_id:step_name` so two repositories with identical step names never collide.
  * **FR-HEAL-008-AC02**: `HealingStore` persists and retrieves all 5 tables across store re-initialization.
* **Traceability**: `healthci_heal_triage_0022` (`server/store/datastore/healing.go`, `server/pipeline/healing/predictive.go`).

### FR-HEAL-009: Configurable Autonomous Code Repair with Approval Safeguards
* **Description**: Administrators configure `AutonomousRepairScope` (`off` | `config_only` | `draft_pr` | `branch_with_approval`) and `RepairApprovalTier` in `/admin/safety`. Every repair candidate must pass Turn 2 clinical safety checks and DCB0129 provenance recording, and direct pushes to protected branches are hard-blocked.
* **Acceptance Criteria**:
  * **FR-HEAL-009-AC01**: Default scope `off` fails closed (`ErrAutonomousRepairDisabled`); `config_only` blocks non-config code patches.
  * **FR-HEAL-009-AC02**: Valid draft patches record SHA-256 provenance while protected-branch direct pushes fail closed (`ErrProtectedDirectPush`).
* **Traceability**: `healthci_heal_triage_0023`, `healthci_heal_triage_0024` (`server/pipeline/healing/repair_worker.go`).

### FR-HEAL-010: Policy-Driven CSO Sign-Off & SuperPersona Rehearsal
* **Description**: Decouple sign-off execution from regulatory policy via `SignOffPolicy` (`HUMAN_CSO_REQUIRED` fail-closed default vs. `SUPERPERSONA_ENGINEERING` rehearsal mode).
* **Acceptance Criteria**:
  * **FR-HEAL-010-AC01**: `HUMAN_CSO_REQUIRED` blocks go-live while DCB0129 drafts are unsigned; `SUPERPERSONA_ENGINEERING` completes end-to-end rehearsal without recording official human sign-off (`official_sign_off_applied: false`).
* **Traceability**: `healthci_heal_triage_0025` (`server/api/safety_config.go`).

---

## 2. Non-Functional Requirements (NFR)

### NFR-HEAL-001: Air-Gapped Local LLM Inference (Qwen 2.5 Coder 32B)
* **Description**: The self-healing engine must operate 100% offline within hospital perimeters, interfacing with local Ollama or vLLM instances without cloud data egress.
* **Acceptance Criteria**:
  * **NFR-HEAL-001-AC01**: Communicate with OpenAI-compatible `/v1/chat/completions` API targeting `qwen2.5-coder:32b`.
  * **NFR-HEAL-001-AC02**: In the event of network disconnection, timeout, or unreachable endpoint, gracefully fall back to local deterministic regex heuristics within 10 seconds without build crashes or hangs.

### NFR-HEAL-002: Zero Down-Scrolling Single-Page Ergonomics
* **Description**: The clinical dashboard must present all self-healing telemetry, DCB0129 provenance status, and pipeline matrices in a single viewport (`overflow: hidden`) without down-scrolling.
* **Acceptance Criteria**:
  * **NFR-HEAL-002-AC01**: SignalBox layout audit must confirm `has_unnecessary_scroll: false` with page content bottom $\le 991\text{px}$.
  * **NFR-HEAL-002-AC02**: Tabbed segmentation must be used to partition clinical gate, self-healing telemetry, and CDR 1.0.0 views.

### NFR-HEAL-003: Zero-PHI & Zero-Secret LLM Boundary, Gateway Auth & Local Model Default
* **Description**: Every step log and runner error string must pass through PHI and credential-token scrubbing before leaving the Woodpecker process to any LLM endpoint. Gateway requests must support bearer authentication (`WOODPECKER_SELF_HEALING_API_KEY`), configurable timeout (`WOODPECKER_SELF_HEALING_TIMEOUT_SEC`, default `30s`), Ollama native `/api/chat` responses, and default to the installed local model `qwen2.5-coder:7b-continue-json-tools`.
* **Acceptance Criteria**:
  * **NFR-HEAL-003-AC01**: `sanitizeForLLM` must redact BulletTrain IDs (`CR-*`, `MPI-*`, `BT-PAT-*`, `BT-*`), valid NHS Modulus 11 numbers, and credential tokens (`ghp_*`, `github_pat_*`, `Bearer *`, `sk-*`, `token=*`) before HTTP dispatch.
  * **NFR-HEAL-003-AC02**: Requests attach `Authorization: Bearer <APIKey>` when configured, resolve empty model config to `qwen2.5-coder:7b-continue-json-tools`, and parse both OpenAI/LiteLLM `/v1/chat/completions` and Ollama `/api/chat` JSON payloads.
* **Traceability**: `healthci_heal_triage_0020` (`server/pipeline/healing/healing.go`, `cmd/server/flags.go`, `cmd/server/setup.go`, `server/config.go`).

### NFR-HEAL-004: Shadow-Mode Prometheus Observability
* **Description**: Self-healing decisions, redactions, restarts, LLM latency, and LLM errors must be exported via Prometheus metrics (using `promauto`) to close the observability blind spot identified by `caid_validate` during shadow-mode operation.
* **Acceptance Criteria**:
  * **NFR-HEAL-004-AC01**: Expose `woodpecker_healing_diagnoses_total{classification, source}`, `woodpecker_healing_restarts_total{outcome}`, `woodpecker_healing_llm_duration_seconds`, `woodpecker_healing_llm_errors_total`, and `woodpecker_healing_redactions_total` without runtime panics.
* **Traceability**: `healthci_heal_triage_0021` (`server/pipeline/healing/metrics.go`, `server/pipeline/healing/healing.go`).

### NFR-HEAL-005: Evidence-Gated Replay Benchmark (`n >= 50`) & GPU/CPU Backend Probe
* **Description**: Replay benchmarks must evaluate `n >= 50` redacted pilot failures and detect active Ollama inference hardware (`gpu` vs `cpu` vs `offline`) via `/api/ps`.
* **Acceptance Criteria**:
  * **NFR-HEAL-005-AC01**: `ProbeOllamaBackend` classifies `gpu`, `cpu`, and `offline` accurately and `shadow_replay_benchmark.py` achieves `100%` LLM JSON parse rate and `<= 30s` p95 latency (`n = 50` receipt: `30/30` JSON valid, `16.9s` p95 on CPU).
* **Traceability**: `healthci_heal_triage_0026` (`server/pipeline/healing/phi_audit_async.go`, `contrib/symphonix/tests/shadow_replay_benchmark.py`).

### NFR-HEAL-006: Consolidated Governance Configuration Reflection Gate
* **Description**: `TestConsolidatedConfigGate` must reflect over `SelfHealing`, `Pipeline`, `Permissions`, and `Prometheus` and fail CI if any new governance config field bypasses `/api/admin/safety-config`.
* **Acceptance Criteria**:
  * **NFR-HEAL-006-AC01**: All governance fields across all 4 config structs are exposed or secret-masked in `SafetyConfigResponse`.
* **Traceability**: `server/api/safety_config_test.go::TestConsolidatedConfigGate`.

### NFR-HEAL-007: Hybrid Async PHI Audit & Live SignalBox Telemetry
* **Description**: Preserve `< 1ms` inline regex/Modulus 11 streaming redaction while providing opt-in post-step local-LLM unstructured PHI audit (`AuditLogPHIAsync`) and live Prometheus telemetry in `GET /api/admin/safety-config/telemetry` and `useSignalBox.ts`.
* **Acceptance Criteria**:
  * **NFR-HEAL-007-AC01**: `AuditLogPHIAsync` flags unstructured PHI and increments `woodpecker_healing_redactions_total`; `SnapshotTelemetry()` returns live non-negative Prometheus counter values.
* **Traceability**: `healthci_heal_triage_0027` (`server/pipeline/healing/phi_audit_async.go`, `server/pipeline/healing/metrics.go`, `web/src/compositions/useSignalBox.ts`).
