# Clinical Safety Case Report — Symphonix HealthCI (Woodpecker Fork)

> **Status: DRAFT — PENDING NAMED HUMAN CSO REVIEW & SIGN-OFF**
> This starter report summarizes implemented controls and verification evidence as of `2026-12-30`. It is **not** a clinical release approval until reviewed and signed by a named human Clinical Safety Officer (CSO).

| Field | Value |
|---|---|
| **System / Product** | Symphonix HealthCI (`GmailTedam/woodpecker`, branch `feat/healing-structured-local-triage`) |
| **Document ID** | `DOC-CSCR-HEALTHCI-001` |
| **Related Documents** | [CRMP.md](./CRMP.md) · [HAZARD_LOG.md](./HAZARD_LOG.md) · [HEALTHCI_SELF_HEALING_REQUIREMENTS.md](./HEALTHCI_SELF_HEALING_REQUIREMENTS.md) |
| **Date** | `2026-12-30` |
| **Named CSO Approval** | `[PENDING — Insert Named Human CSO]` |

---

## 1. System Overview & Intended Use
Symphonix HealthCI is an internal CI/CD build, linting, security-scanning, and testing platform for Symphonix-Health repositories. It does **not** process live patient care workflows or make clinical diagnoses. Its self-healing layer (`server/pipeline/healing/`) classifies failed pipeline steps into `TRANSIENT`, `CODE_DEFECT`, or `CONFIG_DRIFT` using deterministic heuristics first and an optional single-shot local LLM (`qwen2.5-coder:7b-continue-json-tools`) via the local LiteLLM gateway (`127.0.0.1:4000/v1`).

## 2. Summary of Clinical Risk Management Activity
1. **Empirical Architecture Gate (Go / No-Go)**: Evaluated regex baseline vs. single-shot 7B local LLM vs. free-form 7B tool-calling agent across `15` real, PHI/secret-redacted failed pipelines from the live Woodpecker pilot (`6,965` failures vs. `2,638` successes):
   - Legacy regex: `40.0%` 3-class accuracy, `0.0%` transient precision/recall (`TP=0, FP=1, FN=2`).
   - **Single-shot local LLM (adopted)**: **`73.3%`** 3-class accuracy (`+33.3%` lift), **`100.0%`** transient precision/recall, **`100%`** valid JSON, `24.7s` p95 latency on CPU.
   - Free-form 7B tool-calling agent (**rejected / No-Go**): `40.0%` accuracy, `60.0%` JSON parse rate, `0/2` transient recall.
2. **Hazard Identification**: 6 hazards documented in [HAZARD_LOG.md](./HAZARD_LOG.md) (`HZ-001` through `HZ-006`).
3. **Requirements & Traceability**: Updated [HEALTHCI_SELF_HEALING_REQUIREMENTS.md](./HEALTHCI_SELF_HEALING_REQUIREMENTS.md) with `FR-HEAL-007`, `NFR-HEAL-003`, and `NFR-HEAL-004`, linked directly to canonical scenarios `healthci_heal_triage_0018`–`0021`.

## 3. Verification Evidence
| Check | Result | Evidence |
|---|---|---|
| **Canonical 14-Column Matrix Schema** | **PASS** (`21` scenarios, `11` requirement IDs) | `TestCanonical14ColumnMatrixSchema` |
| **Canonical 14-Column Execution Rehearsal** | **PASS** (`21/21`, `0 failed, 0 skipped`) | `TestCanonical14ColumnExecution`, `contrib/symphonix/tests/runtime/scenario_execution/healthci_self_healing_matrix.json` |
| **Go Unit Tests (`healing` + `phi`)** | **PASS** (`0.050s` + `0.008s`) | `go test -v ./server/pipeline/healing/... ./server/pipeline/phi/...` (Go `1.27.3`) |
| **`caid_review` (`OWASP-2021`, `HIPAA`, `GDPR`)** | **PASS** (`0` findings across `10` files) | Post-remediation scan on `server/pipeline/healing` |
| **Prometheus Observability** | **Implemented** (`5` metrics via `promauto`) | `server/pipeline/healing/metrics.go` |

## 4. Residual Risks & Conditions for Release
- All 6 hazards in `HAZARD_LOG.md` require formal confirmation by the named human CSO.
- **Hard condition before expanding autonomy**: Do not wire autonomous PR writing, automated branch merging, or automated test quarantine until `provenance.go` and `quarantine.go` are migrated from in-memory maps to persistent PostgreSQL storage and re-audited.
- **External action tracked outside this repo**: Rotate the live GitHub classic PAT flagged by TruffleHog in `symphonix-health/workspace-tooling` (`feat/caid-flow-gate`, `reports/symphonix_architecture_inventory.json:132`).

## 5. CSO Safety Statement & Sign-Off
`[PENDING — Named human CSO to record final clinical safety statement, any conditions, and approval date here.]`

| Role | Name | Registration / Title | Signature | Date |
|---|---|---|---|---|
| **Clinical Safety Officer (CSO)** | `[PENDING]` | `[PENDING]` | `[PENDING]` | `[PENDING]` |
| **Engineering Lead** | `[PENDING]` | `[PENDING]` | `[PENDING]` | `[PENDING]` |
