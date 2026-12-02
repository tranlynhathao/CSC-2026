#!/usr/bin/env python3
"""Factor N using p = 17^a (mod M): per-a 2D CVP on k*r_q + l*r_p = Y (mod M)."""
import sys, os
from multiprocessing import Pool

M = 31721752939659896617792337171084495768312741523809821454149295955199893657462682088273
ORD = 21621600
N = int(open(os.path.join(os.path.dirname(os.path.abspath(__file__)), "N.txt")).read()) if len(sys.argv) < 2 or sys.argv[1] != "test" else None


def try_residue(N, rp):
    try:
        inv = pow(rp, -1, M)
    except ValueError:
        return None
    rq = N * inv % M
    Y = (N - rp * rq) // M % M
    u = rq * inv % M          # l = w - k*u (mod M)
    w = Y * inv % M
    # lattice points (k, k*u - m*M); want close to (0, w)
    a, b = (1, u), (0, M)
    while True:  # Lagrange reduction
        na, nb = a[0]**2 + a[1]**2, b[0]**2 + b[1]**2
        if na > nb:
            a, b, na, nb = b, a, nb, na
        mu = (2 * (a[0]*b[0] + a[1]*b[1]) + na) // (2 * na)
        if mu == 0:
            break
        b = (b[0] - mu*a[0], b[1] - mu*a[1])
        if b[0]**2 + b[1]**2 >= na:
            break
    det = a[0]*b[1] - a[1]*b[0]
    t0, t1 = 0, w
    n1 = t0*b[1] - t1*b[0]; n2 = a[0]*t1 - a[1]*t0
    if det < 0:
        det, n1, n2 = -det, -n1, -n2
    c1 = (2*n1 + det) // (2*det); c2 = (2*n2 + det) // (2*det)
    for d1 in (-1, 0, 1):
        for d2 in (-1, 0, 1):
            k = (c1+d1)*a[0] + (c2+d2)*b[0]
            for kk in (k, -k):
                if kk > 0:
                    p = rp + kk*M
                    if N % p == 0 and 1 < p < N:
                        return p
    return None


def work(args):
    N, lo, hi = args
    rp = pow(17, lo, M)
    for a in range(lo, hi):
        p = try_residue(N, rp)
        if p:
            return a, p
        rp = rp * 17 % M
    return None


if __name__ == "__main__":
    if N is None:
        import random
        from sympy import isprime
        a = random.randrange(ORD); rp = pow(17, a, M)
        while True:
            p = rp + random.randrange(1 << 98, 1 << 99) * M
            if p.bit_length() == 384 and isprime(p): break
        while True:
            q = random.getrandbits(384) | (1 << 383) | 1
            if isprime(q): break
        print("self-test", try_residue(p*q, rp) == p)
        sys.exit()
    step = 50000
    jobs = [(N, lo, min(lo+step, ORD)) for lo in range(0, ORD, step)]
    with Pool(os.cpu_count()) as pool:
        for r in pool.imap_unordered(work, jobs):
            if r:
                a, p = r
                print("a =", a); print("p =", p); print("q =", N // p)
                open(os.path.join(os.path.dirname(os.path.abspath(__file__)), "pq.txt"), "w").write(f"{p}\n{N//p}\n")
                pool.terminate(); break
