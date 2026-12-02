#!/usr/bin/env python3
"""
Short-nonce ECDSA private-key recovery via the Hidden Number Problem (HNP).

Scheme (secp256k1):
    z = int.from_bytes(sha256(msg),'big') % n
    k = secrets.randbelow(1 << nonce_bits)      # nonce short: k in [0, 2^nonce_bits)
    R = k*G ; r = R.x % n ; s = k^{-1} (z + d*r) mod n

From s = k^{-1}(z + d r) we get
    k = s^{-1} z + s^{-1} r d   (mod n)
Let a_i = z_i s_i^{-1} mod n and b_i = r_i s_i^{-1} mod n. Then
    a_i + b_i * d = k_i   (mod n),   0 <= k_i < 2^nonce_bits
which is a standard Hidden Number Problem. We solve it with a
Boneh-Venkatesan / Kannan-embedding lattice reduced by LLL (pure python3 +
fpylll, no Sage required).

Public API:
    recover_ecdsa_d(sigs, n=EN, nonce_bits=128) -> int
where `sigs` is a list of (r, s, z) integer tuples.
"""

# ---------------------------------------------------------------------------
# secp256k1 constants
# ---------------------------------------------------------------------------
EN = 0xFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFEBAAEDCE6AF48A03BBFD25E8CD0364141  # group order n
P  = 0xFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFEFFFFFC2F  # field prime
A_CURVE = 0
B_CURVE = 7
GX = 0x79BE667EF9DCBBAC55A06295CE870B07029BFCDB2DCE28D959F2815B16F81798
GY = 0x483ADA7726A3C4655DA4FBFC0E1108A8FD17B448A68554199C47D08FFB10D4B8


# ---------------------------------------------------------------------------
# Minimal secp256k1 point arithmetic (only used for optional pubkey check)
# ---------------------------------------------------------------------------
def _ec_add(Pt, Qt):
    if Pt is None:
        return Qt
    if Qt is None:
        return Pt
    x1, y1 = Pt
    x2, y2 = Qt
    if x1 == x2 and (y1 + y2) % P == 0:
        return None
    if x1 == x2 and y1 == y2:
        lam = (3 * x1 * x1 + A_CURVE) * pow(2 * y1, -1, P) % P
    else:
        lam = (y2 - y1) * pow((x2 - x1) % P, -1, P) % P
    x3 = (lam * lam - x1 - x2) % P
    y3 = (lam * (x1 - x3) - y1) % P
    return (x3, y3)


def _ec_mul(k, Pt):
    R = None
    while k:
        if k & 1:
            R = _ec_add(R, Pt)
        Pt = _ec_add(Pt, Pt)
        k >>= 1
    return R


def pubkey_from_d(d):
    """Return d*G as an (x, y) tuple."""
    return _ec_mul(d % EN, (GX, GY))


# ---------------------------------------------------------------------------
# Lattice reduction backend
# ---------------------------------------------------------------------------
def _lll_reduce(matrix_rows):
    """Reduce a list-of-lists integer basis with fpylll LLL; return list-of-lists."""
    from fpylll import IntegerMatrix, LLL

    nrows = len(matrix_rows)
    ncols = len(matrix_rows[0])
    A = IntegerMatrix(nrows, ncols)
    for i in range(nrows):
        for j in range(ncols):
            A[i, j] = int(matrix_rows[i][j])
    LLL.reduction(A)
    return [[A[i, j] for j in range(ncols)] for i in range(nrows)]


# ---------------------------------------------------------------------------
# Core HNP solver
# ---------------------------------------------------------------------------
def _hnp_candidates(sigs, n, K):
    """
    Build the scaled Kannan-embedding lattice for the equations
        a_i + b_i*d = k_i (mod n),  0 <= k_i < K
    reduce it, and yield candidate private keys d.

    Rational basis (dim m+2):
        [ n * I_m        | 0    | 0 ]
        [ b_0 .. b_{m-1} | K/n  | 0 ]
        [ a_0 .. a_{m-1} | 0    | K ]
    Multiplied through by n to become integer:
        rows i<m : n^2 * e_i
        row m    : [n*b_0, ..., n*b_{m-1}, K, 0]
        row m+1  : [n*a_0, ..., n*a_{m-1}, 0, n*K]
    The target lattice vector is
        d*row_m + 1*row_{m+1} - sum c_i*row_i
        = (n*k_0, ..., n*k_{m-1}, d*K, n*K)
    all coordinates ~ n*K, so LLL surfaces it. From a reduced row v with
    v[m+1] != 0:  d = v[m] * n // v[m+1].
    """
    m = len(sigs)
    a = []
    b = []
    for (r, s, z) in sigs:
        sinv = pow(s % n, -1, n)
        a.append(z * sinv % n)
        b.append(r * sinv % n)

    dim = m + 2
    rows = [[0] * dim for _ in range(dim)]
    for i in range(m):
        rows[i][i] = n * n
    for i in range(m):
        rows[m][i] = n * b[i]
    rows[m][m] = K
    for i in range(m):
        rows[m + 1][i] = n * a[i]
    rows[m + 1][m + 1] = n * K

    reduced = _lll_reduce(rows)

    seen = set()
    for v in reduced:
        col_m = v[m]
        col_last = v[m + 1]
        cands = []
        # Primary extraction from the two embedding columns.
        if col_last != 0 and (col_m * n) % col_last == 0:
            cands.append((col_m * n) // col_last % n)
        # Fallback: recover from any reconstructed small nonce k_i = v[i]//n.
        for i in range(m):
            if v[i] % n == 0 and b[i] % n != 0:
                ki = (v[i] // n) % n
                cands.append((ki - a[i]) * pow(b[i], -1, n) % n)
                cands.append((-ki - a[i]) * pow(b[i], -1, n) % n)
        for d in cands:
            d %= n
            if d and d not in seen:
                seen.add(d)
                yield d


def _verify_d(d, sigs, n, K):
    """A key is correct iff every signature yields a nonce in [0, K)."""
    for (r, s, z) in sigs:
        sinv = pow(s % n, -1, n)
        k = (z * sinv + r * sinv * d) % n
        if not (0 <= k < K):
            return False
    return True


def recover_ecdsa_d(sigs, n=EN, nonce_bits=128):
    """
    Recover an ECDSA private key d from short-nonce signatures.

    Parameters
    ----------
    sigs : list of (r, s, z) integer tuples (r, s from the signature; z the
           hashed message reduced mod n).
    n    : group order (default secp256k1).
    nonce_bits : bound on the nonce; k in [0, 2^nonce_bits).

    Returns the integer private key d, or raises ValueError if recovery fails.
    """
    sigs = [(int(r) % n, int(s) % n, int(z) % n) for (r, s, z) in sigs]
    K = 1 << nonce_bits

    # Try the full set first, then a few subsets for robustness. With 40 sigs
    # and 128-bit nonces the full lattice is far above the recovery threshold,
    # but subsets keep the dimension smaller and defend against a stray bad sig.
    import itertools

    attempts = [sigs]
    if len(sigs) > 20:
        attempts.append(sigs[:24])
        attempts.append(sigs[:16])
    if len(sigs) > 8:
        attempts.append(sigs[:12])
        attempts.append(sigs[:8])

    for subset in attempts:
        if len(subset) < 2:
            continue
        try:
            for d in _hnp_candidates(subset, n, K):
                if _verify_d(d, sigs, n, K):
                    return d
        except Exception:
            continue

    raise ValueError("HNP lattice recovery failed for the given signatures")


# ---------------------------------------------------------------------------
# Self-test
# ---------------------------------------------------------------------------
if __name__ == "__main__":
    import json
    import os

    here = os.path.dirname(os.path.abspath(__file__))
    candidates = [
        os.path.join(here, "synth_debug.json"),
    ]
    path = next((p for p in candidates if os.path.exists(p)), None)
    if path is None:
        raise SystemExit("synth_debug.json not found for self-test")

    data = json.load(open(path))
    sigs = [(int(r), int(s), int(z)) for (r, s, z) in data["TX"]]
    de = int(data["de"])

    d = recover_ecdsa_d(sigs, n=EN, nonce_bits=128)
    ok = (d == de)
    print("recovered d =", hex(d))
    print("ground truth =", hex(de))
    # Optional pubkey cross-check.
    try:
        assert pubkey_from_d(d) == pubkey_from_d(de)
        print("pubkey check: OK")
    except Exception as e:
        print("pubkey check skipped:", e)
    print("MATCH" if ok else "MISMATCH")
