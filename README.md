# Python: insecure code — the SAST scan fails the run

> ⚠️ **Deliberately broken test fixture.** This branch exists to prove that Pipeline Builder stops it. Do not copy this code. Nothing here is deployed or reachable.

| | |
|---|---|
| **Language** | Python |
| **Expected outcome** | ❌ **Failed** at stage **Security**, step **bandit** |
| **What it proves** | Code that is functionally fine but unsafe is blocked by static analysis. |
| **Gates in this pipeline** | python (pip install + pytest), bandit (SAST), trivy (dependency CVEs), git-secrets (gitleaks + TruffleHog) |

## Why this is the outcome
shipping.ping_carrier passes a caller-supplied host into a shell (subprocess with shell=True): a command-injection risk. Tests pass (they never call it). bandit fails on MEDIUM+ severity and confidence.

## The exact finding
bandit B602 subprocess_popen_with_shell_equals_true (HIGH severity, HIGH confidence) in shipping.py.

## How to make it pass
Call subprocess.run(['ping', '-c', '1', host], check=True) without a shell, and validate host.

## Run it
- **AI (Generate from URL):** Dashboard → Create pipeline → Git URL → `https://github.com/kgumbs/pipeline-builder-proof/tree/python-fail-insecure-code` → Generate → review → Create and deploy.
  The AI drafts its own steps; if its draft omits a gate this scenario relies on, that omission is itself a finding.
- **Deterministic (the proof):** Create pipeline → Upload → paste [`pipeline.json`](pipeline.json) → Create and deploy, or
  `pipeline-manager pipeline create --file pipeline.json` then `pipeline-manager pipeline deploy --id <id> --profile <target-account-profile>`.
- **Expected result, machine-readable:** [`expected.json`](expected.json) — QA compares the run with it.

Part of [kgumbs/pipeline-builder-proof](https://github.com/kgumbs/pipeline-builder-proof) — the index on `main` lists every scenario.
