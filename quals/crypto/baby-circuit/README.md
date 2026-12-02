# Baby Circuit (Crypto)

**Status:** unsolved. No flag was recovered.

> While learning zero-knowledge proofs, a student vibe-coded a PLONK prover with an AI and wired it into a hardware accelerator you can tune. It builds, the tests are green, every proof verifies. But does any of it actually run correctly?
>
> The device holds a master key and will only ever tell you one scalar hash and a proof. You get the source of the prover, the verifier and the network launcher; only the device's witness builder ships as a compiled module.
>
> Recover the master key and decrypt the flag.

Endpoint during the contest: `nc 113.20.103.55 1337`.

## Handout

[`challenge/`](challenge/) holds the five files of `baby_circuit.7z` (SHA-256 `c7da295fffad83f42a4da39dbfddcdfde7e53b3ba388788db2688f7b6170ed04`): the launcher `hsm_main.py`, the prover and verifier `plonk_engine.py`, the compiled witness builder `hw_model.cpython-311-x86_64-linux-gnu.so`, a Dockerfile and the organisers' README.

## What was established

- One TCP connection is one session: fresh master registers, MDS matrix, round constants, IV and ciphertext. Two `prove` queries per session.
- Secret registers: `w` (96 bits) and `r1`, `r2` (54 bits each). The AES key is `SHA256(w || r1 || r2)`, each register as 32 bytes big-endian.
- The published relation is `load = r1^2 + A*r1*r2 + B*r2^2 + C*r1 + D*r2 + E (mod p)`. The sponge absorbs `[load, w, nonce1, nonce2]` and the device publishes the first output lane.
- From the published timing model, the nominal setting `(1200 mV, 80 MHz)` violates no stage. The most aggressive legal setting `(1000 mV, 133 MHz)` violates `stage_a`, `stage_e` and `stage_f`. A fault there was the intended lever, but which register each stage feeds is only inside the compiled module.
- The proof's witness polynomials are blinded by random multiples of `X^64 - 1`, so the evaluations in a proof are not raw witness rows.
- The module is a stripped Nuitka build. Its strings name `new_session`, `session_public`, `session_key` and `build_columns`, but give no readable source.

## Where it stopped

The 2^204 key space rules out brute force. The working hypothesis was that the faulted `(1000, 133)` hash is a simpler function of one register: for example, one sponge lane forced to zero. Comparing nominal and faulted hashes from the same session would have tested that. It was not confirmed before the round ended.
