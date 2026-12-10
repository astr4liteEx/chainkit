"""The phase 1 Nessus -> KB -> report and Nessus -> scope chains."""

import collections
import copy
import http.server
import json
import os
from pathlib import Path
import subprocess
import tempfile
import textwrap
import threading
import unittest


TOOLS = Path(__file__).resolve().parents[2]
BIN = TOOLS / "bin"
KB = TOOLS / "knowledgebase"
SCAN = TOOLS / "scanparse/testdata/scans/pro-10.nessus"

# (plugin ID, host, port, protocol), independent of the programs under test.
# Two 57582 rows deliberately have the same target and must both be retained.
EXPECTED = [
    (19506, "192.0.2.10", 0, "tcp"),
    (10335, "192.0.2.10", 445, "tcp"),
    (10335, "192.0.2.10", 3389, "tcp"),
    (22964, "192.0.2.10", 3389, "tcp"),
    (34277, "192.0.2.10", 161, "udp"),
    (10114, "192.0.2.10", 0, "icmp"),
    (57582, "192.0.2.10", 3389, "tcp"),
    (57582, "192.0.2.10", 3389, "tcp"),
    (201010, "192.0.2.10", 445, "tcp"),
    (10335, "192.0.2.20", 22, "tcp"),
    (10335, "192.0.2.20", 443, "tcp"),
    (104743, "192.0.2.20", 443, "tcp"),
    (57582, "192.0.2.20", 443, "tcp"),
    (156899, "192.0.2.30", 80, "tcp"),
]
PLUGIN_IDS = {str(row[0]) for row in EXPECTED}


def seeded_definitions():
    """Serve the checked-in keys and emit templates, not rewritten copies."""
    keys = {}
    source = (KB / "seed/keys.yaml").read_text()
    blocks = source.split("\n- name:")
    first = blocks[0].removeprefix("- name:")
    for block in [first, *blocks[1:]]:
        lines = block.splitlines()
        name = lines[0].strip()
        key = {}
        for line in lines[1:]:
            line = line.strip()
            if not line or ": " not in line:
                continue
            field, value = line.split(": ", 1)
            key[field] = value.strip("'\"")
        if not key.get("input"):
            continue
        key.update(kind="kb-key", schema_version=1, name=name)
        keys[name] = key

    # The golden response supplies the other type fields; the emits themselves
    # are taken from the live seed so this test notices changes to those
    # templates.
    typ = json.loads(
        (KB / "internal/server/testdata/golden/type.json").read_text()
    )
    types = (KB / "seed/types/report-finding.yaml").read_text()
    for emit, end in (("finding", "  - name: table\n"), ("table", "\nchecks:")):
        block = types.split(f"  - name: {emit}\n", 1)[1].split(end, 1)[0]
        template = block.split("    template: |\n", 1)[1]
        item = next(e for e in typ["emits"] if e["name"] == emit)
        item["template"] = textwrap.dedent(template).strip() + "\n"
    return keys, typ


def fixture_entries():
    demo = [
        json.loads(line)
        for line in (KB / "seed/demo.jsonl").read_text().splitlines()
    ]
    original = next(e for e in demo if e["slug"] == "tls-weak-protocols")
    entries = {}
    for index, plugin in enumerate(sorted(PLUGIN_IDS), 1):
        entry = copy.deepcopy(original)
        entry.update(
            id=f"kb_01jd{index:022d}",
            slug=f"fixture-{plugin}",
            title=f"Fixture finding {plugin}",
            status="published",
        )
        entry["keys"] = {"nessus.plugin_id": [plugin]}
        entries[plugin] = entry
    return entries


class FakeKB(http.server.BaseHTTPRequestHandler):
    def log_message(self, _format, *args):
        pass

    def respond(self, value, status=200):
        data = json.dumps(value).encode()
        self.send_response(status)
        self.send_header("Content-Type", "application/json")
        self.send_header("Content-Length", str(len(data)))
        self.end_headers()
        self.wfile.write(data)

    def do_GET(self):
        if self.path.startswith("/api/v1/keys/"):
            name = self.path.removeprefix("/api/v1/keys/")
            self.respond(self.server.keys[name])
        elif self.path == "/api/v1/types/report-finding":
            self.respond(self.server.typ)
        else:
            self.respond({"error": "unexpected GET " + self.path}, 500)

    def do_POST(self):
        if self.path != "/api/v1/lookup":
            self.respond({"error": "unexpected POST " + self.path}, 500)
            return
        data = json.loads(self.rfile.read(int(self.headers["Content-Length"])))
        key = data.get("key")
        if key not in self.server.keys or data.get("type") != "report-finding":
            self.respond({"error": "unexpected lookup"}, 500)
            return
        entries = self.server.entries.get(key, {})
        self.respond(
            {
                "matches": [
                    {
                        "value": value,
                        "entries": (
                            [entries[value]] if value in entries else []
                        ),
                    }
                    for value in data["values"]
                ]
            }
        )


def records(data):
    return [json.loads(line) for line in data.splitlines() if line.strip()]


def snapshot(root):
    """Include paths, directories, symlinks and file bytes, not only findings."""
    result = {}
    for path in sorted(root.rglob("*")):
        name = str(path.relative_to(root))
        if path.is_symlink():
            result[name] = ("link", os.readlink(path))
        elif path.is_dir():
            result[name] = ("dir",)
        else:
            result[name] = ("file", path.read_bytes())
    return result


class NessusReportChain(unittest.TestCase):
    def setUp(self):
        self.tmp = tempfile.TemporaryDirectory(prefix="chainkit-", dir=TOOLS / ".tmp")
        self.addCleanup(self.tmp.cleanup)
        self.root = Path(self.tmp.name)
        self.home = self.root / "home"
        self.home.mkdir()
        self.server = http.server.ThreadingHTTPServer(("127.0.0.1", 0), FakeKB)
        self.server.keys, self.server.typ = seeded_definitions()
        self.server.entries = {"nessus.plugin_id": fixture_entries()}
        self.thread = threading.Thread(target=self.server.serve_forever, daemon=True)
        self.thread.start()
        self.addCleanup(self.stop_server)
        self.env = {
            "PATH": f"{BIN}:{TOOLS / 'scanparse/extensions'}:{os.environ['PATH']}",
            "HOME": str(self.home),
            "XDG_CONFIG_HOME": str(self.home / "config"),
            "XDG_DATA_HOME": str(self.home / "data"),
            "XDG_CACHE_HOME": str(self.home / "cache"),
            "TMPDIR": str(self.root),
            "LANG": "C.UTF-8",
            "KNOWLEDGEBASE_URL": f"http://127.0.0.1:{self.server.server_port}",
            "KNOWLEDGEBASE_TOKEN": "fixture-token",
            "KNOWLEDGEBASE_CACHE": str(self.home / "kb-cache.sqlite"),
            "SCANPARSE_BIN": str(BIN / "scanparse"),
        }
        self.truncated = self.root / "truncated.nessus"
        self.truncated.write_bytes(SCAN.read_bytes()[:-40])

    def stop_server(self):
        self.server.shutdown()
        self.server.server_close()
        self.thread.join()

    def command(self, *args):
        result = subprocess.run(
            args,
            cwd=self.root,
            env=self.env,
            capture_output=True,
            text=True,
            timeout=60,
        )
        self.assertEqual(
            result.returncode, 0, f"{args}: {result.stdout}\n{result.stderr}"
        )
        return records(result.stdout)

    def pipeline(self, commands):
        # tee captures every actual pipe's records while the commands run
        # concurrently. Keep each stage's exit code and stderr separately.
        with tempfile.TemporaryDirectory(dir=self.root) as directory:
            directory = Path(directory)
            processes = []
            streams = []
            stage_processes = []
            previous = None
            try:
                for index, args in enumerate(commands):
                    err = open(directory / f"{index}.err", "w+b")
                    streams.append(err)
                    process = subprocess.Popen(
                        args,
                        stdin=previous.stdout if previous else subprocess.DEVNULL,
                        stdout=subprocess.PIPE,
                        stderr=err,
                        cwd=self.root,
                        env=self.env,
                    )
                    if previous:
                        previous.stdout.close()
                    processes.append(process)
                    stage_processes.append(process)
                    previous = process
                    if index < len(commands) - 1:
                        tee = subprocess.Popen(
                            ["tee", str(directory / f"{index}.out")],
                            stdin=process.stdout,
                            stdout=subprocess.PIPE,
                            stderr=subprocess.DEVNULL,
                            cwd=self.root,
                            env=self.env,
                        )
                        process.stdout.close()
                        processes.append(tee)
                        previous = tee
                final, _ = stage_processes[-1].communicate(timeout=60)
                for process in processes:
                    process.wait(timeout=60)
                errors = []
                for stream in streams:
                    stream.seek(0)
                    errors.append(stream.read().decode())
                codes = [p.returncode for p in stage_processes]
                tee_codes = [p.returncode for p in processes if p not in stage_processes]
                self.assertEqual(tee_codes, [0] * (len(commands) - 1), errors)
                outputs = [
                    records((directory / f"{i}.out").read_text())
                    for i in range(len(commands) - 1)
                ]
                outputs.append(records(final.decode()))
                return codes, outputs, errors
            finally:
                for process in processes:
                    if process.poll() is None:
                        process.kill()
                        process.wait()
                for stream in streams:
                    stream.close()

    def report(self, name, scoped=False):
        report = self.root / name
        self.command(str(BIN / "report"), "new", str(report))
        if scoped:
            (report / "scope.csv").write_text(
                "id,host,port,protocol\nS-1,192.0.2.0/24,,\n"
            )
        return report

    def finding_chain(self, scan, report):
        return self.pipeline(
            [
                # The report pipeline still consumes lossless Results until
                # step 8.2 writes a shared finding emit.
                [str(BIN / "scanparse"), "results", "--raw", str(scan)],
                [
                    str(BIN / "knowledgebase"), "match", "--key", "nessus.plugin_id",
                    "--type", "report-finding", "--emit", "finding",
                    "--published-only",
                ],
                [str(BIN / "report"), "scope", "match", "--report", str(report)],
                [str(BIN / "report"), "finding", "add", "--report", str(report)],
            ]
        )

    def assert_targets(self, findings, scoped):
        self.assertEqual(len(findings), len(PLUGIN_IDS))
        expected = collections.defaultdict(collections.Counter)
        for plugin, host, port, protocol in EXPECTED:
            expected[str(plugin)][
                (host, port or None, protocol if protocol in ("tcp", "udp") else None)
            ] += 1
        actual = {}
        for finding in findings:
            self.assertEqual(finding["kind"], "finding")
            knowledgebase = finding["x-kb"]
            plugin = knowledgebase["slug"].removeprefix("fixture-")
            self.assertIn(plugin, PLUGIN_IDS)
            self.assertNotIn(plugin, actual)
            self.assertEqual(
                knowledgebase["id"], self.server.entries["nessus.plugin_id"][plugin]["id"]
            )
            actual[plugin] = collections.Counter()
            for target in finding["targets"]:
                if "port" in target:
                    self.assertIsInstance(target["port"], int)
                    self.assertGreater(target["port"], 0)
                if "protocol" in target:
                    self.assertIn(target["protocol"], ["tcp", "udp"])
                if scoped:
                    self.assertEqual(target.get("scope"), "S-1")
                actual[plugin][
                    (target["host"], target.get("port"), target.get("protocol"))
                ] += 1
        self.assertEqual(actual, dict(expected))

    def assert_upstream_problem(self, outputs):
        self.assertGreater(len(outputs[0]), 1, "the truncated scan must yield data first")
        problem = outputs[0][-1]
        self.assertEqual(problem["kind"], "problem")
        self.assertEqual(problem["level"], "error")
        for output in outputs[1:]:
            self.assertTrue(output)
            self.assertEqual(output[-1], problem)
        self.assertEqual(outputs[-1], [problem])

    def test_finding_import_and_atomic_upstream_failure(self):
        report = self.report("findings", scoped=True)
        before = snapshot(report)
        codes, outputs, errors = self.finding_chain(self.truncated, report)
        # scope match is a filter (P3.3): the upstream error passes through
        # without becoming its own result, while the writer is a sink (P3.4)
        # and must still fail without changing anything.
        self.assertEqual(codes, [1, 0, 0, 1], errors)
        self.assert_upstream_problem(outputs)
        problem = outputs[0][-1]
        self.assertEqual(len(outputs[0][:-1]), 14)
        self.assert_targets(outputs[1][:-1], scoped=False)
        self.assertEqual(
            len(outputs[2]), len(outputs[1]), "scope match dropped findings"
        )
        self.assert_targets(outputs[2][:-1], scoped=True)
        self.assertEqual(snapshot(report), before)

        codes, outputs, errors = self.finding_chain(SCAN, report)
        self.assertEqual(codes, [0, 0, 0, 0], errors)
        self.assertEqual(len(outputs[0]), 14)
        self.assertTrue(all(r["kind"] == "nessus-result" for r in outputs[0]))
        self.assert_targets(outputs[1], scoped=False)
        self.assert_targets(outputs[2], scoped=True)
        self.assert_targets(outputs[3], scoped=True)
        scoped_findings = outputs[2]
        stored = self.command(str(BIN / "report"), "finding", "get", "--report", str(report))
        self.assert_targets(stored, scoped=True)
        self.command(str(BIN / "report"), "validate", "--report", str(report))
        assembled = self.command(str(BIN / "report"), "assemble", "--report", str(report))
        self.assertEqual(len(assembled), 1)
        self.assertEqual(assembled[0]["kind"], "report")

        # scope match now passes the findings and the upstream problem on
        # unchanged (P3.3). Also send scoped findings followed by a problem
        # directly to the writer, so its own all-or-nothing rule is exercised
        # without relying on the filter's behaviour.
        payload = "".join(json.dumps(r) + "\n" for r in scoped_findings + [problem])
        for destination in [self.report("writer-empty", scoped=True), report]:
            before_writer = snapshot(destination)
            result = subprocess.run(
                [str(BIN / "report"), "finding", "add", "--report", str(destination)],
                input=payload,
                cwd=self.root,
                env=self.env,
                capture_output=True,
                text=True,
                timeout=60,
            )
            self.assertEqual(result.returncode, 1, result.stderr)
            self.assertEqual(records(result.stdout), [problem])
            self.assertEqual(snapshot(destination), before_writer)

        populated = snapshot(report)
        codes, outputs, errors = self.finding_chain(self.truncated, report)
        self.assertEqual(codes, [1, 0, 0, 1], errors)
        self.assert_upstream_problem(outputs)
        self.assertEqual(snapshot(report), populated)

    def test_scope_import_and_atomic_upstream_failure(self):
        report = self.report("scope")

        def scope_chain(scan):
            return self.pipeline(
                [
                    [str(BIN / "scanparse"), "scope", str(scan)],
                    [str(BIN / "report"), "scope", "add", "--report", str(report)],
                ]
            )

        before = snapshot(report)
        codes, outputs, errors = scope_chain(self.truncated)
        self.assertEqual(codes, [1, 1], errors)
        self.assert_upstream_problem(outputs)
        self.assertEqual(snapshot(report), before)
        codes, outputs, errors = scope_chain(SCAN)
        self.assertEqual(codes, [0, 0], errors)
        hosts = {"192.0.2.10", "192.0.2.20", "192.0.2.30"}
        self.assertTrue(all(r["kind"] == "scope" for r in outputs[0] + outputs[1]))
        self.assertEqual({r["host"] for r in outputs[0]}, hosts)
        self.assertEqual(len(outputs[0]), 3)
        self.assertEqual(len(outputs[1]), 3)
        self.assertEqual({r["host"] for r in outputs[1]}, hosts)
        stored = self.command(str(BIN / "report"), "scope", "get", "--report", str(report))
        self.assertEqual(len(stored), 3)
        self.assertEqual({r["host"] for r in stored}, hosts)

        populated = snapshot(report)
        codes, outputs, errors = scope_chain(self.truncated)
        self.assertEqual(codes, [1, 1], errors)
        self.assert_upstream_problem(outputs)
        self.assertEqual(snapshot(report), populated)


if __name__ == "__main__":
    unittest.main()
