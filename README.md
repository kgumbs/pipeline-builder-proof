# Go: vulnerable dependency — the reachability-aware CVE scan fails the run

> ⚠️ **Deliberately broken test fixture.** This branch exists to prove that Pipeline Builder stops it. Do not copy this code. Nothing here is deployed or reachable.

| | |
|---|---|
| **Language** | Go |
| **Expected outcome** | ❌ **Failed** at stage **Security**, step **govulncheck** |
| **What it proves** | A vulnerable library function that the code actually calls is caught (govulncheck reports only vulnerabilities your code can reach). |
| **Gates in this pipeline** | go (go build, go test -race, go vet), govulncheck (reachable dependency CVEs), gosec (SAST), git-secrets (gitleaks + TruffleHog) |

## Why this is the outcome
go.mod requires golang.org/x/text v0.3.5 and locale.go calls language.ParseAcceptLanguage, a vulnerable function.

## The exact finding
govulncheck GO-2022-1059 (CVE-2022-32149, denial of service in ParseAcceptLanguage) and GO-2021-0113 (CVE-2021-38561); fixed in x/text v0.3.8.

## How to make it pass
go get golang.org/x/text@latest && go mod tidy.

## Run it
- **AI (Generate from URL):** Dashboard → Create pipeline → Git URL → `https://github.com/kgumbs/pipeline-builder-proof/tree/go-fail-vulnerable-dependency` → Generate → review → Create and deploy.
  The AI drafts its own steps; if its draft omits a gate this scenario relies on, that omission is itself a finding.
- **Deterministic (the proof):** Create pipeline → Upload → paste [`pipeline.json`](pipeline.json) → Create and deploy, or
  `pipeline-manager pipeline create --file pipeline.json` then `pipeline-manager pipeline deploy --id <id> --profile <target-account-profile>`.
- **Expected result, machine-readable:** [`expected.json`](expected.json) — QA compares the run with it.

Part of [kgumbs/pipeline-builder-proof](https://github.com/kgumbs/pipeline-builder-proof) — the index on `main` lists every scenario.
