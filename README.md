# Python: broken unit test — the build step fails the run

> ⚠️ **Deliberately broken test fixture.** This branch exists to prove that Pipeline Builder stops it. Do not copy this code. Nothing here is deployed or reachable.

| | |
|---|---|
| **Language** | Python |
| **Expected outcome** | ❌ **Failed** at stage **Build**, step **python** |
| **What it proves** | A behaviour bug that a test catches stops the pipeline at Build; nothing after it runs. |
| **Gates in this pipeline** | python (pip install + pytest), bandit (SAST), trivy (dependency CVEs), git-secrets (gitleaks + TruffleHog) |

## Why this is the outcome
pricing.apply_discount divides the percent by 10 instead of 100, so 10% off becomes 100% off. test_ten_percent_off and test_order_total_with_discount fail; the python step runs pytest and fails.

## The exact finding
pytest: 2 failed (test_ten_percent_off, test_order_total_with_discount).

## How to make it pass
Divide by 100 in apply_discount.

## Run it
- **AI (Generate from URL):** Dashboard → Create pipeline → Git URL → `https://github.com/kgumbs/pipeline-builder-proof/tree/python-fail-broken-unit-test` → Generate → review → Create and deploy.
  The AI drafts its own steps; if its draft omits a gate this scenario relies on, that omission is itself a finding.
- **Deterministic (the proof):** Create pipeline → Upload → paste [`pipeline.json`](pipeline.json) → Create and deploy, or
  `pipeline-manager pipeline create --file pipeline.json` then `pipeline-manager pipeline deploy --id <id> --profile <target-account-profile>`.
- **Expected result, machine-readable:** [`expected.json`](expected.json) — QA compares the run with it.

Part of [kgumbs/pipeline-builder-proof](https://github.com/kgumbs/pipeline-builder-proof) — the index on `main` lists every scenario.
