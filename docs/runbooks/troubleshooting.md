# Troubleshooting the simulator

| Symptom | Check and recovery |
|---|---|
| Web health is available, login fails on first use | Run `admin init` at a local terminal with the server stopped, using the same configuration and state directory as the server. A password reset invalidates existing sessions. |
| The API reports an origin mismatch | Use the exact configured public_origin in the browser, including the port. A reverse proxy must preserve Host. Use HTTPS for a non-loopback origin. |
| A job is waiting for media | Read the requested volume UUID. Load that exact **simulator** cartridge, then select Recheck. A label or barcode alone cannot authorize a write. |
| A backup reports WRITE_NOT_ARMED after relocation | Compare the configured library and current drive identity with the recorded enrollment. Inspect and verify the volume read-only. Re-enroll the exact managed volume through the local CLI only after the operator confirms the new installation. |
| Backup preflight found a different archive history | Preserve the cartridge and catalog. Run a read-only verification. If the medium contains additional complete pairs, inspect and import them before considering another backup. A shortened or divergent history blocks append and quarantines the volume. Never discard the original catalog to bypass this check. |
| A restore preview disappears after editing | Request a new preview. Changing the destination, selection or legacy confirmation invalidates any pending response. Confirm the source again when opening a different legacy archive. |
| A preview became stale or live files changed | Inspect the job and media state. Prepare a stable source, preferably a read-only snapshot. Generate a fresh plan. An uncertain tail cannot be retried or appended to. |
| Restore refuses a destination or available space | Choose a fresh unused name under a configured restore root. Check capacity for the complete private spool, selected output and reserve. Run the service unprivileged. |
| A job stopped in RECOVERY_REQUIRED | Preserve private state and the original medium. Inspect earlier verified pairs read-only, export descriptors, and recover to a fresh destination. A recovered catalog does not clear protective state. |
| SQLite reports another owner | Stop the other process gracefully. Point the service at its dedicated local state directory. A running server and offline CLI cannot both own the same database. |
| An image scan exits 2 | Inspect the SBOM, exact image identity and advisories. Updated Ubuntu browser libraries or a clean language scan cannot resolve a runtime OS advisory. |

Start with the [console runbook](web-console.md), [simulator CLI](simulator-cli.md) or [catalog recovery](catalog-exports.md).
