# Go: broken unit test — the build step fails the run

> ⚠️ **Deliberately broken test fixture.** This branch exists to prove that Pipeline Builder stops it. Do not copy this code. Nothing here is deployed or reachable.

| | |
|---|---|
| **Language** | Go |
| **Expected outcome** | ❌ **Failed** at stage **Build**, step **go** |
| **What it proves** | A behaviour bug that a Go test catches stops the pipeline at Build. |
| **Gates in this pipeline** | go (go build, go test -race, go vet), govulncheck (reachable dependency CVEs), gosec (SAST), git-secrets (gitleaks + TruffleHog) |

## Why this is the outcome
ApplyDiscount divides the percent by 10 instead of 100. TestTenPercentOff and TestOrderTotalWithDiscount fail; the go step runs go test -race.

## The exact finding
go test: --- FAIL: TestTenPercentOff, --- FAIL: TestOrderTotalWithDiscount.

## How to make it pass
Divide by 100 in ApplyDiscount.

## Run it
- **AI (Generate from URL):** Dashboard → Create pipeline → Git URL → `https://github.com/kgumbs/pipeline-builder-proof/tree/go-fail-broken-unit-test` → Generate → review → Create and deploy.
  The AI drafts its own steps; if its draft omits a gate this scenario relies on, that omission is itself a finding.
- **Deterministic (the proof):** Create pipeline → Upload → paste [`pipeline.json`](pipeline.json) → Create and deploy, or
  `pipeline-manager pipeline create --file pipeline.json` then `pipeline-manager pipeline deploy --id <id> --profile <target-account-profile>`.
- **Expected result, machine-readable:** [`expected.json`](expected.json) — QA compares the run with it.

Part of [kgumbs/pipeline-builder-proof](https://github.com/kgumbs/pipeline-builder-proof) — the index on `main` lists every scenario.
