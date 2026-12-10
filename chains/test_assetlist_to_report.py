"""The phase 8 inventory-to-report workflow.

Seed a report scope, import a whole fixture network with scanparse, assess the
imported components with assetcheck, verify them, assess again, turn the
verified inventory into summary rows and knowledgebase table findings, and keep those
tables fresh without touching hand-written text.
"""

import collections
import http.server
import json
import os
from pathlib import Path
import re
import subprocess
import tempfile
import threading
import unittest

try:
    from chains.test_nessus_to_report import (
        BIN,
        KB,
        TOOLS,
        FakeKB,
        records,
        seeded_definitions,
        snapshot,
    )
except ImportError:  # unittest discover -s chains puts chains/ on sys.path
    from test_nessus_to_report import (
        BIN,
        KB,
        TOOLS,
        FakeKB,
        records,
        seeded_definitions,
        snapshot,
    )


SCAN = TOOLS / "scanparse/testdata/scans/assets.nessus"
SCOPE = Path(__file__).resolve().parent / "testdata/assets-scope.csv"
INVALID_SUMMARY = Path(__file__).resolve().parent / "testdata/invalid-summary.jsonl"
AT = "2026-12-09T12:00:00Z"

TITLES = {
    "network-device": "Outdated or unsupported network devices",
    "operating-system": "Outdated or unsupported operating systems",
    "hardware": "Outdated or unsupported hardware",
    "software": "Outdated or unsupported software",
}
FINDING_ORDER = ["network-device", "operating-system", "hardware", "software"]


def finding_entries():
    demo = [
        json.loads(line)
        for line in (KB / "seed/demo.jsonl").read_text().splitlines()
    ]
    entries = {}
    for entry in demo:
        values = entry.get("keys", {}).get("finding")
        if entry["type"] == "report-finding" and values:
            entries[values[0]] = entry
    if set(entries) != set(FINDING_ORDER):
        raise ValueError("the seeded table entries no longer cover four findings")
    return entries


def target_name(target):
    for member in ("hostname", "host", "fqdn", "name", "ip", "address"):
        if target.get(member):
            return target[member]
    if target.get("ips"):
        return target["ips"][0]
    return target.get("asset_id") or target.get("id") or ""


class InventoryReportChain(unittest.TestCase):
    def setUp(self):
        self.tmp = tempfile.TemporaryDirectory(prefix="chainkit-", dir=TOOLS / ".tmp")
        self.addCleanup(self.tmp.cleanup)
        self.root = Path(self.tmp.name)
        self.home = self.root / "home"
        self.home.mkdir()
        self.inventory = self.root / "assetlist.jsonl"

        self.server = http.server.ThreadingHTTPServer(("127.0.0.1", 0), FakeKB)
        self.server.keys, self.server.typ = seeded_definitions()
        self.server.entries = {"finding": finding_entries()}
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

    def stop_server(self):
        self.server.shutdown()
        self.server.server_close()
        self.thread.join()

    def invoke(self, *args, input=None):
        return subprocess.run(
            args,
            input=input,
            cwd=self.root,
            env=self.env,
            capture_output=True,
            text=True,
            timeout=120,
        )

    def command(self, *args):
        result = self.invoke(*args)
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
                final, _ = stage_processes[-1].communicate(timeout=120)
                for process in processes:
                    process.wait(timeout=120)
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

    def import_scan(self):
        self.command(str(BIN / "assetlist"), "--file", str(self.inventory), "init")
        codes, outputs, errors = self.pipeline(
            [
                [str(BIN / "scanparse"), "assets", str(SCAN)],
                [
                    str(BIN / "assetlist"), "--file", str(self.inventory),
                    "import", "--scan", "assets.nessus",
                ],
            ]
        )
        self.assertEqual(codes, [0, 0], errors)
        self.assertEqual(
            {r["kind"] for r in outputs[0]},
            {"host", "service", "component", "problem"},
        )
        problems = [r for r in outputs[1] if r["kind"] == "problem"]
        if len(problems) != 1 or problems[0]["level"] != "warning":
            self.fail(f"the fixture warning did not pass through: {problems}")
        self.assertEqual(
            next(r for r in outputs[1] if r["kind"] != "problem")["kind"],
            "inventory-scan",
        )

    def components(self):
        return records(
            self.invoke(
                str(BIN / "assetlist"), "--file", str(self.inventory),
                "list", "--kind", "inventory-component",
            ).stdout
        )

    def check_once(self):
        codes, outputs, errors = self.pipeline(
            [
                [
                    str(BIN / "assetlist"), "--file", str(self.inventory),
                    "component", "get",
                ],
                [str(BIN / "assetcheck"), "check", "--at", AT],
                [str(BIN / "assetlist"), "--file", str(self.inventory), "import"],
            ]
        )
        self.assertEqual(codes, [0, 0, 0], errors)
        return outputs

    def verify_all(self):
        ids = sorted(r["id"] for r in self.components())
        self.assertTrue(ids)
        self.command(
            str(BIN / "assetlist"), "--file", str(self.inventory),
            "component", "verify", *ids, "--note", "checked the invented device page",
        )
        return ids

    def summary(self):
        result = self.invoke(
            str(BIN / "assetlist"), "--file", str(self.inventory), "summary"
        )
        self.assertEqual(result.returncode, 0, result.stderr)
        return result.stdout

    def table_findings(self):
        codes, outputs, errors = self.pipeline(
            [
                [
                    str(BIN / "assetlist"), "--file", str(self.inventory),
                    "summary",
                ],
                [
                    str(BIN / "knowledgebase"), "match", "--type", "report-finding",
                    "--emit", "table", "--require-all", "--quiet",
                ],
            ]
        )
        self.assertEqual(codes, [0, 0], errors)
        return outputs

    def report(self, name):
        report = self.root / name
        self.command(str(BIN / "report"), "new", str(report))
        (report / "report.yaml").write_text(
            "format: 2\nrequired_sections: [description, remediation]\n"
        )
        (report / "scope.csv").write_bytes(SCOPE.read_bytes())
        return report

    def add_findings(self, report):
        codes, outputs, errors = self.pipeline(
            [
                [
                    str(BIN / "assetlist"), "--file", str(self.inventory),
                    "summary",
                ],
                [
                    str(BIN / "knowledgebase"), "match", "--type", "report-finding",
                    "--emit", "table", "--require-all", "--quiet",
                ],
                [str(BIN / "report"), "scope", "match", "--report", str(report)],
                [str(BIN / "report"), "finding", "add", "--report", str(report)],
            ]
        )
        self.assertEqual(codes, [0, 0, 0, 0], errors)
        self.assertEqual(len(outputs[3]), 4)
        for finding in outputs[3]:
            self.assertEqual(finding["kind"], "finding")
            self.assertIn(finding["title"], TITLES.values())
        self.command(str(BIN / "report"), "validate", "--report", str(report))
        stored = self.command(
            str(BIN / "report"), "finding", "get", "--report", str(report)
        )
        self.assertEqual(len(stored), 4)
        return outputs, stored

    def test_full_workflow_and_each_section_refresh(self):
        self.import_scan()
        ids = sorted(r["id"] for r in self.components())
        self.assertEqual(len(ids), 17)

        first = self.check_once()
        assessments = first[1]
        self.assertEqual(len(assessments), len(ids))
        self.assertEqual(
            [a["subject_id"] for a in assessments], ids
        )
        self.assertTrue(all(a["kind"] == "assetcycle-assessment" for a in assessments))
        imported = first[2]
        self.assertEqual([r["kind"] for r in imported], ["inventory-assessment"] * len(ids))
        self.assertEqual(
            [r["id"] for r in imported],
            [f"AS-{n:03d}" for n in range(1, len(ids) + 1)],
        )

        self.verify_all()
        before_second = self.inventory.read_bytes()
        second = self.check_once()
        self.assertEqual(first[1], second[1], "a check after verify changed its verdict")
        self.assertEqual(second[2], [], "the repeat assessment import added records")
        self.assertEqual(self.inventory.read_bytes(), before_second)

        one = self.summary()
        two = self.summary()
        self.assertEqual(one, two, "two summaries of one inventory differ")
        rows = records(one)
        self.assertEqual(len(rows), 17)
        self.assertEqual(rows, records(two))
        self.assertTrue(all(r["kind"] == "inventory-summary" for r in rows))
        self.assertTrue(all(re.fullmatch(r"SUM-[0-9a-f]{16}", r["id"]) for r in rows))
        self.assertTrue(all(r["assessment_status"] == "current" for r in rows))
        self.assertTrue(all(r["verified"] is True for r in rows))
        counts = collections.Counter(r["finding"] for r in rows)
        self.assertEqual(
            counts,
            {"network-device": 1, "operating-system": 3, "hardware": 2, "software": 11},
        )
        order = [FINDING_ORDER.index(r["finding"]) for r in rows]
        self.assertEqual(order, sorted(order), "summary rows are not in finding order")
        self.assertEqual(len({r["id"] for r in rows}), len(rows), "row IDs repeat")
        for row in rows:
            self.assertTrue(row["targets"], f"{row['product']} has no targets")
            self.assertTrue(
                all(t.get("asset_id") and t.get("id") for t in row["targets"])
            )

        tables = self.table_findings()
        findings = tables[1]
        self.assertEqual(len(findings), 4)
        by_title = {f["title"]: f for f in findings}
        self.assertEqual(set(by_title), set(TITLES.values()))
        rows_by_finding = collections.defaultdict(list)
        for row in rows:
            rows_by_finding[row["finding"]].append(row)
        for finding, title in TITLES.items():
            section = by_title[title]["sections"]["Outdated and unsupported"]
            self.assertTrue(
                section.startswith(
                    "| Software | Version | CVEs | Unsupported | EoL Date | Affected assets |\n"
                    "| --- | --- | --- | --- | --- | --- |"
                )
            )
            body = section.splitlines()[2:]
            self.assertEqual(len(body), len(rows_by_finding[finding]))
            for row, line in zip(rows_by_finding[finding], body):
                self.assertIn(f"| {row['product']} |", line)
                for target in row["targets"]:
                    self.assertIn(target_name(target), line)

        report = self.report("report")
        outputs, stored = self.add_findings(report)
        tables_by_title = {
            f["title"]: f["sections"]["Outdated and unsupported"]
            for f in outputs[1]
        }
        hand = {
            "description": "Hand-written description kept by a table refresh.",
            "remediation": "Hand-written remediation kept by a table refresh.",
        }
        for finding in stored:
            for member, text in hand.items():
                self.command(
                    str(BIN / "report"), "finding", "set", "--report", str(report),
                    finding["id"], member, text,
                )
            result = self.invoke(
                str(BIN / "report"), "finding", "set", "--report", str(report),
                finding["id"], "sections.Outdated and unsupported",
                input="| an old table |\n| --- |\n| stale |",
            )
            self.assertEqual(result.returncode, 0, result.stderr)

        findings_dir = report / "findings"
        before = snapshot(findings_dir)
        for finding in stored:
            title = finding["title"]
            table = tables_by_title[title]
            target = Path(finding["path"]).name
            self.assertIn(target, before)
            result = self.invoke(
                str(BIN / "report"), "finding", "set", "--report", str(report),
                finding["id"], "sections.Outdated and unsupported",
                input=table,
            )
            self.assertEqual(result.returncode, 0, result.stderr)
            self.assertNotIn("problem", {r["kind"] for r in records(result.stdout)})
            after = snapshot(findings_dir)
            changed = sorted(
                name
                for name in set(before) | set(after)
                if before.get(name) != after.get(name)
            )
            self.assertEqual(changed, [target], f"{title} changed more than its table section")
            text = (findings_dir / target).read_text()
            for value in hand.values():
                self.assertIn(value, text)
            self.assertNotIn("an old table", text, f"{title} kept its old table")
            current = next(
                r for r in self.command(
                    str(BIN / "report"), "finding", "get", "--report", str(report)
                )
                if r["id"] == finding["id"]
            )
            self.assertEqual(
                current["sections"]["Outdated and unsupported"].strip(),
                table.strip(),
                f"{title} did not get the emitted table",
            )
            result = self.invoke(
                str(BIN / "report"), "finding", "set", "--report", str(report),
                finding["id"], "sections.Outdated and unsupported",
                input=table,
            )
            self.assertEqual(result.returncode, 0, result.stderr)
            self.assertEqual(snapshot(findings_dir), after, f"{title} is not refresh-stable")
            before = after
        self.command(str(BIN / "report"), "validate", "--report", str(report))

    def test_invalid_summary_leaves_the_report_unchanged(self):
        self.import_scan()
        self.check_once()
        self.verify_all()
        before_check = self.inventory.read_bytes()
        self.check_once()
        self.assertEqual(self.inventory.read_bytes(), before_check)
        report = self.report("report")
        self.add_findings(report)
        before = snapshot(report)

        codes, outputs, errors = self.pipeline(
            [
                ["cat", str(INVALID_SUMMARY)],
                [
                    str(BIN / "knowledgebase"), "match", "--type", "report-finding",
                    "--emit", "table", "--require-all",
                ],
                [str(BIN / "report"), "scope", "match", "--report", str(report)],
                [str(BIN / "report"), "finding", "add", "--report", str(report)],
            ]
        )
        self.assertEqual(codes, [0, 1, 0, 1], errors)
        self.assertEqual(
            [r["kind"] for r in outputs[1]], ["problem"],
            "an unknown finding produced a table finding",
        )
        self.assertEqual(outputs[3], outputs[2], "the writer changed its input")
        self.assertEqual(snapshot(report), before)

        broken = self.root / "broken-assetlist.jsonl"
        broken.write_bytes(self.inventory.read_bytes() + b"not a record\n")
        codes, outputs, errors = self.pipeline(
            [
                [
                    str(BIN / "assetlist"), "--file", str(broken), "summary",
                ],
                [
                    str(BIN / "knowledgebase"), "match", "--type", "report-finding",
                    "--emit", "table", "--require-all",
                ],
                [str(BIN / "report"), "scope", "match", "--report", str(report)],
                [str(BIN / "report"), "finding", "add", "--report", str(report)],
            ]
        )
        self.assertEqual(codes, [1, 0, 0, 1], errors)
        self.assertEqual(outputs[0][-1]["kind"], "problem")
        self.assertEqual(outputs[1], outputs[0], "knowledgebase did not pass the summary problem on")
        self.assertEqual(snapshot(report), before)


if __name__ == "__main__":
    unittest.main()
