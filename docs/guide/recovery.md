# Verify a tape and restore a file

[User guide](README.md) · [Make a backup to use in this walkthrough](backup.md)

Imagine someone asks for the field notes from the north bank. You can find the right archive before retrieving the cartridge. You can also check that the entire tape is still readable before promising anyone a copy.

## Find the right archive

Open **Catalog**. In **Archived path**, enter `field-notes` and choose **Search catalog**. The search matches literal, case-sensitive text. Look for `north-bank/field-notes.txt` on **RIVER-001**, then choose **Open archive** on that row. If you've backed up the same path more than once, expand **Filter by tape, source, job or archive date** to narrow the result. The date fields use your browser's local time.

![Catalog search returning north-bank/field-notes.txt on tape RIVER-001 with verified integrity](../images/river-catalog.png)

Under **Browse an archive**, check **Tape required**, **Current integrity**, **Integrity basis**, and **Full spool size**. The catalog can answer this search while the tape is on the shelf. You'll need the matching cartridge for the next steps.

## Verify a managed tape

1. Use **Tapes** to check which cartridge is loaded. For the sample, insert `river-01` if necessary. In **Catalog**, open the archive and choose **Verify tape read-only**.
2. Follow the selected **verify** job in **Jobs**. This checks the managed volume and its archive records, including their recorded byte counts and digests. You can run it even when the original source directory is unavailable.
3. When the job succeeds, return to **Catalog**, choose **Refresh data**, and reopen the archive if needed. Check **Current integrity**. The last successful verification time is historical evidence. If a later read fails, that earlier timestamp can still be visible alongside a failed or unknown current assessment.

![Jobs showing a successful read-only verify job and its recorded state transitions](../images/river-verification.png)

If the job requests media, check the volume and use **Recheck selected tape** in the job. If it reports **recovery required** or the archive is blocked, preserve the cartridge and catalog. Avoid further writes. Earlier complete archive pairs may still be recoverable. [Independent recovery procedure](../runbooks/simulator-recovery.md)

## Restore one file

1. In **Catalog**, open the archive containing the notes. Clear **Restore the full archive**. Select the checkbox beside `north-bank/field-notes.txt`. For a larger archive, use **Archive root** to browse directories. Selections persist as you move between directories and pages.
2. Choose **recovered** under **Restore root** and enter `notes-review` under **New destination name**. Use a name that doesn't already exist.
3. Choose **Preview restore**. In this example you selected one file, and TapePilot adds its parent directory. The preview shows two members, the logical output size, the space required to spool the entire archive, and the destination `recovered/notes-review`. Check these before choosing **Run restore**.
4. Wait for **succeeded** in **Jobs**. The selected job records the destination and how many members were restored. For a whole-archive restore, leave **Restore the full archive** checked and choose another fresh destination.

![Restore preview listing the selected field notes, their parent directory, the spool requirement and the fresh destination](../images/river-restore-preview.png)

For the native example, press Ctrl-C in the terminal running `tp serve` to return to the shell that defined `work`. Compare the original with the recovered file, then restart the console when you're ready.

```sh
cmp "$work/source/north-bank/field-notes.txt" \
    "$work/restored/notes-review/north-bank/field-notes.txt"
ls "$work/restored/notes-review/north-bank"
tp serve
```

A successful `cmp` prints nothing. The directory listing should show only `field-notes.txt`. The readings CSV was in the archive but wasn't selected. With the Compose storage overlay, use `/srv/tapepilot/restores/notes-review` as the output directory.

TapePilot checks the complete archive in a private spool before extracting into a fresh tree. Allow disk space for the full archive, the requested output, and the configured reserve. Restore runs unprivileged and omits original ownership, ACLs, extended attributes and privileged permission bits.

## Recover with the console offline

After stopping TapePilot, preserve the complete simulator cartridge directory and work on a copy. For the native example, its path is `$work/state/simulator/river-01`. File `000000.tar` holds the volume label and recovery instructions. The first backup's data and commit are `000001.tar` and `000002.tar`. Read the instructions directly with GNU tar:

```sh
tar -xOf "$work/state/simulator/river-01/000000.tar" tapepilot/RECOVERY.txt
```

The [independent recovery runbook](../runbooks/simulator-recovery.md) walks through checking the commit chain, hashing the exact data TAR and extracting into a private destination. To rebuild a missing catalog or work with a legacy collection, see [library operations](library.md#import-an-existing-archive).
