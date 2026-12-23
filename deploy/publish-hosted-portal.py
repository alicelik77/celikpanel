#!/usr/bin/env python3
"""Publish a pinned download-portal package to a website CelikPanel hosts.

It runs on the operator's own computer (Windows or Linux, Python 3.10 or
newer, the system's ``ssh``) and signs in with the website's own SFTP login and
a key. SFTP is all it uses: no command runs on the server, and the login reaches
that website's folder only. ``publish-download-portal.ps1`` stays the way to a
host with a full shell and Python.

The rules exist once: the package and content-only rules are those of
``promote-download-portal.py``, the public check is
``verify-download-portal-public.py``. The new site is built and read back beside
the live one, two renames put it in place, and the public check follows. When
that fails, the former site goes back.

``account/index.php`` of the package is not uploaded: on such a website the
member service is a program (``membership``), and it answers that address.

Exit codes: 0 published; 1 not published, the former site is live; 3 the
outcome is unknown: do not run it again, run it with ``--settle``.
"""

from __future__ import annotations

import argparse
import hashlib
import importlib.util
import json
import os
import re
import secrets
import signal
import sys
import tempfile
import threading
import time
from pathlib import Path
from typing import Iterable

DEPLOY = Path(__file__).resolve().parent
SITE_FOLDER_RE = re.compile(r"^[a-z0-9](?:[a-z0-9.-]*[a-z0-9])?$")
LOGIN_RE = re.compile(r"^[a-z_][a-z0-9_.-]*@[A-Za-z0-9.:\[\]-]+$")
LOGIN_ROOT = "/"
MEMBER_PAGES = {"account/index.php", "account/index.html"}  # the program answers here
SMALL = 1024 * 1024
SPARE_BYTES = 64 * 1024 * 1024


class PublishError(RuntimeError):
    """Nothing was published and the former site is live."""


class UnknownOutcome(RuntimeError):
    """What is live could not be found out."""


def load(name: str):
    module_name = "celikpanel_" + re.sub(r"\W", "_", name)
    if module_name in sys.modules:
        return sys.modules[module_name]
    spec = importlib.util.spec_from_file_location(module_name, DEPLOY / name)
    assert spec is not None and spec.loader is not None
    module = importlib.util.module_from_spec(spec)
    sys.modules[module_name] = module
    spec.loader.exec_module(module)
    return module


sftp_session = load("sftp_session.py")
Sftp, SftpError, ConnectionLost = sftp_session.Sftp, sftp_session.SftpError, sftp_session.ConnectionLost


def connect(args: argparse.Namespace) -> Sftp:
    command = [
        args.ssh, "-i", str(args.identity_file), "-p", str(args.port),
        "-o", "BatchMode=yes", "-o", "IdentitiesOnly=yes", "-o", "StrictHostKeyChecking=yes",
        "-o", "UpdateHostKeys=no", "-o", "ConnectTimeout=15",
        "-o", "ServerAliveInterval=15", "-o", "ServerAliveCountMax=2",
    ]
    if args.known_hosts is not None:
        command += ["-o", f"UserKnownHostsFile={args.known_hosts}"]
    return Sftp([*command, "-s", args.target, "sftp"], args.control_timeout)


class Places:
    """The paths of one publication. The lock is a folder: making it is the one
    step that two publications cannot both succeed in. Inside, the record says
    what this publication calls its own, and ``kept`` that its public check passed."""

    def __init__(self, site: str, stage: str = "", backup: str = ""):
        self.site, self.public = site, f"{site}/public_html"
        self.lock = f"{site}/.portal-deploy.lock"
        self.record, self.kept = f"{self.lock}/record.json", f"{self.lock}/kept"
        self.backups = f"{site}/portal-backups"
        self.stage, self.backup = stage, backup

    @classmethod
    def of_record(cls, site: str, data: bytes) -> "Places":
        try:
            record = json.loads(data)
            stage, backup = record["stage"], record["backup"]
        except (ValueError, TypeError, KeyError) as exc:
            raise UnknownOutcome("the lock's record cannot be read") from exc
        if not re.fullmatch(r"\.stage-portal-[A-Za-z0-9.+-]+", stage) \
                or not re.fullmatch(r"public_html\.before-[A-Za-z0-9.+-]+", backup):
            raise UnknownOutcome("the lock's record names other folders than a publication's")
        return cls(site, f"{site}/{stage}", f"{site}/portal-backups/{backup}")


def remove_tree(sftp: Sftp, root: str) -> None:
    entries = sftp.tree(root)
    sftp.remove(*(f"{root}/{path}" for path, entry in entries.items() if entry.kind == "f"))
    folders = sorted((path for path, entry in entries.items() if entry.kind == "d"), reverse=True)
    for path in folders:
        sftp.rmdir(f"{root}/{path}")
    sftp.rmdir(root)


def release_lock(sftp: Sftp, places: Places) -> None:
    # The record goes first: a lock without one belongs to a publication that
    # has nothing left to undo.
    for path in (places.record, places.kept):
        if sftp.lstat(path) is not None:
            sftp.remove(path)
    sftp.rmdir(places.lock)


def settle(sftp: Sftp, places: Places) -> str:
    """Bring the site to one of its two whole states, from any point: "published"
    when the public check had passed, otherwise "former". Then open the lock.
    Without the record nothing is left to undo, and a backup that is there says
    that the new site stayed."""
    if places.stage and sftp.lstat(places.record) is None:
        state = "former" if sftp.lstat(places.backup) is None else "published"
        release_lock(sftp, places)
        return state
    if places.stage:
        kept = sftp.lstat(places.kept) is not None
        public, stage, backup = (sftp.lstat(path) is not None for path in (places.public, places.stage, places.backup))
        if kept and public and backup and not stage:
            release_lock(sftp, places)
            return "published"
        if public and backup and not stage:
            sftp.rename((places.public, places.stage), (places.backup, places.public))
            stage = True
        elif backup and stage and not public:
            sftp.rename((places.backup, places.public))
        elif not public or backup:
            raise UnknownOutcome("the live folder, the new one and the backup are not where a publication leaves them")
        if stage:
            remove_tree(sftp, places.stage)
    release_lock(sftp, places)
    return "former"


def settle_again(args: argparse.Namespace, sftp: Sftp, places: Places) -> str:
    """Settle in this session, or once more in a new one when it is gone."""
    try:
        return settle(sftp, places)
    except ConnectionLost:
        pass
    again = connect(args)
    try:
        if again.lstat(places.lock) is None:
            return "former" if again.lstat(places.backup) is None else "published"  # the lost session had finished
        return settle(again, places)
    finally:
        again.close()


def public_check(verifier, candidate: Path, args: argparse.Namespace) -> dict:
    """The one public pass of the transaction, inside its total time."""
    result: list[object] = []

    def check() -> None:
        try:
            result.append(verifier.verify_public_portal(
                candidate, args.public_base_url, args.target_version, timeout=args.public_timeout))
        except Exception as exc:  # reported below, whatever it is
            result.append(exc)

    worker = threading.Thread(target=check, daemon=True)
    worker.start()
    worker.join(args.public_total_timeout)
    if not result:
        raise PublishError("the public check did not end in time")
    if isinstance(result[0], Exception):
        raise PublishError(f"the public check failed: {result[0]}")
    return result[0]  # type: ignore[return-value]


def old_releases(live: dict, new: dict) -> set[str]:
    """The live site's release folders that the package does not carry."""
    return {path for path, entry in live.items()
            if entry.kind == "d" and re.fullmatch(r"releases/[^/]+", path) and path not in new}


def below(path: str, folders: set[str]) -> bool:
    return "/".join(path.split("/")[:2]) in folders


def build(args, rules, sftp: Sftp, places: Places, candidate: Path, inventory, live: dict) -> None:
    """Make the whole new site in the stage folder and read it back."""
    new = {path: (kind, size, digest) for path, kind, size, digest in inventory if path != "account/index.php"}
    old = old_releases(live, new)
    links = [path for path, entry in live.items() if entry.kind == "f" and below(path, old)]
    if args.site_content_only:
        same = [(path, entry.size) for path, entry in live.items()
                if entry.kind == "f" and path not in MEMBER_PAGES and not below(path, old)]
        digests = {path: hashlib.sha256(data).hexdigest() for (path, _size), data in
                   zip(same, sftp.get([(f"{places.public}/{path}", size) for path, size in same]))}
        rules.check_site_content_update(
            {path: ("d", "") if entry.kind == "d" else ("f", digests[path]) for path, entry in live.items()
             if path not in MEMBER_PAGES and not below(path, old)},
            {path: (kind, digest) for path, (kind, _size, digest) in new.items() if path not in MEMBER_PAGES},
            lambda: b"",
        )
        links += [path for path, digest in digests.items() if new.get(path, ("", 0, ""))[2] == digest]
    linked = set(links)
    uploads = {path: size for path, (kind, size, _digest) in new.items() if kind == "f" and path not in linked}
    if sftp.free_bytes(places.site) < sum(uploads.values()) + SPARE_BYTES:
        raise PublishError("there is not enough free space on the server")

    folders = {path for path, (kind, _size, _digest) in new.items() if kind == "d"}
    folders |= {path for path, entry in live.items() if entry.kind == "d" and below(path, old)}
    sftp.mkdir(places.stage)
    # A parent before what is in it, and every level answered before the next.
    for depth in sorted({path.count("/") for path in folders}):
        sftp.mkdir(*(f"{places.stage}/{path}" for path in sorted(folders) if path.count("/") == depth))
    # A file is the web server's to read by its own mode, never by the group
    # its folder happens to give it.
    mode = lambda path: 0o755 if path == "get.sh" else 0o644
    sftp.put([(f"{places.stage}/{path}", (candidate / path).read_bytes(), mode(path))
              for path, size in sorted(uploads.items()) if size <= SMALL])
    for path, size in sorted(uploads.items()):
        if size > SMALL:
            with (candidate / path).open("rb") as source:
                sftp.put_large(f"{places.stage}/{path}", source, mode(path))
    sftp.link([(f"{places.public}/{path}", f"{places.stage}/{path}") for path in sorted(linked)])
    sftp.chmod([(f"{places.stage}/{path}", 0o644) for path in sorted(linked) if live[path].mode & 0o444 != 0o444])

    names = sorted(uploads)
    for path, data in zip(names, sftp.get([(f"{places.stage}/{path}", uploads[path]) for path in names])):
        if hashlib.sha256(data).hexdigest() != new[path][2]:
            raise PublishError(f"the server holds other bytes than were sent: {path}")
    stage = sftp.tree(places.stage)
    wanted = {path: ("d", 0) for path in folders} | {path: ("f", size) for path, size in uploads.items()} \
        | {path: ("f", live[path].size) for path in linked}
    if {path: (entry.kind, entry.size) for path, entry in stage.items()} != wanted:
        raise PublishError("the new site on the server is not complete")
    for path, entry in stage.items():
        if entry.mode & 0o444 != 0o444 or entry.kind == "d" and entry.mode & 0o111 != 0o111:
            raise PublishError(f"the web server could not read {path}")


def unchanged(live: dict) -> dict:
    return {path: (entry.kind, entry.size, entry.modified if entry.kind == "f" else 0) for path, entry in live.items()}


def exchange(args, rules, verifier, sftp: Sftp, places: Places, candidate: Path, inventory, package) -> dict:
    live = sftp.tree(places.public)
    latest = live.get("releases/latest.txt")
    published = sftp.get([(f"{places.public}/releases/latest.txt", latest.size)])[0].decode("ascii", "replace").strip() \
        if latest is not None and latest.size < 256 else "none"
    if published != args.previous_version:
        raise PublishError(f"the live site publishes {published}, not {args.previous_version}")
    if not args.site_content_only and f"releases/{args.target_version}" in live:
        raise PublishError("the target release is already live")
    build(args, rules, sftp, places, candidate, inventory, live)
    rules.reverify_pinned_path(package, "package")
    if sftp.lstat(places.backups) is None:
        sftp.mkdir(places.backups, mode=0o700)
    if unchanged(sftp.tree(places.public)) != unchanged(live):
        raise PublishError("the live site changed while the new one was built")
    # One message, so that the server does the second rename right after the first.
    sftp.rename((places.public, places.backup), (places.stage, places.public))
    result = public_check(verifier, candidate, args)
    rules.require_public_ok(verifier, result)
    sftp.put([(places.kept, b"", 0o600)])
    return result


def stop_signals(handler) -> None:
    for name in ("SIGINT", "SIGTERM", "SIGHUP"):
        if hasattr(signal, name):
            signal.signal(getattr(signal, name), handler)


def interrupted(*_unused) -> None:
    raise PublishError("it was interrupted")


def publish(args: argparse.Namespace) -> dict:
    rules = load("promote-download-portal.py")
    verifier = load("verify-download-portal-public.py")
    if args.previous_version != "none":
        rules.valid_version(args.previous_version, "previous version")
    rules.valid_version(args.target_version, "target version")
    if args.site_content_only and args.previous_version != args.target_version:
        raise PublishError("a content-only update must keep the current release version")
    if not args.site_content_only and args.previous_version == args.target_version:
        raise PublishError("previous and target versions must differ")
    if not verifier.validate_base_url(args.public_base_url).startswith("https://"):
        raise PublishError("the public address must be an https:// origin")

    package = rules.open_pinned_regular(args.package.absolute(), args.package_size, args.package_sha256, "package")
    try:
        with tempfile.TemporaryDirectory(prefix="celikpanel-portal-") as scratch:
            candidate = Path(scratch) / "portal"
            inventory = rules.extract_candidate(package, candidate)
            if verifier.load_target(candidate).version != args.target_version:
                raise PublishError("the package does not publish the pinned target version")
            return transact(args, rules, verifier, candidate, inventory, package)
    finally:
        os.close(package.descriptor)


def transact(args, rules, verifier, candidate: Path, inventory, package) -> dict:
    site = LOGIN_ROOT + args.site_folder
    name = f"{args.target_version}-{time.strftime('%Y%m%dT%H%M%SZ', time.gmtime())}-{secrets.token_hex(4)}"
    stage, backup = f".stage-portal-{name}", f"public_html.before-{name}"
    places = Places(site, f"{site}/{stage}", f"{site}/portal-backups/{backup}")
    sftp = connect(args)
    try:
        for folder in (site, places.public):
            entry = sftp.lstat(folder)
            if entry is None or entry.kind != "d":
                raise PublishError(f"there is no folder {folder}; check the login and the folder name")
        if sftp.lstat(places.lock) is not None:
            raise PublishError("another publication is running, or one ended without a known outcome (then: --settle)")
        sftp.mkdir(places.lock, mode=0o700)
        stop_signals(interrupted)
        failure: BaseException | None = None
        try:
            sftp.put([(places.record, json.dumps({"stage": stage, "backup": backup}).encode(), 0o600)])
            result = exchange(args, rules, verifier, sftp, places, candidate, inventory, package)
        except BaseException as exc:
            failure = exc
        stop_signals(signal.SIG_IGN)  # what follows must not stop half-way
        try:
            state = settle_again(args, sftp, places)
        except Exception as exc:
            raise UnknownOutcome(f"{exc}; before that: {failure or 'the public check had passed'}") from exc
        if state == "published":
            return {
                "status": "committed", "site_content_only": args.site_content_only,
                "previous_version": args.previous_version, "target_version": args.target_version,
                "backup": places.backup, "public_verification": result if failure is None else None,
            }
        raise PublishError(str(failure or "the lost connection hid whether the mark of the passed check was written"))
    finally:
        sftp.close()


def settle_only(args: argparse.Namespace) -> str:
    places = Places(LOGIN_ROOT + args.site_folder)
    sftp = connect(args)
    try:
        if sftp.lstat(places.lock) is None:
            return "nothing to settle: no publication holds the lock"
        record = sftp.lstat(places.record)
        if record is None or not record.size:
            settle(sftp, places)
            return "settled: nothing was left to undo, the lock is open"
        places = Places.of_record(places.site, sftp.get([(places.record, record.size)])[0])
        state = settle_again(args, sftp, places)
        return "settled: the new site is live" if state == "published" else "settled: the former site is live"
    finally:
        sftp.close()


def parse_args(argv: Iterable[str] | None = None) -> argparse.Namespace:
    parser = argparse.ArgumentParser(description="publish a pinned portal package to a website CelikPanel hosts")
    parser.add_argument("--identity-file", required=True, type=Path, help="private key of the website's SFTP login")
    parser.add_argument("--target", required=True, help="login@server, as File access shows them")
    parser.add_argument("--port", type=int, default=22)
    parser.add_argument("--known-hosts", type=Path, help="file with the server's host key (default: ssh's own)")
    parser.add_argument("--ssh", default="ssh", help="the ssh program")
    parser.add_argument("--site-folder", required=True, help="the website's folder: its domain name")
    parser.add_argument("--settle", action="store_true",
                        help="only after an unknown outcome, while no publication runs: put the site into one whole state")
    parser.add_argument("--package", type=Path)
    parser.add_argument("--package-size", type=int)
    parser.add_argument("--package-sha256")
    parser.add_argument("--previous-version", help="the live version, or none for the first publication")
    parser.add_argument("--target-version")
    parser.add_argument("--site-content-only", action="store_true")
    parser.add_argument("--public-base-url")
    parser.add_argument("--control-timeout", type=float, default=60.0)
    parser.add_argument("--public-timeout", type=float, default=30.0)
    parser.add_argument("--public-total-timeout", type=float, default=600.0)
    args = parser.parse_args(argv)
    if not LOGIN_RE.fullmatch(args.target) or args.target.startswith("root@"):
        parser.error("--target must be the website's own login@server, never root")
    if not SITE_FOLDER_RE.fullmatch(args.site_folder) or ".." in args.site_folder:
        parser.error("--site-folder must be the website's domain name")
    if not 0 < args.port < 65536:
        parser.error("--port is out of range")
    if not 0 < args.public_timeout <= 60 or not 0 < args.public_total_timeout <= 900:
        parser.error("the public check takes at most 60 seconds per request and 900 seconds in all")
    needed = ("package", "package_size", "package_sha256", "previous_version", "target_version", "public_base_url")
    missing = ["--" + name.replace("_", "-") for name in needed if getattr(args, name) is None]
    if missing and not args.settle:
        parser.error(f"missing: {', '.join(missing)}")
    return args


def main(argv: Iterable[str] | None = None) -> int:
    args = parse_args(argv)
    try:
        if args.settle:
            print(settle_only(args))
            return 0
        result = publish(args)
    except UnknownOutcome as exc:
        print(f"OUTCOME UNKNOWN. DO NOT RUN THIS AGAIN; run it with --settle. {exc}", file=sys.stderr)
        return 3
    except Exception as exc:
        if args.settle:
            print(f"not settled: {exc}", file=sys.stderr)
            return 3
        print(f"not published; the former site is live: {exc}", file=sys.stderr)
        return 1
    print(json.dumps(result, sort_keys=True, separators=(",", ":")))
    print(load("promote-download-portal.py").SUCCESS_MARKER)
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
