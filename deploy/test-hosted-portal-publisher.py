#!/usr/bin/env python3
"""The hosted-site publisher against OpenSSH's own SFTP server, without a network.

A small program stands where ``ssh`` would: it starts ``sftp-server`` in the
fixture's folder. It can also lose the connection after a chosen request.
"""

from __future__ import annotations

import contextlib
import hashlib
import importlib.util
import io
import json
import os
import signal
import stat
import sys
import tarfile
import tempfile
import textwrap
import time
import types
import unittest
from pathlib import Path

DEPLOY = Path(__file__).resolve().parent
SERVERS = ("/usr/lib/openssh/sftp-server", "/usr/lib/ssh/sftp-server", "/usr/libexec/openssh/sftp-server")
SERVER = next((path for path in SERVERS if os.path.exists(path)), None)
OLD, NOW, NEW = "v0.1.0-alpha.42", "v0.1.0-alpha.43", "v0.1.0-alpha.44"

# Passes requests on, one at a time, and answers back. After the request that
# CUT names (type, n-th of that type, and whether it still reaches the server)
# the connection is gone; a file says that this happened once already.
RELAY = textwrap.dedent('''
    #!{python}
    import os, struct, subprocess, sys, threading
    server = subprocess.Popen([{server!r}, "-e"], stdin=subprocess.PIPE, stdout=subprocess.PIPE)
    def back():
        while data := server.stdout.read1(65536):
            sys.stdout.buffer.write(data); sys.stdout.buffer.flush()
    threading.Thread(target=back, daemon=True).start()
    cut, used, seen = os.environ.get("CUT", ""), {used!r}, 0
    if cut and os.path.exists(used) and not cut.endswith("always"):
        cut = ""
    while len(head := sys.stdin.buffer.read(4)) == 4:
        body = sys.stdin.buffer.read(struct.unpack(">I", head)[0])
        if cut:
            kind, number, passed = cut.split(",")[:3]
            hit = body[0] == int(kind) and (body[0] != 200 or b"rename" in body)
            seen += hit
            if hit and seen == int(number):
                open(used, "w").close()
                if passed == "yes":
                    server.stdin.write(head + body); server.stdin.flush(); server.stdin.close(); server.wait()
                os._exit(1)
        server.stdin.write(head + body); server.stdin.flush()
''').lstrip()


def load():
    spec = importlib.util.spec_from_file_location("hosted_publisher_under_test", DEPLOY / "publish-hosted-portal.py")
    module = importlib.util.module_from_spec(spec)
    sys.modules[spec.name] = module
    spec.loader.exec_module(module)
    return module


class Site:
    """A live site, its package and the publisher that knows both."""

    def __init__(self, base: Path):
        self.base, self.root = base, base / "login"
        self.site = self.root / "example.test"
        self.live = self.site / "public_html"
        self.module = load()
        self.module.LOGIN_ROOT = f"{self.root}/"
        self.module.SPARE_BYTES = 0
        self.checks: list[str] = []
        self.public_fails = False
        self.status = "ok"
        self.during_check = lambda: None
        relay = base / "ssh"
        relay.write_text(RELAY.format(python=sys.executable, server=SERVER, used=str(base / "cut-used")))
        relay.chmod(0o755)
        self.put(self.live, {
            "index.html": b"old page", "assets/site.css": b"s", "get.sh": b"g", "account/member.css": b"m",
            "account/index.html": b"moving", "releases/latest.txt": NOW.encode() + b"\n",
            f"releases/{NOW}/a.bin": b"A" * 70_000, f"releases/{OLD}/deep/er/b.bin": b"B" * 100,
        })
        # What a hand-made copy may have left: readable by the group only.
        os.chmod(self.live / f"releases/{OLD}/deep/er/b.bin", 0o640)
        os.chmod(self.live / "assets/site.css", 0o640)
        verifier = types.ModuleType("verifier")
        verifier.HARD_REQUEST_LIMIT = 27
        verifier.validate_base_url = lambda value: value
        verifier.load_target = lambda path: types.SimpleNamespace(
            version=(path / "releases/latest.txt").read_text().strip())
        verifier.verify_public_portal = self.public
        sys.modules["celikpanel_verify_download_portal_public_py"] = verifier

    def public(self, candidate, base_url, version, *, timeout):
        self.checks.append((self.live / "index.html").read_text())
        self.during_check()
        if self.public_fails:
            raise RuntimeError("public bytes differ")
        return {"status": self.status, "requests": 3, "request_limit": 27, "archive_gets": 1}

    @staticmethod
    def put(root: Path, files: dict[str, bytes]) -> None:
        for name, data in files.items():
            (root / name).parent.mkdir(parents=True, exist_ok=True)
            (root / name).write_bytes(data)

    def package(self, files: dict[str, bytes]) -> Path:
        path = self.base / "portal.tar.gz"
        folders = {"/".join(name.split("/")[:n]) for name in files for n in range(1, name.count("/") + 1)}
        with tarfile.open(path, "w:gz") as archive:
            for name in ["", *sorted(folders)]:
                entry = tarfile.TarInfo(f"portal/{name}".rstrip("/"))
                entry.type = tarfile.DIRTYPE
                archive.addfile(entry)
            for name, data in sorted(files.items()):
                entry = tarfile.TarInfo(f"portal/{name}")
                entry.size = len(data)
                archive.addfile(entry, io.BytesIO(data))
        return path

    def release(self) -> dict[str, bytes]:
        return {"index.html": b"new page", "assets/site.css": b"s2", "get.sh": b"g2", "account/member.css": b"m2",
                "account/index.php": b"<?php", "releases/latest.txt": NEW.encode() + b"\n",
                f"releases/{NEW}/c.bin": b"C" * 2_500_000}

    def content(self) -> dict[str, bytes]:
        return {"index.html": b"better page", "assets/site.css": b"s", "get.sh": b"g", "account/member.css": b"m",
                "account/index.php": b"<?php", "releases/latest.txt": NOW.encode() + b"\n",
                f"releases/{NOW}/a.bin": b"A" * 70_000}

    def run(self, files=None, previous=NOW, target=NEW, *extra: str, cut: str = "", sha: str | None = None):
        connection = ["--identity-file", "key", "--target", "site@server", "--site-folder", "example.test",
                      "--ssh", str(self.base / "ssh"), "--control-timeout", "10"]
        if files is None:
            arguments = [*connection, "--settle"]
        else:
            path = self.package(files)
            arguments = [*connection, "--package", str(path), "--package-size", str(path.stat().st_size),
                         "--package-sha256", sha or hashlib.sha256(path.read_bytes()).hexdigest(),
                         "--previous-version", previous, "--target-version", target,
                         "--public-base-url", "https://example.test", *extra]
        os.environ["CUT"] = cut
        (self.base / "cut-used").unlink(missing_ok=True)
        out, err = io.StringIO(), io.StringIO()
        with contextlib.redirect_stdout(out), contextlib.redirect_stderr(err):
            code = self.module.main(arguments)
        return code, out.getvalue() + err.getvalue()

    def tree(self, root: Path | None = None) -> dict[str, bytes]:
        root = root or self.live
        return {str(path.relative_to(root)): path.read_bytes() for path in root.rglob("*") if path.is_file()}

    def leftovers(self) -> list[str]:
        return sorted(path.name for path in self.site.iterdir() if path.name not in {"public_html", "portal-backups"})


@unittest.skipIf(SERVER is None, "OpenSSH's sftp-server is not installed")
class HostedPublisher(unittest.TestCase):
    def setUp(self):
        folder = tempfile.TemporaryDirectory()
        self.addCleanup(folder.cleanup)
        self.addCleanup(os.umask, os.umask(0o027))  # what the server's login may have
        self.site = Site(Path(folder.name))
        self.before = self.site.tree()

    def assert_former(self):
        self.assertEqual(self.site.tree(), self.before)
        self.assertEqual(self.site.leftovers(), [])
        backups = self.site.site / "portal-backups"
        self.assertEqual(list(backups.iterdir()) if backups.exists() else [], [])

    def test_a_release(self):
        code, said = self.site.run(self.site.release())
        self.assertEqual(code, 0, said)
        self.assertIn("CELIKPANEL_DOWNLOAD_PORTAL_PUBLISHED", said)
        self.assertEqual(self.site.checks, ["new page"])
        expected = {name: data for name, data in self.site.release().items() if name != "account/index.php"}
        kept = {name: data for name, data in self.before.items() if name.startswith((f"releases/{OLD}/", f"releases/{NOW}/"))}
        self.assertEqual(self.site.tree(), expected | kept)
        self.assertEqual(self.site.leftovers(), [])
        backup = Path(json.loads(said.splitlines()[0])["backup"])
        self.assertEqual(self.site.tree(backup), self.before)
        old = f"releases/{OLD}/deep/er/b.bin"
        self.assertTrue((backup / old).samefile(self.site.live / old))
        # Every file and folder is everybody's to read by its own mode.
        self.assertEqual(stat.S_IMODE(self.site.live.stat().st_mode), 0o755)
        for path in self.site.live.rglob("*"):
            mode = stat.S_IMODE(path.stat().st_mode)
            self.assertEqual(mode, 0o755 if path.is_dir() or path.name == "get.sh" else 0o644, path)

    def test_the_first_publication(self):
        for path in sorted(self.site.live.rglob("*"), reverse=True):
            path.rmdir() if path.is_dir() else path.unlink()
        (self.site.live / "index.html").write_text("empty site")
        self.assertEqual(self.site.run(self.site.release())[0], 1)
        code, said = self.site.run(self.site.release(), "none")
        self.assertEqual(code, 0, said)
        self.assertEqual((self.site.live / "index.html").read_text(), "new page")

    def test_content_only(self):
        archive = self.site.live / f"releases/{NOW}/a.bin"
        inode = archive.stat().st_ino
        code, said = self.site.run(self.site.content(), NOW, NOW, "--site-content-only")
        self.assertEqual(code, 0, said)
        self.assertEqual((self.site.live / "index.html").read_text(), "better page")
        self.assertEqual(archive.stat().st_ino, inode)  # linked, not sent again
        self.assertEqual(stat.S_IMODE((self.site.live / "assets/site.css").stat().st_mode), 0o644)

    def test_content_only_adds_and_removes_a_language(self):
        pages = {"en/index.html": b"English", "ar/index.html": b"Arabic", "ar/systems.html": b"systems"}
        code, said = self.site.run(self.site.content() | pages, NOW, NOW, "--site-content-only")
        self.assertEqual(code, 0, said)
        for name, data in pages.items():
            self.assertEqual((self.site.live / name).read_bytes(), data)
        self.assertEqual(stat.S_IMODE((self.site.live / "ar").stat().st_mode), 0o755)
        code, said = self.site.run(self.site.content(), NOW, NOW, "--site-content-only")
        self.assertEqual(code, 0, said)
        self.assertFalse((self.site.live / "ar").exists())

    def test_content_only_protects_the_rest(self):
        for name, data in ((f"releases/{NOW}/a.bin", b"A" * 69_999 + b"x"), ("get.sh", b"other"), ("extra.html", b"x"),
                           ("de/extra.html", b"x"), ("it/index.html", b"x")):
            with self.subTest(name):
                code, said = self.site.run(self.site.content() | {name: data}, NOW, NOW, "--site-content-only")
                self.assertEqual(code, 1, said)
                self.assertIn(name.split("/")[0] if name.startswith("it/") else name, said)
                self.assert_former()
        self.assertEqual(self.site.checks, [])

    def test_refusals_before_anything_is_made(self):
        for arguments, words in (((self.site.release(), OLD), "publishes " + NOW),
                                 ((self.site.release() | {"releases/latest.txt": OLD.encode() + b"\n"}, NOW, OLD), "already live")):
            code, said = self.site.run(*arguments)
            self.assertEqual(code, 1, said)
            self.assertIn(words, said)
            self.assert_former()
        self.assertEqual(self.site.run(self.site.release(), sha="0" * 64)[0], 1)
        (self.site.live / "link").symlink_to("/etc/hostname")
        code, said = self.site.run(self.site.release())
        self.assertEqual(code, 1)
        self.assertIn("a link or special object", said)
        self.assertEqual(self.site.leftovers(), [])

    def test_too_little_space(self):
        self.site.module.SPARE_BYTES = 1 << 60
        code, said = self.site.run(self.site.release())
        self.assertEqual((code, "not enough free space" in said), (1, True))
        self.assert_former()

    def test_a_failed_public_check_goes_back(self):
        self.site.public_fails = True
        code, said = self.site.run(self.site.release())
        self.assertEqual(code, 1, said)
        self.assertIn("public bytes differ", said)
        self.assertEqual(self.site.checks, ["new page"])
        self.assert_former()

    def test_only_an_explicit_ok_publishes(self):
        self.site.status = "partly"
        code, said = self.site.run(self.site.release())
        self.assertEqual((code, "explicit ok" in said), (1, True))
        self.assert_former()

    def test_other_bytes_on_the_server(self):
        module = self.site.module
        put = module.Sftp.put
        module.Sftp.put = lambda sftp, files: put(
            sftp, [(path, data.replace(b"new", b"NEW"), mode) for path, data, mode in files])
        self.addCleanup(setattr, module.Sftp, "put", put)
        code, said = self.site.run(self.site.release())
        self.assertEqual((code, "other bytes" in said), (1, True))
        self.assertEqual(self.site.checks, [])
        self.assert_former()

    def test_a_live_site_that_changes_meanwhile(self):
        module, build = self.site.module, self.site.module.build

        def changing(*arguments):
            build(*arguments)
            (self.site.live / "index.html").write_text("edited by hand")

        module.build = changing
        code, said = self.site.run(self.site.release())
        self.assertEqual((code, "changed while" in said), (1, True))
        self.assertEqual((self.site.live / "index.html").read_text(), "edited by hand")
        self.assertEqual(self.site.leftovers(), [])

    def test_a_held_lock(self):
        lock = self.site.site / ".portal-deploy.lock"
        lock.mkdir()
        code, said = self.site.run(self.site.release())
        self.assertEqual((code, "another publication" in said), (1, True))
        self.assertTrue(lock.is_dir())
        self.assertEqual(self.site.run()[0], 0)
        self.assert_former()

    def test_the_connection_is_lost_once(self):
        # A request's type and number: an upload, the first and the second
        # rename (each with and without reaching the server).
        for cut, state in (("6,3,no", "former"), ("6,3,yes", "former"), ("200,1,no", "former"),
                           ("200,1,yes", "former"), ("200,2,no", "former"), ("200,2,yes", "former")):
            with self.subTest(cut):
                code, said = self.site.run(self.site.release(), cut=cut)
                self.assertEqual(code, 1, said)
                self.assert_former()

    def test_the_connection_is_lost_after_the_check(self):
        # 13: removing the record, then the mark; 15: the lock's folder.
        for cut in ("13,1,no", "13,1,yes", "13,2,no", "13,2,yes", "15,1,no", "15,1,yes"):
            with self.subTest(cut):
                code, said = self.site.run(self.site.release(), cut=cut)
                self.assertEqual(code, 0, said)
                self.assertEqual((self.site.live / "index.html").read_text(), "new page")
                self.assertEqual(self.site.leftovers(), [])
                self.setUp()

    def test_the_server_stays_away_and_settle_brings_it_back(self):
        for cut in ("200,1,yes", "200,2,no", "200,2,yes"):
            with self.subTest(cut):
                module, connect, calls = self.site.module, self.site.module.connect, []

                def once(args):
                    calls.append(1)
                    if len(calls) > 1:
                        raise module.ConnectionLost("no route")
                    return connect(args)

                module.connect = once
                code, said = self.site.run(self.site.release(), cut=cut)
                module.connect = connect
                self.assertEqual(code, 3, said)
                self.assertIn("--settle", said)
                self.assertNotEqual(self.site.leftovers(), [])
                code, said = self.site.run()
                self.assertEqual(code, 0, said)
                self.assertIn("former site is live", said)
                self.assert_former()

    def test_settle_keeps_what_was_checked(self):
        module, connect, calls = self.site.module, self.site.module.connect, []

        def once(args):
            calls.append(1)
            if len(calls) > 1:
                raise module.ConnectionLost("no route")
            return connect(args)

        module.connect = once
        self.assertEqual(self.site.run(self.site.release(), cut="13,1,no")[0], 3)
        module.connect = connect
        code, said = self.site.run()
        self.assertEqual((code, "new site is live" in said), (0, True))
        self.assertEqual((self.site.live / "index.html").read_text(), "new page")
        self.assertEqual(self.site.leftovers(), [])

    def test_settle_touches_only_a_publications_own_folders(self):
        lock = self.site.site / ".portal-deploy.lock"
        lock.mkdir()
        for stage in ("app", "../other", "public_html"):
            (lock / "record.json").write_text(json.dumps({"stage": stage, "backup": "public_html.before-x"}))
            self.assertEqual(self.site.run()[0], 3)
        self.assertEqual(self.site.tree(), self.before)
        self.assertTrue(lock.is_dir())

    def test_an_interruption_goes_back(self):
        self.site.during_check = lambda: os.kill(os.getpid(), signal.SIGTERM) or time.sleep(1)
        for number in (signal.SIGINT, signal.SIGTERM, signal.SIGHUP):
            self.addCleanup(signal.signal, number, signal.getsignal(number))
        code, said = self.site.run(self.site.release())
        self.assertEqual((code, "interrupted" in said), (1, True))
        self.assert_former()

    def test_who_signs_in(self):
        for target in ("root@server", "server", "-oProxyCommand=x@server"):
            with self.assertRaises(SystemExit), contextlib.redirect_stderr(io.StringIO()):
                self.site.module.parse_args(["--identity-file", "k", "--target", target, "--site-folder", "example.test", "--settle"])


if __name__ == "__main__":
    unittest.main()
