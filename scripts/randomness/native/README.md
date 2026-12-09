# RANDOM-AUDIT-5.3 native BN254 backend

`build.sh OUTPUT_DIRECTORY` compiles the Linux x86-64 backend. Keep both shared
libraries together in a directory writable only by the build or deployment
system. The build also emits license texts, a timing executable, and
`native-build-identity.txt` with the upstream commit, toolchain versions, and
SHA-256 hashes. Retain the built artifacts and identity from the same qualification
run. The wrapper expects glibc and reads entropy with Linux `getrandom`.

## Secret arithmetic

Constantine 0.2.0 at commit
[`4083170f19ec8dba15604bf0d443b5d852d634d6`](https://github.com/mratsim/constantine/tree/4083170f19ec8dba15604bf0d443b5d852d634d6)
is dual licensed under MIT and Apache-2.0. The pinned
[README](https://github.com/mratsim/constantine/blob/4083170f19ec8dba15604bf0d443b5d852d634d6/README.md)
specifies the constant-time API convention for operations without a `vartime`
suffix. Review the following paths for the actual call chain.

| Operation | Pinned implementation |
| --- | --- |
| BN254 G1 scalar multiplication | `bindings/lib_curves.nim` registers `bn254_snarks_g1_jac`. In `bindings/c_curve_decls.nim`, `scalar_mul_fr_coef` calls `scalarMul`. The implementation in `constantine/math/elliptic/ec_scalar_mul.nim` uses fixed-order-bitlength recoding and secret table selection, including the BN254 GLV path. |
| Scalar field addition and multiplication | `constantine/math/arithmetic/finite_fields.nim` uses conditional modular reduction and Montgomery multiplication. |
| Point encoding and validation | `constantine/math/elliptic/ec_shortweierstrass_jacobian.nim` computes affine coordinates using the fixed-schedule field inversion API. The wrapper bounds-checks canonical field encodings, rejects off-curve points and uses the cofactor-one BN254 G1 subgroup. |
| Secret generation | The native wrapper gets fresh kernel entropy, rejects noncanonical scalars and zero, and caps retries. Conditioning on acceptance produces a uniform nonzero scalar. The rejection count has no dependency on the accepted scalar. |
| DKG coefficients and shares | The native wrapper applies Horner evaluation and computes commitments with secret scalar multiplication. It validates each contribution against the dealer's public polynomial evaluation before scalar-field aggregation. Public aggregation and commitments from authenticated network messages are safe inputs to the reference public arithmetic. |
| DLEQ proof | The native wrapper derives the public gamma and nonce points, hashes the ABI transcript with Constantine Keccak-256, reduces the public challenge, and computes the response in the native scalar field. Each attempt gets a fresh nonce from the kernel. The caller supplies only the public request transcript and a writable scalar buffer. |

Canonical scalar and contribution validity are exposed by rejection. Accepted
secret arithmetic uses fixed-size operands. Challenge reduction operates on a
candidate derived from points that are checked or reconstructed from the public
proof. The backend wipes its temporary secret buffers, including C-owned scalar
and point objects, and the binding wipes packed contribution copies. Custody owns
the lifetime and cleanup of the writable buffers passed to Python. These measures
do not guarantee erasure of all compiler spills, register contents or upstream
stack temporaries. The operating process must prevent dumps and keep memory
isolated from untrusted code. Constantine's stated timing scope does not cover
physical power, electromagnetic, and fault attacks.

## Qualification

Set `RANDOM420_NATIVE_LIBRARY` to the built `librandom420.so` and run
`python -m unittest -v test_native420` from `scripts/randomness`. The suite
uses public qualification fixtures and checks generator and inverse-generator
answers, reference arithmetic agreement, canonical scalar and point rejection,
Feldman validation, DLEQ nonce point uniqueness, and output agreement across all
valid two-of-three subsets. EVM verification is a separate workflow step.

`random420-timing` compares fixed and varied valid scalars for native public-key
derivation and DLEQ proof generation. For each endpoint it interleaves 30,000
measurements after warm-up, then reports raw and pooled-99th-percentile-trimmed
Welch t-statistics. Both statistics must have magnitude below 10. Retain endpoint
output with the build identity. This is statistical screening in the qualified
environment and cannot demonstrate a universal constant-time guarantee.
