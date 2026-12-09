# Schedule backups and verification

[User guide](README.md) · [Create the backup profile first](backup.md)

The survey team adds readings throughout the week. They want a new archive on Friday evening and a fresh read of the cartridge on Monday morning. These are two separate schedules for the same enabled profile.

## Back up every Friday at 18:30

1. Open **Schedules**. In **Create schedule**, choose **Backup** under **Operation** and **River survey records** under **Backup profile**.
2. Set **Cadence** to **Weekly**, **Day** to **Friday**, and **Local time** to **18:30**. For a nightly backup, use **Daily** and choose the time.
3. Enter `America/Chicago` under **IANA timezone**, then choose **Save schedule**. Use the timezone where you want the work to happen, especially if you administer the host remotely.
4. Read the entry under **Saved schedules**. Check the operation, target tape, local time, timezone and **Next scheduled slot**. **Last outcome: No consumed slot** is normal for a new schedule.

## Read the tape again on Monday

Create a second schedule. This time choose **Read-only verification**, the same profile, **Weekly**, **Monday**, **08:00**, and `America/Chicago`. Save it. You should see one backup and one verification entry. The verification reads the profile's target volume and checks existing archives. It does not need the original source files or write enrollment.

![Saved schedules for Friday backup and Monday verification of RIVER-001](../images/river-schedules.png)

## What to check after a scheduled time

The service must be running to execute jobs. Look at **Last outcome** in **Schedules**, then open **Jobs** for the actual result. A schedule can enqueue a job before the requested cartridge is available. If you see **waiting media**, insert the matching cartridge and recheck the job. **Alerts** records requests for attention, including a backup blocked by a disabled profile or revoked enrollment.

After downtime, TapePilot coalesces eligible missed slots rather than running every missed backup. A newly created schedule starts from its creation time. During a fall clock change, a repeated local time runs once. During a spring clock change, a skipped time moves to the first valid later minute that day.

Choose **Pause schedule** before planned downtime if you want to suspend future runs. The saved entry stays visible and offers **Enable schedule**. Check **Jobs** separately for work already queued. For timing rules, SMTP delivery and retry behavior, see [schedules and notifications](../runbooks/scheduling-notifications.md).
