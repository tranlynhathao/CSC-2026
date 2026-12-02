#!/usr/bin/env python3
"""kappa: Boneh-Durfee on real params from front.json. Uses boneh_durfee lattice."""
import json, sys, os, time, hashlib
sys.path.insert(0, os.path.dirname(os.path.abspath(__file__)))
from sage.all import *
import boneh_durfee as B
R = json.load(open('front.json'))
kd = eval(R['_kappa']) if isinstance(R['_kappa'], str) else R['_kappa']
n, e, c = int(kd['n']), int(kd['e']), int(kd['c'])
grid = [(0.27,5,3),(0.27,6,3),(0.275,7,3),(0.28,8,4)]
if len(sys.argv) > 1: grid = [tuple(eval(sys.argv[1]))]
for (delta, mm, tt) in grid:
    t0 = time.time()
    res = B._try_params(n, e, c, delta, mm, tt)
    print(f"delta={delta} m={mm} t={tt} -> {'OK' if res else 'fail'} {time.time()-t0:.1f}s", flush=True)
    if res:
        d, msg = res
        assert pow(pow(2, e, n), d, n) == 2
        assert pow(int.from_bytes(msg,'big'), e, n) == c
        print("d bits", d.bit_length(), "d =", d)
        print("bd_msg =", msg.hex(), " key_bd =", hashlib.sha256(msg).digest()[:16].hex())
        json.dump({'d': str(d), 'bd_msg': msg.hex()}, open('kappa.json','w'))
        break
