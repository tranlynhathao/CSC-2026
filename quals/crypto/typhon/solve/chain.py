#!/usr/bin/env python3
"""
TYPHON cascade solver — main chain (non-lattice stages) + orchestration.
Stages: alpha(LCG+Hastad) -> gamma(GCM-nonce-reuse+LFSR) -> delta(Pohlig-Hellman DLP)
        -> zeta(SHA256 length-extension) -> eta(CC-log) -> theta(RAT-config)
        -> iota(ECDSA HNP) -> kappa(Boneh-Durfee) -> lambda(Coppersmith) -> Omega(flag).

Lattice stages (iota/kappa/lambda) are delegated to helper modules; if unavailable,
answers can be injected from a KAT dict for synthetic verification.
"""
import hashlib, json, struct, re, sys, os
from hashlib import sha256
from Crypto.Cipher import AES

def B2L(b): return int.from_bytes(b, 'big')
def L2B(n, l=None):
    if l is None:
        l = (n.bit_length() + 7) // 8 or 1
    return int(n).to_bytes(l, 'big')

# secp256k1
EP=0xFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFEFFFFFC2F
EN=0xFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFEBAAEDCE6AF48A03BBFD25E8CD0364141
EGx=0x79BE667EF9DCBBAC55A06295CE870B07029BFCDB2DCE28D959F2815B16F81798
EGy=0x483ADA7726A3C4655DA4FBFC0E1108A8FD17B448A68554199C47D08FFB10D4B8
def _add(A,B,p=EP):
    if A is None:return B
    if B is None:return A
    x1,y1=A;x2,y2=B
    if x1==x2:
        if (y1+y2)%p==0:return None
        l=3*x1*x1*pow(2*y1,-1,p)%p
    else:l=(y2-y1)*pow(x2-x1,-1,p)%p
    x3=(l*l-x1-x2)%p;return x3,(l*(x1-x3)-y1)%p
def _mul(k,T,p=EP):
    R,Q=None,T
    while k:
        if k&1:R=_add(R,Q,p)
        Q=_add(Q,Q,p);k>>=1
    return R

# ---- exact SHA-256 internals copied from challenge (for length extension) ----
SK=[0x428a2f98,0x71374491,0xb5c0fbcf,0xe9b5dba5,0x3956c25b,0x59f111f1,0x923f82a4,0xab1c5ed5,0xd807aa98,0x12835b01,0x243185be,0x550c7dc3,0x72be5d74,0x80deb1fe,0x9bdc06a7,0xc19bf174,0xe49b69c1,0xefbe4786,0x0fc19dc6,0x240ca1cc,0x2de92c6f,0x4a7484aa,0x5cb0a9dc,0x76f988da,0x983e5152,0xa831c66d,0xb00327c8,0xbf597fc7,0xc6e00bf3,0xd5a79147,0x06ca6351,0x14292967,0x27b70a85,0x2e1b2138,0x4d2c6dfc,0x53380d13,0x650a7354,0x766a0abb,0x81c2c92e,0x92722c85,0xa2bfe8a1,0xa81a664b,0xc24b8b70,0xc76c51a3,0xd192e819,0xd6990624,0xf40e3585,0x106aa070,0x19a4c116,0x1e376c08,0x2748774c,0x34b0bcb5,0x391c0cb3,0x4ed8aa4a,0x5b9cca4f,0x682e6ff3,0x748f82ee,0x78a5636f,0x84c87814,0x8cc70208,0x90befffa,0xa4506ceb,0xbef9a3f7,0xc67178f2]
rr=lambda x,n:((x>>n)|(x<<(32-n)))&0xFFFFFFFF
def _sc(st,bl):
    w=list(struct.unpack('>16I',bl))
    for i in range(16,64):w.append((w[i-16]+(rr(w[i-15],7)^rr(w[i-15],18)^(w[i-15]>>3))+w[i-7]+(rr(w[i-2],17)^rr(w[i-2],19)^(w[i-2]>>10)))&0xFFFFFFFF)
    a,b,c,d,e,f,g,h=st
    for i in range(64):
        t1=(h+(rr(e,6)^rr(e,11)^rr(e,25))+((e&f)^(~e&g))+SK[i]+w[i])&0xFFFFFFFF
        t2=((rr(a,2)^rr(a,13)^rr(a,22))+((a&b)^(a&c)^(b&c)))&0xFFFFFFFF
        h=g;g=f;f=e;e=(d+t1)&0xFFFFFFFF;d=c;c=b;b=a;a=(t1+t2)&0xFFFFFFFF
    return[(st[i]+v)&0xFFFFFFFF for i,v in enumerate([a,b,c,d,e,f,g,h])]
def sp(n):return b'\x80'+b'\x00'*((55-n)%64)+struct.pack('>Q',n*8)
def sha_ext(mh,sl,om,ex):
    il=sl+len(om);tot=il+len(sp(il))
    st=[int.from_bytes(bytes.fromhex(mh)[i:i+4],'big') for i in range(0,32,4)]
    bl=ex+sp(tot+len(ex))
    for i in range(0,len(bl),64):st=_sc(st,bl[i:i+64])
    return b''.join(struct.pack('>I',s) for s in st)

# ---- LFSR (faithful copy of challenge lb/lB, state passed explicitly) ----
LT=[32,30,26,24]
class LFSR:
    def __init__(self, state): self.s=state & 0xFFFFFFFF
    def bit(self):
        b=self.s&1; fb=0
        for t in LT: fb^=(self.s>>(t-1))&1
        self.s=(self.s>>1)|(fb<<31)
        return b
    def bytes(self,n):
        v=0
        for _ in range(n*8): v=(v<<1)|self.bit()
        return v.to_bytes(n,'big')

# ---- AES-GCM helper ----
def gcm_dec(key, nonce, ct, tag, verify=True):
    if isinstance(nonce,str): nonce=bytes.fromhex(nonce)
    if isinstance(ct,str): ct=bytes.fromhex(ct)
    if isinstance(tag,str): tag=bytes.fromhex(tag)
    c=AES.new(key, AES.MODE_GCM, nonce=nonce)
    if verify:
        return c.decrypt_and_verify(ct, tag)
    return c.decrypt(ct)

def _phi(d): return d['Φ'] if 'Φ' in d else d['Φ']
def _get(out, key):
    return out[key] if key in out else out['\\u%04x'%ord(key)]

# ---- CRT ----
def crt(rs, ms):
    from functools import reduce
    M=reduce(lambda a,b:a*b, ms)
    x=0
    for r,m in zip(rs,ms):
        Mi=M//m
        x=(x + r*Mi*pow(Mi,-1,m))%M
    return x, M

def icbrt(n):
    # exact integer cube root via Newton's method (float estimate is off by ~2^68
    # for 360-bit inputs, so seed from bit length instead)
    if n < 0: raise ValueError
    if n == 0: return 0
    x = 1 << ((n.bit_length() + 2) // 3)   # >= true root
    while True:
        y = (2*x + n // (x*x)) // 3
        if y >= x:
            break
        x = y
    while x**3 > n: x -= 1
    while (x+1)**3 <= n: x += 1
    return x

# ---- Pohlig-Hellman DLP (pure python; works because PP-1 is fully smooth) ----
def factorize_smooth(n):
    f={}
    d=2
    while d*d<=n:
        while n%d==0:
            f[d]=f.get(d,0)+1; n//=d
        d+=1 if d==2 else 2
    if n>1: f[n]=f.get(n,0)+1
    return f

def _bsgs_small(g,h,p,order):
    cur=1
    for x in range(order+1):
        if cur==h: return x
        cur=cur*g%p
    raise ValueError("no small dlog")

def _dlp_pp(g,h,p,q,e):
    x=0
    gamma=pow(g,q**(e-1),p)
    ginv=pow(g,-1,p)
    for k in range(e):
        hk=pow((pow(ginv,x,p)*h)%p, q**(e-1-k), p)
        dk=_bsgs_small(gamma,hk,p,q)
        x+=dk*(q**k)
    return x%(q**e)

def pohlig_hellman(g,h,p):
    # order of g
    order=p-1
    for q in factorize_smooth(p-1):
        while order%q==0 and pow(g, order//q, p)==1:
            order//=q
    fac=factorize_smooth(order)
    rs=[]; ms=[]
    for q,e in fac.items():
        pe=q**e
        gi=pow(g, order//pe, p)
        hi=pow(h, order//pe, p)
        rs.append(_dlp_pp(gi,hi,p,q,e)); ms.append(pe)
    x,M=crt(rs,ms)
    return x%M, M

# ---- lattice stage plug-ins ----
def recover_ecdsa_d(sigs):
    import importlib
    sys.path.insert(0, os.path.dirname(os.path.abspath(__file__)))
    m=importlib.import_module('ecdsa_hnp')
    return m.recover_ecdsa_d(sigs, EN)

def solve():
    pass

# ------------------------ DRIVER ------------------------
def run(out, KAT=None, lattice=True, verbose=False):
    """out: parsed output json. KAT: optional dict of injected lattice answers for testing."""
    R={}
    G=lambda k: out[k]
    def log(m):
        if verbose: print("[*] "+m, file=sys.stderr, flush=True)
    # --- alpha: LCG ---
    A=G('α'); M=A['M']; lo=A['out']
    a=(lo[2]-lo[1])*pow(lo[1]-lo[0],-1,M)%M
    c=(lo[1]-a*lo[0])%M
    assert (a*lo[2]+c)%M==lo[3] and (a*lo[3]+c)%M==lo[4], "LCG recover failed"
    x5=(a*lo[4]+c)%M
    k0=sha256(L2B(x5,16)).digest()[:16]
    bp=gcm_dec(k0, _phi(A)['N'], _phi(A)['C'], _phi(A)['T'])
    assert len(bp)==96, f"alpha plaintext len {len(bp)}"
    Hn=[B2L(bp[i:i+16]) for i in (0,16,32)]
    Hc=[B2L(bp[i:i+16]) for i in (48,64,80)]
    # Hastad e=3
    m3,_=crt(Hc,Hn)
    Mh=icbrt(m3)
    assert Mh**3==m3, "Hastad cube root not exact"
    s1=L2B(Mh,15)
    Kw=sha256(s1).digest()[:16]
    R['k0']=k0.hex(); R['s1']=s1.hex(); R['Kw']=Kw.hex()
    log(f"alpha: k0={k0.hex()} s1={s1.hex()}")

    # --- gamma: GCM nonce reuse -> lf -> LFSR -> kL ---
    GA=G('γ'); gd=json.loads(gcm_dec(Kw, _phi(GA)['N'], _phi(GA)['C'], _phi(GA)['T']))
    P1=bytes.fromhex(gd['p1']); C1=bytes.fromhex(gd['c1']); C2=bytes.fromhex(gd['c2'])
    ks=bytes(x^y for x,y in zip(C1,P1))
    P2=bytes(x^y for x,y in zip(C2,ks))
    lf=P2[:8]
    # recover 32-bit LFSR state from first 32 bits of lf, then regenerate
    v=B2L(lf); bits=[(v>>(63-i))&1 for i in range(64)]
    state=0
    for j in range(32): state|=(bits[j]<<j)
    lfsr=LFSR(state)
    lf_chk=lfsr.bytes(8)
    assert lf_chk==lf, f"LFSR state recovery failed {lf_chk.hex()} != {lf.hex()}"
    kL=lfsr.bytes(16)
    R['lf']=lf.hex(); R['kL']=kL.hex()
    # (independent check available via Wiener; see gd['nw'],gd['ew'],gd['wc'])
    R['_gamma']={'nw':gd['nw'],'ew':gd['ew'],'wc':gd['wc']}
    log(f"gamma: lf={lf.hex()} kL={kL.hex()}")

    # --- delta: DLP ---
    DA=G('δ'); pd=json.loads(gcm_dec(kL, _phi(DA)['N'], _phi(DA)['C'], _phi(DA)['T']))
    PP=pd['ph_p']; PG=pd['ph_g']; PH=pd['ph_h']
    Px, ordM = pohlig_hellman(PG, PH, PP)
    # Px may be given mod ord(g); actual Px<2^128
    assert pow(PG,Px,PP)==PH, "DLP check failed"
    if Px>=(1<<128):
        # reduce into <2^128 by subtracting multiples of order if needed
        pass
    kP=L2B(Px,16)
    KE=sha256(kP).digest()[:16]
    R['Px']=Px; R['kP']=kP.hex(); R['KE']=KE.hex()
    log(f"delta: Px={Px} kP={kP.hex()}")

    # --- zeta: length extension ---
    ZA=G('ζ'); zd=json.loads(gcm_dec(KE, _phi(ZA)['N'], _phi(ZA)['C'], _phi(ZA)['T']))
    Sm=zd['sha_mac']; SM=bytes.fromhex(zd['sha_msg']); slen=zd['secret_len']
    Se=b"::uid=root::op=exec"
    fM=sha_ext(Sm, slen, SM, Se)
    kS=fM[:16]
    Ke=sha256(kS).digest()[:16]
    R['kS']=kS.hex(); R['Ke']=Ke.hex()
    log(f"zeta: kS={kS.hex()}")

    # --- eta: CC log ---
    EA=G('η'); cc=gcm_dec(Ke, _phi(EA)['N'], _phi(EA)['C'], _phi(EA)['T']).decode()
    hosts=["ws-alpha","ws-bravo","ws-charlie","ws-delta","ws-echo","ws-foxtrot","ws-golf","ws-hotel",
           "ws-india","ws-juliet","ws-kilo","ws-lima","ws-mike","ws-november","ws-oscar","ws-papa"]
    h2i={h:i for i,h in enumerate(hosts)}
    kcc=[None]*16
    for line in cc.splitlines():
        m=re.match(r'^\d+ BEACON #(\d+) (\S+) ',line)
        if m:
            kcc[h2i[m.group(2)]]=int(m.group(1))
    assert all(x is not None for x in kcc), "cc log parse incomplete"
    key_cc=bytes(kcc)
    Kcc=sha256(key_cc).digest()[:16]
    R['key_cc']=key_cc.hex(); R['Kcc']=Kcc.hex()
    log(f"eta: key_cc={key_cc.hex()}")

    # --- theta: RAT config ---
    TA=G('θ'); rat=json.loads(gcm_dec(Kcc, _phi(TA)['N'], _phi(TA)['C'], _phi(TA)['T']))
    mn_order=["keylogger","screencap","filegrab","shellexec","clipboard","browser_stealer",
              "credential_dump","network_scan","lateral_move","persistence","exfil","c2_rotate",
              "av_evasion","process_inject","memory_scan","log_wipe"]
    ex=[]
    for mn in mn_order:
        for md in rat["modules"]:
            if md["name"]==mn: ex.append(md["interval"]); break
    key_rat=bytes(ex)
    Krat=sha256(key_rat).digest()[:16]
    R['key_rat']=key_rat.hex(); R['Krat']=Krat.hex()
    log(f"theta: key_rat={key_rat.hex()}")

    # --- iota: decrypt to2 then tx(kS) -> ECDSA HNP -> de ---
    IA=G('ι'); to2=json.loads(gcm_dec(Krat, _phi(IA)['N'], _phi(IA)['C'], _phi(IA)['T']))
    tb=gcm_dec(kS, to2['tx_nonce'], to2['tx_ct'], to2['tx_tag'])
    assert len(tb)==40*96, f"tx len {len(tb)}"
    sigs=[]
    for i in range(40):
        o=i*96
        sigs.append((B2L(tb[o:o+32]), B2L(tb[o+32:o+64]), B2L(tb[o+64:o+96])))
    R['_sigs']=sigs
    if KAT and 'de' in KAT and not lattice:
        de=KAT['de']
    else:
        log("iota: running ECDSA HNP lattice ...")
        de=recover_ecdsa_d(sigs)
    # verify against pub
    pub=G('pub'); Q=_mul(de,(EGx,EGy))
    assert Q==(pub['Qx'],pub['Qy']), "ECDSA de does not match public key"
    K_ec=sha256(L2B(de,32)).digest()[:16]
    R['de']=de; R['K_ec']=K_ec.hex()
    log(f"iota: de={de} (pub check OK) K_ec={K_ec.hex()}")

    # --- kappa: Boneh-Durfee ---
    KA=G('κ'); kd=json.loads(gcm_dec(K_ec, _phi(KA)['N'], _phi(KA)['C'], _phi(KA)['T']))
    R['_kappa']=kd
    log(f"kappa: decrypted RSA params n({kd['n'].bit_length()}b) e({kd['e'].bit_length()}b); running Boneh-Durfee ...")
    if KAT and 'bd_msg' in KAT and not lattice:
        bd_msg=bytes.fromhex(KAT['bd_msg'])
    else:
        bd_msg=_run_bd(kd['n'], kd['e'], kd['c'])
    key_bd=sha256(bd_msg).digest()[:16]
    R['bd_msg']=bd_msg.hex(); R['key_bd']=key_bd.hex()
    log(f"kappa: bd_msg={bd_msg.hex()} key_bd={key_bd.hex()}")

    # --- lambda: Coppersmith ---
    LA=G('λ'); ld=json.loads(gcm_dec(key_bd, _phi(LA)['N'], _phi(LA)['C'], _phi(LA)['T']))
    R['_lambda']=ld
    log(f"lambda: decrypted n({ld['n'].bit_length()}b) known_bits={ld.get('known_bits')}; running Coppersmith ...")
    if KAT and 'p_cop' in KAT and not lattice:
        p_cop=KAT['p_cop']
    else:
        p_cop=_run_cop(ld['n'], ld['p_top'], log=log)
    assert ld['n']%p_cop==0, "Coppersmith p does not divide n"
    key_cop=sha256(L2B(p_cop,32)).digest()[:16]
    R['p_cop']=p_cop; R['key_cop']=key_cop.hex()
    log(f"lambda: p_cop recovered, key_cop={key_cop.hex()}")

    # --- Omega: MASTER -> FLAG ---
    MASTER=sha256(kL+kP+kS+key_cc+key_rat+key_bd+key_cop).digest()
    OM=G('Ω')
    FLAG=gcm_dec(MASTER, OM['N'], OM['C'], OM['T'])
    R['MASTER']=MASTER.hex(); R['FLAG']=FLAG
    return R

def _run_bd(n,e,c):
    """Boneh-Durfee small-d recovery (needs sage; run driver under `sage -python`).
    BD is delta-sensitive: an overshot delta (n^delta >> true k) can make the
    Herrmann-May lattice miss the root, so sweep delta near the true d/n ratio."""
    sys.path.insert(0, os.path.dirname(os.path.abspath(__file__)))
    import boneh_durfee as M
    n=int(n); e=int(e); c=int(c)
    # true d ~ n^0.26-0.27 here; try tight deltas first, then broaden.
    deltas=[0.27,0.265,0.272,0.26,0.275,0.262,0.268,0.28,0.285,0.29,0.30,0.255]
    mts=[(5,3),(4,2),(6,3),(6,4),(7,4),(7,5),(8,5)]
    for delta in deltas:
        for (m,t) in mts:
            try:
                res=M._try_params(n,e,c,delta,m,t)
            except Exception:
                res=None
            if res is not None:
                d, msg = res
                if len(msg)!=16:
                    msg=int.from_bytes(msg,'big').to_bytes(16,'big')
                return msg
    raise RuntimeError("Boneh-Durfee failed across broadened grid")

def _run_cop(n,p_top,unknown=128,log=lambda m:None):
    """Coppersmith known-high-bits factoring (needs sage; run under `sage -python`).
    Brute the top K unknown bits, then a small/cheap HG lattice on the remaining
    (unknown-K)-bit root, which sits well below the n^0.25 boundary. This is far
    faster than sweeping a large lattice against the exact-boundary X=2^128."""
    sys.path.insert(0, os.path.dirname(os.path.abspath(__file__)))
    import coppersmith_p as M
    from sage.all import Integer
    n=int(n); p_top=int(p_top); base0=p_top<<unknown
    for (K,m,t) in [(7,12,12),(8,14,14),(9,16,16),(10,20,20),(12,24,24)]:
        log(f"cop: brute K={K} (2^{K} guesses), lattice m={m} t={t}, X=2^{unknown-K}")
        for hi in range(1<<K):
            base=base0 + (hi << (unknown-K))
            X=1 << (unknown-K)
            try:
                cand=M._hg_lattice(Integer(n), Integer(base), Integer(X), m, t)
            except Exception:
                cand=None
            if cand and n%int(cand)==0:
                log(f"cop: hit at guess {hi} (K={K})")
                return int(cand)
    raise RuntimeError("Coppersmith failed after escalation")

if __name__=='__main__':
    args=[a for a in sys.argv[1:] if not a.startswith('--')]
    flags=[a for a in sys.argv[1:] if a.startswith('--')]
    path=args[0] if args else os.path.join(os.path.dirname(os.path.abspath(__file__)), '..', 'challenge', 'output_typhon.txt')
    out=json.loads(open(path).read())
    kat=None
    if len(args)>1:
        kat=json.loads(open(args[1]).read())
        kat={'de':int(kat['de']),'bd_msg':kat['bd_msg'],'p_cop':int(kat['p_cop'])}
    R=run(out, KAT=kat, lattice=('--lattice' in flags), verbose=True)
    print("="*60)
    for k in ['k0','s1','Kw','lf','kL','Px','kP','kS','key_cc','key_rat','de','key_bd','key_cop','MASTER']:
        print(f"{k:10} = {R.get(k)}")
    print("FLAG =", R['FLAG'])
