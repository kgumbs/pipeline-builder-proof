# Go: leaked secret — the secret scan fails the run

> ⚠️ **Deliberately broken test fixture.** This branch exists to prove that Pipeline Builder stops it. Do not copy this code. Nothing here is deployed or reachable.

| | |
|---|---|
| **Language** | Go |
| **Expected outcome** | ❌ **Failed** at stage **Security**, step **git-secrets** |
| **What it proves** | A credential committed to the repository is caught, whatever language the project is in. |
| **Gates in this pipeline** | go (go build, go test -race, go vet), govulncheck (reachable dependency CVEs), gosec (SAST), git-secrets (gitleaks + TruffleHog) |

## Why this is the outcome
config/payment.env contains PAYMENT_API_KEY with a high-entropy value. gitleaks' generic api-key rule finds it. The value is FAKE and works nowhere.

## The exact finding
gitleaks generic-api-key in config/payment.env.

## How to make it pass
Remove the value from the repository and read it at runtime from AWS Secrets Manager.

## Run it
- **AI (Generate from URL):** Dashboard → Create pipeline → Git URL → `https://github.com/kgumbs/pipeline-builder-proof/tree/go-fail-leaked-secret` → Generate → review → Create and deploy.
  The AI drafts its own steps; if its draft omits a gate this scenario relies on, that omission is itself a finding.
- **Deterministic (the proof):** Create pipeline → Upload → paste [`pipeline.json`](pipeline.json) → Create and deploy, or
  `pipeline-manager pipeline create --file pipeline.json` then `pipeline-manager pipeline deploy --id <id> --profile <target-account-profile>`.
- **Expected result, machine-readable:** [`expected.json`](expected.json) — QA compares the run with it.

Part of [kgumbs/pipeline-builder-proof](https://github.com/kgumbs/pipeline-builder-proof) — the index on `main` lists every scenario.
