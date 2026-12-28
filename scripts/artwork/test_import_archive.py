import io
import json
import stat
import tempfile
import unittest
import zipfile
from pathlib import Path

from PIL import Image
from import_archive import import_archive


def png(color=(1, 2, 3, 255)):
    out = io.BytesIO()
    image = Image.new("RGBA", (8, 8), color)
    image.putpixel((0, 0), (0, 0, 0, 0))
    image.save(out, format="PNG")
    return out.getvalue()


class ImportTests(unittest.TestCase):
    def setUp(self):
        self.temp = tempfile.TemporaryDirectory()
        self.addCleanup(self.temp.cleanup)
        self.root = Path(self.temp.name)
        self.dest = "bong-goggles/web/assets/games/example/portraits"
        (self.root / self.dest).mkdir(parents=True)
        (self.root / "scripts/artwork").mkdir(parents=True)
        (self.root / "scripts/artwork/import-policy.json").write_text(json.dumps(
            {"asset_roots": ["bong-goggles/web/assets/games"]}))
        self.archive = self.root / "example.zip"

    def write(self, entries):
        with zipfile.ZipFile(self.archive, "w") as z:
            for name, data in entries:
                z.writestr(name, data)

    def run_import(self, **kwargs):
        return import_archive(self.root, self.archive, self.dest, **kwargs)

    def test_dry_run(self):
        self.write([("a.png", png())])
        r = self.run_import(require_alpha=True, size=(8, 8))
        self.assertEqual(r["files"][0]["action"], "add")
        self.assertFalse((self.root / self.dest / "a.png").exists())

    def test_add_and_identical(self):
        self.write([("nested/a.png", png())])
        self.run_import(dry_run=False)
        self.assertEqual(self.run_import()["files"][0]["action"], "unchanged")

    def test_replace(self):
        self.write([("a.png", png())])
        self.run_import(dry_run=False)
        self.write([("a.png", png((4, 5, 6, 255)))])
        with self.assertRaises(ValueError):
            self.run_import(dry_run=False)
        self.assertEqual(self.run_import(mode="replace", dry_run=False)["files"][0]["action"], "replace")

    def test_bad_paths(self):
        for name in ("../a.png", "/a.png", "c:/a.png", "x\\a.png", ".git/a.png", "con.png"):
            with self.subTest(name=name):
                self.write([(name, png())])
                with self.assertRaises(ValueError):
                    self.run_import()

    def test_case_collision(self):
        self.write([("a.png", png()), ("A.png", png())])
        with self.assertRaises(ValueError):
            self.run_import()

    def test_symlink_member(self):
        entry = zipfile.ZipInfo("a.png")
        entry.create_system = 3
        entry.external_attr = (stat.S_IFLNK | 0o777) << 16
        self.write([(entry, b"target")])
        with self.assertRaises(ValueError):
            self.run_import()

    def test_destination_symlink(self):
        (self.root / self.dest / "link").symlink_to(self.root, target_is_directory=True)
        self.write([("link/a.png", png())])
        with self.assertRaises(ValueError):
            self.run_import()

    def test_reject_outside_root(self):
        self.write([("a.png", png())])
        with self.assertRaises(ValueError):
            import_archive(self.root, self.archive, "scripts/artwork")

    def test_no_partial_write(self):
        self.write([("a.png", png()), ("bad.png", b"not png")])
        with self.assertRaises(ValueError):
            self.run_import(dry_run=False)
        self.assertFalse((self.root / self.dest / "a.png").exists())

    def test_dimensions(self):
        self.write([("a.png", png())])
        with self.assertRaises(ValueError):
            self.run_import(size=(9, 9))

    def test_type(self):
        self.write([("a.js", b"not allowed")])
        with self.assertRaises(ValueError):
            self.run_import()

    def test_opaque_alpha(self):
        b = io.BytesIO()
        Image.new("RGB", (8, 8)).save(b, format="PNG")
        self.write([("a.png", b.getvalue())])
        with self.assertRaises(ValueError):
            self.run_import(require_alpha=True)


if __name__ == "__main__":
    unittest.main()
