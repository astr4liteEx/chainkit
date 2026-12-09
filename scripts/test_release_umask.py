"""Archive bytes must not depend on the caller's umask."""

import os
from pathlib import Path
import subprocess
import tempfile
import unittest


RELEASE = Path(__file__).resolve().parent / "release.sh"


class UmaskTests(unittest.TestCase):
    def test_archive_directory_modes_are_reproducible(self):
        with tempfile.TemporaryDirectory(prefix="chainkit-umask-test-") as tmp:
            base = Path(tmp)
            root = base / "repo"
            (root / ".chainkit").mkdir(parents=True)
            (root / "go.mod").write_text("module example.test/umask\n\ngo 1.20\n")
            (root / "main.go").write_text('package main\nfunc main() {}\n')
            (root / ".chainkit/package.sh").write_text(
                'package_name=fixture\npackage_builds=("fixture=./")\n'
            )
            env = {**os.environ, "GOWORK": "off"}
            subprocess.run(["git", "init", "-q"], cwd=root, env=env, check=True)
            subprocess.run(["git", "add", "."], cwd=root, env=env, check=True)
            subprocess.run(
                ["git", "-c", "user.name=Packaging Test", "-c",
                 "user.email=packaging@example.test", "commit", "-qm", "fixture"],
                cwd=root, env=env, check=True,
            )
            for mode, name in ((0o022, "public"), (0o077, "private")):
                subprocess.run(
                    ["bash", RELEASE, "--root", root, "--output", base / name, "--snapshot"],
                    cwd=root, env=env, check=True, umask=mode,
                    stdout=subprocess.PIPE, stderr=subprocess.PIPE,
                )
            for name in ("fixture_snapshot_linux_amd64.tar.gz",
                         "fixture_snapshot_linux_arm64.tar.gz", "SHA256SUMS"):
                self.assertEqual((base / "public" / name).read_bytes(),
                                 (base / "private" / name).read_bytes(), name)


if __name__ == "__main__":
    unittest.main()
