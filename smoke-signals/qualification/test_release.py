import hashlib, io, json, pathlib, tarfile, tempfile, unittest
import release

class ReleaseSafety(unittest.TestCase):
    def test_reject_invalid_packages(self):
        with tempfile.TemporaryDirectory() as d:
            base=pathlib.Path(d);root=base/"root"
            for i,name in enumerate(("../escape","dist/../../escape","/etc/escape","private.env")):
                package=base/f"invalid{i}.tgz"
                with tarfile.open(package,"w:gz") as tar:
                    item=tarfile.TarInfo(name);item.size=1;tar.addfile(item,io.BytesIO(b"x"))
                with self.assertRaises(ValueError):release.install(root,package,release.file_hash(package))
                self.assertFalse((base/"escape").exists())
            package=base/"link.tgz"
            with tarfile.open(package,"w:gz") as tar:
                item=tarfile.TarInfo("dist/link");item.type=tarfile.SYMTYPE;item.linkname="/etc";tar.addfile(item)
            with self.assertRaises(ValueError):release.install(root,package,release.file_hash(package))
            with self.assertRaises(ValueError):release.install(root,package,"0"*64)
    def test_manifest_tamper_and_atomic_rollback(self):
        with tempfile.TemporaryDirectory() as d:
            root=pathlib.Path(d);releases=root/"releases";releases.mkdir()
            ids=[]
            for n in ("a","b"):
                stage=releases/("stage-"+n);stage.mkdir()
                names=["bin/smoke-signals","dist/index.html","dist/account.html","dist/signals.html","dist/social.html","publication.json"]
                files={}
                for name in names:
                    path=stage/name;path.parent.mkdir(parents=True,exist_ok=True);path.write_text(n)
                    mode=0o555 if name.startswith("bin/") else 0o444;path.chmod(mode)
                    files[name]={"bytes":1,"sha256":release.file_hash(path),"mode":mode}
                (stage/"release.json").write_text(json.dumps({"schema":release.SCHEMA,"source":n*40,"go":"go1.26.12","files":files}))
                _,rid=release.verify_tree(stage);stage.rename(releases/rid);ids.append(rid)
            release.activate(root,ids[0]);release.activate(root,ids[1]);self.assertEqual(release.pointer(root,"current"),ids[1])
            release.rollback(root);self.assertEqual(release.pointer(root,"current"),ids[0])
            corrupt=releases/ids[1]/"dist/index.html";corrupt.chmod(0o644);corrupt.write_text("bad")
            with self.assertRaises(ValueError):release.activate(root,ids[1])
            self.assertEqual(release.pointer(root,"current"),ids[0])

if __name__=="__main__":unittest.main()
