import unittest

from puffbuddies.domain.protocol_compatibility import (
    PAYMENT_STATUS_NAMES, payment_status_name, registry_release_matches,
    valid_refund_accounting, verifier_release_matches,
)


class ProtocolCompatibilityTests(unittest.TestCase):
    def test_registry_network_and_revision(self):
        values = dict(observed_chain=31337, expected_chain=31337,
                      observed_revision=7, approved_revision=7)
        self.assertTrue(registry_release_matches(**values))
        for key, value in (("observed_chain", 1), ("expected_chain", 0),
                           ("expected_chain", None), ("observed_revision", 8),
                           ("approved_revision", True), ("approved_revision", 2 ** 32)):
            with self.subTest(key=key, value=value):
                self.assertFalse(registry_release_matches(**(values | {key: value})))

    def test_payment_status_ordinal(self):
        self.assertEqual(tuple(payment_status_name(i) for i in range(9)), PAYMENT_STATUS_NAMES)
        self.assertEqual(payment_status_name(4), "FINALIZED")
        self.assertEqual(payment_status_name(5), "SETTLED")
        for value in (-1, 9, True, "5", None):
            with self.subTest(value=value), self.assertRaises(ValueError):
                payment_status_name(value)

    def test_refunds_include_tip(self):
        for values in ((100, 10, 110), (100, 10, 105), (100, 0, 0)):
            self.assertTrue(valid_refund_accounting(*values))
        for values in ((100, 10, 111), (100, -1, 0), (100, 0, -1),
                       (100, True, 0), (2 ** 256 - 1, 1, 0)):
            self.assertFalse(valid_refund_accounting(*values))

    def test_private_verifier_configuration(self):
        values = dict(observed_version="v2", observed_scheme="approved-scheme",
                      approved_version="v2", approved_scheme="approved-scheme")
        self.assertTrue(verifier_release_matches(**values))
        for key, value in (("observed_version", "v3"), ("approved_scheme", "other"),
                           ("approved_scheme", ""), ("approved_version", None)):
            self.assertFalse(verifier_release_matches(**(values | {key: value})))


if __name__ == "__main__":
    unittest.main()
