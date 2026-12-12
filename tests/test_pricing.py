import pytest

from pricing import apply_discount, order_total


def test_ten_percent_off():
    assert apply_discount(200.0, 10) == 180.0


def test_no_discount():
    assert apply_discount(19.99, 0) == 19.99


def test_order_total_with_discount():
    assert order_total([50.0, 50.0], 25) == 75.0


def test_rejects_bad_percent():
    with pytest.raises(ValueError):
        apply_discount(10.0, 150)
