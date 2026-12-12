# Go: insecure code — the SAST scan fails the run

> ⚠️ **Deliberately broken test fixture.** This branch exists to prove that Pipeline Builder stops it. Do not copy this code. Nothing here is deployed or reachable.

| | |
|---|---|
| **Language** | Go |
| **Expected outcome** | ❌ **Failed** at stage **Security**, step **gosec** |
| **What it proves** | Disabling TLS certificate verification is blocked by static analysis even though the code compiles and tests pass. |
| **Gates in this pipeline** | go (go build, go test -race, go vet), govulncheck (reachable dependency CVEs), gosec (SAST), git-secrets (gitleaks + TruffleHog) |

## Why this is the outcome
carrier.go builds an HTTP client with tls.Config{InsecureSkipVerify: true}, which accepts any certificate (man-in-the-middle). gosec fails on any finding.

## The exact finding
gosec G402 'TLS InsecureSkipVerify set true' (HIGH) in carrier.go.

## How to make it pass
Remove InsecureSkipVerify; trust a private CA through RootCAs if one is needed.

## Run it
- **AI (Generate from URL):** Dashboard → Create pipeline → Git URL → `https://github.com/kgumbs/pipeline-builder-proof/tree/go-fail-insecure-code` → Generate → review → Create and deploy.
  The AI drafts its own steps; if its draft omits a gate this scenario relies on, that omission is itself a finding.
- **Deterministic (the proof):** Create pipeline → Upload → paste [`pipeline.json`](pipeline.json) → Create and deploy, or
  `pipeline-manager pipeline create --file pipeline.json` then `pipeline-manager pipeline deploy --id <id> --profile <target-account-profile>`.
- **Expected result, machine-readable:** [`expected.json`](expected.json) — QA compares the run with it.

Part of [kgumbs/pipeline-builder-proof](https://github.com/kgumbs/pipeline-builder-proof) — the index on `main` lists every scenario.
