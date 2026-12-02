#!/usr/bin/env python3
"""Omega: MASTER = sha256(kL+kP+kS+key_cc+key_rat+key_bd+key_cop) -> AES-GCM verify -> FLAG."""
import json, hashlib, os
from Crypto.Cipher import AES
out = json.load(open(os.path.join(os.path.dirname(os.path.abspath(__file__)), '..', 'challenge', 'output_typhon.txt')))
F = json.load(open('front.json'))
bd_msg = bytes.fromhex(json.load(open('kappa.json'))['bd_msg'])
p = int(json.load(open('lambda_p.json'))['p_cop'])
ld = json.load(open('lambda.json')); assert ld['n'] % p == 0
h = lambda k: bytes.fromhex(F[k])
key_bd = hashlib.sha256(bd_msg).digest()[:16]
key_cop = hashlib.sha256(p.to_bytes(32,'big')).digest()[:16]
MASTER = hashlib.sha256(h('kL')+h('kP')+h('kS')+h('key_cc')+h('key_rat')+key_bd+key_cop).digest()
O = out['Ω']
flag = AES.new(MASTER, AES.MODE_GCM, nonce=bytes.fromhex(O['N'])).decrypt_and_verify(bytes.fromhex(O['C']), bytes.fromhex(O['T']))
print("MASTER =", MASTER.hex()); print("Omega GCM tag OK"); print("FLAG =", flag.decode())
