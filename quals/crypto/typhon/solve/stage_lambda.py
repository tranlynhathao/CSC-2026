#!/usr/bin/env python3
"""lambda: p = p_top*2^128 + x0, x0<2^128. Guess top K bits of x0, then
Howgrave-Graham lattice (f=base+x mod p, shifts n^(m-i) f^i, x^j f^m) with a
centered bound |x|<2^(127-K). Accept only if n % p == 0."""
import json, sys, time, hashlib
from sage.all import ZZ, PolynomialRing, Matrix, Integer
ld = json.load(open('lambda.json'))
n = Integer(ld['n']); p_top = Integer(ld['p_top'])
K = int(sys.argv[1]) if len(sys.argv)>1 else 6
m = int(sys.argv[2]) if len(sys.argv)>2 else 12
t = m
u = 128 - K
Zx = PolynomialRing(ZZ,'x'); x = Zx.gen()
X = Integer(2)**(u-1)
def attempt(g):
    base = (p_top << 128) + (Integer(g) << u) + X   # centered
    f = base + x
    polys = [n**(m-i) * f**i for i in range(m+1)] + [x**j * f**m for j in range(1,t+1)]
    d = len(polys)
    M = Matrix(ZZ, d, d)
    for r,pl in enumerate(polys):
        for cidx,co in enumerate(pl(x*X).list()): M[r,cidx]=co
    M = M.LLL()
    for row in range(min(3,d)):
        h = sum((M[row][i] // X**i) * x**i for i in range(d))
        for root,_ in h.roots():
            p = base + root
            if p > 1 and n % p == 0: return int(p)
    return None
t0=time.time()
for g in range(2**K):
    p = attempt(g)
    if p:
        q = int(n)//p
        assert p*q == int(n) and p >> 128 == int(p_top)
        print(f"FOUND at guess {g} after {time.time()-t0:.1f}s; p bits {p.bit_length()}")
        print("key_cop =", hashlib.sha256(p.to_bytes(32,'big')).digest()[:16].hex())
        json.dump({'p_cop': str(p)}, open('lambda_p.json','w'))
        break
    if g == 0: print(f"one attempt {time.time()-t0:.2f}s", flush=True)
else:
    print("not found")
