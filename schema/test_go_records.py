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


if __name__ == "__main__":
    unittest.main()
