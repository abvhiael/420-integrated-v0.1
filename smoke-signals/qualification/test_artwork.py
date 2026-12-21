import json
import tempfile
import shutil
import unittest
from pathlib import Path
from qualify_artwork import WEB, qualify, build
class Artwork(unittest.TestCase):
    def test_inventory_and_publication(self):
        m,names,total=qualify()
        self.assertEqual(len(m["assets"]),67)
        self.assertEqual(len(names),64)
        with tempfile.TemporaryDirectory() as tmp:
            out=Path(tmp)/"dist"
            result=build(WEB,out)
            self.assertEqual(result["published"],64)
            self.assertTrue((out/"assets/brand/smoke-signals-logo.png").is_file())
            self.assertFalse((out/"assets/brand/header-lockup.png").exists())
            self.assertFalse((out/"assets/brand/a").exists())
            self.assertFalse((out/"asset-manifest.json").exists())
    def test_reject_unapproved_and_changed_bytes(self):
        with tempfile.TemporaryDirectory() as tmp:
            web=Path(tmp)/"web"
            shutil.copytree(WEB,web)
            unknown=web/"assets/brand/unknown.png"
            unknown.write_bytes(b"unapproved")
            with self.assertRaises(ValueError): qualify(web)
            unknown.unlink()
            p=web/"assets/feed/reply.png"
            p.write_bytes(p.read_bytes()+b"tamper")
            with self.assertRaises(ValueError): qualify(web)
if __name__=="__main__": unittest.main()
