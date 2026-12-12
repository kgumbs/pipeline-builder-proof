# Python: vulnerable dependency — the dependency scan fails the run

> ⚠️ **Deliberately broken test fixture.** This branch exists to prove that Pipeline Builder stops it. Do not copy this code. Nothing here is deployed or reachable.

| | |
|---|---|
| **Language** | Python |
| **Expected outcome** | ❌ **Failed** at stage **Security**, step **trivy** |
| **What it proves** | A known-vulnerable library is caught before release even though the code compiles and every test passes. |
| **Gates in this pipeline** | python (pip install + pytest), bandit (SAST), trivy (dependency CVEs), git-secrets (gitleaks + TruffleHog) |

## Why this is the outcome
requirements.txt pins requests 2.19.1. trivy reads requirements.txt and fails on HIGH/CRITICAL findings (TRIVY_FAIL_ON, which a step may tighten but never loosen).

## The exact finding
requests 2.19.1 — CVE-2018-18074 (credentials sent to a redirect host), plus CVE-2023-32681 and CVE-2024-35195; fixed in 2.32.4+.

## How to make it pass
Upgrade requests to the current release in requirements.txt.

## Run it
- **AI (Generate from URL):** Dashboard → Create pipeline → Git URL → `https://github.com/kgumbs/pipeline-builder-proof/tree/python-fail-vulnerable-dependency` → Generate → review → Create and deploy.
  The AI drafts its own steps; if its draft omits a gate this scenario relies on, that omission is itself a finding.
- **Deterministic (the proof):** Create pipeline → Upload → paste [`pipeline.json`](pipeline.json) → Create and deploy, or
  `pipeline-manager pipeline create --file pipeline.json` then `pipeline-manager pipeline deploy --id <id> --profile <target-account-profile>`.
- **Expected result, machine-readable:** [`expected.json`](expected.json) — QA compares the run with it.

Part of [kgumbs/pipeline-builder-proof](https://github.com/kgumbs/pipeline-builder-proof) — the index on `main` lists every scenario.
