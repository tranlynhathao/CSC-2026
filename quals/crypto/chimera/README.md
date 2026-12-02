# Chimera (Crypto)

**Status:** solved. **Flag:** `CSCV2026{ch1m3r4_h1dd3n_m0dulus_th3n_b1453d_k3yg3n_2026}`

## Challenge

[`challenge/chimera.py`](challenge/chimera.py) models a secure element with a 768-bit RSA key `N = p*q` that is never published. For 200 random 128-bit challenges `c` it publishes the attestation

```
v = 3^(token XOR c) mod N
```

and the RSA encryption of the flag under `e = 65537`. Output: [`challenge/output_chimera.txt`](challenge/output_chimera.txt).

The firmware also states how the "on-die library" generates `p`:

```
p ≡ 17^a (mod M),   0 <= a < ord_M(17),   M = 31721752939659896617792337171084495768312741523809821454149295955199893657462682088273
```

## Solution

### 1. Recover the hidden modulus N

Write `token XOR c` bit by bit. For each bit `j`, `t_j XOR c_j = t_j + c_j - 2 t_j c_j`, so every exponent is an integer affine function of the 128 challenge bits:

```
e_i = (token XOR c_i) = alpha_0 + sum_j beta_j * c_{i,j}
```

with unknown coefficients that are the same for every sample. Any integer vector `k` in the left kernel of the 200 x 129 matrix `[1 | bits(c_i)]` therefore satisfies `sum_i k_i e_i = 0`, and hence

```
prod_{k_i > 0} v_i^{k_i}  ≡  prod_{k_i < 0} v_i^{-k_i}   (mod N)
```

LLL on the kernel basis gives short relations. The two sides are computed over the integers, their difference is a multiple of `N`, and the gcd over a few relations is `N` times small factors (2s here). [`solve/solve.py`](solve/solve.py) does this under Sage; the recovered modulus is [`solve/N.txt`](solve/N.txt) and the raw gcd is in [`solve/relation_gcd.txt`](solve/relation_gcd.txt).

### 2. Factor N using the biased key generation

`ord_M(17) = 21,621,600`, so `p mod M` takes only about 2^24.4 values. For each candidate residue `r_p = 17^a mod M`:

- `r_q = N * r_p^{-1} mod M`;
- write `p = r_p + k*M`, `q = r_q + l*M`; then `N = r_p r_q + M(k r_q + l r_p) + M^2 k l`, which gives a linear relation `k*r_q + l*r_p ≡ Y (mod M)` with `Y = (N - r_p r_q)/M mod M`;
- `k` and `l` are about 2^100, much smaller than `M` (285 bits), so the pair is a close vector in a 2-D lattice. Lagrange reduction plus rounding finds it, and `p = r_p + k*M` is checked by `N % p == 0`.

[`solve/factor_n.py`](solve/factor_n.py) runs this over all `a` in parallel; `a = 13097986` gives the factorisation ([`solve/factor.log`](solve/factor.log), [`solve/pq.txt`](solve/pq.txt)). `python3 factor_n.py test` runs a self-test on a freshly generated key.

### 3. Decrypt

[`solve/decrypt.py`](solve/decrypt.py) checks `p*q == N`, computes `d = e^{-1} mod phi(N)` and decrypts `flag_ct`.

```
$ python3 solve/decrypt.py
N sanity OK
b'CSCV2026{ch1m3r4_h1dd3n_m0dulus_th3n_b1453d_k3yg3n_2026}'
```

## Run

```sh
cd solve
sage -python solve.py        # prints N (already saved as N.txt)
python3 factor_n.py          # writes pq.txt (searches all 21,621,600 residues in parallel)
python3 decrypt.py
```

## Root cause

- An exponent that is an affine function of public data leaks linear relations between outputs, which reveal the modulus even when `N` is kept secret.
- Constraining `p mod M` to a small subgroup means `p mod M`, a 285-bit value, carries only about 24 bits of entropy. With that residue known, the unknown parts of `p` and `q` are small enough for a 2-D lattice to find them (CWE-331, insufficient entropy).
