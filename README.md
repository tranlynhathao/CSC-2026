# CSC 2026: Cybersecurity Student Contest (Sinh viên An ninh mạng 2026)

Source, solvers and write-ups from team **HCMUS-ForFreeFood** (HCMUS, team02 in the finals) at the Cybersecurity Student Contest 2026, category A.

Full write-up of the finals: <https://tranlynhathao.github.io/blog/2026/csc-2026/>

| Round | Date | Format | Contents |
|---|---|---|---|
| [Qualifier](quals/) | 25 Sep 2026 | Jeopardy | 7 challenges: 3 solved, 1 verified only on a local instance, 3 unsolved |
| [Finals](finals/) | 16 Oct 2026 | Recovery phase (ransomware), then attack-defence | Ransomware unlocker reversed and 43 files restored; payslip portal exploit chain |

The team received the **Category A consolation prize** at the finals.

## Layout

```
quals/
  crypto/typhon/          solved      10-stage key cascade (LCG, Hastad, LFSR, Pohlig-Hellman, ... Coppersmith)
  crypto/chimera/         solved      hidden RSA modulus recovered from attestations, then biased keygen
  crypto/baby-circuit/    unsolved    PLONK prover + fault-injectable hardware model
  crypto/residuegate/     unsolved    handout too large to mirror, partial analysis
  web/exam-score/         local only  LFI -> jsreport child template -> prototype gadget -> RCE
  misc/bank/              solved      prompt injection against a banking chatbot
  misc/super-agent/       unsolved    112-byte custom bytecode handout
finals/
  1-recovery-ransomware/  unlocker analysis, decryptor, inventory, restore scripts
  2-attack-defense/       payslip portal source + padding-oracle -> template file write -> yaegi RCE exploit
```

Each challenge folder has the same shape where it applies: `challenge/` holds the files the organisers handed out, unmodified; `solve/` or a single solver script holds our code; `WRITEUP.md` or `README.md` explains the solution and its status.

## Status legend

- **solved**: the flag was recovered and is reproducible from the files in the folder.
- **local only**: the exploit chain runs end to end against the handout built locally, but the remote instance was unreachable during the contest, so no real flag was captured.
- **unsolved**: notes on what was established; no flag.

## What is not in this repository

Left out on purpose:

- Credentials from the organisers' team sheet (host root passwords, VPN and pfSense accounts, scoreboard token). Scripts that used them now read them from environment variables.
- Organiser handouts too large for GitHub (Residuegate, ~520 MB). Their SHA-256 is recorded in the challenge README.
- Raw host captures from the finals network, preparation material from other events, and the team's paperwork.

Flags printed here are from a finished contest whose infrastructure has been shut down.
