# HP Ultrium LTO-5 qualification worksheet

**Status: unqualified.** No drive, host, cartridge, firmware, identity or device path has been observed by this project. The worksheet is for an operator with a dedicated Linux SAS test host. Record a separate copy for each drive/firmware/kernel/deployment combination.

## Before connecting the service

1. Record the operator, date, approved scope, isolated host, alternate backup and cartridge inventory. Set the write-protect tab on the known reference TAR. Remove production media. Keep hardware writes disabled in configuration.
2. With explicit authorization for inventory, record the Linux distribution and kernel, HBA model/firmware, SAS path, drive vendor/model, serial or WWN, firmware, and installed tool versions. Match the device identity through sysfs and the nonrewinding tape node. Keep raw serials and catalog material in local operational records.
3. Inspect the installed st driver configuration with the host administrator. Record actual variable/fixed block mode, block-size limits, synchronous close behavior, single-filemark configuration, compression setting, and how position and EOD are reported. If a property cannot be verified after reconnect, leave that profile closed.
4. Start with HW-01 and HW-02 using the write-protected reference. Capture host and deployment identity mappings, independently known archive length and digest, observed record sizes and marks, and ordinary GNU tar recovery hashes. Compare every result before granting a read-only qualification.
5. Request separate approval covering identified sacrificial RW cartridges before any initialization, write, interruption or EOM work. Agree on profile-specific procedures and pass criteria for HW-03 through HW-14 with the supervising operator before testing. Stop on a mismatch, a short record, an uncertain close or position, or a changed identity. Keep the medium read-only for investigation. A failed qualification must be retained with the profile history.
6. Have another operator recover the completed fixture using Linux utilities with the service stopped and catalog unavailable. Attach exact commands and content hashes. Collect three comparable baseline and application trials, separate write and readback figures, CPU, RSS, and endurance results.
7. Record separate signoffs for native and Compose deployments, identity invalidation on reconnect, accepted operations and limitations. A profile decision, per-volume enrollment, local initialization authority and release approval are separate decisions.

| Test | Evidence required | Result |
|---|---|---|
| HW-01 | Host/container identity and nonrewinding-node mapping | Pending |
| HW-02 | Independent read-only baseline and restored hashes | Pending |
| HW-03 | Driver semantics and known blank classification | Pending |
| HW-04 | Header records, SHA-256, checked close and filemark | Pending |
| HW-05 | EOD proof, two appends and preservation of earlier bytes | Pending |
| HW-06 | Readback, offline catalog, complete and selected restore | Pending |
| HW-07 | Write protection, wrong media, revoked and stale authorizations | Pending |
| HW-08 | Interrupted tail and preservation of earlier commits | Pending |
| HW-09 | Operator-approved EOM evidence and limitations | Pending |
| HW-10 | Crash, restart, read-only recovery and no automatic replay | Pending |
| HW-11 | Second-operator GNU tar recovery with application offline | Pending |
| HW-12 | Three comparable raw and application measurements | Pending |
| HW-13 | Long soak, resource use and exact restored hashes | Pending |
| HW-14 | Deployment permissions, reconnect, reboot and parity | Pending |

For every row attach the profile fingerprint, operator, UTC time, observed commands and exit status, evidence location, pass/fail/skipped result and reason. Keep irreversible actions under direct operator control. Failure or unavailable evidence keeps the corresponding qualification open.

[Qualification boundaries](../runbooks/qualification-boundaries.md)

For offline review, copy record-template.json to a private evidence directory, complete it from the supervised worksheet and run `bin/tapepilot qualification-check "$evidence/record.json"`. The pending template exits nonzero. A complete report is a candidate for human verification. Keep the raw logs, checksums and authorization record available to both operators. This command reads one JSON file and has no device privileges.
