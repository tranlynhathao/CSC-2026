#!/usr/bin/env python3
"""Run chain stages alpha..iota on the REAL output (GCM tags verified by
decrypt_and_verify), then decrypt kappa params. Dumps front.json."""
import json, sys, os
sys.path.insert(0, os.path.dirname(os.path.abspath(__file__)))
import chain as C

class Stop(Exception): pass
def _bd(n,e,c): raise Stop()
C._run_bd = _bd
out = json.load(open(sys.argv[1] if len(sys.argv)>1 else os.path.join(os.path.dirname(os.path.abspath(__file__)), '..', 'challenge', 'output_typhon.txt')))
R = {}
orig_run = C.run
try:
    # run() populates R internally; capture via monkeypatching sha of kappa
    res = None
    import types
    def run_capture():
        try:
            return C.run(out, lattice=True, verbose=True)
        except Stop:
            return None
    # re-implement capture: run() doesn't expose R on exception, so wrap _run_bd to grab frame locals
    import inspect
    def _bd2(n,e,c):
        fr = inspect.currentframe().f_back
        R.update({k:v for k,v in fr.f_locals['R'].items() if not k.startswith('_sigs')})
        raise Stop()
    C._run_bd = _bd2
    run_capture()
finally:
    pass
json.dump(R, open('front.json','w'), indent=1, default=str)
for k in ['k0','s1','Kw','lf','kL','Px','kP','KE','kS','Ke','key_cc','Kcc','key_rat','Krat','de','K_ec']:
    print(f"{k:8} = {R.get(k)}")
kd = R['_kappa']
print("kappa n bits", kd['n'].bit_length(), "e bits", kd['e'].bit_length())
