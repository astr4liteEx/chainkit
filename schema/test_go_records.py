"""Check the Go record emitter's actual output against the shared schemas."""

import json
from pathlib import Path
import subprocess
import unittest

from jsonschema import Draft202012Validator


ROOT = Path(__file__).resolve().parent.parent


class GoRecordsMatchSchemas(unittest.TestCase):
    def test_emitted_shared_records(self):
        result = subprocess.run(
            ["go", "run", "./record/testdata/schema-records"],
            cwd=ROOT, text=True, capture_output=True, timeout=180, check=True,
        )
        records = [json.loads(line) for line in result.stdout.splitlines()]
        self.assertEqual([r["kind"] for r in records], ["problem", "command", "version"])
        for record in records:
            with self.subTest(kind=record["kind"]):
                schema_path = ROOT / "schema" / f"{record['kind']}.schema.json"
                schema = json.loads(schema_path.read_text())
                errors = list(Draft202012Validator(schema).iter_errors(record))
                self.assertEqual(errors, [], [str(error) for error in errors])

    def test_go_types_load_every_valid_fixture(self):
        result = subprocess.run(
            ["go", "run", "./record/testdata/schema-fixtures",
             "-dir", "schema/testdata"],
            cwd=ROOT, text=True, capture_output=True, timeout=180, check=True,
        )
        loaded = [json.loads(line) for line in result.stdout.splitlines()]
        self.assertTrue(loaded, "the Go fixture loader emitted nothing")
        kinds = set()
        for entry in loaded:
            record = entry["record"]
            path = Path(entry["file"])
            with self.subTest(case=str(path)):
                fixture = json.loads((ROOT / path).read_text())
                kinds.add(record["kind"])
                self.assertEqual(record["kind"], fixture["kind"])
                self.assertEqual(record["schema_version"], 1)
                schema_path = ROOT / "schema" / f"{record['kind']}.schema.json"
                schema = json.loads(schema_path.read_text())
                errors = list(Draft202012Validator(schema).iter_errors(record))
                self.assertEqual(errors, [], [str(error) for error in errors])
                for key, value in fixture.items():
                    self.assertEqual(record.get(key), value, f"member {key} changed")
        self.assertEqual(kinds, {"observation", "host", "service", "component"})


if __name__ == "__main__":
    unittest.main()
