import unittest
from release_gate420 import require_release

class ReleaseGateTests(unittest.TestCase):
    def test_reference_backend_cannot_be_activated(self):
        for manifest in ({},{"releaseAuthorized":False},{"releaseAuthorized":True}):
            with self.assertRaises(RuntimeError):
                require_release(manifest)
