# Synthetic Record Exchange

This Go demo records an access decision before opening a synthetic patient record. Compare a time-limited consent grant with an emergency request, then inspect what happens when the audit write fails.

[Implementation](internal/policy/policy.go) · [Tests](internal/policy/policy_test.go) · [Specification](SPEC.md) · [Screenshot](docs/patient.png) · [CI runs](https://github.com/MohitDesabathina/blockchain-healthcare-records/actions/workflows/ci.yml)

[Regression test](https://github.com/MohitDesabathina/blockchain-healthcare-records/blob/9815d688cd6a2ea484be9932d51510b89f6468aa/internal/policy/policy_test.go#L49) · The emergency access test fails if the record opens before the audit event is written.

> **Project history.** Published on GitHub in December 2026. The commit history includes reconstructed milestones. [Development notes](STATUS.md) explain the dates and the scope of the tests.

Patients see permissions for their demo observation as of the displayed server time.
Refresh Activity to check for expiry or changes from another tab. Grant states come directly
from the ledger, even if the grant is older than the latest 100 decisions. Filter those
decisions to review emergency use or denials. A decision records authorization and does
not prove delivery of an observation. Emergency access never creates ongoing consent.

Synthetic observations only. No HIPAA or clinical claims. See SPEC.md and STATUS.md for scope and verification limits.

On Windows x64 run setup.bat online then run.bat and open http://127.0.0.1:8771/. Stop with Ctrl+C. Use verify.bat fast for unit and integration tests, lite for vet and Chrome too, full to report the unresolved network gate. On macOS use sh setup.sh online, sh run.sh and sh verify.sh lite. macOS runtime support unverified. Use a fresh directory per build. Offline setup needs the two matching distribution archives under .tools plus .tools/npm/_cacache and .tools/gopath/pkg/mod/cache/download from a successful setup on the same platform. Use offline instead of online.

Use Patient A to grant Clinician A access. Switch to that clinician to read obs-0001. Return to the patient to revoke. Try another read, then confirm a single emergency read and inspect the patient activity. Local users can select any role. Demo data and the key are both under .runtime/exchange. Protect the entire folder. This offers no protection from someone with local file access. The activity history reports decisions, including when delivery later fails. A retry with a used token is rejected.

The Windows demo uses bbolt and encrypted local blobs. Fabric chaincode lives under cmd/chaincode and uses the ClinicMSP syntheticActor certificate attribute, transient request bytes and collections.json. The collection requires a second eligible peer. Network deployment, proposal timestamp trust, committed endorsement checks, private membership enforcement and integration with off-chain delivery remain unverified. No real patient information or compliance claims.
