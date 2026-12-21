#!/usr/bin/env python3
"""Verify Xcode simulator entitlements in the actual signed Mach-O slices.

Xcode uses a separate simulated .xcent and places its XML and DER in
__TEXT,__entitlements and __TEXT,__ents_der. The macOS code signature
can legitimately have an empty entitlement dictionary. Never re-sign,
infer permissions from source alone, or substitute for the live Keychain test.
"""
import json
import pathlib
import plistlib
import struct
import subprocess
import sys
import tempfile

app, intermediates, out = map(pathlib.Path, sys.argv[1:])
expected_id = "org.integrated420.liftd.preview"
expected = {"application-identifier": expected_id,
            "keychain-access-groups": [expected_id],
            "get-task-allow": True}
info = plistlib.loads((app / "Info.plist").read_bytes())
assert info["CFBundleIdentifier"] == expected_id
binary = app / info["CFBundleExecutable"]
assert binary.parent == app and binary.is_file()
source = intermediates / (app.name + "-Simulated.xcent")
der_source = intermediates / (app.name + "-Simulated.xcent.der")
assert plistlib.loads(source.read_bytes()) == expected
assert der_source.stat().st_size > 0
# The regular signature is separately verified by codesign --verify --deep
# --strict before invoking this audit. Record its actual entitlement dictionary.
signed = plistlib.loads((out / "signature-entitlements.plist").read_bytes())
assert signed == {}, "Unexpected host signature entitlements"

def extract_sections(data):
    assert len(data) >= 32 and data[:4] == b"\xcf\xfa\xed\xfe", "Expected 64-bit Mach-O"
    magic, cpu, subtype, filetype, ncmds, sizeofcmds, flags, reserved = struct.unpack_from("<8I", data)
    assert filetype == 2 and 32 + sizeofcmds <= len(data)
    pos = 32
    sections = {}
    platforms = []
    for _ in range(ncmds):
        cmd, size = struct.unpack_from("<II", data, pos)
        assert size >= 8 and pos + size <= 32 + sizeofcmds
        if cmd == 0x32:  # LC_BUILD_VERSION; iOS Simulator platform = 7
            assert size >= 24
            platforms.append(struct.unpack_from("<I", data, pos + 8)[0])
        if cmd == 0x19:  # LC_SEGMENT_64
            assert size >= 72
            nsects = struct.unpack_from("<I", data, pos + 64)[0]
            assert 72 + nsects * 80 <= size
            for k in range(nsects):
                off = pos + 72 + k * 80
                name, seg, addr, length, offset = struct.unpack_from("<16s16sQQI", data, off)
                name = name.rstrip(b"\0")
                seg = seg.rstrip(b"\0")
                if seg == b"__TEXT" and name in (b"__entitlements", b"__ents_der"):
                    assert name not in sections and length > 0
                    assert offset + length <= len(data)
                    sections[name] = data[offset:offset + length]
        pos += size
    assert pos == 32 + sizeofcmds and platforms == [7], platforms
    assert set(sections) == {b"__entitlements", b"__ents_der"}
    return sections

arches = subprocess.check_output(["xcrun", "lipo", "-archs", str(binary)], text=True).split()
assert len(arches) == len(set(arches)) and set(arches) == {"arm64", "x86_64"}, arches
for arch in arches:
    with tempfile.TemporaryDirectory() as tmp:
        thin = pathlib.Path(tmp) / "slice"
        subprocess.run(["xcrun", "lipo", str(binary), "-thin", arch, "-output", str(thin)], check=True)
        sections = extract_sections(thin.read_bytes())
    xml, der = sections[b"__entitlements"], sections[b"__ents_der"]
    actual = plistlib.loads(xml.rstrip(b"\0"))
    assert actual == expected, (arch, actual)
    assert der == der_source.read_bytes(), (arch, "DER mismatch")
    (out / ("simulator-entitlements-" + arch + ".plist")).write_bytes(xml.rstrip(b"\0"))
    (out / ("simulator-entitlements-" + arch + ".der")).write_bytes(der)

(out / "simulator-entitlement-audit.json").write_text(json.dumps({
    "bundle": expected_id, "architectures": arches,
    "platform": "iOS Simulator", "source": "Mach-O __TEXT sections",
    "simulated_entitlements": expected, "host_signature_entitlements": signed,
    "der_matches_xcode": True, "live_keychain_test_required": True
}, indent=2) + "\n")
print("PASS: executable simulator XML and DER entitlements verified for both architectures")
