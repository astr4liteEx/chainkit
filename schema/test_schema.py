"""Validate the shared schemas and representative v1 records, offline."""

import copy
import json
from pathlib import Path
import unittest

from jsonschema import Draft202012Validator


ROOT = Path(__file__).resolve().parent
KINDS = ("problem", "command", "version",
         "observation", "host", "service", "component")
SHARED_KINDS = ("observation", "host", "service", "component")
ROLES = ("source", "filter", "converter", "checker", "sink", "renderer")
PROBLEM = {
    "kind": "problem", "rule": "input", "level": "error",
    "message": "bad input", "command": "example",
}
COMMAND = {
    "kind": "command", "name": "read", "source": "builtin",
    "summary": "Read records",
}
VERSION = {
    "kind": "version", "version": "dev",
    "schema_versions": {"version": 1, "command": 1, "problem": 1, "item": 3},
}
OBSERVATION = {
    "kind": "observation", "scanner": "nessus", "check_id": "1",
    "title": "t", "target": {"host": "h"},
}
HOST = {"kind": "host", "hostname": "h"}
SERVICE = {"kind": "service", "hostname": "h", "port": 1, "protocol": "tcp"}
COMPONENT = {"kind": "component", "type": "software", "hostname": "h", "product": "p"}


class SharedSchemas(unittest.TestCase):
    @classmethod
    def setUpClass(cls):
        cls.schemas = {}
        for kind in KINDS:
            schema = json.loads((ROOT / f"{kind}.schema.json").read_text())
            Draft202012Validator.check_schema(schema)
            cls.schemas[kind] = schema

    def valid(self, kind, record):
        errors = list(Draft202012Validator(self.schemas[kind]).iter_errors(record))
        self.assertEqual(errors, [], [str(error) for error in errors])

    def invalid(self, kind, record):
        self.assertFalse(Draft202012Validator(self.schemas[kind]).is_valid(record),
                         f"unexpectedly valid {kind}: {record!r}")

    def test_ids_and_draft_belong_to_chainkit(self):
        for kind, schema in self.schemas.items():
            with self.subTest(kind=kind):
                self.assertEqual(schema["$schema"], "https://json-schema.org/draft/2020-12/schema")
                self.assertEqual(schema["$id"],
                                 f"https://github.com/astr4liteEx/chainkit/schema/{kind}.schema.json")
                self.assertTrue(schema["additionalProperties"])

    def test_every_kind_accepts_the_v1_default_and_unknown_members(self):
        originals = {
            "problem": PROBLEM, "command": COMMAND, "version": VERSION,
            "observation": OBSERVATION, "host": HOST,
            "service": SERVICE, "component": COMPONENT,
        }
        for kind in KINDS:
            with self.subTest(kind=kind):
                record = copy.deepcopy(originals[kind])
                record["x-example"] = {"nested": [1, {"keep": True}]}
                self.valid(kind, record)
                record["schema_version"] = 1
                self.valid(kind, record)
                for unknown in (0, 2, 3, "1", None, True):
                    record["schema_version"] = unknown
                    self.invalid(kind, record)

    def test_problem_needs_the_originating_tool_but_not_a_path(self):
        self.valid("problem", PROBLEM)
        detailed = dict(PROBLEM, path="-", line=1, column=2, end_column=3,
                        level="warning", suggestions=["replacement"], rev="abc")
        self.valid("problem", detailed)
        for field in ("kind", "rule", "level", "message", "command"):
            with self.subTest(missing=field):
                record = dict(PROBLEM)
                del record[field]
                self.invalid("problem", record)
        self.invalid("problem", dict(PROBLEM, level="info"))
        self.invalid("problem", dict(PROBLEM, line=0))
        self.invalid("problem", dict(PROBLEM, command=" "))

    def test_command_accepts_all_six_roles_and_both_sources(self):
        for source in ("builtin", "extension"):
            self.valid("command", dict(COMMAND, source=source, roles=list(ROLES),
                                       reads=["thing"], emits=["thing", "problem"],
                                       input="jsonl/nuclei", output="records"))
        for source in ("plugin", "writer", ""):
            self.invalid("command", dict(COMMAND, source=source))
        for roles in (["writer"], ["filter", "filter"], ["filter", 1]):
            self.invalid("command", dict(COMMAND, roles=roles))
        self.invalid("command", dict(COMMAND, reads=[""]))
        self.invalid("command", dict(COMMAND, input="XML/Nessus"))

    def test_extension_description_and_schema_declarations(self):
        record = dict(COMMAND, source="extension", requires={
            "schema_versions": {"finding": {"min": 3, "max": 4}, "problem": {}},
            "format": {"min": 2}, "x-extra": True,
        }, schemas={
            "finding": {"x-example": {"type": "string"}},
            "page": {"x-example": True}, "scope": {"x-example": False},
            "config": {"type": "object"}, "kinds": {"x-example-item": True},
        })
        self.valid("command", record)
        description = {
            "$schema": self.schemas["command"]["$schema"],
            "$defs": self.schemas["command"]["$defs"],
            "$ref": "#/$defs/description",
        }
        validator = Draft202012Validator(description)
        self.assertTrue(validator.is_valid({
            "summary": "Read items", "reads": ["item"], "emits": ["problem"],
            "roles": ["converter"], "requires": record["requires"],
        }))
        self.assertFalse(validator.is_valid({"summary": "Read items", "roles": ["writer"]}))

    def test_legacy_and_invalid_compatibility_requirements_are_rejected(self):
        for requires in (
            {"schema_version": {"min": 3}},
            {"schema_versions": {"finding": {"min": 0}}},
            {"schema_versions": {"finding": {"max": "3"}}},
            {"schema_versions": {"finding": 3}},
            {"schema_versions": {"": {"min": 1}}},
            {"format": {"min": -1}},
        ):
            with self.subTest(requires=requires):
                self.invalid("command", dict(COMMAND, requires=requires))

    def test_version_advertisement_is_distinct_and_format_is_optional(self):
        self.valid("version", VERSION)
        self.valid("version", dict(VERSION, format=2, schema_version=1))
        for change in (
            {"schema_versions": {}},
            {"schema_versions": {"version": 2}},
            {"schema_versions": {"version": 1, "finding": 0}},
            {"schema_versions": {"version": 1, "finding": True}},
            {"schema_versions": {"version": 1, "finding": "3"}},
            {"schema_versions": {"version": 1, "": 3}},
            {"schema_versions": 3},
            {"format": 0},
        ):
            with self.subTest(change=change):
                self.invalid("version", dict(VERSION, **change))
        legacy = {"kind": "version", "version": "dev", "schema_version": 3, "format": 2}
        self.invalid("version", legacy)

    def test_every_kind_has_shared_valid_and_invalid_cases(self):
        for kind in SHARED_KINDS:
            for group in ("valid", "invalid"):
                with self.subTest(kind=kind, group=group):
                    paths = sorted((ROOT / "testdata" / kind / group).glob("*.json"))
                    self.assertTrue(paths, f"no {group} examples for {kind}")

    def test_shared_valid_cases(self):
        for kind in SHARED_KINDS:
            for path in sorted((ROOT / "testdata" / kind / "valid").glob("*.json")):
                with self.subTest(case=str(path.relative_to(ROOT))):
                    self.valid(kind, json.loads(path.read_text()))

    def test_shared_invalid_cases(self):
        for kind in SHARED_KINDS:
            for path in sorted((ROOT / "testdata" / kind / "invalid").glob("*.json")):
                with self.subTest(case=str(path.relative_to(ROOT))):
                    self.invalid(kind, json.loads(path.read_text()))


if __name__ == "__main__":
    unittest.main()
