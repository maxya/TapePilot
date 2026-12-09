# Access TapePilot from a second LAN machine

Run the stack on the Linux host that owns the catalog and drive. The mini PC needs curl and the client credentials. Choose stable IPv4 addresses for both machines. The backend checks the direct TCP peer and the bearer key on every HTTPS request, including health. The bearer grants administrative access to operational data and jobs. The browser console keeps its existing session login and CSRF checks.

## Set up the LTO host

From the checkout, substitute the actual addresses. The destination must be new and outside the repository. The helper uses Python 3 and OpenSSL to generate a random 256-bit key and an IP-address certificate valid for one year. The server stores a SHA-256 digest of the bearer key.

```sh
export TAPEPILOT_LAN_BIND_IP=192.168.1.20
client_ip=192.168.1.30
credentials="$HOME/tapepilot-lan"
python3 scripts/prepare-lan-api.py --server-ip "$TAPEPILOT_LAN_BIND_IP" --client-ip "$client_ip" "$credentials"
export TAPEPILOT_LAN_CONFIG="$credentials/server/lan-api.json"
export TAPEPILOT_LAN_CERT="$credentials/server/server.crt"
export TAPEPILOT_LAN_KEY="$credentials/server/server.key"
setfacl -m u:65532:r-- "$TAPEPILOT_LAN_CONFIG" "$TAPEPILOT_LAN_CERT" "$TAPEPILOT_LAN_KEY"
python3 scripts/compose-lan.py config --quiet
python3 scripts/compose-lan.py up -d --build --wait
```

Use the same Compose project name, volumes and application configuration as your existing stack. The ACL command grants the backend read access to the three bind-mounted files on ordinary rootful Docker. For remapped container users, grant the mapped backend UID that access. Keep the credentials directory private. Port 9443 is published on the chosen host address (set `TAPEPILOT_LAN_PORT` to override the host port). Restrict inbound traffic to the client at the LAN firewall as well. Use a direct route preserving the client IP. A shared proxy or NAT gateway obscures client identity. Keep the allowlist set to the individual machine.

For native deployment, generate credentials in a new directory with the additional flag `--native`. Give the native service user access to its server files and parent directories. Start your existing backend with `bin/tapepilot-native -config "$config" -lan-config "$credentials/server/lan-api.json" serve` (use `bin/tapepilot-native` from `make native` for the embedded web console, or `bin/tapepilot` from `make build` for API/CLI-only runs). For systemd, provision the server files under a service-readable path such as /etc/tapepilot and set the native listener paths accordingly. The supplied unit protects home directories. Run one backend per catalog. Omitting the LAN config disables the extra listener.

## Test from the mini PC

Transfer **only the client directory** to the mini PC over an authenticated channel such as SSH. Protect its header file like an administrator password. The certificate copy establishes trust in that server. Keep the TLS private key on the LTO host. These commands assume the transferred files are in `$HOME/tapepilot-client`.

```sh
client="$HOME/tapepilot-client"
api=https://192.168.1.20:9443/api/v1
tp_request() {
  curl --noproxy '*' --proto '=https' --fail-with-body --silent --show-error \
    --cacert "$client/server.crt" --header @"$client/authorization.header" "$@"
}
tp_request "$api/health"
tp_request "$api/jobs"
tp_request "$api/volumes"
```

A credential-free health request from the allowed mini PC should return 401. From a second LAN host, the same request should return 403 when the firewall allows the TCP connection, or fail to connect when the firewall blocks it. Only the public certificate is needed for these negative checks.

```sh
curl --noproxy '*' --cacert "$client/server.crt" --silent --show-error \
  --output /dev/null --write-out '%{http_code}\n' "$api/health"
```

The API supports the simulator's inventory, backup, verification, catalog and restore workflows. For example, with an initialized simulator volume loaded, submit a readback job and poll its returned job ID. Reuse the same idempotency key when retrying the same submission.

```sh
request_id=$(cat /proc/sys/kernel/random/uuid)
tp_request -H 'Content-Type: application/json' -H "Idempotency-Key: $request_id" \
  --data '{}' "$api/volumes/$volume_id/verify"
tp_request "$api/jobs/$job_id"
tp_request "$api/jobs/$job_id/events"
```

Consult the [OpenAPI contract](../../api/openapi.yaml) for request bodies, response envelopes and operations. Session management and the browser event stream belong to the browser listener. HTTP 401 indicates a missing or invalid credential. HTTP 403 can indicate a disallowed direct peer or a browser-origin request. For TLS errors check the certificate IP, expiry, client trust file and system time.

## Read an operator's physical observation

Normal service jobs use the simulator even on an LTO host. Real-device discovery requires separate local authorization, a matching read profile and write-protected reference media. Follow the [supervised physical-read procedure](physical-read.md) first. Within that authorized session, the operator can publish a diagnostic to the existing private state directory used by the backend.

```sh
bin/tapepilot -config "$config" physical-doctor --confirm-read-only --confirm-write-protected --publish
```

From the mini PC run `tp_request "$api/physical/last-observation"`. Check `observed_at` before using the report. The GET reads a historical file and performs no tape I/O. The local command serializes publication attempts. An admitted, confirmed publication attempt withdraws the previous result before collecting its replacement. HTTP 404 means there is no published observation. For Compose, the local diagnostic and backend must share the same private state directory, with permissions for the backend UID. Leave device access off the LAN service. Physical writing and hardware qualification remain gated.

## Rotate or revoke access

Generate fresh credentials in a new directory, grant the service access, provision the new client files securely and restart the listener with the new configuration. For Compose, update the exported file paths and run `python3 scripts/compose-lan.py up -d --force-recreate backend`. Check the new credentials and confirm the old credentials fail. To revoke LAN access entirely, recreate the backend using the base Compose configuration or restart native serve without the LAN option. Keep the catalog and state volumes.

For persisted progress and successful restore publication, poll `GET /api/v1/jobs/{id}/snapshot`. Its `progress` is null until an observation exists. Transfer counts describe observations and do not establish job success. The same snapshot is sent on the browser event stream. The machine client can read email configuration references from system info and explicitly request a fixed-recipient test with `POST /api/v1/system/email/test` and an empty JSON object.

The [storage mount example](deployment.md#mount-backup-sources-and-restore-output) enables operational backups and restores with a host-configured source and a separate output directory. It also describes how to combine those mounts with the LAN listener.
