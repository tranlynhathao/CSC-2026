# CSC 2026 qualifier

Jeopardy round, 25 September 2026. Flag format `CSCV2026{...}`. Every challenge below was worth 500 points (dynamic scoring) when it was downloaded.

| Challenge | Category | Status | Flag | Folder |
|---|---|---|---|---|
| Typhon | Crypto | solved | `CSCV2026{typh0n_LCG_h4st4d_w13n3r_LFSR_PH_SHA_C2log_RAT_ECDSA_BD_Coppersm1th}` | [crypto/typhon](crypto/typhon/) |
| Chimera | Crypto | solved | `CSCV2026{ch1m3r4_h1dd3n_m0dulus_th3n_b1453d_k3yg3n_2026}` | [crypto/chimera](crypto/chimera/) |
| Bank (GemOA Bot) | Misc | solved | `CSCV2026{c3ee44888b3ba940a49751fea88a1520}` | [misc/bank](misc/bank/) |
| Exam Score | Web | local only | not captured (remote unreachable) | [web/exam-score](web/exam-score/) |
| Baby Circuit | Crypto | unsolved | none | [crypto/baby-circuit](crypto/baby-circuit/) |
| Residuegate | Crypto | unsolved | none | [crypto/residuegate](crypto/residuegate/) |
| Super Agent | Misc | unsolved | none | [misc/super-agent](misc/super-agent/) |

## Reproducing

- Python 3.10+ with `pycryptodome` and `sympy` covers most scripts.
- The lattice stages (Typhon's ECDSA/Boneh-Durfee/Coppersmith stages, Chimera's modulus recovery) need [SageMath](https://www.sagemath.org/) with `fpylll`. Run them with `sage -python <script>`. Set `DOT_SAGE` to a writable directory if Sage complains about its cache.
- Exam Score's local lab needs Node.js; the full handout needs Docker (see its README).
