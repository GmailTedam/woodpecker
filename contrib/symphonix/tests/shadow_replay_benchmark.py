#!/usr/bin/env python3
"""Repeatable Phase 2A shadow-replay benchmark for Symphonix HealthCI.

Pulls up to N stratified real failed pipeline steps from pilot-postgres-1 +
Woodpecker API (redacting BulletTrain/NHS PHI and credential tokens before
any LLM prompt), detects active Ollama hardware backend (gpu vs cpu), and
evaluates deterministic fast-path vs. hybrid single-shot local LLM triage.
"""

from __future__ import annotations

import argparse
import base64
import json
import re
import subprocess
import time
import urllib.request
from datetime import datetime, timezone
from pathlib import Path

CLIENT_REGISTRY_RE = re.compile(r"\b(?:CR|MPI|BT-PAT|BT)-[0-9]{5,12}\b")
NHS_CANDIDATE_RE = re.compile(r"\b\d{3}[ -]?\d{3}[ -]?\d{4}\b")
SECRET_RE = re.compile(
    r"(?i)(?:ghp_[A-Za-z0-9]{20,}|github_pat_[A-Za-z0-9_]{20,}|Bearer\s+[A-Za-z0-9._\-]{20,}|sk-[A-Za-z0-9]{20,}|token=[A-Za-z0-9._\-]{16,})"
)

TRANSIENT_PATTERNS = [
    ("connection refused", "Network connection refused"),
    ("i/o timeout", "I/O timeout during network transfer"),
    ("tls handshake timeout", "TLS handshake timeout"),
    ("temporary failure in name resolution", "DNS resolution transient"),
    ("could not resolve host", "DNS host resolution transient"),
    ("dns server returned general failure", "DNS server transient failure"),
    ("network is unreachable", "Network temporarily unreachable"),
    ("context deadline exceeded", "Context deadline exceeded"),
    ("server misbehaving", "Upstream server misbehaving"),
    ("broken pipe", "Transient socket broken pipe"),
    ("docker.proxy.sock", "Transient Docker daemon proxy disconnect"),
    ("502 bad gateway", "Upstream HTTP 502 Bad Gateway"),
    ("503 service unavailable", "Upstream HTTP 503 Service Unavailable"),
    ("504 gateway timeout", "Upstream HTTP 504 Gateway Timeout"),
    ("database is locked", "SQLite/Database temporary lock contention"),
    ("deadlock detected", "Database deadlock detected"),
    ("too many open files", "System file descriptor exhaustion"),
]


def is_valid_nhs_mod11(digits: str) -> bool:
    if len(digits) != 10 or not digits.isdigit():
        return False
    total = sum(int(digits[i]) * (11 - (i + 1)) for i in range(9))
    check = 11 - (total % 11)
    if check == 11:
        check = 0
    elif check == 10:
        return False
    return check == int(digits[9])


def sanitize_text(text: str) -> tuple[str, int]:
    redactions = 0
    text, n = CLIENT_REGISTRY_RE.subn("[REDACTED_CLIENT_REGISTRY_PATIENT_ID]", text)
    redactions += n

    def _nhs_sub(m: re.Match) -> str:
        nonlocal redactions
        digits = re.sub(r"\D", "", m.group(0))
        if is_valid_nhs_mod11(digits):
            redactions += 1
            return "[REDACTED_NATIONAL_HEALTH_ID]"
        return m.group(0)

    text = NHS_CANDIDATE_RE.sub(_nhs_sub, text)
    text, n = SECRET_RE.subn("[REDACTED_SECRET]", text)
    redactions += n
    return text, redactions


def detect_ollama_backend(ollama_base: str) -> str:
    try:
        with urllib.request.urlopen(f"{ollama_base}/api/ps", timeout=5) as resp:
            data = json.loads(resp.read().decode("utf-8"))
        for m in data.get("models", []):
            if m.get("size_vram", 0) > 0:
                return "gpu"
        return "cpu"
    except Exception:
        return "offline"


def psql_query(sql: str) -> list[dict]:
    cmd = [
        "docker", "exec", "pilot-postgres-1",
        "psql", "-U", "woodpecker", "-d", "woodpecker",
        "-t", "-A", "-c", f"SELECT json_agg(t) FROM ({sql}) t;",
    ]
    res = subprocess.run(cmd, capture_output=True, text=True, check=True)
    out = res.stdout.strip()
    return json.loads(out) or [] if out else []


def get_wp_pat() -> str:
    cmd = [
        "powershell", "-NoProfile", "-ExecutionPolicy", "Bypass",
        "-Command", "[Environment]::GetEnvironmentVariable('WOODPECKER_PAT','User')",
    ]
    return subprocess.run(cmd, capture_output=True, text=True, check=True).stdout.strip()


def wp_get_logs(repo_id: int, pipeline_number: int, step_id: int, pat: str, wp_url: str) -> str:
    req = urllib.request.Request(
        f"{wp_url}/api/repos/{repo_id}/logs/{pipeline_number}/{step_id}",
        headers={"Authorization": f"Bearer {pat}"},
    )
    try:
        with urllib.request.urlopen(req, timeout=10) as resp:
            entries = json.loads(resp.read().decode("utf-8", errors="replace"))
        if not isinstance(entries, list):
            return ""
        out = []
        for entry in entries[-50:]:
            data = entry.get("data", "")
            if data:
                try:
                    out.append(base64.b64decode(data).decode("utf-8", errors="replace"))
                except Exception:
                    out.append(str(data))
        return "\n".join(out)
    except Exception:
        return ""


def fast_path_match(step_error: str, log_tail: str, exit_code: int) -> dict | None:
    combined = f"{step_error}\n{log_tail}".lower()
    for substr, cause in TRANSIENT_PATTERNS:
        if substr in combined:
            return {"classification": "TRANSIENT", "root_cause": cause, "confidence": 0.95, "source": "regex"}
    if exit_code == 137:
        return {"classification": "TRANSIENT", "root_cause": "Exit 137 / OOM", "confidence": 0.85, "source": "exit_137"}
    return None


def llm_triage(ollama_base: str, model: str, step_name: str, exit_code: int, step_error: str, log_tail: str) -> tuple[dict, bool, float]:
    t0 = time.perf_counter()
    prompt = f"Analyze this CI step failure:\nStep Name: {step_name}\nExit Code: {exit_code}\n"
    if step_error:
        prompt += f"Runner Error: {step_error}\n"
    prompt += f"Log Excerpt:\n{log_tail}\n\nClassify root cause into TRANSIENT, CODE_DEFECT, or CONFIG_DRIFT."
    payload = {
        "model": model,
        "stream": False,
        "options": {"temperature": 0.1, "num_predict": 180},
        "messages": [
            {
                "role": "system",
                "content": (
                    "You are Symphonix HealthCI Diagnostic Agent. Respond ONLY with valid JSON having exact keys: "
                    "classification (TRANSIENT, CODE_DEFECT, or CONFIG_DRIFT), root_cause (concise string), "
                    "confidence (float 0..1), recommended_action (RESTART, MANUAL_INSPECTION, or AUTO_FIX)."
                ),
            },
            {"role": "user", "content": prompt},
        ],
    }
    req = urllib.request.Request(
        f"{ollama_base}/api/chat",
        data=json.dumps(payload).encode("utf-8"),
        headers={"Content-Type": "application/json"},
    )
    with urllib.request.urlopen(req, timeout=60) as resp:
        raw = json.loads(resp.read().decode("utf-8"))
    latency_ms = round((time.perf_counter() - t0) * 1000, 1)
    content = (raw.get("message", {}).get("content", "") or "").strip()
    content = re.sub(r"^```(?:json)?\s*|\s*```$", "", content).strip()
    try:
        obj = json.loads(content)
        if obj.get("classification") in {"TRANSIENT", "CODE_DEFECT", "CONFIG_DRIFT"}:
            obj["source"] = "llm"
            return obj, True, latency_ms
    except Exception:
        pass
    return {"classification": "UNKNOWN", "root_cause": content[:120], "confidence": 0.0, "source": "llm_error"}, False, latency_ms


def main() -> None:
    parser = argparse.ArgumentParser(description="Symphonix HealthCI Phase 2A Replay Benchmark")
    parser.add_argument("--limit", type=int, default=50)
    parser.add_argument("--model", default="qwen2.5-coder:7b-continue-json-tools")
    parser.add_argument("--ollama-url", default="http://127.0.0.1:11434")
    parser.add_argument("--wp-url", default="http://127.0.0.1:19100")
    parser.add_argument("--out", default="contrib/symphonix/tests/runtime/shadow_replay_benchmark_receipt.json")
    args = parser.parse_args()

    pat = get_wp_pat()
    # Pull stratified recent failures across distinct step names + runner errors
    rows = psql_query(f"""
        SELECT r.id AS repo_id, r.full_name AS repo, p.number AS pipeline_number,
               s.id AS step_id, s.name AS step_name, s.exit_code, COALESCE(s.error, '') AS step_error
        FROM steps s
        JOIN pipelines p ON p.id = s.pipeline_id
        JOIN repos r ON r.id = p.repo_id
        WHERE s.state IN ('failure', 'error')
        ORDER BY (CASE WHEN COALESCE(s.error, '') <> '' THEN 0 ELSE 1 END), p.id DESC
        LIMIT {int(args.limit)}
    """)

    backend_before = detect_ollama_backend(args.ollama_url)
    results = []
    latencies = []
    total_redactions = 0
    fast_hits = 0
    llm_calls = 0
    json_ok = 0

    for idx, row in enumerate(rows):
        raw_log = wp_get_logs(row["repo_id"], row["pipeline_number"], row["step_id"], pat, args.wp_url)
        safe_log, r1 = sanitize_text(raw_log)
        safe_err, r2 = sanitize_text(row["step_error"])
        total_redactions += r1 + r2
        tail_30 = "\n".join(safe_log.splitlines()[-30:])

        t0 = time.perf_counter()
        fp = fast_path_match(safe_err, tail_30, row["exit_code"])
        if fp is not None:
            fast_hits += 1
            lat = round((time.perf_counter() - t0) * 1000, 2)
            latencies.append(lat)
            results.append({**row, "step_error": safe_err[:120], "diagnosis": fp, "latency_ms": lat, "parse_ok": True})
            continue

        llm_calls += 1
        try:
            diag, ok, lat = llm_triage(args.ollama_url, args.model, row["step_name"], row["exit_code"], safe_err, tail_30)
            if ok:
                json_ok += 1
        except Exception as exc:
            diag, ok, lat = {"classification": "UNKNOWN", "root_cause": str(exc)[:120], "source": "llm_error"}, False, 0.0
        latencies.append(lat)
        results.append({**row, "step_error": safe_err[:120], "diagnosis": diag, "latency_ms": lat, "parse_ok": ok})

    backend_after = detect_ollama_backend(args.ollama_url)
    latencies_sorted = sorted(latencies)
    p50 = latencies_sorted[len(latencies_sorted) // 2] if latencies_sorted else 0.0
    p95 = latencies_sorted[min(len(latencies_sorted) - 1, int(len(latencies_sorted) * 0.95))] if latencies_sorted else 0.0

    counts: dict[str, int] = {}
    for r in results:
        c = r["diagnosis"]["classification"]
        counts[c] = counts.get(c, 0) + 1

    receipt = {
        "executed_at": datetime.now(timezone.utc).isoformat(),
        "model": args.model,
        "inference_backend": backend_after if backend_after != "offline" else backend_before,
        "sample_count": len(results),
        "fast_path_hits": fast_hits,
        "llm_calls": llm_calls,
        "llm_json_parse_rate": f"{json_ok}/{llm_calls} ({(json_ok / llm_calls * 100.0):.1f}%)" if llm_calls else "N/A",
        "phi_and_secret_redactions": total_redactions,
        "classification_counts": counts,
        "latency_p50_ms": p50,
        "latency_p95_ms": p95,
        "samples": results,
    }
    out_path = Path(args.out)
    out_path.parent.mkdir(parents=True, exist_ok=True)
    out_path.write_text(json.dumps(receipt, indent=2), encoding="utf-8")
    print(json.dumps({k: v for k, v in receipt.items() if k != "samples"}, indent=2))


if __name__ == "__main__":
    main()
