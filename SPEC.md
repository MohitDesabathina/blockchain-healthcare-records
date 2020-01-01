# 07 · Synthetic record exchange

A patient can inspect a synthetic FHIR-shaped Observation, allow a named clinician to read it until a chosen expiry, revoke access and see a history of access attempts. A clinician can request one emergency read with a predefined reason. No real patients, clinical decisions, billing or compliance claims. The collection and the role selector are simulations in lite mode.

## Design and acceptance

1. Go domain policy shared by the local adapter and Go Fabric chaincode. Bind patient, resource and clinician at every decision. Deny unknown actors and expired or revoked grants. A grant ends at its stated instant. Test cross-patient isolation, boundary times, revocation and malformed commands. Pass transaction time into chaincode explicitly from the stub and avoid local clock calls there.
2. Generate synthetic Observation resources with stable opaque IDs. Store only identifiers, digest and consent status on the shared ledger. Keep restricted consent details and emergency reasons in a Fabric private data collection. Obtain sensitive request details through transient data. Require a real Docker Fabric deployment, private collection access checks and confirmed transactions for full verification.
3. Seal off-chain resource bytes with Go standard library AES-GCM, fresh random nonces and patient and record IDs as authenticated data. Store the random local key separately under the runtime folder with restricted permissions where supported. Never replace a missing key for existing data. A local administrator can access this key. Check restart, altered bytes, missing key and swapped records.
4. Serialize local updates. Commit the decision and audit entry before disclosing any bytes. Fail closed on audit failure. Emergency access is single use and never creates a grant. Test replay, interruptions, concurrent revoke and read, corrupt storage and competing processes. Use durable local transactions. Never log bodies, keys or identifiers in server logs.
5. Serve React on loopback with explicit local request checks. Use selectable synthetic roles, keyboard-accessible consent controls, emergency confirmation and a patient activity view. Test invalid input, authorization, restart and Chrome keyboard workflow. Inspect screenshots at desktop and mobile sizes.
6. Measure reads, grants and audit lookup over at least 1,000 populated synthetic resources. Preserve raw samples, hardware details and percentiles. Target fast checks under 60 seconds.
7. Pin Go and Node distributions and dependencies, use app-local caches, verify online and offline installation, test Windows launchers and provide macOS counterparts. Run go test ./..., dependency review and deterministic ZIP checks on fresh accented paths. Exclude runtime data and credentials.

## Specification self-review

Revocation blocks future disclosures. It cannot retrieve an earlier copy. A denied Fabric read must commit its audit decision without returning a transaction error that discards writes. Explicitly separate durable authorization from off-chain delivery. A grant alone never proves a record belongs to the requesting patient. Local role selection offers no identity assurance. Independent audit pending.
