# Java: insecure code — the SAST scan fails the run

> ⚠️ **Deliberately broken test fixture.** This branch exists to prove that Pipeline Builder stops it. Do not copy this code. Nothing here is deployed or reachable.

| | |
|---|---|
| **Language** | Java |
| **Expected outcome** | ❌ **Failed** at stage **Security**, step **semgrep** |
| **What it proves** | SQL injection and command injection patterns are blocked by static analysis even though the code compiles and tests pass. |
| **Gates in this pipeline** | java (Maven clean verify: compile + JUnit), semgrep (SAST), trivy (dependency CVEs), git-secrets (gitleaks + TruffleHog) |

## Why this is the outcome
OrderLookup builds a SQL query by string concatenation and runs a shell command built from input. semgrep (rules: auto) fails on ERROR/WARNING findings.

## The exact finding
semgrep java.lang.security.audit.formatted-sql-string and java.lang.security.audit.command-injection-formatted-runtime-call in OrderLookup.java.

## How to make it pass
Use a PreparedStatement with a bound parameter; use ProcessBuilder with a fixed argument list and validate input.

## Run it
- **AI (Generate from URL):** Dashboard → Create pipeline → Git URL → `https://github.com/kgumbs/pipeline-builder-proof/tree/java-fail-insecure-code` → Generate → review → Create and deploy.
  The AI drafts its own steps; if its draft omits a gate this scenario relies on, that omission is itself a finding.
- **Deterministic (the proof):** Create pipeline → Upload → paste [`pipeline.json`](pipeline.json) → Create and deploy, or
  `pipeline-manager pipeline create --file pipeline.json` then `pipeline-manager pipeline deploy --id <id> --profile <target-account-profile>`.
- **Expected result, machine-readable:** [`expected.json`](expected.json) — QA compares the run with it.

Part of [kgumbs/pipeline-builder-proof](https://github.com/kgumbs/pipeline-builder-proof) — the index on `main` lists every scenario.
