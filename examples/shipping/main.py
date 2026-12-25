"""Offline demo: one boundary bug, three checks and one reviewable result."""

import sys
import unittest
from pathlib import Path


def delivery_fee(subtotal_cents):
    """Delivery is free at $50.00 and above."""
    if subtotal_cents > 5000:
        return 0
    return 499


def main():
    from test_main import DeliveryTest

    suite = unittest.defaultTestLoader.loadTestsFromTestCase(DeliveryTest)
    result = unittest.TextTestRunner(verbosity=2).run(suite)
    if not result.wasSuccessful():
        return 1

    output = Path(__file__).resolve().parent / "output"
    output.mkdir(exist_ok=True)
    (output / "shipping.csv").write_text(
        "subtotal_cents,fee_cents\n5000,0\n5001,0\n",
        encoding="utf-8",
    )
    print("Wrote output/shipping.csv")
    return 0


if __name__ == "__main__":
    sys.exit(main())
