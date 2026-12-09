# Supervised read-only physical snapshot

No production drive profile has been qualified. Prepare a read-only reference on an isolated host using the [HP Ultrium worksheet](../hardware/hp-ultrium-5-candidate.md). Record explicit operator approval for HW-01/HW-02 before accessing a real device. Verify write protection mechanically and in driver status. Compare an independent known archive length and SHA-256 after reading.

The simulator service and its ordinary Doctor check do not discover hardware. The following commands describe a **separate approved session**. They require an administrator-owned config with a physical_read object specifying device, expected_identity, profile_file and lock_dir. Use the operator's observed nonrewinding identity. Put the lock on a local private directory shared by every TapePilot instance that might access this drive. Prevent other utilities from moving it during the lease.

The read profile must match the observed stable identity, vendor, model, firmware, kernel and mt-st version. Document variable block mode, the qualified maximum record size and any exact record-size requirement, the zero-read EOF/EOD status observations and a local qualification reference. Passing a profile validation check does not establish that the recorded hardware behavior is correct. The operator supplies the evidence and explicitly approves read-only operations.

1. Set a host-configured legacy_roots ID such as `reference` to a fresh, absent target below a private directory. Provision disk space for the complete reference tape plus the configured reserve. Keep unrelated and production media physically separate.
2. After local read-only authorization, run `bin/tapepilot -config "$config" physical-doctor --confirm-read-only --confirm-write-protected`. Record the identity, profile fingerprint and result. Stop on any discrepancy.
3. Only within that same approved scope, set `max_files` and `max_bytes` to explicit limits for the known reference tape. Use `bin/tapepilot -config "$config" physical-snapshot reference "$max_files" "$max_bytes" --confirm-read-only --confirm-write-protected > "$evidence/snapshot.json"`. Require a successful exit and published report. Keep the report with the operator's evidence. An error or ambiguous terminal record requires investigation.
4. Verify the individual numbered TAR hashes and reference contents with ordinary Linux utilities independently of TapePilot. Do this on the disk copy. Keep any incomplete snapshot private and out of the catalog. Do not reuse its destination or infer that another attempt can continue where the failed operation stopped.
5. For a supported legacy collection, run `bin/tapepilot -config "$config" legacy-import reference "Reference archive" --confirm` against the published disk snapshot. The independent historical baseline belongs in the qualification record. Catalog integrity for a newly observed legacy archive remains OBSERVED.

The read-only adapter cannot open a writer. Read qualification, physical write qualification, per-cartridge authorization and release approval require separate records. No operator-supervised hardware commands above were executed in the simulator acceptance suite.

See the [LAN API runbook](lan-api.md) for the direct HTTPS listener, client credentials and operator-published physical observations.
