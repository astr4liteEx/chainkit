#!/usr/bin/env python3
"""Black-box checks for the chainkit protocol and CLI rules.

Run `conformance.py <tool> [--spec <file>] [--verbose]`. Every check names
the rule it tests, from docs/protocol.md (P) and docs/style.md (S), so a
failure says which rule broke. It exits 0 when every check it could make
passed, 1 when one failed, and 3 when a check could not be made at all.

Without a spec it checks `--describe` for the tool and for every command in
`help --json`, the `command` and `version` records, and that an extension
receives its own arguments. The cases that need input are driven by a
fixture spec, whose paths are relative to the spec file:

    {
      "describe": ["scan import"],      commands help --json does not list
      "report_format": true,            this is report; it alone sets format
      "interface": "extension",         an extension: --describe, no help --json
      "version_args": ["--version"],    check this prints --describe's version
      "streams": [{                     one case per command reading records
        "name": "finding add",          the name used in the report
        "role": "sink",                 source, filter, converter, checker,
                                        sink or renderer (protocol P2)
        "args": ["finding", "add", "--report", "$WORK/report"],
        "fixture": "fixtures/report",   copied into the work folder first
        "env": {"TOOL_URL": "..."},     extra environment, with $WORK
        "stdin": "findings.jsonl",      good records the command handles
        "large": "one-line.jsonl",      one short line, repeated past 16 MiB
        "nested": "findings.jsonl",     records to annotate and read back
        "readback": ["finding", "get", "--report", "$WORK/report"],
        "timeout": 120
      }],
      "sources": [{                     one case per command reading a format
        "name": "results",
        "args": ["results", "$WORK/scan.nessus"],
        "file": "scan.nessus",          plant the input here, not on stdin
        "stdin": "scans/whole.nessus",  the whole, good input
        "truncate": 40                  or "truncated": a cut-off fixture
      }]
    }

Each run gets a throwaway work folder, HOME and XDG folders; nothing outside
them is touched.
"""

import argparse
import json
import os
from pathlib import Path
import re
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

    def report(self, out, verbose=False, allow_blocked=False):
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
        if self.failed:
            return 1
        if self.blocked and not allow_blocked:
            return 3
        return 0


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
            open_stdin=False, extension=False, followup=None, plant=None):
        with tempfile.TemporaryDirectory(prefix="chainkit-conformance-") as tmp:
            root = Path(tmp)
            work = root / "work"
            home = root / "home"
            bindir = root / "bin"
            for path in (work, home, bindir):
                path.mkdir()
            if fixture:
                shutil.copytree(fixture, work, dirs_exist_ok=True, symlinks=True)
            for name, data in (plant or {}).items():
                planted = work / name
                planted.parent.mkdir(parents=True, exist_ok=True)
                planted.write_bytes(data)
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


ROLES = ("source", "filter", "converter", "checker", "sink", "renderer")
SOURCES = ("builtin", "extension")
FORMAT = re.compile(r"^[a-z0-9][a-z0-9+._-]*(/[a-z0-9][a-z0-9+._-]*)?$")


def strings(value):
    return isinstance(value, list) and all(
        isinstance(item, str) and item.strip() for item in value
    )


def vocabulary(results, name, doc):
    """Check the members a description and a command record share.

    Only members that are present are judged: P5.2 is the one required
    member. The checks catch the words the tools disagree on (ER finding 10).
    """
    for member in ("input", "output"):
        if member in doc:
            value = doc[member]
            results.check("P5.3", f"{name} {member}",
                          isinstance(value, str)
                          and (value == "records" or bool(FORMAT.match(value))),
                          f"{member} is {value!r}, not records or <format>[/<tool>]")
    if "roles" in doc:
        value = doc["roles"]
        results.check("P5.4", f"{name} roles",
                      strings(value) and all(role in ROLES for role in value),
                      f"roles {value!r} are not a subset of {list(ROLES)}")
    for member in ("reads", "emits"):
        if member in doc:
            results.check("P5.5", f"{name} {member}", strings(doc[member]),
                          f"{member} is {doc[member]!r}, not an array of kind names")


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
    vocabulary(results, f"{name} --describe", desc)
    return desc


def schema_check(results, rule, kind, records):
    """Validate records against chainkit's local schema, or report a blocker."""
    case = f"{kind} schema"
    try:
        from jsonschema import Draft202012Validator
        from jsonschema.exceptions import SchemaError
    except ImportError as exc:
        results.block(rule, case, f"JSON Schema validator unavailable: {exc}")
        return
    try:
        path = Path(__file__).resolve().parent.parent / "schema" / f"{kind}.schema.json"
        schema = json.loads(path.read_text(encoding="utf-8"))
        Draft202012Validator.check_schema(schema)
        validator = Draft202012Validator(schema)
    except (OSError, ValueError, SchemaError) as exc:
        results.block(rule, case, f"shared schema unavailable or invalid: {exc}")
        return
    if not records:
        results.check(rule, case, False, "no parseable records to validate")
        return
    errors = []
    for index, record in enumerate(records, 1):
        error = next(validator.iter_errors(record), None)
        if error:
            location = "/".join(str(part) for part in error.absolute_path) or "(record)"
            errors.append(f"record {index}, {location}: {error.message}")
            continue
        # JSON Schema cannot compare two values in the same object.
        if kind == "command":
            requires = record.get("requires", {})
            ranges = list(requires.get("schema_versions", {}).items())
            if "format" in requires:
                ranges.append(("report format", requires["format"]))
            for name, bounds in ranges:
                if "min" in bounds and "max" in bounds and bounds["min"] > bounds["max"]:
                    errors.append(f"record {index}, {name}: min exceeds max")
    results.check(rule, case, not errors, "; ".join(errors))


def extension_version(box, results, desc, version_args):
    """Check an extension's identity: --describe names a version, and any
    --version the spec names must print the same version."""
    version = desc.get("version") if desc else None
    results.check("P5.2", "(tool) --describe version",
                  isinstance(version, str) and bool(version.strip()),
                  "missing or empty version")
    if not version_args:
        return
    execution = box.run(version_args, timeout=2)
    results.check("S2.16", "(tool) --version exit",
                  execution["code"] == 0 and not execution["timeout"],
                  f"exit {execution['code']}, timed out {execution['timeout']}")
    results.check("P5.1", "(tool) --version side effects",
                  not execution["changed"], "changed sandbox files")
    got = execution["stdout"].decode("utf-8", "replace").strip()
    results.check("S2.16", "(tool) --version matches --describe",
                  version in got.split(), f"printed {got!r}, --describe says {version!r}")


def metadata(box, results, extra_commands=(), report_format=False,
             interface="tool", version_args=()):
    descriptions = {}
    desc = describe(box, results, [])
    if interface == "extension":
        extension_version(box, results, desc, version_args)
        return descriptions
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
    schema_check(results, "S2.15", "command", commands)
    for record in commands:
        listed = f"help --json {record['name']}"
        results.check("S2.15", f"{listed} summary",
                      isinstance(record.get("summary"), str)
                      and bool(record["summary"].strip()),
                      "a listed command has no summary")
        if "source" in record:
            results.check("P5.6", f"{listed} source", record["source"] in SOURCES,
                          f"source is {record['source']!r}, not one of {list(SOURCES)}")
        vocabulary(results, listed, record)
    names = {tuple(record["name"].split()) for record in commands}
    names.update(tuple(command.split()) for command in extra_commands)
    for command in sorted(names):
        descriptions[" ".join(command)] = describe(box, results, list(command))

    version = box.run(["version", "--json"])
    results.check("S2.16", "version --json exit", version["code"] == 0,
                  f"exit {version['code']}")
    records = []
    try:
        records = json_lines(version["stdout"])
        if len(records) != 1 or records[0].get("kind") != "version":
            raise ValueError("expected one version record")
    except (ValueError, UnicodeDecodeError) as exc:
        results.check("S2.16", "version --json record", False, str(exc))
        records = []
    schema_check(results, "S2.16", "version", records)
    if records:
        # N1/S7: report's report format is report-only. A non-report version
        # record that advertises one has borrowed report vocabulary, and a
        # report record that omits it cannot be matched by a format requirement.
        has_format = "format" in records[0]
        if report_format:
            results.check("S2.16", "version report format", has_format,
                          "report must advertise its report format")
        else:
            results.check("S2.16", "version format only report", not has_format,
                          "only report advertises format")

    if records and isinstance(records[0].get("schema_versions"), dict):
        advertised = records[0]["schema_versions"]
        emitted = {"command", "version"}
        for command in commands:
            if command.get("source") == "builtin" and strings(command.get("emits")):
                emitted.update(command["emits"])
        missing = sorted(emitted - advertised.keys())
        results.check("S2.16", "advertised output kinds", not missing,
                      f"missing versions for {missing}")

    probe = box.run(["conformance-probe", "--version"], extension=True)
    results.check(
        "S6.4", "extension --version",
        probe["code"] == 0 and probe["stdout"] == b"conformance-extension-version\n",
        f"exit {probe['code']}; extension version was not forwarded unchanged",
    )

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


def diagnosed(box, stderr, line=None):
    """Is there a stderr line in P3.2's shape, naming the line when given?"""
    prefix = Path(box.tool).name + ": "
    for text in stderr.decode("utf-8", "replace").splitlines():
        if not text.startswith(prefix):
            continue
        if line is None or f":{line}:" in text[len(prefix):]:
            return True
    return False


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

    # An incomplete object is a truncated JSON Lines record. Put good records
    # and a second broken line after the first, so a reader that stops at a
    # bad line is caught: P1.6 says to drop the line and keep reading.
    broken = b'{"kind":\n'
    count = len(good.splitlines())
    lines = (count + 1, 2 * count + 2)
    malformed = run_case(box, case, good + broken + good + broken)
    records = stream_output(results, name, malformed["stdout"])
    found = {r.get("line") for r in records
             if r.get("kind") == "problem" and r.get("rule") == "input"
             and r.get("level") == "error"}
    results.check("P1.6", f"{name} truncated record problem", set(lines) <= found,
                  f"want an input error problem on stdout for lines {list(lines)}, "
                  f"got {sorted(line for line in found if line is not None)}")
    results.check("P3.2", f"{name} truncated record stderr",
                  all(diagnosed(box, malformed["stderr"], line) for line in lines),
                  "want a stderr line '<program>: <path>:<line>: <message>' for "
                  f"lines {list(lines)}")
    results.check("P1.6", f"{name} truncated record exit", malformed["code"] == 1,
                  f"exit {malformed['code']}, want 1")
    if stops:
        results.check("P3.4", f"{name} malformed atomicity", not malformed["changed"],
                      "state or output changed despite malformed input")
    else:
        # Dropping the bad lines must leave what the same input without them
        # gives, whether the command maps records one to one or groups them.
        doubled = run_case(box, case, good + good)
        if doubled["code"] != 0:
            results.block("P1.6", name, "the good fixture sent twice did not succeed")
        else:
            want = [r for r in stream_output(results, name, doubled["stdout"])
                    if r.get("kind") != "problem"]
            got = [r for r in records if r.get("kind") != "problem"]
            results.check("P1.6", f"{name} good records", got == want,
                          f"got {len(got)} good records, want the {len(want)} that "
                          "the same input without the malformed lines gives")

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


def run_source(box, case, data):
    """Give the input as a planted file when the case names one, else on stdin."""
    if case.get("file"):
        return run_case(box, case, b"", plant={case["file"]: data})
    return run_case(box, case, data)


def check_source(box, results, case):
    good = run_source(box, case, case["_stdin"])
    if good["code"] != 0:
        results.block("P3.2", case["name"], "good source fixture did not succeed")
        return
    broken = run_source(box, case, case["_truncated"])
    records = stream_output(results, case["name"], broken["stdout"])
    problem = any(r.get("kind") == "problem" and r.get("level") == "error"
                  for r in records)
    results.check("P3.2", f"{case['name']} truncated source problem", problem,
                  "no error-level problem on stdout")
    results.check("P3.2", f"{case['name']} truncated source stderr",
                  diagnosed(box, broken["stderr"]), "no diagnostic on stderr")
    results.check("P4.1", f"{case['name']} truncated source exit",
                  broken["code"] == 1, f"exit {broken['code']}, want 1")


def load_spec(path):
    """Load fixture paths relative to the spec, refusing malformed cases."""
    path = Path(path).resolve()
    spec = json.loads(path.read_text())
    if not isinstance(spec, dict):
        raise ValueError("spec must be an object")
    report_format = spec.get("report_format", False)
    if not isinstance(report_format, bool):
        raise ValueError("report_format must be a boolean")
    interface = spec.get("interface", "tool")
    if interface not in ("tool", "extension"):
        raise ValueError("interface must be tool or extension")
    version_args = spec.get("version_args", [])
    if not (isinstance(version_args, list)
            and all(isinstance(a, str) and a for a in version_args)):
        raise ValueError("version_args must be an array of strings")
    for case in spec.get("streams", []) + spec.get("sources", []):
        if not isinstance(case.get("name"), str) or not case["name"]:
            raise ValueError("each case needs a name")
        if not isinstance(case.get("args"), list) or not all(
            isinstance(a, str) for a in case["args"]
        ):
            raise ValueError(f"{case['name']}: args must be an array of strings")
        env = case.get("env")
        if env is not None and not (isinstance(env, dict) and all(
            isinstance(k, str) and isinstance(v, str) for k, v in env.items()
        )):
            raise ValueError(f"{case['name']}: env must map names to strings")
        for member in ("stdin", "large", "nested", "truncated"):
            if case.get(member):
                case["_" + member] = (path.parent / case[member]).read_bytes()
        if "fixture" in case:
            case["_fixture"] = path.parent / case["fixture"]
            if not case["_fixture"].is_dir():
                raise ValueError(f"{case['name']}: no fixture folder {case['fixture']}")
        if "_stdin" not in case:
            raise ValueError(f"{case['name']}: stdin fixture is required")
        if case["_stdin"] and not case["_stdin"].endswith(b"\n"):
            # Raw source files, unlike record streams, need not end in LF.
            if case in spec.get("streams", []):
                raise ValueError(f"{case['name']}: stdin must end in LF")
    for case in spec.get("streams", []):
        if case.get("role") not in ("filter", "converter", "checker", "sink", "renderer"):
            raise ValueError(f"{case['name']}: invalid reader role")
        back = case.get("readback")
        if back is not None and not (isinstance(back, list)
                                     and all(isinstance(arg, str) for arg in back)):
            raise ValueError(f"{case['name']}: readback must be an array of strings")
        if case.get("nested") and not back and case["role"] in ("sink", "renderer"):
            raise ValueError(f"{case['name']}: a sink's nested case needs a readback")
        objects(case["_stdin"])
        line = case.get("_large", b"")
        if len(line.splitlines()) != 1 or not line.endswith(b"\n") or len(line) > 65536:
            raise ValueError(f"{case['name']}: large must be one short JSON line ending in LF")
        objects(line)
        if case.get("nested"):
            objects(case["_nested"])
    for case in spec.get("sources", []):
        name = case.get("file")
        if name is not None:
            if not isinstance(name, str) or not name or Path(name).is_absolute() \
                    or ".." in Path(name).parts:
                raise ValueError(f"{case['name']}: file must be a relative path "
                                 "inside the work folder")
            if not any("$WORK/" + name in arg for arg in case["args"]):
                raise ValueError(f"{case['name']}: no argument names $WORK/{name}")
        cut = case.get("truncate")
        if "_truncated" not in case and cut is not None:
            if not isinstance(cut, int) or isinstance(cut, bool) or not 0 < cut < len(case["_stdin"]):
                raise ValueError(f"{case['name']}: truncate must cut part of the input")
            case["_truncated"] = case["_stdin"][:-cut]
        if "_truncated" not in case:
            raise ValueError(f"{case['name']}: truncated or truncate is required")
    return spec


def fixtures(box, results, spec, descriptions):
    if spec and spec.get("interface") == "extension":
        return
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
        # A case for `finding add` covers the `finding` entry it belongs to.
        if desc and desc.get("input") == "records" and not any(
            case == name or case.startswith(name + " ") for case in covered
        ):
            results.block("P3.3", name, "record reader has no fixture case")
    if not any(case.get("nested") for case in spec.get("streams", [])):
        results.block("P1.4", "nested members", "no record-change fixture supplied")


def main(argv=None):
    parser = argparse.ArgumentParser(
        description=__doc__,
        formatter_class=argparse.RawDescriptionHelpFormatter,
    )
    parser.add_argument("tool", help="executable to test")
    parser.add_argument("--verbose", action="store_true", help="also print passing checks")
    parser.add_argument("--spec", help="JSON file describing safe fixture runs")
    parser.add_argument("--allow-blocked", action="store_true",
                        help="exit 0 when no check failed but some were blocked")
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
    descriptions = metadata(
        box, results, spec.get("describe", []) if spec else (),
        report_format=spec.get("report_format", False) if spec else False,
        interface=spec.get("interface", "tool") if spec else "tool",
        version_args=spec.get("version_args", []) if spec else (),
    )
    fixtures(box, results, spec, descriptions)
    return results.report(sys.stdout, args.verbose, args.allow_blocked)


if __name__ == "__main__":
    sys.exit(main())
