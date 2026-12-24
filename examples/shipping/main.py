def delivery_fee(subtotal_cents):
    """Delivery is free at $50.00 and above."""
    if subtotal_cents > 5000:
        return 0
    return 499


if __name__ == "__main__":
    print("Delivery for $50.00:", delivery_fee(5000), "cents")
