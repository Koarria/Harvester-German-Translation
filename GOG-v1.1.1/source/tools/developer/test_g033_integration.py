"""GOG v1.1.1: G033 resource integration tests; ScummVM tests stay separate."""
import hashlib
from pathlib import Path
import tempfile
import unittest
import xml.etree.ElementTree as ET
import delta_video_addon as video
from runtime import g033_k010_renderer as k010

class IntegrationTests(unittest.TestCase):
    def test_pinned_payload_98_active_11px_positions(self):
        rows = k010.preflight(video.audit.REPO / "payload")
        self.assertEqual(len(rows), 98)
        self.assertEqual({r["mode"] for r in rows}, {"11px"})
        self.assertEqual(len({(r["film_id"], r["mode"]) for r in rows}),66)
    def test_new_native_manifest_matrix_and_no_loose_idx(self):
        rules_path = video.audit.REPO / "payload/Regeln.xml"
        self.assertEqual(hashlib.sha256(rules_path.read_bytes()).hexdigest(), video.audit.EXPECTED_RULES_SHA256)
        rules = ET.parse(rules_path).getroot()
        self.assertEqual(len(rules.findall("Assets/Asset")),33)
        self.assertEqual([len(x.findall("Bitmap")) for x in rules.findall("Image")],[22,22,11])
        self.assertEqual(sum(len(x.findall("Replace"))+len(x.findall("Bitmap")) for x in rules.findall("Image")),85)
        self.assertTrue(all(x.get("path").upper() != "DIALOGUE.IDX" and not x.get("path").upper().endswith("/DIALOGUE.IDX") for x in rules.findall("Loose")))
        self.assertEqual(rules.find("Executable").get("target"), "7163eeedd9302a401f7dc3da291ca43dbed9fca11f815a4134058e7e9c6e19a5")
        self.assertEqual(rules.find("Executable").get("source"), "6a9f3844254c6b18900685f10a83ca146bc1eec1a396d68eb7dff16cd217e72c")
    def test_mask_wrong_hash_rejected(self):
        with tempfile.TemporaryDirectory() as t:
            p=Path(t)/"mask.bin"; p.write_bytes(b"changed")
            with self.assertRaises(ValueError): k010.exact(p,"0"*64)
