# Java: vulnerable dependency (Log4Shell) — the dependency scan fails the run

> ⚠️ **Deliberately broken test fixture.** This branch exists to prove that Pipeline Builder stops it. Do not copy this code. Nothing here is deployed or reachable.

| | |
|---|---|
| **Language** | Java |
| **Expected outcome** | ❌ **Failed** at stage **Security**, step **trivy** |
| **What it proves** | A famous, actively exploited library vulnerability is caught even though the build and every test pass. |
| **Gates in this pipeline** | java (Maven clean verify: compile + JUnit), semgrep (SAST), trivy (dependency CVEs), git-secrets (gitleaks + TruffleHog) |

## Why this is the outcome
pom.xml depends on log4j-core 2.14.1. trivy reads pom.xml and fails on HIGH/CRITICAL findings.

## The exact finding
log4j-core 2.14.1 — CVE-2021-44228 'Log4Shell' (CRITICAL, on CISA's Known Exploited Vulnerabilities list), plus CVE-2021-45046 and others; fixed in 2.17.1+.

## How to make it pass
Upgrade log4j-core to the current 2.x release.

## Run it
- **AI (Generate from URL):** Dashboard → Create pipeline → Git URL → `https://github.com/kgumbs/pipeline-builder-proof/tree/java-fail-vulnerable-dependency` → Generate → review → Create and deploy.
  The AI drafts its own steps; if its draft omits a gate this scenario relies on, that omission is itself a finding.
- **Deterministic (the proof):** Create pipeline → Upload → paste [`pipeline.json`](pipeline.json) → Create and deploy, or
  `pipeline-manager pipeline create --file pipeline.json` then `pipeline-manager pipeline deploy --id <id> --profile <target-account-profile>`.
- **Expected result, machine-readable:** [`expected.json`](expected.json) — QA compares the run with it.

Part of [kgumbs/pipeline-builder-proof](https://github.com/kgumbs/pipeline-builder-proof) — the index on `main` lists every scenario.
