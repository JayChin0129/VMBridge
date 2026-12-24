import unittest
from main import delivery_fee


class DeliveryTest(unittest.TestCase):
    def test_below(self):
        self.assertEqual(delivery_fee(4999), 499)

    def test_free_shipping_threshold(self):
        self.assertEqual(delivery_fee(5000), 0)

    def test_above(self):
        self.assertEqual(delivery_fee(5001), 0)
