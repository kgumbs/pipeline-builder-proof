# Java: broken unit test — the build step fails the run

> ⚠️ **Deliberately broken test fixture.** This branch exists to prove that Pipeline Builder stops it. Do not copy this code. Nothing here is deployed or reachable.

| | |
|---|---|
| **Language** | Java |
| **Expected outcome** | ❌ **Failed** at stage **Build**, step **java** |
| **What it proves** | A behaviour bug that a JUnit test catches stops the pipeline at Build. |
| **Gates in this pipeline** | java (Maven clean verify: compile + JUnit), semgrep (SAST), trivy (dependency CVEs), git-secrets (gitleaks + TruffleHog) |

## Why this is the outcome
Pricing.applyDiscount divides the percent by 10 instead of 100. tenPercentOff and orderTotalWithDiscount fail; the java step runs mvn clean verify, which runs the tests.

## The exact finding
Maven Surefire: Tests run: 4, Failures: 2.

## How to make it pass
Divide by 100 in applyDiscount.

## Run it
- **AI (Generate from URL):** Dashboard → Create pipeline → Git URL → `https://github.com/kgumbs/pipeline-builder-proof/tree/java-fail-broken-unit-test` → Generate → review → Create and deploy.
  The AI drafts its own steps; if its draft omits a gate this scenario relies on, that omission is itself a finding.
- **Deterministic (the proof):** Create pipeline → Upload → paste [`pipeline.json`](pipeline.json) → Create and deploy, or
  `pipeline-manager pipeline create --file pipeline.json` then `pipeline-manager pipeline deploy --id <id> --profile <target-account-profile>`.
- **Expected result, machine-readable:** [`expected.json`](expected.json) — QA compares the run with it.

Part of [kgumbs/pipeline-builder-proof](https://github.com/kgumbs/pipeline-builder-proof) — the index on `main` lists every scenario.
