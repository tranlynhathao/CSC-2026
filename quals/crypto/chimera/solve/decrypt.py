#!/usr/bin/env python3
"""Decrypt flag_ct once p, q are recovered (pq.txt)."""
import json
import sys
from pathlib import Path

from sympy import isprime

ROOT = Path(__file__).resolve().parent
data = json.loads((ROOT.parent / "challenge" / "output_chimera.txt").read_text())
N = int((ROOT / "N.txt").read_text())
ct = int(data["flag_ct"])
vals = [int(v) for _, v in data["attestations"]]


def sanity():
    assert N.bit_length() == 768, N.bit_length()
    assert all(v < N for v in vals) and ct < N
    assert all(N % s for s in range(2, 1 << 20))
    print("N sanity OK")


if __name__ == "__main__":
    sanity()
    pq = ROOT / "pq.txt"
    if not pq.exists():
        sys.exit("pq.txt not present yet")
    p, q = map(int, pq.read_text().split())
    assert p * q == N and isprime(p) and isprime(q)
    assert p.bit_length() == 384 and q.bit_length() == 384
    d = pow(65537, -1, (p - 1) * (q - 1))
    m = pow(ct, d, N)
    print(m.to_bytes((m.bit_length() + 7) // 8, "big"))
