# Pipeline Builder proof scenarios

Small projects that **prove what Pipeline Builder promises**: a healthy project goes green, and each kind of
problem — a vulnerable dependency, a broken test, insecure code, a leaked secret — is **stopped by the right gate,
with the reason named**. Three languages, five scenarios each.

This is the public repository. Its private twin, [`kgumbs/pipeline-builder-proof-private`](https://github.com/kgumbs/pipeline-builder-proof-private),
holds the same scenarios so the private-repository read path is proven too.

> ⚠️ The `*-fail-*` branches are **deliberately broken test fixtures**. Do not copy their code. Nothing here is
> deployed anywhere reachable; the leaked "secret" is fake and works nowhere.

## Why one branch per scenario
The security scans read the **whole checkout** (and gitleaks/TruffleHog its history). If every scenario lived in a
folder on one branch, the leaked-secret and vulnerable-dependency folders would fail the healthy scenarios too.
Each branch is an **orphan branch** — its own history, only its own scenario — so every pipeline sees exactly one.

## Scenarios
| Branch | Language | Expected | Stops at | What it proves |
|---|---|---|---|---|
| [`python-pass-healthy-app`](https://github.com/kgumbs/pipeline-builder-proof/tree/python-pass-healthy-app) | Python | ✅ Succeeded | — | A clean project builds, its tests pass, and every security gate passes, so the run succeeds. This is the control case: if it goes red, the platform (or a gate's new finding) is the cause, not the code. |
| [`java-pass-healthy-app`](https://github.com/kgumbs/pipeline-builder-proof/tree/java-pass-healthy-app) | Java | ✅ Succeeded | — | A clean project builds, its tests pass, and every security gate passes, so the run succeeds. This is the control case: if it goes red, the platform (or a gate's new finding) is the cause, not the code. |
| [`go-pass-healthy-app`](https://github.com/kgumbs/pipeline-builder-proof/tree/go-pass-healthy-app) | Go | ✅ Succeeded | — | A clean project builds, its tests pass, and every security gate passes, so the run succeeds. This is the control case: if it goes red, the platform (or a gate's new finding) is the cause, not the code. |
| [`python-fail-vulnerable-dependency`](https://github.com/kgumbs/pipeline-builder-proof/tree/python-fail-vulnerable-dependency) | Python | ❌ Failed | Security → `trivy` | A known-vulnerable library is caught before release even though the code compiles and every test passes. |
| [`python-fail-broken-unit-test`](https://github.com/kgumbs/pipeline-builder-proof/tree/python-fail-broken-unit-test) | Python | ❌ Failed | Build → `python` | A behaviour bug that a test catches stops the pipeline at Build; nothing after it runs. |
| [`python-fail-insecure-code`](https://github.com/kgumbs/pipeline-builder-proof/tree/python-fail-insecure-code) | Python | ❌ Failed | Security → `bandit` | Code that is functionally fine but unsafe is blocked by static analysis. |
| [`python-fail-leaked-secret`](https://github.com/kgumbs/pipeline-builder-proof/tree/python-fail-leaked-secret) | Python | ❌ Failed | Security → `git-secrets` | A credential committed to the repository is caught, whatever language the project is in. |
| [`java-fail-vulnerable-dependency`](https://github.com/kgumbs/pipeline-builder-proof/tree/java-fail-vulnerable-dependency) | Java | ❌ Failed | Security → `trivy` | A famous, actively exploited library vulnerability is caught even though the build and every test pass. |
| [`java-fail-broken-unit-test`](https://github.com/kgumbs/pipeline-builder-proof/tree/java-fail-broken-unit-test) | Java | ❌ Failed | Build → `java` | A behaviour bug that a JUnit test catches stops the pipeline at Build. |
| [`java-fail-insecure-code`](https://github.com/kgumbs/pipeline-builder-proof/tree/java-fail-insecure-code) | Java | ❌ Failed | Security → `semgrep` | SQL injection and command injection patterns are blocked by static analysis even though the code compiles and tests pass. |
| [`java-fail-leaked-secret`](https://github.com/kgumbs/pipeline-builder-proof/tree/java-fail-leaked-secret) | Java | ❌ Failed | Security → `git-secrets` | A credential committed to the repository is caught, whatever language the project is in. |
| [`go-fail-vulnerable-dependency`](https://github.com/kgumbs/pipeline-builder-proof/tree/go-fail-vulnerable-dependency) | Go | ❌ Failed | Security → `govulncheck` | A vulnerable library function that the code actually calls is caught (govulncheck reports only vulnerabilities your code can reach). |
| [`go-fail-broken-unit-test`](https://github.com/kgumbs/pipeline-builder-proof/tree/go-fail-broken-unit-test) | Go | ❌ Failed | Build → `go` | A behaviour bug that a Go test catches stops the pipeline at Build. |
| [`go-fail-insecure-code`](https://github.com/kgumbs/pipeline-builder-proof/tree/go-fail-insecure-code) | Go | ❌ Failed | Security → `gosec` | Disabling TLS certificate verification is blocked by static analysis even though the code compiles and tests pass. |
| [`go-fail-leaked-secret`](https://github.com/kgumbs/pipeline-builder-proof/tree/go-fail-leaked-secret) | Go | ❌ Failed | Security → `git-secrets` | A credential committed to the repository is caught, whatever language the project is in. |

## Gates per language
| Language | Pipeline (from each branch's `pipeline.json`) |
|---|---|
| Python | python (pip install + pytest), bandit (SAST), trivy (dependency CVEs), git-secrets (gitleaks + TruffleHog) |
| Java | java (Maven clean verify: compile + JUnit), semgrep (SAST), trivy (dependency CVEs), git-secrets (gitleaks + TruffleHog) |
| Go | go (go build, go test -race, go vet), govulncheck (reachable dependency CVEs), gosec (SAST), git-secrets (gitleaks + TruffleHog) |

A security step **always fails the run** on a finding at its threshold (HIGH/CRITICAL for the dependency scans,
MEDIUM+ for bandit, ERROR/WARNING for semgrep, any finding for gosec and gitleaks). A step may make its threshold
stricter but never weaker.

## Running a scenario
Each branch's README explains its outcome and how to run it two ways:
1. **Deterministic — the proof:** upload the branch's `pipeline.json` (or `pipeline-manager pipeline create --file`).
2. **AI — Generate from URL:** paste the branch URL. The AI drafts its own steps; a draft that omits a gate the
   scenario relies on is reported as a finding.

[`scenarios.json`](scenarios.json) lists every scenario's expected outcome for automated checks (the QA suite
compares each run with it).
