#!/usr/bin/env python3
"""Recover the hidden RSA modulus and decrypt the Chimera transcript."""

import json
import math
from pathlib import Path

from sage.all import ZZ, gcd, matrix, primes


ROOT = Path(__file__).resolve().parent
data = json.loads((ROOT.parent / "challenge" / "output_chimera.txt").read_text())
samples = [(int(c), int(v)) for c, v in data["attestations"]]
attestations = [v for _, v in samples]


def exponent_kernel():
    # Each exponent is an integer linear combination of 1 and challenge bits.
    rows = [[1] + [(c >> j) & 1 for j in range(128)] for c, _ in samples]
    a = matrix(ZZ, rows)
    print("challenge matrix rank", a.rank(), flush=True)
    kernel = a.left_kernel().basis_matrix()
    print("kernel shape", kernel.nrows(), kernel.ncols(), flush=True)
    reduced = kernel.LLL(algorithm="fpLLL:proved")
    for i in range(min(10, reduced.nrows())):
        row = list(reduced.row(i))
        print("relation", i, "L1", sum(abs(x) for x in row),
              "max", max(abs(x) for x in row), flush=True)
    return reduced


def relation_difference(row):
    lhs = 1
    rhs = 1
    for coeff, value in zip(row, attestations):
        coeff = int(coeff)
        if coeff > 0:
            lhs *= pow(value, coeff)
        elif coeff < 0:
            rhs *= pow(value, -coeff)
    return abs(lhs - rhs)


def recover_modulus(relations, count=20):
    modulus_multiple = 0
    for i in range(min(count, relations.nrows())):
        row = list(relations.row(i))
        diff = relation_difference(row)
        if diff == 0:
            continue
        modulus_multiple = diff if modulus_multiple == 0 else int(gcd(modulus_multiple, diff))
        print("gcd after relation", i, "bits", modulus_multiple.bit_length(), flush=True)
    lower_bound = max(attestations + [int(data["flag_ct"])])
    # The gcd is N times small cofactors (powers of 3, 5, 7, ... here): strip them.
    candidate = modulus_multiple
    for small in primes(1 << 20):
        while candidate % small == 0:
            candidate //= small
    if candidate <= lower_bound:
        raise ValueError("recovered modulus is too small")
    print("N =", candidate, flush=True)
    print("N bits", candidate.bit_length(), flush=True)
    (ROOT / "N.txt").write_text(str(candidate))
    return candidate


if __name__ == "__main__":
    relations = exponent_kernel()
    recover_modulus(relations)
