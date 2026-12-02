import hashlib
import os
import struct
import sys


def ror8(x, n):
    n &= 7
    return ((x >> n) | (x << (8 - n))) & 0xFF


def vaddr_to_off(blob, vaddr):
    phoff = struct.unpack_from("<Q", blob, 0x20)[0]
    phentsize = struct.unpack_from("<H", blob, 0x36)[0]
    phnum = struct.unpack_from("<H", blob, 0x38)[0]
    for i in range(phnum):
        base = phoff + i * phentsize
        p_type = struct.unpack_from("<I", blob, base)[0]
        if p_type != 1:
            continue
        p_offset = struct.unpack_from("<Q", blob, base + 8)[0]
        p_vaddr = struct.unpack_from("<Q", blob, base + 16)[0]
        p_filesz = struct.unpack_from("<Q", blob, base + 32)[0]
        if p_vaddr <= vaddr < p_vaddr + p_filesz:
            return p_offset + (vaddr - p_vaddr)
    raise ValueError("vaddr 0x%x not mapped" % vaddr)


def recover_flag(gdb_path):
    blob = open(gdb_path, "rb").read()
    text_off = vaddr_to_off(blob, 0x4000B0)
    salt = hashlib.sha256(blob[text_off : text_off + 0x7E6]).digest()
    exp_off = vaddr_to_off(blob, 0x401000)
    exp = blob[exp_off : exp_off + 62]
    flag = bytearray()
    prev = 0
    for k in range(62):
        cur = ((ror8(exp[k], k & 7) ^ salt[k & 0x1F]) - prev) & 0xFF
        flag.append(cur)
        prev = cur
    return bytes(flag)


def derive_key(flag):
    d = hashlib.sha256(b"pepper:v2:kdf:01" + flag).digest()
    for _ in range(99999):
        d = hashlib.sha256(d).digest()
    return d


def rc4(key, data):
    S = list(range(256))
    j = 0
    for i in range(256):
        j = (j + S[i] + key[i % len(key)]) & 0xFF
        S[i], S[j] = S[j], S[i]
    out = bytearray(len(data))
    i = j = 0
    for n, b in enumerate(data):
        i = (i + 1) & 0xFF
        j = (j + S[i]) & 0xFF
        S[i], S[j] = S[j], S[i]
        out[n] = b ^ S[(S[i] + S[j]) & 0xFF]
    return bytes(out)


def main(argv):
    here = os.path.dirname(os.path.abspath(__file__))
    gdb = os.path.join(here, "rootfs", "opt", "debug", "gdb")
    if not os.path.isfile(gdb):
        gdb = os.path.join(here, "gdb")
    if not os.path.isfile(gdb):
        print("gdb not found: " + gdb)
        return 1
    flag = recover_flag(gdb)
    print("flag: " + flag.decode("ascii", "replace"))
    key = derive_key(flag)
    for f in argv[1:]:
        data = open(f, "rb").read()
        if data[:8] != b"CSCV2026":
            print("skip (no CSCV2026 magic): " + f)
            continue
        plain = rc4(key, data[8:])
        out = f + ".dec"
        open(out, "wb").write(plain)
        print("restored %s -> %s (%d bytes)" % (f, out, len(plain)))
    return 0


if __name__ == "__main__":
    raise SystemExit(main(sys.argv))
