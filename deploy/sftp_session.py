"""A small SFTP client over the system's ssh, for the hosted-site publisher.

Python's standard library only. The ``sftp`` program waits for every answer
before it sends the next command; this client can put several requests into
one message, which is what makes the two renames of a publication follow each
other on the server without the network in between.
"""

from __future__ import annotations

import queue
import stat
import struct
import subprocess
import threading
import time
from dataclasses import dataclass

OPEN, CLOSE, READ, WRITE, LSTAT, SETSTAT, FSETSTAT = 3, 4, 5, 6, 7, 9, 10
OPENDIR, READDIR, REMOVE, MKDIR, RMDIR, EXTENDED = 11, 12, 13, 14, 15, 200
STATUS, HANDLE, DATA, NAME, ATTRS, EXTENDED_REPLY = 101, 102, 103, 104, 105, 201
OK, EOF, NO_SUCH_FILE = 0, 1, 2
CREATE_NEW = 0x02 | 0x08 | 0x20  # write, create, refuse an existing file
NEEDED = ("posix-rename@openssh.com", "hardlink@openssh.com", "fsync@openssh.com", "statvfs@openssh.com")
BLOCK = 32 * 1024
WINDOW = 128  # requests on the way at one time
OPEN_FILES = 32


class SftpError(RuntimeError):
    """The server refused one request; the session goes on."""


class ConnectionLost(RuntimeError):
    """The session ended; what the last requests did is not known."""


@dataclass(frozen=True)
class Entry:
    kind: str  # "f", "d" or "other"
    mode: int
    size: int
    modified: int


def text(value: str | bytes) -> bytes:
    data = value.encode("utf-8", "surrogateescape") if isinstance(value, str) else value
    return struct.pack(">I", len(data)) + data


class Reader:
    def __init__(self, data: bytes):
        self.data, self.at = data, 0

    def number(self, form: str = ">I") -> int:
        value = struct.unpack_from(form, self.data, self.at)[0]
        self.at += struct.calcsize(form)
        return value

    def string(self) -> bytes:
        size = self.number()
        value = self.data[self.at:self.at + size]
        self.at += size
        return value

    def attributes(self) -> Entry:
        flags = self.number()
        size = self.number(">Q") if flags & 1 else 0
        if flags & 2:
            self.at += 8
        mode = self.number() if flags & 4 else 0
        modified = 0
        if flags & 8:
            self.at += 4
            modified = self.number()
        if flags & 0x80000000:
            for _ in range(2 * self.number()):
                self.string()
        kind = "f" if stat.S_ISREG(mode) else "d" if stat.S_ISDIR(mode) else "other"
        return Entry(kind, stat.S_IMODE(mode), size if kind == "f" else 0, modified)


class Sftp:
    """One SFTP session. Paths are plain strings below the login's own root."""

    def __init__(self, command: list[str], timeout: float):
        self.timeout = timeout
        self.next_id = 0
        self.replies: queue.Queue = queue.Queue()
        self.early: dict[int, tuple[int, Reader]] = {}
        self.errors = bytearray()
        try:
            self.process = subprocess.Popen(
                command, stdin=subprocess.PIPE, stdout=subprocess.PIPE, stderr=subprocess.PIPE
            )
        except OSError as exc:
            raise ConnectionLost(f"cannot run ssh: {exc}") from exc
        self.readers = [threading.Thread(target=work, daemon=True) for work in (self._read_all, self._read_errors)]
        for reader in self.readers:
            reader.start()
        try:
            self._write(struct.pack(">IBI", 5, 1, 3))
            kind, reply = self._next(time.monotonic() + timeout)
            if kind != 2 or reply.number() != 3:
                raise ConnectionLost("the server does not speak SFTP version 3")
            names = set()
            while reply.at < len(reply.data):
                names.add(reply.string().decode("ascii", "replace"))
                reply.string()
            missing = [name for name in NEEDED if name not in names]
            if missing:
                raise ConnectionLost(f"the server's SFTP lacks {', '.join(missing)}")
        except BaseException:
            self.close()
            raise

    def _read_all(self) -> None:
        source = self.process.stdout
        while True:
            head = source.read(4)
            body = source.read(struct.unpack(">I", head)[0]) if len(head) == 4 else b""
            self.replies.put(body or None)
            if not body:
                return

    def _read_errors(self) -> None:
        for line in self.process.stderr:
            if len(self.errors) < 4096:
                self.errors += line

    def _write(self, data: bytes) -> None:
        try:
            self.process.stdin.write(data)
            self.process.stdin.flush()
        except (OSError, ValueError) as exc:
            raise ConnectionLost("the connection ended") from exc

    def _next(self, deadline: float) -> tuple[int, Reader]:
        try:
            body = self.replies.get(timeout=max(0.0, deadline - time.monotonic()))
        except queue.Empty:
            raise ConnectionLost("the server did not answer in time") from None
        if body is None:
            detail = bytes(self.errors).decode("utf-8", "replace").strip()
            raise ConnectionLost(f"the connection ended{': ' + detail[-300:] if detail else ''}")
        return body[0], Reader(body[1:])

    def exchange(self, requests: list[tuple[int, bytes]]) -> list[tuple[int, Reader]]:
        """Send all requests in one message and return their answers in order."""
        first, message = self.next_id, bytearray()
        for kind, payload in requests:
            message += struct.pack(">IBI", 5 + len(payload), kind, self.next_id) + payload
            self.next_id += 1
        self._write(bytes(message))
        answers = []
        for number in range(first, self.next_id):
            deadline = time.monotonic() + self.timeout
            while number not in self.early:
                kind, reply = self._next(deadline)
                self.early[reply.number()] = (kind, reply)
            answers.append(self.early.pop(number))
        return answers

    def many(self, requests: list[tuple[int, bytes]]) -> list[tuple[int, Reader]]:
        return [answer for start in range(0, len(requests), WINDOW)
                for answer in self.exchange(requests[start:start + WINDOW])]

    @staticmethod
    def code(answer: tuple[int, Reader]) -> int:
        """The status code of an answer that carries one; OK otherwise."""
        return answer[1].number() if answer[0] == STATUS else OK

    def expect(self, answers: list[tuple[int, Reader]], what: list[str]) -> None:
        for answer, name in zip(answers, what, strict=True):
            code = self.code(answer)
            if code != OK:
                raise SftpError(f"the server refused (code {code}): {name}")

    # Single operations -------------------------------------------------------

    def lstat(self, path: str) -> Entry | None:
        answer = self.exchange([(LSTAT, text(path))])[0]
        if answer[0] == ATTRS:
            return answer[1].attributes()
        code = self.code(answer)
        if code != NO_SUCH_FILE:
            raise SftpError(f"cannot look at {path} (code {code})")
        return None

    def mkdir(self, *paths: str, mode: int = 0o755) -> None:
        self.expect(self.many([(MKDIR, text(path) + struct.pack(">II", 4, mode)) for path in paths]),
                    [f"new folder {path}" for path in paths])
        self.chmod([(path, mode) for path in paths])

    def chmod(self, files: list[tuple[str, int]]) -> None:
        self.expect(self.many([(SETSTAT, text(path) + struct.pack(">II", 4, mode)) for path, mode in files]),
                    [f"mode of {path}" for path, _mode in files])

    def remove(self, *paths: str) -> None:
        self.expect(self.many([(REMOVE, text(path)) for path in paths]), [f"remove {path}" for path in paths])

    def rmdir(self, path: str) -> None:
        self.expect(self.exchange([(RMDIR, text(path))]), [f"remove folder {path}"])

    def rename(self, *pairs: tuple[str, str]) -> None:
        """Rename in order; all requests travel in one message."""
        self.expect(self.exchange([(EXTENDED, text("posix-rename@openssh.com") + text(source) + text(target))
                                   for source, target in pairs]),
                    [f"rename {source} to {target}" for source, target in pairs])

    def link(self, pairs: list[tuple[str, str]]) -> None:
        self.expect(self.many([(EXTENDED, text("hardlink@openssh.com") + text(source) + text(target))
                               for source, target in pairs]),
                    [f"link {target}" for _source, target in pairs])

    def free_bytes(self, path: str) -> int:
        answer = self.exchange([(EXTENDED, text("statvfs@openssh.com") + text(path))])[0]
        if answer[0] != EXTENDED_REPLY:
            raise SftpError(f"cannot read the free space (code {self.code(answer)})")
        values = struct.unpack_from(">11Q", answer[1].data, answer[1].at)
        return values[1] * values[4]

    # Trees and files ---------------------------------------------------------

    def tree(self, root: str) -> dict[str, Entry]:
        """Every object below root; a link or a special object is an error."""
        result: dict[str, Entry] = {}
        level = [root]
        while level:
            below: list[str] = []
            for start in range(0, len(level), OPEN_FILES):
                group = level[start:start + OPEN_FILES]
                opened = self.exchange([(OPENDIR, text(folder)) for folder in group])
                self.expect(opened, [f"read folder {folder}" for folder in group])
                handles = [answer[1].string() for answer in opened]
                reading = list(zip(group, handles))
                while reading:
                    answers = self.exchange([(READDIR, text(handle)) for _folder, handle in reading])
                    unfinished = []
                    for (folder, handle), answer in zip(reading, answers):
                        if answer[0] == NAME:
                            unfinished.append((folder, handle))
                            below += self._names(root, folder, answer[1], result)
                        elif self.code(answer) != EOF:
                            raise SftpError(f"cannot read folder {folder}")
                    reading = unfinished
                self.exchange([(CLOSE, text(handle)) for handle in handles])
            level = below
        return result

    @staticmethod
    def _names(root: str, folder: str, answer: Reader, result: dict[str, Entry]) -> list[str]:
        folders = []
        for _ in range(answer.number()):
            name = answer.string().decode("utf-8", "surrogateescape")
            answer.string()
            entry = answer.attributes()
            if name in {".", ".."}:
                continue
            path = f"{folder}/{name}"
            if entry.kind == "other":
                raise SftpError(f"a link or special object: {path}")
            result[path[len(root) + 1:]] = entry
            if entry.kind == "d":
                folders.append(path)
        return folders

    def put(self, files: list[tuple[str, bytes, int]]) -> None:
        """Create small files (path, bytes, mode), written through to the disk."""
        for start in range(0, len(files), OPEN_FILES):
            group = files[start:start + OPEN_FILES]
            names = [path for path, _data, _mode in group]
            opened = self.exchange([(OPEN, text(path) + struct.pack(">III", CREATE_NEW, 4, mode))
                                    for path, _data, mode in group])
            self.expect(opened, names)
            handles = [answer[1].string() for answer in opened]
            writes = [(WRITE, text(handle) + struct.pack(">Q", at) + text(data[at:at + BLOCK]))
                      for handle, (_path, data, _mode) in zip(handles, group)
                      for at in range(0, len(data), BLOCK)]
            self.expect(self.many(writes), ["write"] * len(writes))
            for handle, (path, _data, mode) in zip(handles, group):
                self._finish(handle, path, mode)

    def _finish(self, handle: bytes, path: str, mode: int) -> None:
        self.expect(self.exchange([
            (FSETSTAT, text(handle) + struct.pack(">II", 4, mode)),
            (EXTENDED, text("fsync@openssh.com") + text(handle)),
            (CLOSE, text(handle)),
        ]), [path] * 3)

    def put_large(self, path: str, source, mode: int) -> None:
        """Create one file from an open binary file, written through to the disk."""
        opened = self.exchange([(OPEN, text(path) + struct.pack(">III", CREATE_NEW, 4, mode))])
        self.expect(opened, [path])
        handle, at = opened[0][1].string(), 0
        while True:
            blocks = []
            while len(blocks) < WINDOW and (data := source.read(BLOCK)):
                blocks.append((WRITE, text(handle) + struct.pack(">Q", at) + text(data)))
                at += len(data)
            if not blocks:
                break
            self.expect(self.exchange(blocks), [path] * len(blocks))
        self._finish(handle, path, mode)

    def get(self, files: list[tuple[str, int]]) -> list[bytes]:
        """Read files whose size is known."""
        result = []
        for start in range(0, len(files), OPEN_FILES):
            group = files[start:start + OPEN_FILES]
            opened = self.exchange([(OPEN, text(path) + struct.pack(">II", 1, 0)) for path, _size in group])
            self.expect(opened, [path for path, _size in group])
            handles = [answer[1].string() for answer in opened]
            # Reading past the known size shows a file that is longer.
            wanted = [(index, at) for index, (_path, size) in enumerate(group)
                      for at in range(0, size + 1, BLOCK)]
            answers = self.many([(READ, text(handles[index]) + struct.pack(">QI", at, BLOCK)) for index, at in wanted])
            parts = [bytearray() for _ in group]
            for (index, at), answer in zip(wanted, answers):
                if answer[0] == DATA:
                    if len(parts[index]) != at:
                        raise SftpError(f"short read of {group[index][0]}")
                    parts[index] += answer[1].string()
                elif self.code(answer) != EOF:
                    raise SftpError(f"cannot read {group[index][0]}")
            for (path, size), data in zip(group, parts):
                if len(data) != size:
                    raise SftpError(f"another size than expected: {path}")
            self.exchange([(CLOSE, text(handle)) for handle in handles])
            result += [bytes(data) for data in parts]
        return result

    def close(self) -> None:
        try:
            self.process.stdin.close()
        except OSError:
            pass
        try:
            self.process.wait(timeout=5)
        except subprocess.TimeoutExpired:
            self.process.kill()
            self.process.wait()
        for thread in self.readers:
            thread.join(timeout=5)
        self.process.stdout.close()
        self.process.stderr.close()
