"""Packaging regressions. All markers are synthetic and assembled at runtime."""
from pathlib import Path
import tempfile
import unittest
from zipfile import ZipFile

from release import SECRET, archive, inspect


class ReleaseTests(unittest.TestCase):
    def test_markers(self):
        for marker in ["C:" + "/" + "Users/example",
                       "/" + "home/example", "https:" + "//restricted.invalid",
                       "token" + "='examplevalue'", "AKIA" + "A"*16,
                       ".".join(["192", "0", "2", "1"])]:
            self.assertRegex(marker, SECRET)

    def test_archive_has_only_named_files(self):
        with tempfile.TemporaryDirectory() as tmp:
            root = Path(tmp)
            (root / "README.md").write_bytes(b"hello\r\n")
            (root / ".env").write_bytes(b"omitted")
            target = root / "candidate.zip"
            archive(target, "project", root, ["README.md"])
            with ZipFile(target) as z:
                self.assertEqual(z.namelist(), ["project/README.md"])
                self.assertEqual(z.read(z.namelist()[0]), b"hello\n")

    def test_invalid_paths(self):
        with tempfile.TemporaryDirectory() as tmp:
            root = Path(tmp).resolve()
            (root / "scripts").mkdir()
            for invalid in ["../file", ".git/config", "/etc/file", "dist/release", "a\\b"]:
                names = sorted([invalid, "scripts/source.txt"])
                (root / "scripts/source.txt").write_text("\n".join(names), encoding="utf8")
                with self.assertRaisesRegex(SystemExit, "Invalid path"):
                    inspect(root)


if __name__ == "__main__":
    unittest.main()
