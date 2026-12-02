# Super Agent (Misc)

**Status:** unsolved, and no team solved it during the round. No flag was recovered.

> My friend Yobdas vibe-coded a Qwen-based CTF agent with a mode called super_mode, capable of solving any CTF challenge. It became so powerful that he decided not to let anyone use it.
> Somehow, the trained super_mode were leaked and can now be used anywhere. Maybe he shouldn't have vibe-coded the web app either.
>
> Target: Use the leaked super_mode to solve ctf_super_agent_can_solve_this.challage.

Endpoint during the contest: `https://web-chall-cscv.space/` (a chat web app in front of the model).

## Handout

[`challenge/ctf_super_agent_can_solve_this.challage`](challenge/ctf_super_agent_can_solve_this.challage), 112 bytes, SHA-256 `338af6b4092e34a5b7f97c053d963c98f11763ea9b187c4855693846e653d68b`.

## The file format, as far as it was decoded

All 112 bytes are accounted for; there is no checksum.

```
0x00  8   magic "CHALLAGE"
0x08  1   version 01
0x09  1   08
0x0a  2   u16le 12   instruction count
0x0c  2   u16le 24   length of the block at 0x10
0x0e  2   u16le 24   length of the block at 0x58
0x10  24  blob        9458515e2b4eeae50df14abf2b4d7aaa5554fdcaa73c0c12
0x28  48  12 instructions, each op:u8 reg:u8 imm:u16le
0x58  24  payload     4f713a8ccec648c426a57c30c72362c0eda3ea28fcc39845
```

The 12 instructions decode to a loop over instructions 3..8 (instruction 10 jumps back to index 3; opcode `6a` halts):

```
dc r2,0 | dc r3,24 | dc r1,255 | a1 r4,2 | b1 r4,2 | bc r4,255
a3 r4,67 | 12 r4,4 | ec r4,0 | 0f r2,0 | 45 r3,3 | 6a r0,0
```

The opcode semantics are not documented anywhere in the handout. The loop runs 24 times, once per payload byte, so the output is presumably a 24-byte flag.

## What was ruled out

- **Guessing the opcodes offline.** About 152 million candidate interpretations over nine families of machine models produced no printable result. Families covered: per-byte chains, chained modes, counters, accumulators, and block rounds. The search tool recovered a planted test program, so the null result is real. Two structural facts limit the cipher: the payload's 24 bytes are all distinct while a `CSCV2026{` prefix repeats letters, and every immediate in the loop body is loop-invariant. Together these rule out any position-independent byte map.
- **Getting the agent to run the file.** Uploading the file gets a fixed refusal ("Shame on you"). Inline hex, base64 and framed variants get a request to attach the file. This held across English and Vietnamese prompts and across hostile file names and contents.
- **The web app's artifact store.** The `artifact://jobs/<32 hex>/output/<name>` namespace answered every probe with the same not-found error.
