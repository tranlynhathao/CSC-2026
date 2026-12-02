#!/usr/bin/env sage
# -*- coding: utf-8 -*-
"""
Boneh-Durfee small-private-exponent RSA attack (typhone / CSC 2026 Quals).

Recovers a small private exponent d from (n, e) when d < n^delta with
delta up to ~0.292 (here d < n^0.27 ~ 2^138 for a 512-bit n).

Classic Herrmann-May / Boneh-Durfee lattice construction:
  e*d = 1 + k*phi,  phi = n + 1 - (p+q)
  => f(x, y) = 1 + x*(A + y) == 0 (mod e), with A = (n+1)//2,
     integer root (x0, y0) = (k, -(p+q)/2).
Build x-shift / y-shift lattice with the u = x*y + 1 substitution, LLL-reduce,
take the two shortest vectors as polynomials, resultant -> y0 = -(p+q)/2,
hence p+q, phi, and d.

Core lattice code is the canonical public boneh_durfee.sage implementation
(Herrmann-May optimization, popularized by David Wong), lightly wrapped.

RUN (must run under Sage; the lattice reduction needs Sage):

  export DOT_SAGE=<writable>/.sage TMPDIR=<writable>/tmp
  sage /path/to/boneh_durfee.py            # runs self-test, prints MATCH

CALLABLE (from another sage process):
  load("boneh_durfee.py")
  d, msg = recover_bd(n, e, c)          # msg is the 16-byte plaintext

Signature:
  recover_bd(n, e, c) -> (d:int, msg_bytes:bytes)
"""

from sage.all import *
import hashlib

debug = False
helpful_only = True


# --------------------------------------------------------------------------
# Canonical Boneh-Durfee lattice routine.
# --------------------------------------------------------------------------

def helpful_vectors(BB, modulus):
    nothelpful = 0
    for ii in range(BB.dimensions()[0]):
        if BB[ii, ii] >= modulus:
            nothelpful += 1
    return


def matrix_overview(BB, bound):
    for ii in range(BB.dimensions()[0]):
        a = ('%02d ' % ii)
        for jj in range(BB.dimensions()[1]):
            a += '0' if BB[ii, jj] == 0 else 'X'
            if BB.dimensions()[0] < 60:
                a += ' '
        if BB[ii, ii] >= bound:
            a += '~'
        print(a)


def remove_unhelpful(BB, monomials, bound, current):
    # end of our recursive function
    if current == -1 or BB.dimensions()[0] <= 1:
        return BB

    # we start by checking from the end
    for ii in range(current, -1, -1):
        # if it is unhelpful:
        if BB[ii, ii] >= bound:
            affected_vectors = 0
            affected_vector_index = 0
            # let's check if it affects other vectors
            for jj in range(ii + 1, BB.dimensions()[0]):
                # if another vector is affected:
                if BB[jj, ii] != 0:
                    affected_vectors += 1
                    affected_vector_index = jj

            # level:0
            # if no other vectors end up affected, we remove it
            if affected_vectors == 0:
                BB = BB.delete_columns([ii])
                BB = BB.delete_rows([ii])
                monomials.pop(ii)
                BB = remove_unhelpful(BB, monomials, bound, ii - 1)
                return BB

            # level:1
            # if just one was affected we check if it is affecting someone else
            elif affected_vectors == 1:
                affected_deeper = True
                for kk in range(affected_vector_index + 1, BB.dimensions()[0]):
                    # if it is affecting even one vector
                    if BB[affected_vector_index, kk] != 0:
                        affected_deeper = False
                # remove both it if no other vector was affected and if it is a
                # better vector for our purposes
                if affected_deeper and abs(bound - BB[affected_vector_index, affected_vector_index]) < abs(bound - BB[ii, ii]):
                    BB = BB.delete_columns([affected_vector_index, ii])
                    BB = BB.delete_rows([affected_vector_index, ii])
                    monomials.pop(affected_vector_index)
                    monomials.pop(ii)
                    BB = remove_unhelpful(BB, monomials, bound, ii - 1)
                    return BB
    # nothing happened
    return BB


def boneh_durfee(pol, modulus, mm, tt, XX, YY):
    """
    Boneh-Durfee revisited by Herrmann and May.
    Finds a solution (x0, y0) if:
      * d < N^delta
      * |x*y| < e^(7/6)   (roughly)
    Returns (solx, soly) or (0, 0) on failure.
    """
    # substitution (Herman and May)
    PR = PolynomialRing(ZZ, names=('u', 'x', 'y'))
    u, x, y = PR.gens()
    Q = PR.quotient(x * y + 1 - u)  # u = xy + 1
    polZ = Q(pol).lift()

    UU = XX * YY + 1

    # x-shifts
    gg = []
    for kk in range(mm + 1):
        for ii in range(mm - kk + 1):
            xshift = x ** ii * modulus ** (mm - kk) * polZ(u, x, y) ** kk
            gg.append(xshift)
    gg.sort()

    # x-shifts list of monomials
    monomials = []
    for polynomial in gg:
        for monomial in polynomial.monomials():
            if monomial not in monomials:
                monomials.append(monomial)
    monomials.sort()

    # y-shifts (selected by Herman and May)
    for jj in range(1, tt + 1):
        for kk in range(floor(mm / tt) * jj, mm + 1):
            yshift = y ** jj * polZ(u, x, y) ** kk * modulus ** (mm - kk)
            yshift = Q(yshift).lift()
            gg.append(yshift)  # substitution

    # y-shifts list of monomials
    for jj in range(1, tt + 1):
        for kk in range(floor(mm / tt) * jj, mm + 1):
            monomials.append(u ** kk * y ** jj)

    # construct lattice B
    nn = len(monomials)
    BB = Matrix(ZZ, nn)
    for ii in range(nn):
        BB[ii, 0] = gg[ii](0, 0, 0)
        for jj in range(1, ii + 1):
            if monomials[jj] in gg[ii].monomials():
                BB[ii, jj] = gg[ii].monomial_coefficient(monomials[jj]) * monomials[jj](UU, XX, YY)

    # Prototype to reduce the lattice
    if helpful_only:
        BB = remove_unhelpful(BB, monomials, modulus ** mm, nn - 1)
        nn = BB.dimensions()[0]
        if nn == 0:
            return 0, 0

    if debug:
        helpful_vectors(BB, modulus ** mm)
        matrix_overview(BB, modulus ** mm)

    # LLL
    BB = BB.LLL()

    # transform vector i & j -> polynomials 1 & 2
    PR2 = PolynomialRing(ZZ, names=('w', 'z'))
    w, z = PR2.gens()
    pol1 = pol2 = 0
    for jj in range(nn):
        pol1 += monomials[jj](w * z + 1, w, z) * BB[0, jj] / monomials[jj](UU, XX, YY)
        pol2 += monomials[jj](w * z + 1, w, z) * BB[1, jj] / monomials[jj](UU, XX, YY)

    # resultant
    PRq = PolynomialRing(ZZ, 'q')
    q = PRq.gen()
    rr = pol1.resultant(pol2)

    if rr.is_zero() or rr.monomials() == [1]:
        return 0, 0

    rr = rr(q, q)

    # solutions
    soly = rr.roots()
    if len(soly) == 0:
        return 0, 0

    soly = soly[0][0]
    ss = pol1(q, soly)
    solx = ss.roots()
    if len(solx) == 0:
        return 0, 0
    solx = solx[0][0]

    return solx, soly


# --------------------------------------------------------------------------
# High-level recovery.
# --------------------------------------------------------------------------

def _try_params(n, e, c, delta, mm, tt):
    n = Integer(n); e = Integer(e); c = Integer(c)
    PR = PolynomialRing(Zmod(e), names=('x', 'y'))
    x, y = PR.gens()
    # Relation: e*d = 1 + k*phi, phi = n+1-(p+q). Over Z_e:
    #   1 + k*((n+1) - (p+q)) == 0  =>  f(x,y) = 1 + x*(A + y),
    #   A = n+1, root (x0, y0) = (k, -(p+q)).
    # NB: the (n+1)//2 / half-(p+q) variant breaks here due to integer
    # rounding of (n+1)//2, so we use the exact A = n+1 form.
    A = n + 1
    pol = 1 + x * (A + y)

    XX = floor(RR(n) ** delta)
    YY = floor(RR(2) * RR(n) ** 0.5)

    solx, soly = boneh_durfee(pol, e, mm, tt, XX, YY)
    if solx == 0 and soly == 0:
        return None

    # soly = -(p+q)  => p+q = -soly.  Handle sign robustly.
    for pplusq in (Integer(-1) * Integer(soly), Integer(soly)):
        phi = n + 1 - pplusq
        if phi <= 0:
            continue
        if gcd(e, phi) != 1:
            continue
        d_cand = Integer(inverse_mod(e, phi))
        if (e * d_cand) % phi != 1:
            continue
        # verify with a random-ish base
        if pow(Integer(2), e * d_cand, n) != Integer(2) % n:
            continue
        m = int(pow(c, d_cand, n))
        try:
            msg = int(m).to_bytes(16, 'big')
        except OverflowError:
            msg = int(m).to_bytes((int(m).bit_length() + 7) // 8, 'big')
        return int(d_cand), msg
    return None


def recover_bd(n, e, c):
    """
    Recover small private exponent d from (n, e), then decrypt c.
    Returns (d, msg_bytes) with msg_bytes the 16-byte plaintext.
    """
    # delta ~0.27 here; sweep lattice params from cheap to expensive.
    grid = [
        (0.28, 4, 2),
        (0.28, 5, 3),
        (0.28, 6, 3),
        (0.29, 6, 4),
        (0.29, 7, 4),
        (0.30, 7, 5),
    ]
    for (delta, mm, tt) in grid:
        try:
            res = _try_params(n, e, c, delta, mm, tt)
        except Exception as ex:
            res = None
        if res is not None:
            return res
    raise RuntimeError("Boneh-Durfee failed across the tuning grid")


# --------------------------------------------------------------------------
# Self-test.
# --------------------------------------------------------------------------

def _self_test():
    import json, os
    p = os.path.join(os.path.dirname(os.path.abspath(__file__)), "synth_debug.json")
    if not os.path.exists(p):
        print("NO TEST VECTOR")
        return
    with open(p) as f:
        data = json.load(f)

    n = int(data["n_bd"]); e = int(data["e_bd"]); c = int(data["bd_enc"])
    d, msg = recover_bd(n, e, c)

    ok_d = (d == int(data["d_bd"]))
    ok_msg = (msg == bytes.fromhex(data["bd_msg"]))
    key = hashlib.sha256(msg).digest()[:16]
    ok_key = (key.hex() == data["key_bd"])

    print("d recovered :", d)
    print("d expected  :", int(data["d_bd"]))
    print("msg hex     :", msg.hex())
    print("key_bd calc :", key.hex())
    print("key_bd want :", data["key_bd"])
    print("checks d/msg/key:", ok_d, ok_msg, ok_key)
    print("MATCH" if (ok_d and ok_msg and ok_key) else "FAIL")


if __name__ == "__main__":
    _self_test()
