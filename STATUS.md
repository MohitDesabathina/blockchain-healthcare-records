# Development notes

GitHub records December 30, 2026 (UTC) as the creation date of this repository. Earlier commit dates include reconstructed milestones and cannot establish the original development timeline.

OpenAI Codex assisted with documentation and CI configuration. See the [workflow](.github/workflows/ci.yml) for the checks it runs and [GitHub Actions](https://github.com/MohitDesabathina/blockchain-healthcare-records/actions/workflows/ci.yml) for results by commit. The [benchmark notes](BENCHMARK.md) describe the available measurements.

## Historical log

The entries below retain the original build notes. Pending tasks, local paths and packaging results reflect those runs. Some referenced files are outside this repository. Follow the [README](README.md) for current instructions.

# App 07

Initial inspection found a planned row, no application directory and no Go executable on PATH or at the standard Windows path. Read the approval table. Created specification and completed design self-review. No tests run yet.

## Consent and encrypted storage checkpoint

Official Go archive checksums retained in go.lock. . ./bootstrap.ps1 online exited 0 with Go 1.27.5 windows/amd64. App-local compiler and build cache. Offline bootstrap, gofmt.exe -w internal and go.exe test -v ./... exited 0 with three tests. Added strict record IDs and ran go.exe test -count=1 -v ./... offline, exit 0 with four tests. Added exclusive first-use key creation, read-only reopening and encrypted immutable blobs indexed by digest. Repeated offline test command exited 0 with five tests (policy 0.521 s, vault 0.660 s). go.exe vet ./... exited 0.

TestIDs, TestScope and TestEmergency cover malformed IDs, issue, revoke, exact expiry, owner and clinician isolation, explicit emergency reason and failure of the audit callback. TestBinding and TestDisk cover nonces, binding to patient and resource, integrity, disk reopen, refusal to overwrite keys and missing or truncated keys. Test fixtures are synthetic and under .runtime. Windows ACL hardening unverified. The audit callback is a test double. No durable authorization ledger, API, Fabric deployment, UI, platform package or independent review yet.

## Transactional lite ledger

Pinned bbolt 1.5.1 and Fabric chaincode Go v2.3.0 via go get (exit 0). Implemented synthetic Observation seeding and stored owner lookup, patient history, request receipts and serialized disclosure. go test ./internal/... exited 0 with five existing tests. go test -count=1 -v ./... offline exited 0 with nine tests. TestAtomic rolled back a failed audit, rejected emergency replay after restart and checked patient isolation. TestOrder serialized twenty reads with one revocation. TestCrash checked a competing process, child exit mid-transaction and retry. TestCorrupt preserved a truncated file. Pending Fabric and end-to-end checks.

## API, chaincode, UI and verification

Added Go Fabric shim implementation and private collection definition, HTTP isolation, React UI, setup, launch and verification scripts. go mod tidy and go test ./... exited 0. TestPrivate uses a stub and tests registration, private routing, grant, denial, emergency and replay. TestAPI covers malformed input, cross-origin calls, oversized requests, role separation, replay and no-store. Eleven tests total. node scripts/browser.mjs exited 0 in .runtime/browser-jNcANj. Inspected retained screenshots in docs in light and dark mode including 390px activity view.

go run ./cmd/measure exited 0 twice. First history median was below timer resolution. Repeated with batches of 25. See BENCHMARK.md. npm audit JSON reported zero. go run golang.org/x/vuln/cmd/govulncheck@v1.11.0 -format json ./... returned JSON with seven reachable advisories on first scan (exit 0 in JSON mode). Upgraded x/net to v0.64.0 and gRPC to v1.83.1. go test -count=1 ./... and second scan exited 0 with zero function-level findings. Retained both scans.

setup.bat offline exited 0. verify.bat full exited 2 after eleven tests, vet and Chrome passed. BLOCKED Fabric verification. Missing docker, peer. Dedicated network, live collection isolation and commit checks outstanding. The probe only reports prerequisites and cannot grant a network pass. macOS unverified.

## Next action

Run pwsh -NoProfile -File scripts/release.ps1 -Online. Preserve clean evidence beside the ZIP. Full Fabric requires actual network integration and a private collection deployment.
