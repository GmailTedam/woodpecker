# Clinical Risk Management Plan (CRMP) — Symphonix HealthCI (Woodpecker Fork)

> **Status: DRAFT — PENDING NAMED HUMAN CSO REVIEW & SIGN-OFF**
> This document is a starter draft generated for governance review. An AI agent **cannot** approve or sign off as a Clinical Safety Officer (CSO).

| Field | Value |
|---|---|
| **System / Product** | Symphonix HealthCI (fork of Woodpecker CI, `GmailTedam/woodpecker`) |
| **Document ID** | `DOC-CRMP-HEALTHCI-001` |
| **Standard** | NHS DCB0129 (Clinical Risk Management: Health IT Systems) |
| **Version** | `0.1.0-draft` |
| **Date** | `2026-12-30` |
| **Named CSO** | `[PENDING — Insert Named Human CSO & Registration]` |
| **Top Management / Sponsor** | `[PENDING — Insert Sponsor Name]` |

---

## 1. Purpose and Scope
Symphonix HealthCI is Symphonix-Health's internal continuous integration (CI) platform used to build, lint, security-scan, and test healthcare software repositories.

- **In scope**: Automated failure triage (`server/pipeline/healing/healing.go`), PHI/secret redaction (`server/pipeline/phi/phi.go`, `sanitizeForLLM`), Prometheus observability (`server/pipeline/healing/metrics.go`), deterministic OOM escalation (`pipeline/runtime/self_healing.go`), agent health quarantine (`server/rpc/rpc.go`), and clinical test governance rules (`server/pipeline/healing/`).
- **Out of scope**: Direct clinical decision support, patient record storage, or autonomous production deployment (protected branch merges remain human-gated).

## 2. Clinical Risk Management Governance
- All clinical safety risks are tracked in [HAZARD_LOG.md](./HAZARD_LOG.md).
- Release readiness evidence and residual risk acceptance are recorded in [CLINICAL_SAFETY_CASE_REPORT.md](./CLINICAL_SAFETY_CASE_REPORT.md).
- The named human CSO must review any change that modifies failure-classification logic, auto-restart rules, PHI redaction patterns, or clinical test quarantine invariants.

## 3. Risk Assessment Methodology (DCB0129 5×5 Matrix)
- **Likelihood**: `1` (Very Low) to `5` (Very High)
- **Severity**: `1` (Negligible) to `5` (Catastrophic)
- **Risk Rating**: `Likelihood × Severity` (`1–4` Acceptable / Low, `5–11` Tolerable with ALARP review / Medium, `12–25` Unacceptable without mitigation / High–Critical).

## 4. Roles and Responsibilities
| Role | Responsibility |
|---|---|
| **Clinical Safety Officer (CSO)** | Independent review and sign-off of hazards, mitigations, and safety case releases (`[PENDING NAME]`). |
| **Engineering Lead / FDE** | Implements deterministic controls, maintains requirements traceability (`DOC-REQ-HEALTHCI-HEAL-001`), and executes verification suites. |
| **Security & Compliance** | Reviews `caid_review` (`OWASP-2021`, `HIPAA`, `GDPR`) and TruffleHog secret-scanning results. |

## 5. Review Cadence & Change Triggers
Review this CRMP and the accompanying Hazard Log:
- Before enabling Phase 2/3 automated remediation beyond shadow mode;
- Whenever a new local LLM model replaces `qwen2.5-coder:7b-continue-json-tools`;
- After any safety incident, false auto-restart impacting release checks, or PHI/secret leakage alert;
- At least annually.

## 6. Sign-Off (Required Before Promotion From Draft)
| Role | Name | Registration / Title | Signature | Date |
|---|---|---|---|---|
| **Clinical Safety Officer (CSO)** | `[PENDING]` | `[PENDING]` | `[PENDING]` | `[PENDING]` |
| **Product Owner / Top Management** | `[PENDING]` | `[PENDING]` | `[PENDING]` | `[PENDING]` |
