"""Exercise shared packaging with real Go builds; never create a release tag."""

import hashlib
import os
from pathlib import Path
import platform
import subprocess
import tarfile
import tempfile
import unittest


SCRIPTS = Path(__file__).resolve().parent


def run(*args, cwd=None, check=True):
    return subprocess.run(
        [str(arg) for arg in args],
        cwd=cwd,
        check=check,
        env={**os.environ, "GOWORK": "off"},
        text=True,
        stdout=subprocess.PIPE,
        stderr=subprocess.PIPE,
    )


class PackagingTests(unittest.TestCase):
    @classmethod
    def setUpClass(cls):
        cls.temp = tempfile.TemporaryDirectory(prefix="chainkit-packaging-test-")
        cls.base = Path(cls.temp.name)
        cls.repo = cls.base / "repo"
        cls.repo.mkdir()
        (cls.repo / ".chainkit").mkdir()
        (cls.repo / "cmd/tool").mkdir(parents=True)
        (cls.repo / "go.mod").write_text("module example.test/fixture\n\ngo 1.20\n")
        (cls.repo / "cmd/tool/main.go").write_text(
            'package main\nimport "fmt"\nvar version = "dev"\n'
            "func main() { fmt.Println(version) }\n"
        )
        (cls.repo / "README.md").write_text("fixture\n")
        cls.config = cls.repo / ".chainkit/package.sh"
        cls.config.write_text(
            'package_name=fixture\n'
            'package_version_var=main.version\n'
            'package_builds=("bin/tool=./cmd/tool")\n'
            'package_files=("README.md=README.md")\n'
        )
        run("git", "init", "-q", cwd=cls.repo)
        run("git", "add", ".", cwd=cls.repo)
        run(
            "git", "-c", "user.name=Packaging Test", "-c",
            "user.email=packaging@example.test", "commit", "-qm", "fixture",
            cwd=cls.repo,
        )
        cls.first = cls.base / "first"
        cls.second = cls.base / "second"
        for output in (cls.first, cls.second):
            run("bash", SCRIPTS / "release.sh", "--root", cls.repo,
                "--output", output, "--snapshot")

    @classmethod
    def tearDownClass(cls):
        cls.temp.cleanup()

    def test_archives_are_reproducible_and_checksummed(self):
        expected = {
            "fixture_snapshot_linux_amd64.tar.gz",
            "fixture_snapshot_linux_arm64.tar.gz",
            "SHA256SUMS",
        }
        self.assertEqual({p.name for p in self.first.iterdir()}, expected)
        for name in expected:
            self.assertEqual((self.first / name).read_bytes(),
                             (self.second / name).read_bytes(), name)
        for line in (self.first / "SHA256SUMS").read_text().splitlines():
            digest, name = line.split()
            self.assertEqual(digest, hashlib.sha256((self.first / name).read_bytes()).hexdigest())

    def test_archive_layout_and_archive_install(self):
        arch = {"x86_64": "amd64", "aarch64": "arm64"}[platform.machine()]
        name = f"fixture_snapshot_linux_{arch}"
        with tarfile.open(self.first / f"{name}.tar.gz") as archive:
            members = {member.name: member for member in archive.getmembers()}
            self.assertTrue(members[f"{name}/bin/tool"].mode & 0o111)
            self.assertFalse(members[f"{name}/install.sh"].mode & 0o111)
            self.assertIn(f"{name}/.chainkit/package.sh", members)
        unpacked = self.base / "unpacked"
        unpacked.mkdir()
        run("tar", "-xzf", self.first / f"{name}.tar.gz", "-C", unpacked)
        bindir = self.base / "archive-bin"
        root = unpacked / name
        run("bash", root / "install.sh", "--bin-dir", bindir)
        self.assertEqual(run(bindir / "tool").stdout, "snapshot\n")
        # `sh install.sh` re-runs itself under bash.
        other = self.base / "archive-bin-sh"
        run("sh", root / "install.sh", "--bin-dir", other)
        self.assertEqual(run(other / "tool").stdout, "snapshot\n")

    def test_source_install_and_select_validation(self):
        bindir = self.base / "source-bin"
        bad = run("bash", SCRIPTS / "install.sh", "--root", self.repo,
                  "--bin-dir", bindir, "missing", check=False)
        self.assertNotEqual(bad.returncode, 0)
        self.assertFalse(bindir.exists())
        run("bash", SCRIPTS / "install.sh", "--root", self.repo,
            "--bin-dir", bindir, "tool")
        self.assertTrue(os.access(bindir / "tool", os.X_OK))
        self.assertTrue(run(bindir / "tool").stdout.strip())

    def test_refuses_untagged_release_and_existing_outputs(self):
        untagged = run("bash", SCRIPTS / "release.sh", "--root", self.repo,
                       "--output", self.base / "untagged", check=False)
        self.assertNotEqual(untagged.returncode, 0)
        self.assertIn("not on a v* tag", untagged.stderr)
        before = (self.first / "SHA256SUMS").read_bytes()
        existing = run("bash", SCRIPTS / "release.sh", "--root", self.repo,
                       "--output", self.first, "--snapshot", check=False)
        self.assertNotEqual(existing.returncode, 0)
        self.assertEqual(before, (self.first / "SHA256SUMS").read_bytes())

    def test_package_hooks_take_over_where_documented(self):
        original = self.config.read_text()
        self.addCleanup(self.config.write_text, original)
        self.config.write_text(
            original
            + "\npackage_images() { printf '%s %s\\n' \"$1\" \"$2\" >\"$root/images\"; }\n"
            + "package_install() { printf '%s\\n' \"$*\" >\"$root/install-args\"; }\n"
        )
        output = self.base / "images-output"
        run("bash", SCRIPTS / "release.sh", "--root", self.repo,
            "--output", output, "--snapshot", "--images")
        self.assertEqual((self.repo / "images").read_text(), "snapshot snapshot\n")
        self.addCleanup((self.repo / "images").unlink)

        run("bash", SCRIPTS / "install.sh", "--root", self.repo,
            "--custom-option", "value")
        self.assertIn("--custom-option value",
                      (self.repo / "install-args").read_text())
        self.addCleanup((self.repo / "install-args").unlink)

    def test_refuses_path_traversal(self):
        original = self.config.read_text()
        self.addCleanup(self.config.write_text, original)
        self.config.write_text(original + 'package_builds=("../escape=./cmd/tool")\n')
        result = run("bash", SCRIPTS / "release.sh", "--root", self.repo,
                     "--output", self.base / "bad", "--snapshot", check=False)
        self.assertNotEqual(result.returncode, 0)
        self.assertFalse((self.base / "escape").exists())


if __name__ == "__main__":
    unittest.main()
