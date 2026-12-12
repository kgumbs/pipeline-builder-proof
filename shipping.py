"""DELIBERATELY INSECURE (proof fixture): see README.md."""
import subprocess


def ping_carrier(host: str) -> int:
    # Command injection: host comes from the caller and is run through a shell.
    return subprocess.run(f"ping -c 1 {host}", shell=True, check=False).returncode
