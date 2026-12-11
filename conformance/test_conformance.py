"""Tests for the conformance runner, using a deliberately conformant tool.

`testdata/fake` keeps every rule the runner checks, so the reference run must
pass. A test copies it and names the promises to break in a `fake.break` file
beside the copy, then expects the runner to fail and to name the rule. The
cases are those listed in the review's A2, under the rule numbers in
docs/protocol.md and docs/style.md.
"""

import contextlib
import io
import json
from pathlib import Path
import shutil
import tempfile
import unittest
from unittest import mock

import conformance

TESTDATA = Path(__file__).resolve().parent / "testdata"
SPEC = TESTDATA / "spec.json"


class Fixture(unittest.TestCase):
    """Shared helpers: a copy of the fake tool and the fixture spec."""

    maxDiff = None

    def box(self, *breaks):
        tmp = tempfile.TemporaryDirectory(prefix="chainkit-fake-")
        self.addCleanup(tmp.cleanup)
        tool = Path(tmp.name) / "fake"
        shutil.copy(TESTDATA / "fake", tool)
        if breaks:
            tool.with_name("fake.break").write_text(",".join(breaks))
        return conformance.Sandbox(str(tool))

    def case(self, name):
        spec = conformance.load_spec(SPEC)
        for case in spec["streams"] + spec["sources"]:
            if case["name"] == name:
                return case
        raise KeyError(name)

    def small_stream(self, size=64 * 1024):
        """Keep the 16 MiB rule, but prove it with less data."""
        original = conformance.LARGE
        conformance.LARGE = size
        self.addCleanup(setattr, conformance, "LARGE", original)

    def rules(self, results):
        return sorted({item.split(" ", 1)[0] for item in results.failed})

    def assert_rules(self, results, *rules):
        self.assertEqual(self.rules(results), sorted(rules), results.failed)

    def stream(self, name, *breaks):
        self.small_stream()
        results = conformance.Results()
        conformance.check_stream(self.box(*breaks), results, self.case(name))
        return results

    def source(self, *breaks):
        results = conformance.Results()
        conformance.check_source(self.box(*breaks), results, self.case("read"))
        return results

    def metadata(self, *breaks):
        results = conformance.Results()
        conformance.metadata(self.box(*breaks), results)
        return results


class MetadataTests(Fixture):
    """--describe, help --json, version --json and extension dispatch."""

    def test_the_reference_tool_passes_metadata_including_schemas(self):
        results = self.metadata()
        self.assertEqual(results.failed, [])
        output = io.StringIO()
        self.assertEqual(results.report(output), 0)
        self.assertEqual(results.blocked, [])
        self.assertIn("S2.15 command schema", results.passed)
        self.assertIn("S2.16 version schema", results.passed)

    def test_metadata_schema_and_advertisement_failures_are_named(self):
        self.assert_rules(self.metadata("command-schema"), "S2.15")
        self.assert_rules(self.metadata("version-schema"), "S2.16")
        missing = self.metadata("version-missing-kind")
        self.assert_rules(missing, "S2.16")
        self.assertTrue(any("x-fake-item" in item for item in missing.failed))
        invalid_range = self.metadata("compat-range")
        self.assert_rules(invalid_range, "S2.15")
        self.assertTrue(any("min exceeds max" in item for item in invalid_range.failed))

    def test_extension_output_does_not_belong_in_the_host_advertisement(self):
        self.assertEqual(self.metadata("extension-output").failed, [])

    def test_only_report_advertises_format(self):
        self.assert_rules(self.metadata("version-format"), "S2.16")
        self.assertTrue(any("only report" in item
                            for item in self.metadata("version-format").failed))

    def test_report_must_advertise_its_format(self):
        results = conformance.Results()
        conformance.metadata(self.box(), results, report_format=True)
        self.assert_rules(results, "S2.16")
        self.assertTrue(any("report must advertise" in item
                            for item in results.failed))

    def test_missing_schema_is_reported_as_blocked(self):
        results = conformance.Results()
        with mock.patch("pathlib.Path.read_text", side_effect=FileNotFoundError("missing")):
            conformance.schema_check(results, "S2.15", "command", [{}])
        self.assertEqual(results.failed, [])
        self.assertEqual(len(results.blocked), 1)
        self.assertIn("S2.15 command schema", results.blocked[0])

    def test_describe_is_checked_for_the_tool_and_every_listed_command(self):
        results = self.metadata()
        described = {item.split(" ", 2)[1] for item in results.passed
                     if item.startswith("P5.2 ")}
        self.assertEqual(described,
                         {"(tool)", "filter", "fold", "store", "dump", "read"})

    def test_an_empty_summary_fails_both_describe_and_the_listing(self):
        self.assert_rules(self.metadata("describe-summary"), "P5.2", "S2.15")

    def test_unknown_roles_fail(self):  # ER finding 10
        results = self.metadata("describe-roles")
        self.assert_rules(results, "P5.4", "S2.15")
        self.assertTrue(any("writer" in item for item in results.failed))

    def test_an_extension_source_is_not_called_a_plugin(self):  # ER finding 10
        self.assert_rules(self.metadata("command-source"), "P5.6", "S2.15")

    def test_a_format_name_must_be_lowercase_and_a_kind_list_must_hold_names(self):
        self.assert_rules(self.metadata("describe-format"), "P5.3", "S2.15")
        self.assert_rules(self.metadata("describe-emits"), "P5.5", "S2.15")

    def test_help_and_version_must_be_records(self):  # ER findings 8 and 10
        self.assert_rules(self.metadata("help-json"), "S2.15")
        self.assert_rules(self.metadata("version-record"), "S2.16")

    def test_an_extension_receives_its_own_version_flag(self):
        results = self.metadata("extension-version")
        self.assert_rules(results, "S6.4")
        self.assertTrue(any("not forwarded" in item for item in results.failed))

    def test_describe_does_not_wait_for_stdin_or_write_files(self):
        results = conformance.Results()
        conformance.describe(self.box("describe-stdin", "describe-write"),
                             results, ["filter"])
        self.assert_rules(results, "P5.1")
        self.assertTrue(any("timed out True" in item for item in results.failed))
        self.assertTrue(any("side effects" in item for item in results.failed))

    def test_an_extension_interface_checks_identity_without_help(self):
        results = conformance.Results()
        descriptions = conformance.metadata(
            self.box(), results, interface="extension",
            version_args=["--version"])
        self.assertEqual(results.failed, [])
        self.assertEqual(descriptions, {})
        self.assertIn("S2.16 (tool) --version matches --describe", results.passed)

    def test_an_extension_version_mismatch_fails(self):
        results = conformance.Results()
        conformance.metadata(
            self.box("describe-version"), results, interface="extension",
            version_args=["--version"])
        self.assert_rules(results, "S2.16")
        self.assertTrue(any("--version matches" in item for item in results.failed))

    def test_describe_must_answer_within_two_seconds(self):
        results = conformance.Results()
        conformance.describe(self.box("describe-slow"), results, ["filter"])
        self.assert_rules(results, "P5.1")

    def test_rejects_partial_or_multiple_json_lines(self):
        for data in (b'{"a":1}', b'{"a":1}\n\n', b'[]\n'):
            with self.subTest(data=data), self.assertRaises(ValueError):
                conformance.json_lines(data)
        self.assertEqual(conformance.json_lines(b'{"a":1}\n'), [{"a": 1}])


class StreamTests(Fixture):
    """The cases for a command that reads records, filter and sink alike."""

    def test_the_reference_filter_and_sink_pass_every_case(self):
        for name in ("filter", "store"):
            with self.subTest(case=name):
                results = self.stream(name)
                self.assertEqual(results.failed, [])
                self.assertEqual(results.blocked, [])

    def test_an_upstream_problem_must_come_out_unchanged(self):  # findings 3, 4
        for name in ("filter", "store"):
            with self.subTest(case=name):
                results = self.stream(name, "upstream-problem")
                self.assertIn("P3.3", self.rules(results))

    def test_a_filter_exits_by_its_own_result(self):  # D4
        results = self.stream("filter", "upstream-exit")
        self.assert_rules(results, "P3.3")
        self.assertTrue(any("want 0" in item for item in results.failed))

    def test_a_sink_given_an_error_changes_nothing(self):
        results = self.stream("store", "upstream-write")
        self.assert_rules(results, "P3.4")
        self.assertEqual(len(results.failed), 2, results.failed)

    def test_a_truncated_record_is_reported_on_both_streams(self):  # finding 2
        for name in ("filter", "store"):
            with self.subTest(case=name):
                self.assertIn("P1.6", self.rules(self.stream(name, "truncated-problem")))
                self.assertIn("P3.2", self.rules(self.stream(name, "truncated-stderr")))

    def test_a_grouping_command_keeps_its_good_records(self):
        """A command that holds records must not be judged one record in, one out."""
        results = self.stream("fold")
        self.assertEqual(results.failed, [])
        self.assertEqual(results.blocked, [])
        results = self.stream("fold", "truncated-continue")
        self.assertIn("P1.6", self.rules(results))
        self.assertTrue(any("good records" in item for item in results.failed))

    def test_a_truncated_record_makes_the_exit_code_one(self):
        results = self.stream("filter", "truncated-exit")
        self.assert_rules(results, "P1.6")
        self.assertTrue(any("want 1" in item for item in results.failed))

    def test_a_reader_that_stops_at_a_bad_line_is_caught(self):
        for name in ("filter", "store"):
            with self.subTest(case=name):
                results = self.stream(name, "truncated-continue")
                self.assertEqual(self.rules(results), ["P1.6", "P3.2"], results.failed)

    def test_a_whole_stream_limit_is_a_failure(self):  # finding 5
        for name in ("filter", "store"):
            with self.subTest(case=name):
                self.assert_rules(self.stream(name, "stream-limit"), "P1.7")

    def test_a_nested_unknown_member_must_survive(self):  # finding 1
        results = self.stream("filter", "nested")
        self.assert_rules(results, "P1.4")
        self.assertTrue(any("nested member lost" in item for item in results.failed))

    def test_an_unhandled_kind_passes_through_byte_for_byte(self):
        self.assert_rules(self.stream("filter", "passthrough"), "P2.7")

    def test_the_stream_limit_case_really_sends_more_than_16_mib(self):
        sent = []
        box = self.box()
        original = box.run

        def record_input(args, stdin=b"", **kwargs):
            sent.append(len(stdin))
            return original(args, stdin=stdin, **kwargs)

        box.run = record_input
        conformance.check_stream(box, conformance.Results(), self.case("filter"))
        self.assertGreater(max(sent), 16 * 1024 * 1024)


class SourceTests(Fixture):
    """A command that reads a raw format, given a truncated file."""

    def test_the_reference_source_passes(self):
        results = self.source()
        self.assertEqual(results.failed, [])
        self.assertEqual(results.blocked, [])

    def test_truncated_input_is_reported_on_both_streams_and_exits_one(self):
        self.assert_rules(self.source("source-problem"), "P3.2")
        self.assert_rules(self.source("source-stderr"), "P3.2")
        self.assert_rules(self.source("source-exit"), "P4.1")

    def test_the_input_is_planted_as_a_file_when_the_case_names_one(self):
        case = self.case("read")
        self.assertEqual(case["file"], "source.txt")
        self.assertTrue(case["_stdin"].endswith(b"end\n"))
        self.assertFalse(case["_truncated"].endswith(b"end\n"))


class BlockedTests(Fixture):
    """What cannot be judged is blocked, never quietly passed."""

    def test_without_a_spec_the_fixture_cases_are_blocked(self):
        results = conformance.Results()
        conformance.fixtures(self.box(), results, None, {})
        self.assertEqual(results.failed, [])
        self.assertEqual(len(results.blocked), 3)
        self.assertTrue(all("--spec" in item for item in results.blocked))

    def test_a_record_reader_with_no_case_is_blocked(self):
        spec = conformance.load_spec(SPEC)
        spec["streams"] = []
        results = conformance.Results()
        conformance.fixtures(self.box(), results, spec,
                             {"filter": {"input": "records"}})
        self.assertEqual(results.failed, [])
        self.assertTrue(any("filter: record reader has no fixture case" in item
                            for item in results.blocked))

    def test_a_good_fixture_that_fails_blocks_instead_of_failing(self):
        case = self.case("filter")
        case["args"] = ["filter", "--no-such-flag"]
        results = conformance.Results()
        conformance.check_stream(self.box(), results, case)
        self.assertEqual(results.failed, [])
        self.assertTrue(any("stream checks are inconclusive" in item
                            for item in results.blocked))

    def test_a_sink_whose_fixture_changes_nothing_blocks(self):
        case = self.case("store")
        case["args"] = ["filter"]  # a filter changes no files
        results = conformance.Results()
        conformance.check_stream(self.box(), results, case)
        self.assertEqual(results.failed, [])
        self.assertTrue(any("cannot prove atomicity" in item
                            for item in results.blocked))


class SpecTests(unittest.TestCase):
    """The fixture spec is checked before anything is run."""

    RECORDS = b'{"kind":"x-fake-item","id":"one"}\n'

    def load(self, spec, **files):
        tmp = tempfile.TemporaryDirectory(prefix="chainkit-spec-")
        self.addCleanup(tmp.cleanup)
        root = Path(tmp.name)
        files.setdefault("records.jsonl", self.RECORDS)
        files.setdefault("large.jsonl", self.RECORDS)
        files.setdefault("source.txt", b"item a\nend\n")
        for name, data in files.items():
            (root / name).write_bytes(data)
        path = root / "spec.json"
        path.write_text(json.dumps(spec))
        return conformance.load_spec(path)

    def stream(self, **members):
        case = {"name": "filter", "role": "filter", "args": ["filter"],
                "stdin": "records.jsonl", "large": "large.jsonl"}
        case.update(members)
        return {"streams": [case]}

    def source(self, **members):
        case = {"name": "read", "args": ["read", "-"], "stdin": "source.txt",
                "truncate": 4}
        case.update(members)
        return {"sources": [case]}

    def test_the_repository_spec_loads(self):
        spec = conformance.load_spec(SPEC)
        self.assertEqual([case["name"] for case in spec["streams"]],
                         ["filter", "fold", "store"])
        self.assertEqual(spec["sources"][0]["_stdin"], b"item a\nitem b\nend\n")

    def test_truncate_cuts_the_good_input(self):
        spec = self.load(self.source())
        self.assertEqual(spec["sources"][0]["_truncated"], b"item a\n")

    def test_report_format_must_be_a_boolean(self):
        with self.assertRaises(ValueError):
            self.load({"report_format": "yes"})

    def test_bad_cases_are_refused(self):
        bad = {
            "no name": self.stream(name=""),
            "no args": self.stream(args="filter"),
            "unknown role": self.stream(role="writer"),
            "no stdin": {"streams": [{"name": "x", "role": "filter",
                                      "args": ["filter"]}]},
            "stdin without LF": self.stream(stdin="part.jsonl"),
            "stdin not records": self.stream(stdin="source.txt"),
            "large is two lines": self.stream(large="records.jsonl"),
            "large not a record": self.stream(large="source.txt"),
            "bad readback": self.stream(readback="dump"),
            "bad env": self.stream(env={"A": 1}),
            "missing fixture": self.stream(fixture="nowhere"),
            "sink without readback": self.stream(role="sink",
                                                 nested="records.jsonl"),
            "no truncation": {"sources": [{"name": "read", "args": ["read", "-"],
                                           "stdin": "source.txt"}]},
            "truncate too large": self.source(truncate=999),
            "truncate zero": self.source(truncate=0),
            "truncate not a number": self.source(truncate=True),
            "absolute file": self.source(file="/etc/passwd"),
            "escaping file": self.source(file="../escape.txt"),
            "file not in args": self.source(file="source.txt"),
        }
        for why, spec in bad.items():
            with self.subTest(why=why), self.assertRaises((ValueError, TypeError)):
                self.load(spec, **{"part.jsonl": b'{"kind":"x"}',
                                   "records.jsonl": self.RECORDS * 2})

    def test_a_source_file_is_planted_where_the_args_name_it(self):
        spec = self.load(self.source(file="source.txt",
                                     args=["read", "$WORK/source.txt"]))
        self.assertEqual(spec["sources"][0]["file"], "source.txt")


class RunnerTests(Fixture):
    """The program as a whole, and its exit codes."""

    def main(self, *breaks, spec=SPEC):
        box = self.box(*breaks)
        output = io.StringIO()
        with contextlib.redirect_stdout(output):
            code = conformance.main([box.tool, "--spec", str(spec)])
        return code, output.getvalue()

    def test_the_reference_tool_passes_every_case(self):
        code, output = self.main()
        self.assertNotIn("FAIL", output)
        self.assertIn("0 failed", output)
        self.assertNotIn("BLOCKED", output)
        self.assertEqual(code, 0, output)

    def test_a_broken_tool_exits_one_and_names_its_rules(self):
        self.small_stream()
        code, output = self.main("nested", "upstream-problem", "command-source")
        self.assertEqual(code, 1)
        for rule in ("P1.4 filter nested", "P3.3 filter upstream",
                     "P5.6 help --json filter source"):
            self.assertIn("FAIL    " + rule, output)

    def test_verbose_lists_the_rules_that_passed(self):
        output = io.StringIO()
        results = conformance.Results()
        results.check("P1.1", "a case", True, "")
        self.assertEqual(results.report(output, verbose=True), 0)
        self.assertIn("ok      P1.1 a case", output.getvalue())

    def test_allow_blocked_keeps_blocked_visible_but_exits_zero(self):
        results = conformance.Results()
        results.block("P3.3", "a case", "not checked")
        self.assertEqual(results.report(io.StringIO()), 3)
        output = io.StringIO()
        self.assertEqual(results.report(output, allow_blocked=True), 0)
        self.assertIn("BLOCKED P3.3 a case", output.getvalue())

    def test_a_missing_tool_or_a_bad_spec_is_a_usage_error(self):
        bad = [["no-such-tool-for-conformance"],
               [str(TESTDATA / "fake"), "--spec", str(TESTDATA / "fake")]]
        for argv in bad:
            with self.subTest(argv=argv), self.assertRaises(SystemExit) as caught:
                with contextlib.redirect_stderr(io.StringIO()):
                    conformance.main(argv)
            self.assertEqual(caught.exception.code, 2)


if __name__ == "__main__":
    unittest.main()
