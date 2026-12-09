#!/usr/bin/env python3
"""Black-box checks for the chainkit protocol and CLI rules."""

import argparse
import json
import os
from pathlib import Path
import shutil
import signal
import subprocess
import sys
import tempfile


class Results:
    """Keep passes, failures and unavailable checks separate."""

    def __init__(self):
        self.passed = []
        self.failed = []
        self.blocked = []

    def check(self, rule, case, condition, detail):
        item = f"{rule} {case}"
        if condition:
            self.passed.append(item)
        else:
            self.failed.append(f"{item}: {detail}")

    def block(self, rule, case, detail):
        self.blocked.append(f"{rule} {case}: {detail}")

    def report(self, out, verbose=False):
        if verbose:
            for item in self.passed:
                print(f"ok      {item}", file=out)
        for item in self.failed:
            print(f"FAIL    {item}", file=out)
        for item in self.blocked:
            print(f"BLOCKED {item}", file=out)
        print(
            f"{len(self.passed)} passed, {len(self.failed)} failed, "
            f"{len(self.blocked)} blocked",
            file=out,
        )
        return 1 if self.failed else 3 if self.blocked else 0


def snapshot(root):
    """Compare files, directories and symlinks, including their contents."""
    entries = {}
    for path in sorted(root.rglob("*")):
        name = str(path.relative_to(root))
        if path.is_symlink():
            entries[name] = ("link", os.readlink(path))
        elif path.is_dir():
            entries[name] = ("dir",)
        else:
            entries[name] = ("file", path.read_bytes())
    return entries


class Sandbox:
    """Run one invocation with fresh state and no inherited tool settings."""

    def __init__(self, tool):
        self.tool = tool

    def run(self, args, stdin=b"", fixture=None, env_extra=None, timeout=30,
            open_stdin=False, extension=False):
        with tempfile.TemporaryDirectory(prefix="chainkit-conformance-") as tmp:
            root = Path(tmp)
            work = root / "work"
            home = root / "home"
            bindir = root / "bin"
            for path in (work, home, bindir):
                path.mkdir()
            if fixture:
                shutil.copytree(fixture, work, dirs_exist_ok=True, symlinks=True)
            if extension:
                probe = bindir / (Path(self.tool).name + "-conformance-probe")
                probe.write_text(
                    "#!/bin/sh\n"
                    "case \"$1\" in\n"
                    "  --describe) printf '%s\\n' "
                    "'{\"summary\":\"Conformance probe\"}' ;;\n"
                    "  --version) printf '%s\\n' 'conformance-extension-version' ;;\n"
                    "  *) exit 2 ;;\n"
                    "esac\n"
                )
                probe.chmod(0o755)
            env = {
                "HOME": str(home),
                "XDG_CONFIG_HOME": str(home / "config"),
                "XDG_DATA_HOME": str(home / "data"),
                "XDG_CACHE_HOME": str(home / "cache"),
                "XDG_STATE_HOME": str(home / "state"),
                "TMPDIR": str(root),
                "PATH": os.pathsep.join((str(bindir), "/usr/bin", "/bin")),
                "LANG": "C.UTF-8",
            }
            if env_extra:
                env.update({k: v.replace("$WORK", str(work))
                            for k, v in env_extra.items()})
            expanded = [arg.replace("$WORK", str(work)) for arg in args]
            before = (snapshot(work), snapshot(home))
            # Files prevent a noisy child from filling an output pipe before wait().
            with tempfile.TemporaryFile() as out, tempfile.TemporaryFile() as err:
                proc = subprocess.Popen(
                    [self.tool, *expanded], cwd=work, env=env,
                    stdin=subprocess.PIPE, stdout=out, stderr=err,
                    start_new_session=True,
                )
                timed_out = False
                try:
                    if open_stdin:
                        # Describe must answer even when the writer has not closed stdin.
                        proc.wait(timeout=timeout)
                        proc.stdin.close()
                    else:
                        proc.communicate(input=stdin, timeout=timeout)
                except subprocess.TimeoutExpired:
                    timed_out = True
                    os.killpg(proc.pid, signal.SIGKILL)
                    proc.communicate()
                out.seek(0)
                err.seek(0)
                stdout, stderr = out.read(), err.read()
            after = (snapshot(work), snapshot(home))
            return {
                "code": proc.returncode,
                "stdout": stdout,
                "stderr": stderr,
                "timeout": timed_out,
                "changed": before != after,
            }


def json_lines(data):
    """Return objects from complete JSON Lines; reject blank or partial lines."""
    if not data or not data.endswith(b"\n"):
        raise ValueError("expected complete JSON lines")
    objects = []
    for line in data.splitlines():
        value = json.loads(line)
        if not isinstance(value, dict):
            raise ValueError("expected a JSON object")
        objects.append(value)
    return objects


def describe(box, results, command):
    name = " ".join(command) or "(tool)"
    execution = box.run([*command, "--describe"], timeout=2, open_stdin=True)
    good = execution["code"] == 0 and not execution["timeout"]
    results.check("P5.1", f"{name} --describe", good,
                  f"exit {execution['code']}, timed out {execution['timeout']}")
    results.check("P5.1", f"{name} --describe side effects",
                  not execution["changed"], "changed sandbox files")
    try:
        docs = json_lines(execution["stdout"])
        if len(docs) != 1:
            raise ValueError(f"got {len(docs)} lines")
        desc = docs[0]
    except (ValueError, UnicodeDecodeError) as exc:
        results.check("P5.1", f"{name} --describe JSON", False, str(exc))
        return None
    results.check("P5.1", f"{name} --describe JSON", True, "")
    results.check("P5.2", f"{name} summary",
                  isinstance(desc.get("summary"), str) and bool(desc["summary"].strip()),
                  "missing or empty summary")
    return desc


def metadata(box, results, extra_commands=()):
    describe(box, results, [])
    help_run = box.run(["help", "--json"])
    results.check("S2.15", "help --json exit", help_run["code"] == 0,
                  f"exit {help_run['code']}")
    try:
        commands = json_lines(help_run["stdout"])
        if not commands:
            raise ValueError("empty command list")
        if any(record.get("kind") != "command"
               or not isinstance(record.get("name"), str)
               or not record["name"].strip() for record in commands):
            raise ValueError("each line must name a command record")
    except (ValueError, UnicodeDecodeError) as exc:
        results.check("S2.15", "help --json records", False, str(exc))
        commands = []
    names = {tuple(record["name"].split()) for record in commands}
    names.update(tuple(command.split()) for command in extra_commands)
    for command in sorted(names):
        describe(box, results, list(command))

    version = box.run(["version", "--json"])
    results.check("S2.16", "version --json exit", version["code"] == 0,
                  f"exit {version['code']}")
    try:
        records = json_lines(version["stdout"])
        if len(records) != 1 or records[0].get("kind") != "version":
            raise ValueError("expected one version record")
    except (ValueError, UnicodeDecodeError) as exc:
        results.check("S2.16", "version --json record", False, str(exc))

    probe = box.run(["conformance-probe", "--version"], extension=True)
    results.check(
        "S6.4", "extension --version",
        probe["code"] == 0 and probe["stdout"] == b"conformance-extension-version\n",
        f"exit {probe['code']}; extension version was not forwarded unchanged",
    )

    # The shared command and version schemas do not exist until Q8 is answered.
    # Do not substitute rpt's legacy schemas or call structural checks validation.
    results.block("S2.15", "command schema", "chainkit command schema is not available (step 2.3)")
    results.block("S2.16", "version schema", "chainkit version schema is not available (Q8)")


def main(argv=None):
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("tool", help="executable to test")
    parser.add_argument("--verbose", action="store_true", help="also print passing checks")
    args = parser.parse_args(argv)
    tool = shutil.which(args.tool)
    if not tool:
        parser.error(f"executable not found: {args.tool}")
    results = Results()
    metadata(Sandbox(str(Path(tool).resolve())), results)
    return results.report(sys.stdout, args.verbose)


if __name__ == "__main__":
    sys.exit(main())
