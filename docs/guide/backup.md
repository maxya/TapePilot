# Make your first backup

[User guide](README.md) · [Prepare the sample files and cartridge](getting-started.md)

Suppose Friday's field notes and readings are ready to put away. They live under the source **fieldwork**, and the cartridge **RIVER-001** is loaded and enrolled. You'll create the profile once. On later Fridays you can run it again or let a schedule do it.

## Choose what goes on the tape

1. Open **Backup profiles**. Under **Create profile**, enter **River survey records** as the profile name.
2. Choose **fieldwork** for **Source** and **RIVER-001** for **Target tape**. If you followed the Compose storage example, choose **nas** instead. An empty source list means the host still needs a configured source.
3. Leave **Relative subtree** empty for the complete source. To copy just the north bank on a future run, choose **Browse source**, open **north-bank**, then choose **Use this directory**. You can go back up with **Source parent directory**.
4. Leave **Excluded relative paths** empty for this exercise. For a real source, put each file or directory you want to omit on its own line, such as `north-bank/scratch`. Enter a literal relative path. A directory exclusion covers its children.
5. Choose **Save profile**. Find **River survey records** under **Saved profiles**. Check the source and target before continuing.

![Backup profiles showing the saved River survey records profile and its target tape](../images/river-profiles.png)

## Review the estimate and run the job

1. Choose **Preview backup** on the saved profile. In **Review backup**, compare the entry count and logical source bytes with what you expected. The estimated stream includes TAR metadata and record padding. With a handful of tiny files, it can be much larger than the files themselves.
2. Choose **Run backup** before the preview expires. TapePilot opens **Jobs** and selects the new backup. Leave the cartridge in place while the job writes and verifies. If someone changes the source after preview, read the job outcome and preview the stable source again. A read-only filesystem snapshot makes a better source for files that are actively changing.
3. Wait for **succeeded**. For a managed backup this means the completed archive was closed, read back from the simulator and checked. A byte counter reaching the expected size is only a progress indicator.
4. Open **Catalog**, enter `field-notes` in **Archived path**, and choose **Search catalog**. The result should name `north-bank/field-notes.txt` on **RIVER-001**. You now have an archive you can [verify or restore](recovery.md).

![Review backup with entry count, logical bytes, estimated stream and the Run backup button](../images/river-backup-preview.png)

Use **Edit profile** when the intended source selection, exclusions or target changes. Save your changes and request a new preview. Jobs already queued retain their original settings. Use **Pause profile** to take a saved profile out of use. Review its schedules before enabling it again. Each backup must fit on one cartridge.

## If the job waits for a tape

Open the selected job and check which volume it requests. In **Tapes**, enter `river-01` under **Cartridge ID** and choose **Insert cartridge**. Confirm that **Drive status** shows the requested cartridge. Return to **Jobs**, open the waiting job and choose **Recheck selected tape**. Rechecking lets the scheduler repeat its identity checks.

Use **Request cancellation** if you no longer want the waiting job to run. For a job that was writing, wait for its final state. If it ends in **recovery required**, preserve that cartridge and investigate it read-only. [Troubleshooting](../runbooks/troubleshooting.md)
