# CSCV2026 ransomware: finding the decryptor and recovering the files

This document explains, in detail, how the `CSCV2026` decryptor was found on the
extracted `edge-proxy` rootfs, what the binary actually does, and how the four
encrypted files were recovered.

---

## 1. Starting point

The whole host was pulled into a rootfs tree:

```
services/edge-proxy/rootfs/
```

During triage, four files stood out because they were not their normal selves —
`nginx.conf` and `mime.types` were reported as *binary*, and `usr/sbin/nginx`
(which should be `\x7fELF`) was not an ELF. All four began with the same 8-byte
tag:

```
43 53 43 56 32 30 32 36   =   "CSCV2026"
```

The matching files were:

| File | Size on disk |
|---|---|
| `rootfs/etc/nginx/nginx.conf` | 1536 |
| `rootfs/etc/nginx/mime.types` | 3965 |
| `rootfs/usr/sbin/nginx` | 1240560 |
| `rootfs/var/www/cms/index.html` | 277 |

Everything else that the "ransomware" touched was nginx/web-facing. The `CSCV2026`
tag is the encryptor's marker: `magic (8 bytes) || ciphertext`.

## 2. Locating the decryptor

Triage of recently-modified, non-stock files turned up a fake debugger:

```
rootfs/opt/debug/gdb        4912 bytes   (a real gdb is megabytes)
```

Fingerprinting it showed it is a real Linux ELF:

* `7f 45 4c 46 02 01 01 …` — ELF64, little-endian, `ET_EXEC`
* architecture x86-64, statically linked (no libc — it talks to the kernel via
  raw `syscall` instructions)
* MD5    `21d7e5f559747ab821262b66c89d2485`
* SHA256 `d65d426feb6918df2da8c02b7b3ecdf6d1d09ef6ad3e5192b4f857a3803ed620`

Extracting printable strings gave the game away:

```
Enter the flag: Correct! You got it.
Nope. Try again.
Unlocked ->
(could not open that file)
pepper:v2:kdf:01
```

So `/opt/debug/gdb` is not a debugger at all — it is the ransomware **unlock
tool**: it asks for a 62-character "flag", and if it is right it decrypts the file
you name on the command line.

## 3. Reversing the binary

The binary has only 6 functions:

| Address | Size | Role |
|---|---|---|
| `0x4000b0` | 0x3fa | `start` (entry point, no libc) |
| `0x4004aa` | 0x99  | key derivation (`sub_4004AA`) |
| `0x400543` | 0xcf  | RC4 (`sub_400543`) |
| `0x400612` | 0x1b  | SIGTRAP handler (`sub_400612`) |
| `0x40062d` | 0x07  | `sigreturn` thunk (`sub_40062D`) |
| `0x400634` | 0x262 | SHA-256 (`sub_400634`) |

### 3.1 `sub_400634` = SHA-256

It is a textbook SHA-256: 64-byte block padding with `0x80` and a big-endian
`8 * length`, the eight IV words, the `K` constant table, `ROR 25/11/6` and
`ROR 22/13/2`, and a big-endian output. Signature in pseudocode: `sha256(in, len, out)`.

### 3.2 `sub_400543` = RC4

The classic KSA/PRGA:

* KSA: `S = [0..255]`, then `j = (j + S[i] + key[i % keylen]) & 0xff`, swap.
* PRGA: `i=(i+1)&0xff`, `j=(j+S[i])&0xff`, swap, output `^ S[(S[i]+S[j])&0xff]`.

The key is 32 bytes; the state is re-initialised (full KSA) on every call.

### 3.3 `sub_4004AA` = key derivation (KDF)

```c
copy 16 bytes from buf+94          // buf+94 = "pepper:v2:kdf:01"
append the entered flag            // qword_4011FD bytes
sha256(that_buffer, 16 + len)      // first pass over pepper||flag
for (i = 99999; i; --i)
    sha256(prev_digest, 32)        // 99,999 further passes over its own output
```

So the RC4 key is:

```
key = SHA256^100000("pepper:v2:kdf:01" || flag)
```

### 3.4 `start` = the driver

In order:

1. Installs a handler for signal 5 (**SIGTRAP**) → `sub_400612`, with
   `sub_40062D` as the restorer.
2. Writes `"Enter the flag: "`, reads up to 255 bytes from stdin, strips the
   newline, and records the length in `qword_4011FD`.
3. **Executes `int 3`** (a trap — see §3.5).
4. Runs a validation loop over 62 bytes.
5. If the flag is correct, prints `Correct! You got it.`; then, if a filename was
   given, it opens it, checks for the 8-byte `CSCV2026` header, strips it,
   RC4-decrypts the rest in place with the derived key, writes it back, and prints
   `Unlocked -> <file>`.
6. Otherwise it prints `Nope. Try again.`

### 3.5 The anti-debug trick (this is the important part)

The validation depends on a 32-byte table at `byte_4011D8`. In the **file on
disk that table is all zeros** — it lives in `.bss` and has no initialiser.

The `int 3` in step 3 fires `SIGTRAP`. The installed handler is tiny:

```c
sub_400612() {  sha256(0x4000b0, 0x7e6, &byte_4011D8);  }
```

i.e. it computes `SHA256(.text)` — the whole 0x7e6 bytes of code starting at the
entry point `0x4000b0` — and writes that 32-byte digest into `byte_4011D8`, then
`sigreturn` resumes right after the `int 3`. So the "salt" used by the validator
only exists at runtime and only if the trap handler runs. That is why a naive
static read of the table gives zeros and the recovered flag is wrong.

For this exact binary:

```
salt = SHA256(0x4000b0 .. 0x4000b0+0x7e6)
     = 5342b1a6 7040bbce 778ecf6b 86f17c10
       58451069 9f9e3a13 feb09476 8b3a6cbf
```

## 4. Recovering the flag

The validator is a **sequential single-byte recurrence**, not a hash, so it can
be inverted. For each `k` from `0` to `61`:

```
al = input[k]
al = al + prev                 # prev = input[k-1], input[-1] = 0
al = al XOR salt[k & 0x1f]
al = rol8(al, k & 7)
al = al XOR expected[k]        # expected[] is the 62-byte table at 0x401000
acc = acc OR al
prev = input[k]
```

The check is `length == 62 AND acc == 0`. Because `acc` is a bitwise **OR** of all
62 terms, `acc == 0` forces *every* `al` to be 0. Setting `al = 0` and rearranging:

```
( input[k] + input[k-1] ) XOR salt[k & 0x1f] == ror8( expected[k], k & 7 )
=> input[k] = ( ror8(expected[k], k & 7) XOR salt[k & 0x1f] ) - input[k-1]   (mod 256)
```

Iterating that with `prev = 0` yields all 62 bytes. The result is a clean ASCII
flag:

```
CSCV2026{1s_7h15_h4rd_3n0ugh_1081b3dea8d03248f94ec69a6a6778ce}
```

(Tables used: `expected` = the 62 bytes at file/vaddr `0x401000`; `salt` = the
SHA-256 of `.text` from §3.5.)

## 5. Deriving the key and decrypting

```
key = SHA256 iterated 100000 times, seeded with "pepper:v2:kdf:01" + flag
    = 414d348f 957de542 ad2d4155 c0b46486
      bc78369e e05d16b4 34f3993a 88fe56c5
```

Then for each encrypted file:

```
plaintext = RC4( key , file_bytes[8:] )      # drop the 8-byte "CSCV2026" tag
```

## 6. Results

| File | Ciphertext | Plaintext | Type |
|---|---|---|---|
| `etc/nginx/nginx.conf` | 1536 | 1528 | nginx config |
| `etc/nginx/mime.types` | 3965 | 3957 | nginx MIME map |
| `usr/sbin/nginx` | 1240560 | 1240552 | ELF binary |
| `var/www/cms/index.html` | 277 | 269 | HTML |

Sanity checks: `nginx.conf` starts `user  www-data;`, `mime.types` starts
`.types {`, `nginx` starts `\x7fELF`, `index.html` starts `<!doctype html> …
MegaCorp CMS`.

## 7. Indicators of compromise

| Indicator | Value |
|---|---|
| File magic | `CSCV2026` (8 bytes at offset 0) |
| Encrypted files | `etc/nginx/{nginx.conf,mime.types}`, `usr/sbin/nginx`, `var/www/cms/index.html` |
| Unlocker | `/opt/debug/gdb` (4912 B, static ELF64) |
| KDF prefix | `pepper:v2:kdf:01` |
| Key derivation | `SHA256` x100000 |
| Stream cipher | RC4 (32-byte key) |
| Runtime salt | `SHA256(.text @0x4000b0, 0x7e6)` |
| Flag | `CSCV2026{1s_7h15_h4rd_3n0ugh_1081b3dea8d03248f94ec69a6a6778ce}` |
| RC4 key | `414d348f957de542ad2d4155c0b46486bc78369ee05d16b434f3993a88fe56c5` |
