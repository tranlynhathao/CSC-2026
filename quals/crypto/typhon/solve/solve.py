#!/usr/bin/env python3
"""Typhone end-to-end driver: output_typhon.txt -> FLAG.
Runs the verified stage scripts in order (each writes a JSON consumed by the next).
Needs Sage + pycryptodome + fpylll; set DOT_SAGE to a writable dir.
  alpha..iota : stage_front.py  (chain.run, stops before kappa) -> front.json
  kappa       : stage_kappa.py        (Boneh-Durfee, delta=0.27 m=5 t=3)     -> kappa.json
  lambda      : stage_lambda_dec.py   (decrypt params with key_bd)            -> lambda.json
                stage_lambda.py 6 12  (Coppersmith, 6-bit guess, m=t=12)      -> lambda_p.json
  Omega       : stage_omega.py        (MASTER -> AES-GCM verify -> FLAG)
"""
import os, runpy, sys

HERE = os.path.dirname(os.path.abspath(__file__))
os.chdir(HERE)
sys.path.insert(0, HERE)
STEPS = [
    ("stage_front.py", [os.path.join("..", "challenge", "output_typhon.txt")]),
    ("stage_kappa.py", []),
    ("stage_lambda_dec.py", []),
    ("stage_lambda.py", ["6", "12"]),
    ("stage_omega.py", []),
]
for script, args in STEPS:
    print(f"\n=== {script} {' '.join(args)}", flush=True)
    sys.argv = [script] + args
    runpy.run_path(script, run_name="__main__")
