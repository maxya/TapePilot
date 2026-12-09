# TapePilot

TapePilot is a Linux tape backup manager with a browser console and a local SQLite catalog. The simulator lets you back up files, verify a cartridge by reading it back, and restore into a fresh directory. Completed simulator archives are ordinary GNU-compatible PAX TAR files and can be recovered without TapePilot.

![TapePilot simulator dashboard showing a verified synthetic archive and its loaded cartridge](docs/images/simulator-dashboard.png)

[See more usage examples in the TapePilot user guide.](docs/guide/README.md)

## Start with the simulator

Follow the [Compose quickstart](docs/guide/getting-started.md#run-with-docker-compose) to create the local administrator and start Docker Compose. The default console listens at `http://127.0.0.1:8787`. For a backup exercise with sample data, follow the [simulator CLI walkthrough](docs/runbooks/simulator-cli.md). For recovery with GNU tar and SHA-256, use the [independent recovery guide](docs/runbooks/simulator-recovery.md).

Physical drives have no qualified write profile. Keep independent copies of your data while evaluating TapePilot. [Hardware qualification status](docs/hardware/README.md)

## Backup and restore behavior

TapePilot runs one tape job at a time. Each backup must fit on one cartridge. A managed backup succeeds after the service closes the archive, reads it back and verifies the exact bytes. An uncertain write leaves the cartridge unavailable for append.

Restore reads the complete archive into a private spool before extracting selected members into a fresh directory. Allow enough local disk space for both the spool and restored files. Legacy TAR imports are read-only.

## Documentation

- [Deployment and storage mounts](docs/runbooks/deployment.md) · [Native Linux service](docs/runbooks/native.md) · [Remote administration over HTTPS](docs/runbooks/lan-api.md)
- [Catalog exports](docs/runbooks/catalog-exports.md) · [Schedules and notifications](docs/runbooks/scheduling-notifications.md) · [Drive alerts](docs/runbooks/drive-alerts.md)
- [Physical read-only operations](docs/runbooks/physical-read.md) · [Qualification boundaries](docs/runbooks/qualification-boundaries.md) · [Troubleshooting](docs/runbooks/troubleshooting.md)
- [Local development](docs/runbooks/development.md) · [Contributing](CONTRIBUTING.md) · [Security policy](SECURITY.md) · [Runtime image advisories](docs/runbooks/image-advisories.md)
