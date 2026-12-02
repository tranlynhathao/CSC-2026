# Recovery phase: reversing the ransomware unlocker

**Recovery flag:** `CSCV2026{1s_7h15_h4rd_3n0ugh_1081b3dea8d03248f94ec69a6a6778ce}`
**RC4 key:** `414d348f957de542ad2d4155c0b46486bc78369ee05d16b434f3993a88fe56c5`

## Summary

- Every encrypted file is `"CSCV2026" || RC4(key, original)`. There is no nonce and no tag, and one key covers all 43 files on all six hosts. The inventory shows it: the same token file on two hosts has the same ciphertext hash.
- The unlocker hid as `/opt/debug/gdb`, a 4,912-byte static stripped ELF64 with no libc. It asks for a 62-character flag and then decrypts a file in place.
- `key = SHA-256^100000("pepper:v2:kdf:01" || flag)`.
- The flag check reads a 32-byte salt that is all zeros on disk. A SIGTRAP handler fills it at run time with `SHA-256(.text)`, and only an `int3` placed right after input reaches that handler. Under a debugger, or with a software breakpoint in `.text`, the salt comes out different.
- The check is a byte recurrence, `rol8((x[k] + x[k-1]) ^ salt[k % 32], k % 8) == expected[k]`, so it inverts in one pass to the single accepted flag.

Full analysis: [ANALYSIS.md](ANALYSIS.md). The blog post covers the same ground with disassembly.

## Files

| File | What it is |
|---|---|
| [ANALYSIS.md](ANALYSIS.md) | Reversing notes: the six functions, the SIGTRAP salt, the inverted check, key derivation, results, indicators |
| [decrypt.py](decrypt.py) | Standalone decryptor. Reads the unlocker binary, derives the salt, inverts the check, derives the key, and writes `<file>.dec` next to each input. The original is never modified. |
| [team02-ransom-inventory.yaml](team02-ransom-inventory.yaml) | The organisers' list of encrypted files: host, path, SHA-256 of the original (`org_hash`) and of the ciphertext (`enc_hash`) |
| [restore_runbook.txt](restore_runbook.txt) | The 43 unlock commands host by host, then the commands that bring each service back up |
| [pull_decrypt_deploy.sh](pull_decrypt_deploy.sh) | Copies each file off its host, decrypts the copy with the unlocker locally, and pushes it back |
| [remote_decrypt.sh](remote_decrypt.sh) | Runs each host's own `/opt/debug/gdb` over SSH, and only on files that still carry the `CSCV2026` marker, so a re-run is safe |

```sh
python3 decrypt.py path/to/encrypted-file ...   # needs the unlocker as ./gdb or ./rootfs/opt/debug/gdb
```

The unlocker binary is not included. It came from the organisers' hosts. Its SHA-256 is `d65d426feb6918df2da8c02b7b3ecdf6d1d09ef6ad3e5192b4f857a3803ed620`.

## Notes on the scripts

The two shell scripts are the versions that ran on the day, with one change: `remote_decrypt.sh` no longer contains the six root passwords from the organisers' sheet. It reads them from `PASS_102` … `PASS_111`.

Neither script checks the decrypted result against `org_hash`. RC4 with a wrong key does not fail; it returns noise of the right length. A safer loop keeps the ciphertext and refuses to push back any file whose SHA-256 differs from the inventory. That variant is in the blog post.

Order that kept the restore safe: work on a copy; check its hash against `org_hash`; install it with the original owner, group and mode; disable whatever launched the sample (cron or systemd) before restarting anything; restart the service and check it from outside.
