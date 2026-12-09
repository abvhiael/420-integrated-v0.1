"""Reference provider arithmetic for the 420 BN254 candidate.
Not constant-time. Not approved for custody of operational secrets.
Private share transport and authenticated common transcript agreement are external.
"""
import secrets
from eth_hash.auto import keccak
from eth_abi import encode
from py_ecc.bn128 import G1, add, multiply, curve_order as Q, field_modulus as P, FQ, is_on_curve, b

def point(p):
    if len(p) != 2 or any(type(x) is not int or not 0 <= x < P for x in p):
        raise ValueError("noncanonical point")
    v = tuple(FQ(x) for x in p)
    if not is_on_curve(v, b):
        raise ValueError("invalid point")
    return v

def wire(p):
    if p is None:
        raise ValueError("infinity")
    return tuple(int(x) for x in p)

def scalar():
    return secrets.randbelow(Q - 1) + 1

def evaluate(coefficients, index):
    return sum(c * pow(index, j, Q) for j, c in enumerate(coefficients)) % Q

def dealer(n, t):
    """Each independent dealer calls locally; never publish private shares."""
    if not 2 <= t <= n <= 16:
        raise ValueError("committee")
    coefficients = [scalar() for _ in range(t)]
    return [wire(multiply(G1, c)) for c in coefficients], {
        i: evaluate(coefficients, i) for i in range(1, n + 1)
    }

def public_share(commitments, index):
    result = None
    for j, c in enumerate(commitments):
        result = add(result, multiply(point(c), pow(index, j, Q)))
    return result

def finalize(n, t, index, commitments, received):
    """All members must agree on the same authenticated dealer roster/transcript.
    Abort on missing or invalid contributions; no complaint recovery in this candidate.
    Returns only the local private share and aggregate public commitments.
    """
    if not 2 <= t <= n <= 16 or not 1 <= index <= n:
        raise ValueError("committee")
    if set(commitments) != set(range(1, n + 1)) or set(received) != set(commitments):
        raise ValueError("incomplete transcript")
    aggregate = [None] * t
    for dealer_id in sorted(commitments):
        cs = commitments[dealer_id]
        s = received[dealer_id]
        if len(cs) != t or type(s) is not int or not 0 <= s < Q:
            raise ValueError("invalid share")
        if multiply(G1, s) != public_share(cs, index):
            raise ValueError("dishonest dealer")
        for j, c in enumerate(cs):
            aggregate[j] = add(aggregate[j], point(c))
    share = sum(received.values()) % Q
    if not share:
        raise ValueError("zero share")
    public = [wire(c) for c in aggregate]
    if multiply(G1, share) != public_share(public, index):
        raise ValueError("aggregate mismatch")
    return share, public

SUITE = keccak(b"420.RANDOM.BN254.DLEQ.V1")
def digest(types, values):
    return keccak(encode(types, values))

def hash_point(chain, verifier, key, request, domain, purpose):
    for i in range(256):
        x = int.from_bytes(digest(
            ["bytes32","uint256","address","uint256","uint256","bytes32","bytes32","bytes32","uint256"],
            [SUITE,chain,verifier,*key,request,domain,purpose,i]), "big") % P
        rhs = (x*x*x+3) % P
        y = pow(rhs,(P+1)//4,P)
        if y and y*y % P == rhs:
            return point((x, P-y if y % 2 else y))
    raise ValueError("hash-to-curve")

def prove(chain, verifier, key, request, domain, purpose, secret, index=None, configuration=None):
    if not 0 < secret < Q:
        raise ValueError("secret")
    if index is None and wire(multiply(G1,secret)) != tuple(key):
        raise ValueError("key mismatch")
    h = hash_point(chain,verifier,key,request,domain,purpose)
    gamma = wire(multiply(h,secret))
    while True:
        k = scalar()
        u,v = wire(multiply(G1,k)),wire(multiply(h,k))
        if index is None:
            c = int.from_bytes(digest(
                ["bytes32","uint256","address","uint256","uint256","bytes32","bytes32","bytes32"]+["(uint256,uint256)"]*4,
                [SUITE,chain,verifier,*key,request,domain,purpose,wire(h),gamma,u,v]),"big") % Q
        else:
            c = int.from_bytes(digest(
                ["bytes32","uint256","address","bytes32","bytes32","bytes32","uint256"]+["(uint256,uint256)"]*3,
                [configuration,chain,verifier,request,domain,purpose,index,gamma,u,v]),"big") % Q
        if c:
            break
    words = [*gamma,c,(k+c*secret)%Q]
    if index is not None:
        words.insert(0,index)
    return encode(["uint256"]*len(words),words)

def entropy(chain,verifier,request,domain,purpose,gamma):
    return digest(["bytes32","string","uint256","address","bytes32","bytes32","bytes32","(uint256,uint256)"],
                  [SUITE,"OUTPUT",chain,verifier,request,domain,purpose,wire(gamma)])

def reconstruct(proofs, n, t):
    """Public gamma interpolation only; the on-chain verifier authenticates every proof."""
    if not 2 <= t <= n <= 16 or len(proofs) != t or any(len(p)!=160 for p in proofs):
        raise ValueError("threshold")
    ids = [int.from_bytes(p[:32],"big") for p in proofs]
    if ids != sorted(set(ids)) or not all(1 <= i <= n for i in ids):
        raise ValueError("indices")
    result = None
    for i,p in zip(ids,proofs):
        weight = 1
        for j in ids:
            if j != i:
                weight = weight * (-j) * pow((i-j)%Q,-1,Q) % Q
        g = point(tuple(int.from_bytes(p[k:k+32],"big") for k in (32,64)))
        result = add(result,multiply(g,weight))
    return result
