"""Generate a tool from template/ and hold it to the conformance runner.

This is the step-3.8 promise: a newly generated tool must pass every check
the runner can make, including the fixture case for its filter. The source
template is never built in place; each test works in a temporary folder.
"""

import os
from pathlib import Path
import shutil
import subprocess
import tempfile
import unittest

ROOT = Path(__file__).resolve().parent.parent
TEMPLATE = ROOT / "template"
RUNNER = ROOT / "conformance" / "conformance.py"


def run(command, **kwargs):
    """Run a command with a useful failure message."""
    result = subprocess.run(command, capture_output=True, text=True, **kwargs)
    return result


def build_env(gocache):
    env = os.environ.copy()
    env.update({
        "GOCACHE": str(gocache),
        "GOMAXPROCS": "1",
        "GOFLAGS": "-p=1",
    })
    return env


class TemplateTests(unittest.TestCase):
    def test_generated_tool_passes_conformance(self):
        if shutil.which("go") is None:
            self.fail("go is needed to build the generated tool")
        tmp = tempfile.TemporaryDirectory(prefix="chainkit-template-")
        self.addCleanup(tmp.cleanup)
        base = Path(tmp.name)
        target = base / "wiggle"

        made = run([str(TEMPLATE / "scripts" / "new-tool.sh"),
                    str(target), "example.test/wiggle", "wiggle"])
        self.assertEqual(made.returncode, 0, made.stdout + made.stderr)

        for path in target.rglob("*"):
            if not path.is_file():
                continue
            data = path.read_bytes()
            for token in (b"__TOOL__", b"__MODULE__", b"__CHAINKIT__"):
                self.assertNotIn(token, data, f"{token!r} left in {path}")
        self.assertTrue((target / "cmd" / "wiggle" / "main.go").is_file())
        self.assertFalse((target / "cmd" / "__TOOL__").exists())

        env = build_env(base / "gocache")
        binary = base / "bin" / "wiggle"
        binary.parent.mkdir()
        built = run(["go", "build", "-o", str(binary), "./cmd/wiggle"],
                    cwd=target, env=env)
        self.assertEqual(built.returncode, 0, built.stdout + built.stderr)

        conformed = run([str(RUNNER), str(binary),
                         "--spec", str(target / "conformance" / "spec.json")],
                        cwd=target, env=env)
        output = conformed.stdout + conformed.stderr
        self.assertEqual(conformed.returncode, 0, output)
        self.assertIn("0 failed", output)
        self.assertIn("0 blocked", output)
        self.assertIn("passed", output)

    def test_generator_refuses_a_nonempty_target(self):
        tmp = tempfile.TemporaryDirectory(prefix="chainkit-template-")
        self.addCleanup(tmp.cleanup)
        target = Path(tmp.name) / "wiggle"
        target.mkdir()
        (target / "keep.txt").write_text("user work")
        made = run([str(TEMPLATE / "scripts" / "new-tool.sh"),
                    str(target), "example.test/wiggle", "wiggle"])
        self.assertNotEqual(made.returncode, 0)
        self.assertIn("not empty", made.stderr)
        self.assertEqual((target / "keep.txt").read_text(), "user work")


if __name__ == "__main__":
    unittest.main()
