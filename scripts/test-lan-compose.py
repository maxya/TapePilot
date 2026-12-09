#!/usr/bin/env python3
"""Exercise the optional TLS API using two isolated synthetic Docker clients."""
import argparse
from contextlib import ExitStack
import hashlib
import importlib.util
import json
import os
from pathlib import Path
import secrets
import socket
import subprocess
import sys
import tempfile
import time
import urllib.error
import urllib.request
from uuid import uuid4

sys.dont_write_bytecode = True
REPO = Path(__file__).resolve().parents[1]
CLIENT_IMAGE = "node:24.22.1-bookworm-slim@sha256:55fb5f5a527ea2c5c4a95f963e48ef90aa38c7b346054fdc8ee9957a2b55d205"
specification = importlib.util.spec_from_file_location("compose_lan", REPO / "scripts/compose-lan.py")
launcher = importlib.util.module_from_spec(specification)
specification.loader.exec_module(launcher)


def configuration(directory):
    cert, key, config = [directory / name for name in ("server.crt", "server.key", "lan.json")]
    for file in (cert, key):
        file.write_text("synthetic")
        file.chmod(0o600)
    config.write_text(json.dumps({"listen_address": "0.0.0.0:9443", "allowed_client_ip": "192.168.1.50",
                                 "token_sha256": "a" * 64, "tls_cert_file": "/etc/tapepilot/lan/server.crt",
                                 "tls_key_file": "/etc/tapepilot/lan/server.key"}))
    config.chmod(0o600)
    return {"TAPEPILOT_LAN_BIND_IP": "127.0.0.1", "TAPEPILOT_LAN_CONFIG": str(config),
            "TAPEPILOT_LAN_CERT": str(cert), "TAPEPILOT_LAN_KEY": str(key)}


def configuration_checks(directory):
    environment = configuration(directory)
    launcher.validate_environment(environment)
    for value in ("", "0.0.0.0", "::", "localhost", "192.168.1.0/24", "224.0.0.1", "255.255.255.255"):
        try:
            launcher.validate_environment({**environment, "TAPEPILOT_LAN_BIND_IP": value})
        except ValueError:
            continue
        raise AssertionError("Unsafe host binding accepted")
    for name in ("TAPEPILOT_LAN_CONFIG", "TAPEPILOT_LAN_CERT", "TAPEPILOT_LAN_KEY"):
        try:
            launcher.validate_environment({**environment, name: str(directory / "missing")})
        except OSError:
            continue
        raise AssertionError("Missing credential input accepted")
    key = Path(environment["TAPEPILOT_LAN_KEY"])
    key.chmod(0o644)
    try:
        launcher.validate_environment(environment)
    except ValueError:
        pass
    else:
        raise AssertionError("Public private key accepted")
    key.chmod(0o600)
    alias = directory / "key-link"
    alias.symlink_to(key)
    try:
        launcher.validate_environment({**environment, "TAPEPILOT_LAN_KEY": str(alias)})
    except ValueError:
        pass
    else:
        raise AssertionError("Aliased credential accepted")
    print("LAN deployment validation refused wildcard bindings, missing inputs, public keys and symlinks.")


def free_port():
    with socket.socket() as probe:
        probe.bind(("127.0.0.1", 0))
        return probe.getsockname()[1]


def start_peer(network, client_input, cleanup):
    peer = subprocess.check_output(
        ["docker", "run", "-d", "--network", network, "--read-only", "--cap-drop", "ALL",
         "--security-opt", "no-new-privileges:true", "--user", f"{os.getuid()}:{os.getgid()}",
         "--memory", "128m", "--pids-limit", "32",
         "--mount", f"type=bind,src={client_input},dst=/input,readonly",
         CLIENT_IMAGE, "sleep", "infinity"], text=True).strip()
    cleanup.callback(subprocess.run, ["docker", "rm", "-f", peer], check=True, stdout=subprocess.DEVNULL)
    return peer


def exercise(directory, cleanup):
    token = secrets.token_urlsafe(32)
    network = "tapepilot-api-check-" + uuid4().hex[:12]
    project = "tapepilot-api-" + uuid4().hex[:12]
    subprocess.run(["docker", "network", "create", network], check=True, stdout=subprocess.DEVNULL)
    cleanup.callback(subprocess.run, ["docker", "network", "rm", network], check=True, stdout=subprocess.DEVNULL)
    client_input = directory / "client"
    client_input.mkdir(mode=0o700)
    allowed = start_peer(network, client_input, cleanup)
    denied = start_peer(network, client_input, cleanup)
    environment = {**os.environ, **configuration(directory), "TAPEPILOT_PORT": str(free_port()),
                   "TAPEPILOT_LAN_PORT": str(free_port())}
    started = False
    try:
        peers = json.loads(subprocess.check_output(["docker", "inspect", allowed, denied]))
        allowed_ip, denied_ip = [peer["NetworkSettings"]["Networks"][network]["IPAddress"] for peer in peers]
        assert allowed_ip and denied_ip and allowed_ip != denied_ip
        subprocess.run(["openssl", "req", "-x509", "-newkey", "rsa:2048", "-nodes", "-days", "1",
                        "-subj", "/CN=backend", "-addext", "subjectAltName=DNS:backend",
                        "-keyout", environment["TAPEPILOT_LAN_KEY"], "-out", environment["TAPEPILOT_LAN_CERT"]],
                       check=True, stdout=subprocess.DEVNULL, stderr=subprocess.DEVNULL)
        settings = json.loads(Path(environment["TAPEPILOT_LAN_CONFIG"]).read_text())
        settings.update(allowed_client_ip=allowed_ip, token_sha256=hashlib.sha256(token.encode()).hexdigest())
        Path(environment["TAPEPILOT_LAN_CONFIG"]).write_text(json.dumps(settings))
        launcher.validate_environment(environment)
        fixture = directory / "fixture"
        fixture.mkdir(mode=0o700)
        fixture_environment = {**environment, "GOTOOLCHAIN": "go1.26.11",
            "GOCACHE": environment.get("GOCACHE", "/tmp/tapepilot-go-cache"),
            "GOFLAGS": "-buildvcs=false", "TAPEPILOT_BROWSER_FIXTURE_DIR": str(fixture),
            "TAPEPILOT_BROWSER_ORIGIN": f"http://127.0.0.1:{environment['TAPEPILOT_PORT']}"}
        subprocess.run(["go", "test", "./cmd/tapepilot", "-run", "^TestCreateBrowserFixture$", "-count=1"],
                       cwd=REPO, env=fixture_environment, check=True)
        settings = json.loads((fixture / "config.json").read_text())
        settings.update(state_dir="/var/lib/tapepilot", sources={"sample": "/sources/sample"},
                        restore_roots={"out": "/restore/out"})
        runtime = directory / "runtime.json"
        runtime.write_text(json.dumps(settings))
        runtime.chmod(0o600)
        extra = directory / "test.json"
        extra.write_text(json.dumps({"services": {"backend": {"user": f"{os.getuid()}:{os.getgid()}",
                          "volumes": [f"{fixture}/state:/var/lib/tapepilot",
                                      f"{fixture}/source:/sources/sample:ro", f"{fixture}/restored:/restore/out",
                                      f"{runtime}:/etc/tapepilot/config.yaml:ro"]}},
                          "networks": {"api": {"external": True, "name": network}}}))
        def compose(*args, capture=False):
            return subprocess.run(["docker", "compose", "-p", project, "-f", str(REPO / "compose.yaml"),
                                   "-f", str(REPO / "deploy/compose.lan.yaml"), "-f", str(extra), *args],
                                  cwd=REPO, env=environment, check=True, text=True, capture_output=capture).stdout
        compose("config", "--quiet")
        compose("build")
        # Enrollment binds the observed simulator installation path. Moving the
        # fixture requires explicit local re-enrollment before any service runs.
        volume = (fixture / "volume").read_text()
        started = True
        compose("run", "--rm", "--no-deps", "backend", "-config", "/etc/tapepilot/config.yaml", "enroll", volume)
        compose("up", "-d", "--wait", "--no-build")
        identity = compose("ps", "-q", "backend", capture=True).strip()
        container = json.loads(subprocess.check_output(["docker", "inspect", identity]))[0]
        assert container["HostConfig"]["ReadonlyRootfs"] and not container["HostConfig"]["Privileged"]
        assert not container["HostConfig"]["Devices"]
        assert container["HostConfig"]["PortBindings"]["9443/tcp"][0]["HostIp"] == "127.0.0.1"
        for mount in container["Mounts"]:
            if mount["Destination"].startswith("/etc/tapepilot/lan"):
                assert mount["RW"] is False
        (client_input / "server.crt").write_bytes(Path(environment["TAPEPILOT_LAN_CERT"]).read_bytes())
        client_script = client_input / "client.js"
        client_script.write_text("""const fs = require('node:fs');
const https = require('node:https');
const request = JSON.parse(fs.readFileSync('/input/request.json'));
const data = request.body === undefined ? undefined : JSON.stringify(request.body);
const headers = {Authorization: 'Bearer ' + request.token};
if (request.idempotency_key) headers['Idempotency-Key'] = request.idempotency_key;
if (data) headers['Content-Type'] = 'application/json';
const call = https.request('https://backend:9443/api/v1/' + request.route, {
  method: data ? 'POST' : 'GET', headers, ca: fs.readFileSync('/input/server.crt'), timeout: 10000
}, response => {
  let raw = ''; response.on('data', part => raw += part);
  response.on('end', () => process.stdout.write(JSON.stringify({status: response.statusCode, body: raw})));
});
call.on('timeout', () => call.destroy(new Error('request timeout')));
call.on('error', error => { console.error(error.message); process.exitCode = 1; });
call.end(data);
""")
        def request(client, bearer, route, body=None):
            (client_input / "request.json").write_text(json.dumps({"token": bearer, "route": route,
                **({"body": body, "idempotency_key": str(uuid4())} if body is not None else {})}))
            result = subprocess.check_output(["docker", "exec", client, "node", "/input/client.js"], text=True)
            return json.loads(result)
        assert request(allowed, token, "health")["status"] == 200
        assert request(allowed, token, "system/info")["status"] == 200
        assert request(allowed, token, "volumes", {"label": "LAN synthetic inventory", "location": "test"})["status"] == 201
        assert request(allowed, token, "volumes")["status"] == 200
        def operation(route, body=None):
            response = request(allowed, token, route, body)
            if response["status"] not in (200, 201, 202):
                raise AssertionError(f"HTTPS operation {route} failed with status {response['status']}")
            return json.loads(response["body"])

        def wait_job(identity):
            for _ in range(120):
                job = operation("jobs/" + identity)
                if job["state"] == "SUCCEEDED":
                    return
                if job["state"] in ("FAILED", "RECOVERY_REQUIRED", "CANCELLED", "WAITING_MEDIA"):
                    raise AssertionError(f"HTTPS job failed with {job['state']} / {job['error_code']}")
                time.sleep(0.25)
            raise TimeoutError("HTTPS simulator job did not finish")

        profile = operation("backup-profiles", {"name": "HTTPS acceptance", "source_id": "sample",
            "relative_selection": "", "target_volume_id": volume, "exclusions": [], "enabled": True})
        prefix = "backup-profiles/" + profile["id"] + "/"
        plan = operation(prefix + "plan", {"revision": profile["revision"]})
        backup = operation(prefix + "run", {"revision": profile["revision"], "plan_id": plan["id"]})
        wait_job(backup["id"])
        verify = operation("volumes/" + volume + "/verify", {})
        wait_job(verify["id"])
        member = operation("catalog/search?q=example.txt")[0]
        selection = operation("restores/plan", {"archive_id": member["archive_id"], "member_ids": [member["id"]],
            "restore_root_id": "out", "destination_slug": "https-selected"})
        restore = operation("restores/run", {"plan_id": selection["id"]})
        wait_job(restore["id"])
        assert (fixture / "restored/https-selected/example.txt").read_bytes() == (fixture / "source/example.txt").read_bytes()
        assert not (fixture / "restored/https-selected/another.txt").exists()
        assert request(allowed, "x" * 43, "health")["status"] in (401, 403)
        assert request(denied, token, "health")["status"] in (401, 403)
        assert request(allowed, token, "auth/session")["status"] in (403, 404)
        browser = f"http://127.0.0.1:{environment['TAPEPILOT_PORT']}"
        with urllib.request.urlopen(browser + "/api/v1/health") as response:
            assert response.status == 200
        try:
            urllib.request.urlopen(urllib.request.Request(browser + "/api/v1/volumes", headers={"Authorization": "Bearer " + token}))
        except urllib.error.HTTPError as error:
            assert error.code == 401
        else:
            raise AssertionError("Machine bearer bypassed the browser session")
        print("LAN TLS API completed plan, backup, verification and byte-identical selective restore; accepted the allowed peer/token, denied other peers/tokens, and preserved browser authentication.")
    finally:
        if started:
            subprocess.run(["docker", "compose", "-p", project, "-f", str(REPO / "compose.yaml"),
                            "-f", str(REPO / "deploy/compose.lan.yaml"), "-f", str(directory / "test.json"),
                            "down", "--volumes"], env=environment, cwd=REPO, check=True)


if __name__ == "__main__":
    parser = argparse.ArgumentParser()
    parser.add_argument("--config-only", action="store_true")
    args = parser.parse_args()
    if os.geteuid() == 0:
        raise SystemExit("Use an unprivileged developer account.")
    with tempfile.TemporaryDirectory(prefix="tapepilot-lan-") as temporary:
        directory = Path(temporary)
        configuration_checks(directory)
        if not args.config_only:
            with ExitStack() as cleanup:
                exercise(directory, cleanup)
