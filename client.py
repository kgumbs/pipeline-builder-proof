"""Fetches a carrier quote (not called by the tests)."""
import requests


def carrier_quote(url: str) -> dict:
    return requests.get(url, timeout=10).json()
