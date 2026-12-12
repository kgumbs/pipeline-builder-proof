# Go: healthy app — every gate passes

| | |
|---|---|
| **Language** | Go |
| **Expected outcome** | ✅ **Succeeded** |
| **What it proves** | A clean project builds, its tests pass, and every security gate passes, so the run succeeds. This is the control case: if it goes red, the platform (or a gate's new finding) is the cause, not the code. |
| **Gates in this pipeline** | go (go build, go test -race, go vet), govulncheck (reachable dependency CVEs), gosec (SAST), git-secrets (gitleaks + TruffleHog) |

## Why this is the outcome
No dependency with a known HIGH/CRITICAL CVE, no insecure code pattern, no credential in the repository, and all tests pass.

## The exact finding
None.

## How to make it pass
Nothing to fix. Keep dependencies patched (Dependabot is enabled for this branch where it has dependencies).

## Run it
- **AI (Generate from URL):** Dashboard → Create pipeline → Git URL → `https://github.com/kgumbs/pipeline-builder-proof/tree/go-pass-healthy-app` → Generate → review → Create and deploy.
  The AI drafts its own steps; if its draft omits a gate this scenario relies on, that omission is itself a finding.
- **Deterministic (the proof):** Create pipeline → Upload → paste [`pipeline.json`](pipeline.json) → Create and deploy, or
  `pipeline-manager pipeline create --file pipeline.json` then `pipeline-manager pipeline deploy --id <id> --profile <target-account-profile>`.
- **Expected result, machine-readable:** [`expected.json`](expected.json) — QA compares the run with it.

Part of [kgumbs/pipeline-builder-proof](https://github.com/kgumbs/pipeline-builder-proof) — the index on `main` lists every scenario.
