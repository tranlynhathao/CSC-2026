import json, hashlib, os
from Crypto.Cipher import AES
out = json.load(open(os.path.join(os.path.dirname(os.path.abspath(__file__)), '..', 'challenge', 'output_typhon.txt')))
bd_msg = bytes.fromhex(json.load(open('kappa.json'))['bd_msg'])
key_bd = hashlib.sha256(bd_msg).digest()[:16]
L = out['λ']['Φ']
ld = json.loads(AES.new(key_bd, AES.MODE_GCM, nonce=bytes.fromhex(L['N'])).decrypt_and_verify(bytes.fromhex(L['C']), bytes.fromhex(L['T'])))
print("lambda GCM tag OK")
json.dump(ld, open('lambda.json','w'))
n=ld['n']; pt=ld['p_top']
print({k:(v if k not in('n',) else f'{v.bit_length()}b') for k,v in ld.items() if k!='p_top'}, 'p_top bits', pt.bit_length())
