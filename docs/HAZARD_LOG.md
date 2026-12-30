# Hazard Log — Symphonix HealthCI (Woodpecker Fork)

> **Status: DRAFT — PENDING NAMED HUMAN CSO REVIEW & SIGN-OFF**
> Initial likelihood/severity ratings below are engineering starter estimates and must be confirmed or adjusted by the named human CSO.

| Field | Value |
|---|---|
| **System / Product** | Symphonix HealthCI (`GmailTedam/woodpecker`) |
| **Document ID** | `DOC-HL-HEALTHCI-001` |
| **Related CRMP** | [CRMP.md](./CRMP.md) |
| **Requirements** | [HEALTHCI_SELF_HEALING_REQUIREMENTS.md](./HEALTHCI_SELF_HEALING_REQUIREMENTS.md) |
| **Last Updated** | `2026-12-30` |

---

## Hazard Register

| Hazard ID | Hazard Description | Potential Clinical / Safety Cause | Initial Risk (L×S) | Existing / Implemented Mitigations | Verification Evidence | Residual Risk (L×S) | Status |
|---|---|---|---|---|---|---|---|
| **HZ-001** | **PHI or credential egress to external/LLM service** | Build logs or `step.Error` containing patient IDs (`CR-*`, `MPI-*`, `BT-PAT-*`, NHS Modulus 11) or secrets sent unredacted to an LLM | 4 × 4 = **16** | Local-only Ollama / LiteLLM gateway (`127.0.0.1:4000/v1`); `sanitizeForLLM` calls `phi.SanitizeLogData` + secret-token regex before every LLM request; Prometheus counter `woodpecker_healing_redactions_total` | `healthci_heal_triage_0020`, `TestQueryAIDiagnostic_RedactsPHIAndSecretsAndSendsBearerKey`, `TestSanitizeLogData`, `caid_review` (`HIPAA`/`GDPR`: 0 findings) | 1 × 4 = **4** | **Draft — CSO review** |
| **HZ-002** | **Unreviewed AI patch merged into protected clinical branch** | Automated code repair bypasses human engineering and CSO review | 3 × 5 = **15** | Live `healing.go` performs **triage/restart only** (never commits or merges code). `provenance.go` enforces dual human review + CSO sign-off for protected branches *(note: currently in-memory / unwired — must be persisted before any PR-writing automation is enabled)* | `healthci_heal_prov_0001..0004`, `TestCanonical14ColumnExecution` | 1 × 5 = **5** | **Draft — CSO review** |
| **HZ-003** | **Clinical safety evaluation test silently quarantined or skipped** | Flaky-test isolation suppresses a golden dataset, sepsis, triage, or FHIR safety check | 3 × 5 = **15** | `quarantine.go` hard-blocks clinical keywords (`ErrClinicalTestCannotBeQuarantined`) and enforces 72h TTL for non-clinical tests *(note: currently in-memory / unwired to runner filter)* | `healthci_heal_quar_0005..0007` | 1 × 5 = **5** | **Draft — CSO review** |
| **HZ-004** | **Infinite retry loop or wasted runner capacity on real defects** | False `TRANSIENT` classification repeatedly restarts a genuine code defect or missing dependency | 4 × 2 = **8** | `MaxRetries` cap (`restarts_total{outcome="skipped_max_retries"}`); single-shot `qwen2.5-coder:7b-continue-json-tools` achieved `100%` precision (`0` false restarts) in Phase 1 shadow replay; free-form 7B tool-calling loop explicitly rejected | Phase 1 shadow benchmark (`15` real pilot failures), `healthci_heal_triage_0018`, `healthci_heal_triage_0019` | 1 × 2 = **2** | **Draft — CSO review** |
| **HZ-005** | **Local LLM outage or malformed output hangs CI post-processing** | Ollama/LiteLLM gateway unreachable, times out, or emits invalid JSON | 3 × 2 = **6** | Hard HTTP timeout (`WOODPECKER_SELF_HEALING_TIMEOUT_SEC`, default `30s`); graceful fallback to deterministic heuristics (`Exit 137` / `CODE_DEFECT`); Prometheus counters `woodpecker_healing_llm_errors_total` and `woodpecker_healing_llm_duration_seconds` | `healthci_heal_llm_0017`, `TestQueryAIDiagnostic_OfflineInternetFailureGracefulFallback`, `healthci_heal_triage_0021` | 1 × 2 = **2** | **Draft — CSO review** |
| **HZ-006** | **Hardcoded/leaked CI credential in repository or test fixture** | Inline token string committed to git or flagged in CI reports | 3 × 4 = **12** | `verified-secrets` (TruffleHog) CI gate; `caid_review` (`OWASP-2021`); fixed `OWASP-A02` inline fixture in `healing_test.go` via `t.Setenv`. *(Note: separate live GitHub PAT flagged in `workspace-tooling` `reports/symphonix_architecture_inventory.json:132` requires owner rotation.)* | `caid_review` (`OWASP-2021`: 0 findings on `server/pipeline/healing`), TruffleHog scan | 1 × 4 = **4** | **Draft — CSO review** |

---

## Known Limitations / Open Engineering Items
- `provenance.go`, `quarantine.go`, `predictive.go`, `config_repair.go`, `multi_agent.go`, and `synthetic_eval.go` are currently **unwired / in-memory** modules verified by unit tests only. They must be backed by persistent PostgreSQL storage before enabling autonomous PR proposals or automated test quarantine in production.
- `web/src/compositions/useSignalBox.ts` currently displays static sample stats rather than live backend telemetry.
