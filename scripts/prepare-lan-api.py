#!/usr/bin/env python3
"""Prepare a fresh host config and a client credential for one TapePilot LAN peer."""
import argparse
import hashlib
import ipaddress
import json
import os
from pathlib import Path
import secrets
import shutil
import subprocess


def host_address(value):
    try:
        address = ipaddress.IPv4Address(value)
    except ValueError:
        raise argparse.ArgumentTypeError("enter a single IPv4 address") from None
    if address.is_unspecified or address.is_multicast or address.is_reserved or address.is_link_local or address.packed[0] == 0:
        raise argparse.ArgumentTypeError("enter a specific LAN or loopback host address")
    return str(address)


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--server-ip", type=host_address, required=True)
    parser.add_argument("--client-ip", type=host_address, required=True)
    parser.add_argument("--native", action="store_true", help="use native listener paths and bind address")
    parser.add_argument("directory", type=Path, help="new private directory outside the repository")
    args = parser.parse_args()
    os.umask(0o077)
    dest = args.directory.resolve()
    repo = Path(__file__).resolve().parents[1]
    if dest.is_relative_to(repo):
        parser.error("choose a directory outside the source checkout")
    # mkdir is the no-replace boundary. Cleanup only starts after it succeeds.
    dest.mkdir(mode=0o700)
    try:
        server = dest / "server"
        client = dest / "client"
        server.mkdir()
        client.mkdir()
        subprocess.run([
            "openssl", "req", "-new", "-x509", "-nodes", "-newkey", "ec",
            "-pkeyopt", "ec_paramgen_curve:P-256", "-sha256", "-days", "365",
            "-subj", "/CN=TapePilot LAN API", "-addext", "subjectAltName=IP:" + args.server_ip,
            "-addext", "basicConstraints=critical,CA:FALSE", "-addext", "extendedKeyUsage=serverAuth",
            "-keyout", str(server / "server.key"), "-out", str(server / "server.crt"),
        ], check=True, stdout=subprocess.DEVNULL)
        token = secrets.token_urlsafe(32)
        cert_dir = server if args.native else Path("/etc/tapepilot/lan")
        config = {
            "listen_address": (args.server_ip if args.native else "0.0.0.0") + ":9443",
            "allowed_client_ip": args.client_ip,
            "token_sha256": hashlib.sha256(token.encode("ascii")).hexdigest(),
            "tls_cert_file": str(cert_dir / "server.crt"),
            "tls_key_file": str(cert_dir / "server.key"),
        }
        (server / "lan-api.json").write_text(json.dumps(config, indent=2) + "\n")
        shutil.copyfile(server / "server.crt", client / "server.crt")
        (client / "authorization.header").write_text("Authorization: Bearer " + token + "\n")
    except BaseException:
        shutil.rmtree(dest)
        raise
    print("Server configuration:", server)
    print("Transfer the private client directory over an authenticated channel:", client)


if __name__ == "__main__":
    main()
