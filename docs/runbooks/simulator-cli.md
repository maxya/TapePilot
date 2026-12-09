# Simulator CLI exercise

Build the binary with `go build -o bin/tapepilot ./cmd/tapepilot`. Each offline command takes the exclusive catalog lock. Use a new private directory for this exercise, separate from any running service.

```sh
umask 077
work=$(mktemp -d)
mkdir "$work/source"
printf 'synthetic TapePilot fixture\n' > "$work/source/sample.txt"
cat > "$work/config.json" <<CONFIG
{"mode":"simulator","physical_writes_enabled":false,"verify_after_write":true,
 "state_dir":"$work/state","sources":{"sample":"$work/source"}}
CONFIG
tp() { bin/tapepilot -config "$work/config.json" "$@"; }
tp validate
tp sim-create lab 33554432
tp sim-insert lab
tp sim-status
tp initialize lab LAB-001 --confirm-synthetic > "$work/initialization.json"
volume=$(python3 -c 'import json,sys; print(json.load(open(sys.argv[1]))["volume_id"])' "$work/initialization.json")
tp enroll "$volume"
tp backup "$volume" sample sample.txt
tp backup "$volume" sample sample.txt
tp jobs
tp revoke "$volume"
tar -xOf "$work/state/simulator/lab/000003.tar" sample.txt | cmp - "$work/source/sample.txt"
```

The last command recovers the second payload using GNU tar. See [independent recovery](simulator-recovery.md) for checking its byte count, SHA-256 and commit chain. Enrollment belongs to a particular managed volume and simulator drive/profile. The initialization confirmation expires when its CLI process exits. TapePilot rechecks identity under lease and reads the completed archive back before publishing job success.

Use `tp verify "$volume"` for a read-only verification job against the current catalog. `tp snapshot "$work/catalog-copy.db"` writes an independent SQLite snapshot to a fresh file in a private directory. A snapshot contains catalog metadata and operational history. Store it separately from the cartridge. If verification is attempted with another managed volume loaded, the job waits for matching media. After insertion use `tp recheck JOB_UUID` and `tp run-one`.

## Restore from the catalog

Configure a separate existing private output directory under `restore_roots`, for example `{"out":"/srv/tapepilot-restores"}`. Run the CLI as the unprivileged service user. Allow room for the complete archive spool, the selected output and the configured free-space reserve.

```sh
tp archives "$volume"
tp search sample.txt
tp members "$archive"
tp restore-preview "$archive" out selected "$member"
tp restore "$archive" out selected "$member"
tp restore "$archive" out whole all
```

Set `archive` to the archive UUID and `member` to the numeric member ID returned by the catalog. The destination slug must be fresh. Preview shows selection expansion before extraction. An existing destination causes refusal.

For catalog loss, use a fresh private state directory, copy the complete simulator cartridge directory into its simulator library, insert it and run `tp import "$volume"`. This rereads the archive and commit bytes and reconstructs the catalog. Write enrollment requires an independent decision.

For an existing plain TAR collection, configure a dedicated directory under `legacy_roots` with source ID `old`. The simulator profile expects sequentially numbered ordinary files beginning at `000000.tar`. Use `tp legacy-import old "Old cartridge" --confirm`, inspect the catalog, then run `tp restore "$archive" out recovered all --legacy old`. Legacy evidence records the digest observed during import. Retain any independent historical checksums for comparison.
