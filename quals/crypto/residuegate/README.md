# Residuegate (Crypto)

**Status:** unsolved. No flag was recovered.

> Fomo harder. Hack smarter. Explore everything.

Endpoint during the contest: `http://113.20.103.55:5000`.

## Handout

The organisers' archive `give_to_player.tar.gz` is about 520 MB, almost all of it the service binary `local-server/residuegate-hard` (554,603,352 bytes, a stripped x86-64 Rust/axum ELF). It is too large for this repository and is not mirrored. SHA-256 of the copy we had: `be2d65bbbc2f8f7ab252de52c1bc717833afb7efa87133d1c1bccea0299088c0`. Google Drive's download quota was exhausted for most of the round, so the archive arrived late and incomplete. The binary was recovered from the partial tar; its size matches the tar header.

[`challenge/`](challenge/) keeps the small files from the archive: `docker-compose.yml`, `local-server/Dockerfile` and the badge data in `local-data/` (`base_badge.png`, `qwen_cache.json`, `qwen_cache.bin`, `manifest.txt`).

## What was established

- `base_badge.png` is a 32x32 RGB image in exactly two colours. The cache metadata (`residuegate-qwen-cache-v1`) describes 16 variants, 12-dimensional embeddings, an L-infinity perturbation bound of 8 per byte, a 4-class integer linear head, and a required margin of 12.
- The layout that matches the metadata and the file size is `magic "RGQWEN1\0" || base_digest[32] || 16 x (variant_digest[32] || vector_i8[12])`.
- Scoring every variant with the linear head, `logits[c] = W[c]·v + b[c]`, exactly one variant, index 6, reaches target class 3 with margin at least 12. This matches the metadata's statement that only one variant is accepted.
- The service's obfuscated routes (`/feature_<hash>`) were mapped from the binary. They cover a session, public parameters, a slot, an encrypted evaluation, and an upload.

## Where it stopped

The remote service was not reachable from the environment the analysis ran in. The binary needs x86-64 Linux, and no such runtime was available in time. The relation between the accepted variant and what the upload endpoint verifies was not finished.
