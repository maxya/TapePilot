# Native Linux simulator deployment

Select the Go version in go.mod and Node version in .node-version, then run `make native`. The script installs the locked frontend dependencies, builds the static console, stages Go sources and UI files in a private temporary directory, tests the embedded handler, and writes bin/tapepilot-native. Generated UI assets stay outside tracked Go sources. Normal `go build` produces the API-only binary for the two-service stack. Both binaries use the same storage, scheduler and simulator engine.

For an isolated local review, create a fresh directory and configuration. The following commands create synthetic simulator state and do not install a service.

```bash
native_state=$(mktemp -d /tmp/tapepilot-native-demo.XXXXXXXX)
cat > "$native_state/config.json" <<JSON
{
  "mode": "simulator",
  "physical_writes_enabled": false,
  "verify_after_write": true,
  "public_origin": "http://127.0.0.1:18787",
  "state_dir": "$native_state/state"
}
JSON
bin/tapepilot-native -config "$native_state/config.json" admin init
bin/tapepilot-native -config "$native_state/config.json" serve
```

Open http://127.0.0.1:18787 and sign in with the password entered locally. Account creation requires an interactive terminal and disables password echo. `curl -fsS http://127.0.0.1:18787/api/v1/health` checks liveness. Stop the foreground process with Ctrl-C before running another offline command against its state directory. Preserve that directory to test restart and catalog persistence. Native HTTP serving binds the configured loopback origin. An HTTPS public origin uses a loopback upstream behind an administrator-configured TLS reverse proxy, which must preserve the public Host value.

GNU tar is required for native archive work. mbuffer is optional in simulator mode, where the documented bounded Go record buffer is the fallback. Hardware utility availability and tape semantics are separate qualification evidence. The Docker image includes exact utility versions. Installing packages on the native host remains an operator task.

The reviewed service template is deploy/systemd/tapepilot.service. It uses a dedicated tapepilot account, a private StateDirectory, strict filesystem protections, private temporary files and devices, an empty capability bounding set, and explicit write access to the restore directory. The example configuration is deploy/native.example.yaml. Prepare only the configured source and restore roots, give the service account read permission on source trees, and retain the source mount as read-only. State, sources and restore roots must stay disjoint. The service account needs write permission on its state and restore directories. Runtime sources and destinations are administrator allowlists.

`make native-check` verifies unit syntax and the locally built executable without installing or starting the service. It substitutes the review binary's absolute path in a temporary unit. Installation would place the binary at /usr/local/libexec/tapepilot, configuration at /etc/tapepilot/config.yaml and the unit in the host's systemd unit directory. Account creation, file installation and systemctl changes require the host administrator's authorization. They were excluded from this local implementation session. Service installation and boot-time execution remain unverified.

The template's PrivateDevices isolation supports the simulator. Native physical operation requires its own explicitly reviewed device allowlist, shared host lease directory and qualified profile. No service template enables physical writes. Read-only hardware qualification and all write qualification gates remain pending.

## Upgrade, rollback and removal

Before an upgrade, record the local binary checksum and configuration, create a consistent database export, and verify an independent copy of the simulator library or media. Stop the service gracefully and retain the old executable and state directory. Stage the replacement at the ExecStart path, start in simulator mode, inspect Doctor and the catalog, and verify a synthetic archive. Moving a library or changing its drive profile can invalidate enrollment. A successful upgrade never grants physical write authority.

For rollback, stop the new service. Run the previous executable with its matching configuration and a copy of the pre-upgrade database in a fresh private state directory. Preserve the newer directory intact. Reconcile simulator library identity and verify archived data before any new enrollment. Future schema versions and changed migration checksums are refused. [Database export and recovery](catalog-exports.md)

To retire a systemd installation, the host administrator stops and disables tapepilot.service, preserves the configuration, database, recovery descriptors, simulator library and restore directories, and verifies the independent backups. Remove the installed service unit and executable, then reload the systemd manager. Keep the service account while it still owns retained data. Removing the program requires no media erase, database deletion or source changes. These host-level installation and retirement steps have not been exercised on a real system service.
