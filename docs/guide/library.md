# Operate the library

[User guide](README.md) · [Backup](backup.md) · [Schedules](schedules.md) · [Verification and restore](recovery.md)

## Locate a cartridge on the shelf

In **Tapes**, select **RIVER-001** under **Inventory entry**. Enter `Field office · Shelf B` for **Location** and `RIV0001` for **Barcode**, then choose **Save catalog metadata**. Later, enter `RIV0001` in **Search inventory** and choose **Find tapes**. You can also search by label, location or UUID. The inventory stays searchable after the cartridge is unloaded.

![Tape catalog showing the river survey cartridge, its shelf location, barcode and managed state](../images/river-inventory.png)

Use **New offline inventory entry** to record a cartridge you want to track. Creating a row or changing a label does not initialize media or enroll a tape for writing. **Seal tape** is a permanent catalog decision for a managed volume. Use it only when you intend to close that volume to future appends. Sealed media can still be checked read-only.

Under **Drive status**, **Inspect drive**, **Rewind**, and **Unload** queue simulator jobs. Look in **Jobs** for completion. To load a cartridge already in the simulator library, enter its cartridge ID under **Insert a simulator cartridge**. Check the reported ID before asking a waiting job to recheck it.

## Understand the dashboard and a job result

**Overview** brings together the last verified backup, current work, queue depth, unread alerts, and loaded drive. A previous backup drops out of the last-verified summary if its archive loses verified integrity. For a particular run, open **Jobs**, select the state filter if needed, and choose **View progress & events**. Use **Load older jobs** for earlier history.

| Job state | What to do |
|---|---|
| Queued or preflight | Wait while the scheduler claims the job and checks its prerequisites. TapePilot runs one tape job at a time. |
| Waiting media | Find the requested volume, insert it and recheck the selected job. Cancel the waiting job if the work is no longer needed. |
| Running or verifying | Follow the phase and readback progress. Leave the cartridge in place until the job finishes. |
| Succeeded | Read the result. For a restore, check the published destination. For a backup, the archive is now available in the catalog. |
| Cancel requested or cancelled | A cancellation request can remain pending while resources are released. Read the final job state before using the drive again. |
| Failed or recovery required | Read the error and recorded events. A changed source may need a new preview. An uncertain write calls for read-only investigation. [Troubleshooting](../runbooks/troubleshooting.md) |

## Read alerts and check the host

**Alerts** is the local operator inbox. Choose **Open related job** to see the evidence behind a message, or **Mark read** after reviewing it. Marking an alert read leaves the job result and archive integrity intact.

![Operator inbox with links to the jobs that verified an archive and published a restore](../images/river-alerts.png)

Open **System** and choose **Run doctor** to check utilities and configured filesystem roots. Use it when a source is missing or a restore is short of space. Under **Email notifications** you can inspect delivery status and send a test message if the host has an SMTP relay configured. The host administrator sets the recipient and credentials. [Email setup and delivery behavior](../runbooks/scheduling-notifications.md#optional-smtp)

To inspect recorded administrative actions, choose **Load audit events** in **System**. The current console can leave this list blank even when events exist. While signed in, open `/api/v1/audit?limit=50` on the same console origin to read the JSON records. Each includes the actor, action, object and UTC creation time. To fetch the next page, add `&after=` followed by the last event ID.

## Export an independent catalog or recovery guide

In **System → Catalog & database exports**, choose the output you need. For example, choose **Recovery guide (text)** and **RIVER-001**, click **Create export**, then use the download link. Save the download separately from the simulator's state directory. Catalog downloads contain filenames and should be kept private.

![Recovery guide export with RIVER-001 selected and the generated file ready to download](../images/river-export.png)

| Export | When to use it |
|---|---|
| Consistent SQLite database | Preserve a catalog snapshot with its operational history. Keep the matching cartridge data separately. |
| Volume catalog (NDJSON) | Search or process the inventory of one volume outside the console. |
| Recovery descriptor (JSON) | Preserve machine-readable identifiers and expected archive digests for a volume. |
| Recovery guide (text) | Keep readable instructions and volume-specific recovery information with your independent records. |

For snapshot rollback, expired downloads and the limits of a descriptor when a later archive is damaged, see [catalog exports](../runbooks/catalog-exports.md).

## Import an existing archive

**Managed cartridge.** Use **Tapes → Import catalog read-only** after inserting the simulator cartridge. Choose **Managed cartridge rebuild** and supply the expected volume UUID if you have it. Choose **Queue import job** and follow it in **Jobs**. TapePilot reads the label, archive and commit records to reconstruct the catalog. A newly discovered volume starts without write enrollment.

**Legacy plain TAR.** The host administrator first configures a `legacy_roots` entry for a directory of contiguous plain, uncompressed TAR files starting at `000000.tar`. Select **Legacy plain TAR (read-only)**, the configured source and a catalog label. Confirm the format, queue the import, and review its job. A legacy digest records what TapePilot observed during import. When restoring, select and confirm the same source. [Numbered file layout and CLI example](../runbooks/simulator-recovery.md#catalog-reconstruction-and-legacy-fixtures)

## Work from another machine or inspect hardware evidence

- **Remote administration.** Configure the opt-in HTTPS listener on the drive host. A permitted client uses its bearer credential and trusted server certificate to list volumes, submit work and poll job results. The [LAN runbook](../runbooks/lan-api.md) includes credential setup, a verification request, polling examples and rotation. The [OpenAPI contract](../../api/openapi.yaml) lists the routes.
- **Native service.** For a long-running Linux installation, use a dedicated unprivileged account, persistent private state and the systemd service template. See [native deployment](../runbooks/native.md).
- **Physical drive observations.** The console Doctor checks the host without probing tape hardware. A separate supervised procedure covers read-only inventory and snapshots. Remote clients can read a published observation and its timestamp. [Physical read procedure](../runbooks/physical-read.md) · [Qualification status](../hardware/README.md)
- **Drive alerts.** An operator with an existing TapeAlert capture can interpret it offline with the CLI. The result describes the captured flags and their severities. It does not authorize a write or establish archive integrity. [Drive-alert interpretation](../runbooks/drive-alerts.md)
