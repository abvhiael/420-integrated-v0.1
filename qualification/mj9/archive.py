"""Prepare MJ-9 closure using independently verified original artifact metadata."""
import runpy, sys, os, json
from pathlib import Path
sys.argv=[str(Path(__file__).with_name("verify.py")),"retained"]
v=runpy.run_path(sys.argv[0])
candidate="ae235989ff4f907e58e2b73d0a8f2231f70f6320"
final=dict(label="go-concurrency",artifact_id=17621212344,run=51232688086,head=candidate,bytes=2472,sha256="4757838e5517391354a0780fa304b34772e4fb408b1cf86b745cb0e21872cace",manifest_sha256="bfd1d20d2608156c7ca91a28e406a87af40939a752537518af496b16af039745",checks=7)
artifacts=v["prior"]+[final]
m=dict(status="QUALIFIED_ARCHIVED_PENDING_MERGE",base=v["base"],candidate=candidate,ruleset="hong-kong-mahjong-bonggoggles-v1",ruleset_revision="1.0.0",ruleset_blob="d93a159a74e08ced2f2595b3838f1f449df022a3",artifacts=artifacts,internal_checksums=20,reconciled_main=v["reconciled"],retained_evidence_pins=v["retained"](),source_pins=v["tree_pins"](candidate,v["source_paths"]),archive_run=int(os.environ["GITHUB_RUN_ID"]),production_activation=False,original_zip_verification="All three original ZIP SHA-256 digests and 20 internal members verified independently before archival; exact original members preserved.")
v["verify"](m)
v["manifest"].write_text(json.dumps(m,indent=2)+"\n")
