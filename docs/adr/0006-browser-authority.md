# Browser authority and executable plans

The browser uses the same origin for its static interface and versioned API. The host configures the public origin. The backend checks the configured host and origin itself and disregards client-supplied forwarding headers. Loopback development may use HTTP. A non-loopback public origin requires HTTPS at the operator's TLS endpoint. The container backend remains private.

A single locally configured administrator operates the console. Authentication and CSRF credentials are separate. Operational routes require a valid server-side session. Initialization and write enrollment retain their local authority requirements. A browser session grants neither a device path nor a write permit.

Backup and restore previews bind operator selections to a short-lived plan ID. Execution revalidates the immutable inputs and current safety conditions under the normal engine or restore workflow. A profile revision change invalidates an outstanding backup preview. Duplicate run requests use an idempotency key and immutable job options. Scheduled runs use the same job executor and enrollment checks. The scheduler records its due-slot decision durably before dispatch.

The first deployment has one write-owning process. This keeps queue ownership, session revocation, plan expiry and application-level idempotency within the existing service and SQLite database. No additional network service is required.

The simulator implementation records previews in SQLite for 15 minutes and caps live previews at 128. A manual backup binds the source root identity and the ordered plan metadata digest to the submitted job. The executor regenerates and compares the plan under lease before any write-open. Restore consumes immutable archive and member selections and rechecks the complete spool before extraction. There are at most two concurrent preview operations and eight event streams. Event streams recheck session validity at each update.

Email is an optional host setting. The relay receives terse status codes and job IDs over certificate-verified TLS. The default deployment has no relay. Use a local terminal to create or reset the single admin. Production HTTPS sessions use a host-prefixed cookie.
