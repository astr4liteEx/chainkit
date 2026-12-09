"""Tests for the conformance runner, using invented standalone tools."""

import io
from pathlib import Path
import tempfile
import unittest

import conformance


FAKE = """#!/usr/bin/python3
import json
import sys
args = sys.argv[1:]
if args == ['--describe'] or args == ['filter', '--describe']:
    print(json.dumps({'summary': 'A fake command'}))
elif args == ['help', '--json']:
    print(json.dumps({'kind': 'command', 'name': 'filter'}))
elif args == ['version', '--json']:
    print(json.dumps({'kind': 'version'}))
elif args == ['conformance-probe', '--version']:
    print('conformance-extension-version')
else:
    sys.exit(2)
"""


class MetadataTests(unittest.TestCase):
    def setUp(self):
        self.tmp = tempfile.TemporaryDirectory()
        self.addCleanup(self.tmp.cleanup)
        self.tool = Path(self.tmp.name) / "fake"
        self.tool.write_text(FAKE)
        self.tool.chmod(0o755)

    def run_metadata(self):
        result = conformance.Results()
        conformance.metadata(conformance.Sandbox(str(self.tool)), result)
        return result

    def test_metadata_accepts_reference_but_schemas_are_explicitly_blocked(self):
        result = self.run_metadata()
        self.assertEqual(result.failed, [])
        self.assertEqual(len(result.blocked), 2)
        output = io.StringIO()
        self.assertEqual(result.report(output), 3)
        self.assertIn("BLOCKED S2.16 version schema", output.getvalue())

    def test_failures_name_rules(self):
        self.tool.write_text(FAKE.replace(
            "print('conformance-extension-version')", "print('wrong version')"
        ).replace("'summary': 'A fake command'", "'summary': ''"))
        result = self.run_metadata()
        self.assertTrue(any(item.startswith("S6.4 ") for item in result.failed))
        self.assertTrue(any(item.startswith("P5.2 ") for item in result.failed))
        self.assertEqual(result.report(io.StringIO()), 1)

    def test_describe_does_not_wait_for_stdin_or_write_files(self):
        self.tool.write_text(FAKE.replace(
            "print(json.dumps({'summary': 'A fake command'}))",
            "open('side-effect', 'w').write('x'); sys.stdin.read()",
        ))
        result = conformance.Results()
        conformance.describe(conformance.Sandbox(str(self.tool)), result, [])
        self.assertTrue(any("timed out True" in item for item in result.failed))
        self.assertTrue(any("side effects" in item for item in result.failed))

    def test_rejects_partial_or_multiple_json_lines(self):
        for data in (b'{"a":1}', b'{"a":1}\n\n', b'[]\n'):
            with self.subTest(data=data), self.assertRaises(ValueError):
                conformance.json_lines(data)
        self.assertEqual(conformance.json_lines(b'{"a":1}\n'), [{"a": 1}])


if __name__ == "__main__":
    unittest.main()
