# Run the simulator console

## Docker Compose

Follow the [Compose setup](../guide/getting-started.md#run-with-docker-compose) to initialize the local administrator and start the two-service stack. For source and restore mounts, use the [storage overlay](deployment.md#mount-backup-sources-and-restore-output). To reset the administrator password, stop the service, run the one-shot administrator command from the setup guide with `admin reset`, then restart. Reset revokes existing sessions.

## Native development with a synthetic fixture

The [native walkthrough](../guide/getting-started.md#run-a-sample-archive-on-linux) builds the embedded console, prepares a private source and restore root, and initializes and enrolls a synthetic cartridge. Continue with [backup](../guide/backup.md) and [selective restore](../guide/recovery.md#restore-one-file) to compare recovered bytes with the original.

## Console behavior

Keep the configured public origin exactly aligned with the browser address and reverse proxy Host header. Use TLS termination and an HTTPS public origin for LAN access. The authentication boundary ignores client-supplied forwarding headers. Session cookies are HttpOnly, and mutations require the exact Origin and session CSRF token. The browser can select configured IDs and relative selections. Host mount paths and physical write authorization remain local administrative decisions.

The console's Doctor view reports fixed utility-version probes and filesystem readiness checks. Physical discovery requires a separate local operation and operator approval. For HTTPS behind a reverse proxy, preserve the original Host header and Origin, and use the exact public HTTPS origin in host configuration. Keep backend port 8788 private.

Command-line clients on a second machine can use the [direct LAN API](lan-api.md).

Catalog search supports tape label, archive source label, job UUID and archive creation date filters. Date inputs use the browser's local timezone and are sent as UTC instants. Loading more matches retains the filters from the submitted search. Archive browsing can show all paths or the immediate children of a directory. Member selection persists while browsing directories and loading further pages. Opening a search hit fetches its current archive and tape evidence, including items beyond the initial inventory pages.

Use **Find tapes** to search the offline inventory by literal UUID, label, barcode or location. Load additional results from the same search with **Load more tapes**. API clients can page `GET /api/v1/volumes?q=...&limit=100` with the response's `X-Next-Cursor` header. Editing inventory metadata grants no write authorization.

Overview polls a catalog-only summary every five seconds while open. Last verified backup includes only a successful local backup whose archive still has VERIFIED integrity. The active job's latest persisted phase and measured transfer rate, queue depth and unread notification count are available from `GET /api/v1/dashboard` on either authenticated interface.

Saved backup profiles can be edited with the current revision. Editing preserves the profile's enabled/paused setting and invalidates its open backup preview. A stale revision returns a conflict while retaining the form values for review. The source browser lists children through the configured source ID and permits choosing a relative directory. It follows the same link and mount containment rules as the source planner.

The Jobs view filters the complete retained history on the server. Use **Load older jobs** to continue past the first page. Refresh starts from the newest page for the current filter.
