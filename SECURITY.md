# Security and data integrity

TapePilot is administrative backup software. Host administrators, local tape operators, configured source-root owners and restore-root owners form its trust boundary. Preserve redundant independent backups and retain application-independent recovery documentation.

The simulator is the default. Physical operations require explicit configuration, stable identity, exclusive ownership, matching profiles and separately recorded operator authorization. Hardware qualification and release approval remain pending. Unknown or interrupted media stays protected for read-only investigation.

Authentication uses a locally configured administrator, password hashing, opaque sessions, CSRF/origin validation and bounded requests. Sources and destinations are selected from host-owned allowlists. Archive restoration verifies a private complete spool, validates the entire path/link graph, runs unprivileged GNU tar and publishes a fresh tree with no-replace semantics. Credentials, source paths and command diagnostics need careful handling in operational records.

Report suspected vulnerabilities through the maintainer's configured private disclosure channel when available. Include a synthetic reproduction, affected version, impact, expected behavior and relevant sanitized evidence. A dedicated private contact must be confirmed before public distribution. Keep passwords, session cookies, CSRF tokens, private filenames, tape identities and customer catalog data out of public issues.

For a suspected integrity failure, stop new writes to the affected medium, preserve the recorded job state and write-protect it for investigation. Keep earlier completed archives available for independent read-only recovery. Record exact tool, kernel, drive and firmware versions alongside errors. Preserve failed close, partial-write and EOM evidence.

Run dependency and image scans against the exact delivered artifacts. Record the image digest, findings and fixes with each scan. Project licensing and physical qualification need separate maintainer decisions before distribution.

See the [LAN API runbook](docs/runbooks/lan-api.md) for the direct HTTPS listener, client credentials and operator-published physical observations.
