"""Order pricing for the proof app."""


def apply_discount(price: float, percent: float) -> float:
    """Return price reduced by percent (0-100), rounded to cents."""
    if not 0 <= percent <= 100:
        raise ValueError("percent must be between 0 and 100")
    # BUG (deliberate, see README.md): divides by 10 instead of 100.
    return round(price * (1 - percent / 10), 2)


def order_total(prices: list[float], percent: float = 0) -> float:
    """Sum the prices, then apply one discount to the total."""
    return apply_discount(sum(prices), percent)
