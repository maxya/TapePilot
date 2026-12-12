# Schedules, audit and notifications

Create a backup profile from a configured source ID, relative selection and exact target volume UUID. Profile and schedule edits use revision checks. A stale revision returns a conflict so the administrator can reload current settings. Jobs retain an immutable profile revision and source selection. Manual requests also retain their preview digest. Editing a profile does not change a queued job.

Schedules select BACKUP or VERIFY. Creation defaults to BACKUP when the operation is omitted. An edit that omits the operation preserves the current choice. An empty operation is invalid. VERIFY queues a standalone read-only job for the profile’s captured target UUID. It requires an enabled profile and registered managed header, and works after source removal or write-enrollment revocation. Sealed and quarantined volumes remain eligible for read-only investigation. Verification never clears protection or enrolls media.

Daily and weekly schedules use an explicit IANA timezone and `HH:MM` local time. Repeated DST times run once at their first occurrence. A nonexistent time runs at the first valid later minute on that same date. An entirely skipped calendar date has no occurrence. Creating, editing or re-enabling a schedule starts eligibility at the time of that change. A newly selected operation cannot run a slot from before the edit. After downtime, the latest eligible missed slot becomes at most one outstanding job per profile. A running or waiting job leaves later slots pending for subsequent coalescing. The scheduler waits for the selected volume and never substitutes or initializes another cartridge.

A missing configured source, disabled profile, sealed/quarantined target or revoked local enrollment blocks scheduled BACKUP enqueue and creates an action-required inbox entry. VERIFY ignores source and enrollment status, and reports an actionable block for a disabled profile or unregistered managed target. Profile planning and source validation still run again before the engine opens any writer. Simulator correctness does not authorize a physical profile.

The authenticated inbox records completion, failures, media waits and action-required events. Marking an entry read is durable. The console shows the newest alerts and audit events first. Use the older entries buttons to continue. The unread count covers the whole inbox. For either API, use `before=0` for the newest page and `before=<last ID>` to continue in descending order. The default order is ascending with an exclusive `after` cursor. Supply only one cursor per request. Audit is append-only through application operations and database guards. Host administrators retain control of the underlying files.

## Optional SMTP

If the service stops during the fifth delivery attempt, the inbox reports the uncertain outcome when the five-minute reservation expires. Check the relay before manually resending. The service never schedules a sixth attempt.

SMTP is disabled when the host configuration omits `smtp`. Adding that object opts into delivery of subsequent job-state events over implicit verified TLS, normally port 465. The relay hostname, sender and one recipient are host settings. The web UI cannot supply them. For example, replace these reserved example addresses with the operator's authorized relay settings.

```json
{
  "smtp": {
    "host": "relay.example.invalid",
    "port": 465,
    "username": "tapepilot",
    "password_file": "/run/secrets/smtp_password",
    "from": "tapepilot@example.invalid",
    "to": "operator@example.invalid"
  }
}
```

The password file must be a regular file owned/readable by the backend account with mode 0600 or stricter. Mount it read-only. The runtime needs system CA certificates and hostname verification. Certificate verification cannot be disabled through configuration. An authorized relay that needs no authentication may omit both username and password_file. HTTP cannot read or change these settings.

Messages contain only a job UUID, fixed state code and instruction to consult the console. They omit source names, file inventories and credentials. A stable Message-ID identifies each durable delivery. SMTP can duplicate a message if a relay accepts it but its acknowledgement is lost. An acknowledged DATA transfer is retained as delivered even if the later QUIT fails.

The durable outbox attempts delivery at most five times. Temporary failures use bounded exponential delays. Permanent SMTP responses, invalid credentials, invalid configuration and TLS verification errors stop retries. The service processes bounded batches and retains at most 10,000 pending messages. Capacity and exhausted delivery failures appear in the local inbox. They never change archive integrity or job success. Removing SMTP from host configuration suppresses pending deliveries, and later opt-in does not replay events from the disabled period.

The local TLS relay fixture in `internal/notify/smtp_test.go` verifies delivery without contacting an external mail service. Store tests verify opt-in, bounded retries, queue capacity, inbox reporting and preservation of job outcomes.

The default Compose network confines traffic to the project and loopback web port. An administrator enabling an external relay must provide an explicitly restricted backend egress path to that relay. The default simulator needs no outbound network.


The Tapes page supports an optional manual barcode alongside label and location. Barcode values are bounded to 128 UTF-8 bytes and remain catalog-only metadata. Saving compares the previous label, location and barcode to reject stale edits. Existing clients that update label/location without a barcode leave it intact. Import preserves manually edited metadata. The observed UUID and header continue to determine tape identity and write eligibility.

Regression evidence includes internal/store/barcode_test.go, internal/store/verification_schedule_test.go and internal/api/inventory_schedule_test.go. The full simulator test TestScheduledVerifyWithoutSourceOrEnrollmentPerformsOnlyReadback initializes a cartridge, backs up synthetic data, revokes enrollment, removes its generated source file and configuration, then runs scheduled verification successfully. Its exact recorded byte count and file count remain unchanged, and the same slot never replays. No physical media participates.

The Schedule page shows the target tape, the next future calendar slot and the state of the last consumed slot. A blocked slot displays Action required. Missed slots remain subject to the coalescing and eligibility rules above, so the next future slot is separate from pending catch-up work. Paused schedules show no future slot.

The System page shows whether SMTP is enabled and the configured relay, sender, recipient and authentication status. Credentials and their file path are omitted. An authenticated administrator can explicitly send a test message to that fixed recipient. Both interfaces share a one-minute test cooldown. Test attempts and relay acceptance/failure are audited. An accepted test means the relay acknowledged the message; confirm final delivery in the recipient inbox. Sending a test does not change job outcomes or retry the message automatically.
