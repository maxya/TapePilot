# Independent recovery from simulator files

Each completed numbered simulator file is an ordinary PAX TAR archive. Preserve the entire cartridge directory after stopping the application. Work with a separate copy for investigation. The original cartridge directory, including an interrupted tail, is evidence.

The file `000000.tar` is the volume label. Subsequent odd files contain data and even files contain their commits. A header-only cartridge contains zero archive pairs. Read the label without extracting metadata onto a filesystem.

```sh
tar --extract --to-stdout --file=000000.tar tapepilot/volume.json
tar --extract --to-stdout --file=000000.tar tapepilot/RECOVERY.txt
tar --extract --to-stdout --file=000002.tar tapepilot/commit.json
sha256sum 000000.tar 000001.tar
wc -c <000001.tar
```

For each pair compare the complete data file SHA-256 and length against its commit. Check volume UUID, header digest, sequence, file indices and previous commit digest. All files must be exact multiples of 262144 bytes. The first commit has a null previous digest. Later commits reference the raw preceding commit TAR, including its padding. Keep independent digest copies where available. A digest supplied by the same cartridge supplies accidental-corruption evidence.

List the data file before extracting it. Review member names, types and link destinations. Recovery into a new private directory must use an unprivileged account. The UI's secure restore validation applies additional checks before extraction. Manual GNU tar extraction requires operator assessment of unknown or hostile archives.

```sh
tar --list --verbose --file=000001.tar
mkdir -m 700 recovered-first-archive
tar --extract --file=000001.tar --directory=recovered-first-archive \
    --no-same-owner --no-same-permissions --keep-old-files
```

Never append to a cartridge with an incomplete or unsupported tail. Earlier complete pairs can be inspected independently. Stop on missing commits, unexpected filemarks, read errors, hash mismatches or unsupported metadata. The simulator's `media.json` assists the virtual drive, while completed TAR files remain readable without the application, catalog or simulator.

Automated evidence is `TestSimulatorTwoAppendsRemainIndependentlyRecoverable` in `internal/volume/scan_test.go`. It initializes a synthetic cartridge, appends two pairs, scans every raw record, releases the lease and recovers both payloads using `/usr/bin/tar` and `/usr/bin/sha256sum`. Physical read-only recovery additionally requires a matching read profile and a supervised session. See the [physical read-only runbook](physical-read.md).

## Catalog reconstruction and legacy fixtures

The local `import` command scans the inserted managed simulator cartridge from BOT and stages the actual TAR members. A damaged later pair retains the earlier validated pairs and marks the volume quarantined. Re-importing matching UUIDs and hashes preserves catalog seals and revocations. A fresh catalog starts unarmed.

```sh
bin/tapepilot -config /absolute/path/to/config.json import
```

For a legacy fixture, configure a `legacy_roots` ID mapped to a directory containing only contiguous `000000.tar`, `000001.tar`, and subsequent plain uncompressed TAR files. Use the explicit `simulator-plain-tar-v1` profile selected by the CLI and confirm that the layout is known. This fixture profile is independent of physical tape qualification.

```sh
bin/tapepilot -config /absolute/path/to/config.json legacy-import old "Old cartridge" --confirm
```

Legacy catalog evidence uses `OBSERVED_NOW`, with an observed raw SHA-256 and no verification timestamp. The configured fixture root's filesystem identity is retained with its profile and source ID. Replacing the root or silently substituting different bytes at an existing file index fails closed. GNU/PAX/USTAR archives may use `./` names and conventional 512-byte record padding. Compressed archives, unknown layouts, invalid names, duplicate canonical names and unsupported types are rejected. Restore additionally validates the complete path and link graph and compares the private spool against the stored observed digest.

Older catalogs could record members in filename order, placing a hardlink before the earlier TAR entry that supplied its content. If restore returns `UNSAFE_ARCHIVE` for an archive with hardlinks, preserve the original catalog and compare the archive against its original recorded digest. After confirming the digest and header order, import a copy into a fresh private catalog with the updated binary. Importing into the existing catalog preserves its original member records. Keep the rebuilt volume unarmed and restore to a fresh destination.
