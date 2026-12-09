# Run the simulator console

The service owns one local SQLite catalog, scheduler and simulator library. Choose a local filesystem with private writable space for the catalog, complete archive spools and restored output. The administrator account is created at a local terminal. A fresh installation has no password until this step succeeds.

## Docker Compose

From the repository root, with Docker Compose available, run the following in order.

```sh
docker compose build
docker compose run --rm --no-deps backend -config /etc/tapepilot/config.yaml admin init
docker compose up -d --wait
```

Open http://127.0.0.1:8787 and enter the password chosen at the terminal. The default Compose profile exposes the web service on loopback. It has an empty simulator library and no host source or restore mounts. Use `docker compose down` to stop the project and retain the named state volume. To reset the administrator password, stop the service, run the same one-shot command with `admin reset`, then restart. Reset revokes existing sessions.

For a backup exercise, configure explicit source and restore mounts at the backend only. Mount sources read-only. Keep the restore root distinct from the source, catalog and spool. Select a separate private test installation. Do not point a demo at existing backups. Initialization and enrollment use the offline CLI, while the web console can select an existing synthetic cartridge and queue verified operations.

## Native development with a synthetic fixture

Use the following shell setup as your ordinary Linux account. It creates a new temporary directory for every run. The example reserves 1 MiB of additional free space for the small synthetic dataset. The service default is 10 GiB.

```sh
make native
umask 077
work=$(mktemp -d)
mkdir "$work/source" "$work/restored"
printf 'TapePilot browser fixture\n' > "$work/source/example.txt"
cat > "$work/config.json" <<CONFIG
{"mode":"simulator","physical_writes_enabled":false,"verify_after_write":true,
 "state_dir":"$work/state","sources":{"sample":"$work/source"},
 "restore_roots":{"out":"$work/restored"},"spool_reserve_bytes":1048576,
 "public_origin":"http://127.0.0.1:8787"}
CONFIG
tp() { bin/tapepilot-native -config "$work/config.json" "$@"; }
tp sim-create lab 33554432
tp sim-insert lab
tp initialize lab LAB --confirm-synthetic > "$work/init.json"
volume=$(python3 -c 'import json,sys; print(json.load(open(sys.argv[1]))["volume_id"])' "$work/init.json")
tp enroll "$volume"
tp admin init
tp serve
```

The native binary serves the embedded console. Open http://127.0.0.1:8787. Create an enabled profile for source `sample` and target `LAB`. Preview the backup and submit it. After the job succeeds, find `example.txt` in the catalog, preview a restore under root `out` using a fresh destination slug, then submit it. Compare the recovered file with the original. The restore executor refuses root execution and overwriting existing destinations.

Keep the configured public origin exactly aligned with the browser address and reverse proxy Host header. Use TLS termination and an HTTPS public origin for LAN access. The authentication boundary ignores client-supplied forwarding headers. Session cookies are HttpOnly, and mutations require the exact Origin and session CSRF token. The browser can select configured IDs and relative selections. Host mount paths and physical write authorization remain local administrative decisions.

The console's Doctor view reports fixed utility-version probes and filesystem readiness checks. Physical discovery requires a separate local operation and operator approval. For HTTPS behind a reverse proxy, preserve the original Host header and Origin, and use the exact public HTTPS origin in host configuration. Keep backend port 8788 private.

Command-line clients on a second machine can use the [direct LAN API](lan-api.md).

Catalog search supports tape label, archive source label, job UUID and archive creation date filters. Date inputs use the browser's local timezone and are sent as UTC instants. Loading more matches retains the filters from the submitted search. Archive browsing can show all paths or the immediate children of a directory. Member selection persists while browsing directories and loading further pages. Opening a search hit fetches its current archive and tape evidence, including items beyond the initial inventory pages.

Use **Find tapes** to search the offline inventory by literal UUID, label, barcode or location. Load additional results from the same search with **Load more tapes**. API clients can page `GET /api/v1/volumes?q=...&limit=100` with the response's `X-Next-Cursor` header. Editing inventory metadata grants no write authorization.

Overview polls a catalog-only summary every five seconds while open. Last verified backup includes only a successful local backup whose archive still has VERIFIED integrity. The active job's latest persisted phase and measured transfer rate, queue depth and unread notification count are available from `GET /api/v1/dashboard` on either authenticated interface.

Saved backup profiles can be edited with the current revision. Editing preserves the profile's enabled/paused setting and invalidates its open backup preview. A stale revision returns a conflict while retaining the form values for review. The source browser lists children through the configured source ID and permits choosing a relative directory. It follows the same link and mount containment rules as the source planner.

The Jobs view filters the complete retained history on the server. Use **Load older jobs** to continue past the first page. Refresh starts from the newest page for the current filter.
