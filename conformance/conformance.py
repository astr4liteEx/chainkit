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
            open_stdin=False, extension=False, followup=None):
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
            second = None
            if followup:
                expanded = [arg.replace("$WORK", str(work)) for arg in followup]
                try:
                    second = subprocess.run(
                        [self.tool, *expanded], cwd=work, env=env,
                        input=b"", capture_output=True, timeout=timeout,
                    )
                except subprocess.TimeoutExpired:
                    pass
            return {
                "code": proc.returncode,
                "stdout": stdout,
                "stderr": stderr,
                "timeout": timed_out,
                "changed": before != after,
                "followup": second,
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
    descriptions = {}
    for command in sorted(names):
        descriptions[" ".join(command)] = describe(box, results, list(command))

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
    return descriptions


PLANTED = {
    "kind": "problem",
    "path": "-",
    "rule": "conformance/probe",
    "level": "error",
    "message": "invented upstream problem",
    "command": "conformance",
    "x-conformance": {"nested": [1, {"keep": True}]},
}
NESTED = {"list": [1, {"deep": True}], "object": {"keep": "value"}}
LARGE = 16 * 1024 * 1024


def objects(data):
    """Parse output for stream checks without hiding a malformed record."""
    if not data:
        return []
    return json_lines(data)


def run_case(box, case, stdin, **kwargs):
    return box.run(
        case["args"], stdin=stdin, fixture=case.get("_fixture"),
        env_extra=case.get("env"), timeout=case.get("timeout", 120), **kwargs,
    )


def stream_output(results, name, data):
    try:
        return objects(data)
    except (ValueError, UnicodeDecodeError) as exc:
        results.check("P3.1", f"{name} JSON Lines", False, str(exc))
        return []


def check_stream(box, results, case):
    """Check the promises of a record-reading command against its fixture."""
    name = case["name"]
    role = case["role"]
    stops = role in ("sink", "renderer")
    good = case["_stdin"]
    baseline = run_case(box, case, good)
    if baseline["code"] != 0 or baseline["timeout"]:
        results.block("P3.3", name, "good fixture did not succeed; stream checks are inconclusive")
        return
    if stops and not baseline["changed"]:
        results.block("P3.4", name, "good fixture caused no observed change; cannot prove atomicity")
        return

    planted = json.dumps(PLANTED, separators=(",", ":")).encode() + b"\n"
    upstream = run_case(box, case, good + planted)
    records = stream_output(results, name, upstream["stdout"])
    results.check("P3.3", f"{name} upstream problem",
                  PLANTED in records, "error-level problem was lost or changed")
    expected = 1 if stops else 0
    results.check("P3.4" if stops else "P3.3", f"{name} upstream exit",
                  upstream["code"] == expected and not upstream["timeout"],
                  f"exit {upstream['code']}, want {expected}")
    if stops:
        results.check("P3.4", f"{name} upstream atomicity", not upstream["changed"],
                      "state or output changed after a good record and an upstream error")

    # An incomplete object is a truncated JSON Lines record. Put more good
    # records after it so a reader which stops at the bad line is caught.
    broken = b'{"kind":\n'
    line = len(good.splitlines()) + 1
    malformed = run_case(box, case, good + broken + good)
    records = stream_output(results, name, malformed["stdout"])
    found = any(
        r.get("kind") == "problem" and r.get("rule") == "input"
        and r.get("level") == "error" and r.get("line") == line
        for r in records
    )
    results.check("P1.6", f"{name} truncated record problem", found,
                  f"no input error problem naming line {line} on stdout")
    results.check("P1.6", f"{name} truncated record stderr",
                  bool(malformed["stderr"].strip()), "no diagnostic on stderr")
    results.check("P1.6", f"{name} truncated record exit", malformed["code"] == 1,
                  f"exit {malformed['code']}, want 1")
    if stops:
        results.check("P3.4", f"{name} malformed atomicity", not malformed["changed"],
                      "state or output changed despite malformed input")
    else:
        expected_records = [r for r in stream_output(results, name, baseline["stdout"])
                            if r.get("kind") != "problem"]
        results.check("P1.6", f"{name} good records", all(r in records for r in expected_records),
                      "good records from the fixture were lost")

    if role == "filter":
        unknown = b'{"kind":"x-conformance-other","keep":[1,{"z":2,"a":1}]}\n'
        result = run_case(box, case, good + unknown)
        results.check("P2.7", f"{name} unknown kind",
                      unknown in result["stdout"].splitlines(keepends=True),
                      "unknown kind was not passed through byte for byte")

    large_line = case["_large"]
    twice = run_case(box, case, large_line * 2)
    if twice["code"] != 0:
        results.block("P1.7", name, "two large-stream fixture lines did not succeed")
    else:
        count = LARGE // len(large_line) + 1
        large = run_case(box, case, large_line * count)
        records = stream_output(results, name, large["stdout"])
        input_error = any(r.get("kind") == "problem" and r.get("rule") == "input"
                          and r.get("level") == "error" for r in records)
        results.check("P1.7", f"{name} stream over 16 MiB",
                      large["code"] == 0 and not large["timeout"] and not input_error,
                      f"exit {large['code']}, timed out {large['timeout']}, input error {input_error}")

    if case.get("nested"):
        nested = case["_nested"]
        nested_objects = objects(nested)
        for record in nested_objects:
            record["x-conformance"] = NESTED
        data = b"".join(json.dumps(record, separators=(",", ":")).encode() + b"\n"
                        for record in nested_objects)
        result = run_case(box, case, data, followup=case.get("readback"))
        after = result["followup"]
        if case.get("readback"):
            if after is None or after.returncode != 0:
                results.block("P1.4", name, "readback failed or timed out")
                return
            output = after.stdout
        else:
            output = result["stdout"]
        found = stream_output(results, name, output)
        missing = []
        for original in nested_objects:
            match = any(
                record.get("kind") == original.get("kind")
                and ("id" not in original or record.get("id") == original["id"])
                and record.get("x-conformance") == NESTED
                for record in found
            )
            if not match:
                missing.append(original.get("id", original.get("kind")))
        results.check("P1.4", f"{name} nested unknown member",
                      result["code"] == 0 and not missing,
                      f"nested member lost from {missing}; exit {result['code']}")


def check_source(box, results, case):
    good = run_case(box, case, case["_stdin"])
    if good["code"] != 0:
        results.block("P3.2", case["name"], "good source fixture did not succeed")
        return
    broken = run_case(box, case, case["_truncated"])
    records = stream_output(results, case["name"], broken["stdout"])
    problem = any(r.get("kind") == "problem" and r.get("level") == "error"
                  for r in records)
    results.check("P3.2", f"{case['name']} truncated source problem", problem,
                  "no error-level problem on stdout")
    results.check("P3.2", f"{case['name']} truncated source stderr",
                  bool(broken["stderr"].strip()), "no diagnostic on stderr")
    results.check("P4.1", f"{case['name']} truncated source exit",
                  broken["code"] == 1, f"exit {broken['code']}, want 1")


def load_spec(path):
    """Load fixture paths relative to the spec, refusing malformed cases."""
    path = Path(path).resolve()
    spec = json.loads(path.read_text())
    if not isinstance(spec, dict):
        raise ValueError("spec must be an object")
    for case in spec.get("streams", []) + spec.get("sources", []):
        if not isinstance(case.get("name"), str) or not case["name"]:
            raise ValueError("each case needs a name")
        if not isinstance(case.get("args"), list) or not all(
            isinstance(a, str) for a in case["args"]
        ):
            raise ValueError(f"{case['name']}: args must be an array of strings")
        for member in ("stdin", "large", "nested", "truncated"):
            if case.get(member):
                case["_" + member] = (path.parent / case[member]).read_bytes()
        if "fixture" in case:
            case["_fixture"] = path.parent / case["fixture"]
        if "_stdin" not in case:
            raise ValueError(f"{case['name']}: stdin fixture is required")
        if case["_stdin"] and not case["_stdin"].endswith(b"\n"):
            # Raw source files, unlike record streams, need not end in LF.
            if case in spec.get("streams", []):
                raise ValueError(f"{case['name']}: stdin must end in LF")
    for case in spec.get("streams", []):
        if case.get("role") not in ("filter", "converter", "checker", "sink", "renderer"):
            raise ValueError(f"{case['name']}: invalid reader role")
        objects(case["_stdin"])
        line = case.get("_large", b"")
        if len(line.splitlines()) != 1 or not line.endswith(b"\n") or len(line) > 65536:
            raise ValueError(f"{case['name']}: large must be one short JSON line ending in LF")
        objects(line)
        if case.get("nested"):
            objects(case["_nested"])
    for case in spec.get("sources", []):
        if "_truncated" not in case:
            raise ValueError(f"{case['name']}: truncated fixture is required")
    return spec


def fixtures(box, results, spec, descriptions):
    if spec is None:
        results.block("P3.3", "stream cases", "no fixture spec supplied (--spec)")
        results.block("P3.2", "truncated sources", "no fixture spec supplied (--spec)")
        results.block("P1.4", "nested members", "no fixture spec supplied (--spec)")
        return
    for case in spec.get("streams", []):
        check_stream(box, results, case)
    for case in spec.get("sources", []):
        check_source(box, results, case)
    covered = {case["name"] for case in spec.get("streams", [])}
    for name, desc in descriptions.items():
        if desc and desc.get("input") == "records" and name not in covered:
            results.block("P3.3", name, "record reader has no fixture case")
    if not any(case.get("nested") for case in spec.get("streams", [])):
        results.block("P1.4", "nested members", "no record-change fixture supplied")


def main(argv=None):
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("tool", help="executable to test")
    parser.add_argument("--verbose", action="store_true", help="also print passing checks")
    parser.add_argument("--spec", help="JSON file describing safe fixture runs")
    args = parser.parse_args(argv)
    tool = shutil.which(args.tool)
    if not tool:
        parser.error(f"executable not found: {args.tool}")
    try:
        spec = load_spec(args.spec) if args.spec else None
    except (OSError, ValueError, TypeError, KeyError) as exc:
        parser.error(f"invalid fixture spec: {exc}")
    results = Results()
    box = Sandbox(str(Path(tool).resolve()))
    descriptions = metadata(box, results, spec.get("describe", []) if spec else ())
    fixtures(box, results, spec, descriptions)
    return results.report(sys.stdout, args.verbose)


if __name__ == "__main__":
    sys.exit(main())
