#!/usr/bin/env python3
"""Validate an explicit LAN binding and credentials, then invoke Compose."""
import ipaddress
import json
import os
from pathlib import Path
import re
import stat
import sys

REPO = Path(__file__).resolve().parents[1]


def regular_file(environment, name, private=False):
    value = environment.get(name, "")
    path = Path(value)
    if not path.is_absolute() or path.resolve() != path:
        raise ValueError(f"{name} must name an absolute regular file without symlink components")
    info = path.stat()
    if not stat.S_ISREG(info.st_mode):
        raise ValueError(f"{name} must name a regular file")
    if private and stat.S_IMODE(info.st_mode) & 0o137:
        raise ValueError(f"{name} must have mode 0600 or 0640")
    return path


def validate_environment(environment):
    address = ipaddress.IPv4Address(environment.get("TAPEPILOT_LAN_BIND_IP", ""))
    if address.is_unspecified or address.is_multicast or address.is_reserved or address.is_link_local:
        raise ValueError("TAPEPILOT_LAN_BIND_IP must be one specific host IPv4 address")
    if str(address) != environment["TAPEPILOT_LAN_BIND_IP"]:
        raise ValueError("TAPEPILOT_LAN_BIND_IP must use canonical dotted-decimal IPv4")
    port = environment.get("TAPEPILOT_LAN_PORT", "9443")
    if not port.isdecimal() or not 1024 <= int(port) <= 65535 or str(int(port)) != port:
        raise ValueError("TAPEPILOT_LAN_PORT must be a port from 1024 through 65535")
    configuration = regular_file(environment, "TAPEPILOT_LAN_CONFIG", private=True)
    regular_file(environment, "TAPEPILOT_LAN_CERT")
    regular_file(environment, "TAPEPILOT_LAN_KEY", private=True)
    if configuration.stat().st_size > 4096:
        raise ValueError("LAN configuration is too large")
    settings = json.loads(configuration.read_text())
    required = {"listen_address", "allowed_client_ip", "token_sha256", "tls_cert_file", "tls_key_file"}
    if set(settings) != required:
        raise ValueError("LAN configuration must supply exactly the five supported settings")
    if settings["listen_address"] != "0.0.0.0:9443":
        raise ValueError("The Compose listener must be 0.0.0.0:9443 inside the container")
    client = ipaddress.ip_address(settings["allowed_client_ip"])
    if client.is_unspecified or client.is_multicast or client.is_reserved or client.is_link_local:
        raise ValueError("allowed_client_ip must be one specific client address")
    if not isinstance(settings["token_sha256"], str) or not re.fullmatch(r"[0-9a-f]{64}", settings["token_sha256"]) or set(settings["token_sha256"]) == {"0"}:
        raise ValueError("Replace the example token_sha256 with the generated token digest")
    if settings["tls_cert_file"] != "/etc/tapepilot/lan/server.crt" or settings["tls_key_file"] != "/etc/tapepilot/lan/server.key":
        raise ValueError("Use the fixed read-only certificate and key paths from compose.lan.yaml")


def main():
    try:
        validate_environment(os.environ)
    except (ValueError, OSError, TypeError) as error:
        raise SystemExit(f"LAN deployment refused: {error}") from None
    arguments = sys.argv[1:] or ["config", "--quiet"]
    os.chdir(REPO)
    os.execvp("docker", ["docker", "compose", "-f", str(REPO / "compose.yaml"),
                        "-f", str(REPO / "deploy/compose.lan.yaml"), *arguments])


if __name__ == "__main__":
    main()
