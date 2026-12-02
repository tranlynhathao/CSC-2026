#!/usr/bin/env sage
# -*- coding: utf-8 -*-
"""
Coppersmith known-high-bits factorization (typhone / CSC 2026 Quals).

n = p*q, p and q are 256-bit primes. We are given p_top = p >> 128, i.e. the
top 128 bits of p; the low 128 bits are unknown. Recover full p.

Model (Howgrave-Graham / Coppersmith):
  p = p_top * 2^128 + x0,   0 <= x0 < 2^128
  f(x) = p_top * 2^128 + x  over Z_n has small root x0 modulo the unknown
  factor p (a divisor of n of size ~ n^beta, beta = 0.5).
Use small_roots(X=2^128, beta=0.5); then p = p_top*2^128 + root, verified by
n % p == 0.

RUN (under Sage):
  export DOT_SAGE=<writable>/.sage TMPDIR=<writable>/tmp
  sage /path/to/coppersmith_p.py       # runs self-test, prints MATCH

CALLABLE:
  load("coppersmith_p.py")
  p = recover_p(n, p_top, p_bits=256, known_bits=128)

Signature:
  recover_p(n, p_top, p_bits=256, known_bits=128) -> p:int
"""

from sage.all import *
import hashlib


def _hg_lattice(n, base, X, m, t):
    """
    Manual Howgrave-Graham lattice for f(x)=base+x (monic, degree 1) with a
    root x0 modulo the unknown factor p (p >= n^beta, beta~0.5).

    Shifts:
      g_i(x) = n^(m-i) * f(x)^i         for i = 0..m     (vanish mod p^m)
      h_j(x) = x^j * f(x)^m             for j = 1..t     (vanish mod p^m)
    Build the coefficient matrix of each shift evaluated at x -> x*X, LLL-reduce,
    and read integer roots off the short vectors. Returns p or None.

    Sage's small_roots picks m from epsilon; at ~n^0.25 the required epsilon is
    tiny -> m~50 and it times out. This hand-tuned lattice is far smaller.
    """
    Zx = PolynomialRing(ZZ, 'x')
    x = Zx.gen()
    f = base + x
    polys = [n ** (m - i) * f ** i for i in range(m + 1)]
    polys += [x ** j * f ** m for j in range(1, t + 1)]
    dim = len(polys)

    M = Matrix(ZZ, dim, dim)
    for r, pl in enumerate(polys):
        for c, co in enumerate(pl(x * X).coefficients(sparse=False)):
            M[r, c] = co

    M = M.LLL()

    for ridx in range(dim):
        g = sum(Integer(M[ridx][i] / X ** i) * x ** i for i in range(dim))
        if g == 0:
            continue
        for root, _ in g.roots():
            cand = int(base) + int(root)
            if cand > 1 and int(n) % cand == 0:
                return cand
    return None


def recover_p(n, p_top, p_bits=256, known_bits=128):
    """
    Recover the p_bits-bit factor p of n from its top `known_bits` bits `p_top`.
    Returns p as an int. Raises RuntimeError on failure.

    Model: p = p_top*2^u + x0, u = p_bits-known_bits, 0 <= x0 < 2^u.
    x0 is a small root of f(x)=p_top*2^u + x modulo p (a factor ~ n^0.5).
    Here u=128 but x0 is ~125 bits (< n^0.25), so Coppersmith applies.
    """
    n = Integer(n)
    p_top = Integer(p_top)
    unknown_bits = p_bits - known_bits          # 128
    base = p_top << unknown_bits                 # known high part

    # The full bound X=2^unknown_bits sits exactly at the n^0.25 Coppersmith
    # boundary, where a finite lattice cannot recover the root. In practice the
    # unknown low part is a few bits short of 2^unknown_bits; a bound X that
    # tightly covers the true root leaves enough determinant margin. So sweep
    # X downward: the first X that both (a) upper-bounds the root and (b) is
    # small enough for the m=30 lattice will yield the factor.
    #
    # X must be >= the true root, so once X drops below it no bound will work;
    # we go down ~16 bits, escalating the lattice for the tighter (larger-X)
    # bounds too.
    grids = [(30, 31), (40, 41)]
    for (m, t) in grids:
        for xbits in range(unknown_bits, max(0, unknown_bits - 16), -1):
            X = Integer(2) ** xbits
            try:
                p_cand = _hg_lattice(n, base, X, m, t)
            except Exception:
                p_cand = None
            if p_cand is not None:
                return p_cand
    raise RuntimeError("Coppersmith HG lattice found no valid factor")


def _self_test():
    import json, os
    path = os.path.join(os.path.dirname(os.path.abspath(__file__)), "synth_debug.json")
    if not os.path.exists(path):
        print("NO TEST VECTOR")
        return
    with open(path) as fdata:
        data = json.load(fdata)

    n = int(data["n_cop"]); p_top = int(data["p_top"])
    p = recover_p(n, p_top, p_bits=256, known_bits=128)

    ok_p = (p == int(data["p_cop"]))
    key = hashlib.sha256(int(p).to_bytes(32, 'big')).digest()[:16]
    ok_key = (key.hex() == data["key_cop"])

    print("p recovered :", p)
    print("p expected  :", int(data["p_cop"]))
    print("q = n//p    :", n // p, "divides:", n % p == 0)
    print("key_cop calc:", key.hex())
    print("key_cop want:", data["key_cop"])
    print("checks p/key:", ok_p, ok_key)
    print("MATCH" if (ok_p and ok_key) else "FAIL")


if __name__ == "__main__":
    _self_test()
