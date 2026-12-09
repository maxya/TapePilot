# Start TapePilot and prepare your first cartridge

[User guide](README.md) · [Make your first backup](backup.md)

If you want to try a backup and restore on one Linux machine, follow the native walkthrough below. It gives you sample files, a blank simulator cartridge and a place to restore files. If you already use Docker Compose, the [container setup](#run-with-docker-compose) covers the same pieces.

All commands start in the TapePilot repository. If you do not have a checkout yet, open a Linux terminal and run the following commands.

```sh
git clone https://github.com/maxya/TapePilot.git
cd TapePilot
```

## Quick look with a ready-made demo

If you already have the project Go and Node toolchains, run `make native demo-reset` from the repository root. It creates a new private simulator installation and prints the paths to its configuration and local password file. Start `bin/tapepilot-native -config /path/to/printed/config.json serve`, substituting the printed configuration path. Open **http://127.0.0.1:8787** and sign in using the password in that installation's file.

In this demo, choose **sample** as the source and **lab** as the target when creating a backup profile. Each invocation creates fresh demo state. Stop the server with Ctrl-C before starting the river survey example on the same port.

## Run a sample archive on Linux

Use an ordinary Linux account with GNU tar, Python 3, Make, Go (the version in `go.mod`) and Node (the version in `.node-version`, with its bundled npm). From the TapePilot repository, build the binary that includes the browser console.

```sh
make native
```

In the same shell, create a private workspace for a fictional river survey. Everything in the walkthrough lives here, including the simulated cartridge. A temporary directory is convenient for practice. For records you intend to keep, use persistent storage.

```sh
umask 077
work=$(mktemp -d)
mkdir -p "$work/source/north-bank" "$work/restored"
printf 'North bank survey\nStaff gauge checked at 08:00.\n' > "$work/source/north-bank/field-notes.txt"
printf 'station,depth_cm\nN01,46\nN02,51\n' > "$work/source/north-bank/readings.csv"
printf 'River survey field records\n' > "$work/source/README.txt"
printf 'Practice workspace: %s\n' "$work"
```

Give the source and the restore directory names you can recognize in the console. The source ID is `fieldwork`, and `recovered` is the restore root. The 1 MiB free-space reserve here is for this tiny example. The normal default is 10 GiB.

```sh
cat > "$work/config.json" <<CONFIG
{
  "mode": "simulator",
  "physical_writes_enabled": false,
  "verify_after_write": true,
  "public_origin": "http://127.0.0.1:8787",
  "state_dir": "$work/state",
  "sources": {"fieldwork": "$work/source"},
  "restore_roots": {"recovered": "$work/restored"},
  "spool_reserve_bytes": 1048576
}
CONFIG
tp() { bin/tapepilot-native -config "$work/config.json" "$@"; }
tp validate
```

Create a 64 MiB simulated cartridge called `river-01`, insert it, and give it the catalog label **RIVER-001**. Initialization writes the volume header. Enrollment is a separate local decision that allows backups to this particular volume. Keep the UUID printed by initialization for later CLI use.

```sh
tp sim-create river-01 67108864
tp sim-insert river-01
tp initialize river-01 RIVER-001 --confirm-synthetic > "$work/init.json"
volume=$(python3 -c 'import json,sys; print(json.load(open(sys.argv[1]))["volume_id"])' "$work/init.json")
tp enroll "$volume"
tp sim-status
```

Create the administrator password at the interactive terminal, then start the service.

```sh
tp admin init
tp serve
```

Open **http://127.0.0.1:8787**, sign in, and choose **Tapes**. Under **Drive status**, the cartridge should be `river-01`. The **Tape catalog** lists **RIVER-001**. At this point the tape has a header and no backup archives. [Make your first backup](backup.md)

To stop the foreground service, press Ctrl-C. Run `tp serve` again with the same configuration to return to the same catalog. If you open another shell, use the workspace path you printed earlier and run `bin/tapepilot-native -config /path/to/workspace/config.json serve` from the repository. Run offline commands only while the service is stopped.

## Run with Docker Compose

For a first look at the console, use these commands from the repository root in a Linux terminal with Docker Compose. The one-shot administrator command asks for a password. Compose keeps the backend and its SQLite database separate from the web service.

```sh
docker compose build
docker compose run --rm --no-deps backend -config /etc/tapepilot/config.yaml admin init
docker compose up -d --wait
```

Visit **http://127.0.0.1:8787**. A plain Compose installation starts empty. To run backups, first provision the source and restore directories described in the [storage mount guide](../runbooks/deployment.md#mount-backup-sources-and-restore-output). Its example mounts `/srv/tapepilot/sources/nas` read-only and `/srv/tapepilot/restores` writable by the backend. Place a few sample files in the source. The console will call these roots **nas** and **recovered**.

On a **fresh simulator installation**, stop the stack, use the storage configuration to prepare a cartridge, then start the same project with that configuration. These commands assume you already created the local administrator above. The named state volume survives ordinary shutdown.

```sh
docker compose down
dc() { docker compose -f compose.yaml -f deploy/compose.storage.yaml "$@"; }
tp_container() { dc run --rm -T --no-deps backend -config /etc/tapepilot/config.yaml "$@"; }
tp_container sim-create river-01 67108864
tp_container sim-insert river-01
volume=$(tp_container initialize river-01 RIVER-001 --confirm-synthetic |
  python3 -c 'import json,sys; print(json.load(sys.stdin)["volume_id"])')
tp_container enroll "$volume"
dc up -d --wait
```

Continue with the backup walkthrough, selecting **nas** as your source. The restore destination will appear under `/srv/tapepilot/restores`. For a persistent native service or an HTTPS client on another machine, see [systemd installation](../runbooks/native.md) and [LAN administration](../runbooks/lan-api.md).
