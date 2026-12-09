# TapePilot user guide

Start with a small set of files you can afford to lose. This guide follows a field team that wants to archive its river survey, check the copy, and recover one set of notes. Every screenshot comes from the running simulator. You can complete the whole exercise on Linux without connecting a tape drive.

| What would you like to do? | Start here |
|---|---|
| Install the console and prepare some files | [Set up the simulator with sample data or Docker Compose](getting-started.md) |
| Put the survey on a cartridge | [Create a profile, preview the files and run a backup](backup.md) |
| Back up every Friday or verify on Monday | [Set up schedules and handle a missed run](schedules.md) |
| Check that a backup is still readable | [Verify a managed tape](recovery.md#verify-a-managed-tape) |
| Find a file and get it back | [Search the catalog and restore one file](recovery.md#restore-one-file) |
| Label a cartridge, read an alert or export a catalog | [Operate the library](library.md) |
| Recover without the application | [Inspect and recover the numbered TAR files with GNU tools](../runbooks/simulator-recovery.md) |

For a first session, follow **setup → backup → restore**. Finish by comparing the restored file with the original. Once you have done that successfully, create a schedule.

## How the pieces fit together

A **source** is a directory the host administrator has made available to TapePilot. A **profile** remembers which part of that source to copy and which volume should receive it. A **job** is one attempt to do the work. A completed backup adds an **archive** to the volume. You can run the same profile again and browse the two archives separately.

In the example, `river-01` is the simulator cartridge ID you enter when loading it. **RIVER-001** is its human-readable catalog label. TapePilot checks the UUID from the volume itself before using it. This matters when two cartridges have similar labels.

The **catalog** remembers which files belong to which archive, even after you unload the cartridge. Reading the bytes for verification or restore requires the matching media. A **restore root** is a host-approved output directory. Each restore publishes its files under a fresh name inside that root.

The simulator is the supported starting point. Physical media still requires operator qualification, and no physical write profile is qualified. Keep independent copies of important data. [Hardware status](../hardware/README.md)

## Runbooks

For installation settings, exact commands and failure investigation, use the runbooks directly.

| Area | Runbooks |
|---|---|
| Installation and access | [Compose deployment](../runbooks/deployment.md) · [Native service](../runbooks/native.md) · [Console behavior](../runbooks/web-console.md) · [LAN API](../runbooks/lan-api.md) |
| Archive operations | [Simulator CLI](../runbooks/simulator-cli.md) · [Independent recovery](../runbooks/simulator-recovery.md) · [Catalog exports](../runbooks/catalog-exports.md) · [Schedules and notifications](../runbooks/scheduling-notifications.md) |
| Health and qualification | [Troubleshooting](../runbooks/troubleshooting.md) · [Physical reads](../runbooks/physical-read.md) · [Drive alerts](../runbooks/drive-alerts.md) · [Qualification boundaries](../runbooks/qualification-boundaries.md) |
| Development and release | [Development environment](../runbooks/development.md) · [Image advisories](../runbooks/image-advisories.md) |
