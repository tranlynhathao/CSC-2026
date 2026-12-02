# TYPHON — CSC 2026 Quals (Crypto) — Writeup

**Flag:** `CSCV2026{typh0n_LCG_h4st4d_w13n3r_LFSR_PH_SHA_C2log_RAT_ECDSA_BD_Coppersm1th}`

Recovered fully **offline** from `output_typhon.txt`. Every stage decrypts with
AES-GCM `decrypt_and_verify`, so each recovered key is cryptographically
authenticated by its GCM tag; the final Ω tag verifying is proof the whole
chain and the flag are correct.

## Overview

`challenge_typhon.py` builds a 10-stage **key cascade**. The flag is AES-GCM
encrypted under `MASTER = SHA256(kL ‖ kP ‖ kS ‖ key_cc ‖ key_rat ‖ key_bd ‖ key_cop)`.
Each stage is a distinct textbook crypto weakness; the key you recover in one
stage is the AES-GCM key that decrypts the next stage's ciphertext, so the whole
thing must be solved in order. The flag name lists the chain:
LCG → Håstad → Wiener/LFSR → Pohlig-Hellman → SHA length-extension → C2-log →
RAT-config → ECDSA → Boneh-Durfee → Coppersmith.

## Stage-by-stage

### α — LCG next-output + Håstad broadcast → `Kw`
- `M = 2^127−1`; 5 consecutive outputs `lo` are published. Two unknowns (a,c):
  `a = (s3−s2)(s2−s1)^{-1} mod M`, `c = s2 − a·s1`. Predict the 6th output `x5`.
- `k0 = SHA256(L2B(x5,16))[:16]` decrypts α → `bp` = three 128-bit RSA moduli
  `Hn` and three cubes `Hc = Mh^3 mod n_i` (e=3).
- `Mh = s1` (15 bytes) via **Håstad**: CRT the three `Hc mod Hn`, then exact
  integer cube root (`Mh^3 < n1·n2·n3`). `Kw = SHA256(s1)[:16]`.
- *Gotcha:* the cube root must be an exact integer routine (Newton). A float
  `n**(1/3)` on a 360-bit value is off by ~2^68 and the correction loop hangs.

### γ — GCM nonce reuse + LFSR → `kL`
- `Kw` decrypts γ → `{nw, ew, wc, gn, c1, t1, c2, t2, p1}`.
- **GCM nonce reuse:** `g1` and `g2` use the same key `Gk` and the same nonce
  `GN`, so the keystream repeats. `P1` is published ⇒
  `P2 = C2 ⊕ (C1 ⊕ P1)`; `lf = P2[:8]`. (Wiener on `(nw, ew)`, `dw≈58` bits, is
  an independent way to get `Gk` and confirm.)
- `lf` is 64 output bits of a 32-bit Fibonacci LFSR (taps 32,30,26,24). The first
  32 output bits equal the initial state (LSB-first); reload it and generate the
  next 128 bits → `kL`.

### δ — Pohlig-Hellman DLP → `kP`
- `kL` decrypts δ → `{ph_p=PP, ph_g=2, ph_h=PH}`, with `Px < 2^128`.
- `PP` is a hard-coded 263-bit prime whose **`PP−1` is fully smooth**
  (`2^2·3^4·5·7·…·193`), so Pohlig-Hellman recovers `Px` instantly.
- `kP = L2B(Px,16)`, `KE = SHA256(kP)[:16]`.

### ζ — SHA-256 length extension → `kS`
- `KE` decrypts ζ → `{sha_mac=Sm, sha_msg=SM, secret_len=32}` where
  `Sm = SHA256(SS ‖ SM)` and `SS` is secret (len 32, known).
- Reusing the challenge's own `sha_ext`, append `Se = b"::uid=root::op=exec"`:
  `fM = SHA256(SS ‖ SM ‖ pad ‖ Se)` computed from `Sm` alone. `kS = fM[:16]`,
  `Ke = SHA256(kS)[:16]`.

### η — C2 beacon log → `key_cc`
- `Ke` decrypts η → a shuffled C2 log. Each `"… BEACON #<b> ws-<host> …"` line's
  host name is `hosts[i]`, so it indexes the byte: `key_cc[i] = b`. `Kcc =
  SHA256(key_cc)[:16]`.

### θ — RAT config → `key_rat`
- `Kcc` decrypts θ → a RAT JSON. Module `name` gives the index
  (`mnames_order`), `interval` is the byte: `key_rat[i] = interval`. `Krat =
  SHA256(key_rat)[:16]`.

### ι — ECDSA with 128-bit nonces (HNP) → `de`
- `Krat` decrypts ι → an inner blob; `kS` (from ζ) decrypts its `tx_ct` → 40
  secp256k1 signatures `(r,s,z)` whose nonces are `k = randbelow(1<<128)`.
- `k = s^{-1}z + s^{-1}r·d (mod n)` with `k < 2^128` is a **Hidden Number
  Problem**; a Kannan-embedding lattice (LLL) recovers `d = de`. Verified
  `de·G == pub(Qx,Qy)`. `K_ec = SHA256(L2B(de,32))[:16]`.

### κ — Boneh-Durfee small `d` → `key_bd`
- `K_ec` decrypts κ → `{n,e,c}`, `n` 512-bit, private exponent `d < n^0.27`
  (~135 bits). **Boneh-Durfee** (Herrmann-May lattice) recovers `d`; the
  load-bearing detail is the polynomial `f = 1 + x(A+y)` with `A = n+1` and root
  `y0 = −(p+q)`. `bd_msg = c^d mod n` (16 bytes), `key_bd = SHA256(bd_msg)[:16]`.
  BD is sensitive to `delta`: sweep `delta` near the true `d/n` ratio (0.27),
  an overshoot makes the lattice miss the root.

### λ — Coppersmith known-high-bits → `key_cop`
- `key_bd` decrypts λ → `{n, p_top}`: the top 128 bits of a 256-bit prime `p`
  of the 512-bit `n`. The unknown low 128 bits sit right at the `n^0.25`
  Coppersmith boundary, so brute a few top unknown bits, then a small
  Howgrave-Graham lattice on the remaining (<125-bit) root recovers `p`.
  `key_cop = SHA256(L2B(p,32))[:16]`.

### Ω — the flag
`MASTER = SHA256(kL‖kP‖kS‖key_cc‖key_rat‖key_bd‖key_cop)` decrypts Ω (AES-GCM,
tag verified) → the flag.

## Recovered values (real instance)
```
kL      = 47944dfcec305dc85403a356998b25b5
kP      = baca182163997fbc5796f62b0a23f465
kS      = 76dd36533ce18600c4a36308b6e3de87
key_cc  = 6d134c4ea977c63f94017d4a08b1b0a4
key_rat = 6c1dda87afe2d06cb5486d77144de0b1
de      = 8112524491800452161000796635804670323078761926092192571321597383037955801339
key_bd  = 82f2d491f009d84fb8e217194f7dfd30
key_cop = d4301ba23265e35db6731e9aac05f457
MASTER  = d86b5771b2919ce65c3cd0ee4341f89305a8e0be7bb53e636cd81d5b027900ae
FLAG    = CSCV2026{typh0n_LCG_h4st4d_w13n3r_LFSR_PH_SHA_C2log_RAT_ECDSA_BD_Coppersm1th}
```

## Reproduce
```
cd solve
sage -python solve.py      # runs every stage in order and prints the flag
```
`solve.py` chains the stage scripts, each writing a small JSON file read by the next:
`stage_front.py` (alpha..iota, via `chain.py`) -> `stage_kappa.py` (Boneh-Durfee) ->
`stage_lambda_dec.py` -> `stage_lambda.py` (Coppersmith) -> `stage_omega.py` (flag).
Lattice helpers: `ecdsa_hnp.py` (HNP/fpylll), `boneh_durfee.py`, `coppersmith_p.py`.
Set `DOT_SAGE` to a writable directory if Sage cannot write its cache.

## Root cause / mitigation (per stage)
- LCG is not a CSPRNG (CWE-338); never derive keys from `secrets`-seeded LCG output.
- e=3 with no padding across multiple recipients → Håstad (use OAEP, e=65537).
- **Never reuse an AES-GCM (key,nonce) pair** — it breaks confidentiality (CWE-323).
- Weak RNG/LFSR for keystream (CWE-338); use a CSPRNG.
- DH/DLP modulus must have a large prime factor in `p−1` (avoid smooth order).
- MAC by `SHA256(secret‖msg)` is length-extendable; use HMAC (CWE-328).
- ECDSA nonces must be full-width and uniform (CWE-330); biased/short `k` → HNP.
- RSA `d` must be large (`d > n^0.292`); small `d` → Wiener/Boneh-Durfee (CWE-326).
- Never leak high bits of an RSA prime → Coppersmith factoring.
```
```
