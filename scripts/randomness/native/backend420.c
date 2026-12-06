#define _DEFAULT_SOURCE
#include <errno.h>
#include <stdint.h>
#include <string.h>
#include <sys/random.h>
#include "constantine/curves/bn254_snarks.h"
#include "constantine/hashes/keccak256.h"

#define API __attribute__((visibility("default")))
enum { WORD = 32, POINT = 64, MAX_MEMBERS = 16 };
typedef bn254_snarks_fr scalar;
typedef bn254_snarks_g1_jac point;

static const byte order[WORD] = {
    0x30,0x64,0x4e,0x72,0xe1,0x31,0xa0,0x29,0xb8,0x50,0x45,0xb6,0x81,0x81,0x58,0x5d,
    0x28,0x33,0xe8,0x48,0x79,0xb9,0x70,0x91,0x43,0xe1,0xf5,0x93,0xf0,0x00,0x00,0x01
};
static const byte modulus[WORD] = {
    0x30,0x64,0x4e,0x72,0xe1,0x31,0xa0,0x29,0xb8,0x50,0x45,0xb6,0x81,0x81,0x58,0x5d,
    0x97,0x81,0x6a,0x91,0x68,0x71,0xca,0x8d,0x3c,0x20,0x8c,0x16,0xd8,0x7c,0xfd,0x47
};
static const byte generator[POINT] = {[31] = 1, [63] = 2};

/* Test canonical encoding with a fixed-length unsigned borrow chain. */
static unsigned less_than(const byte a[WORD], const byte b[WORD]) {
    uint32_t borrow = 0;
    for (size_t i = WORD; i > 0; --i)
        borrow = ((uint32_t)a[i - 1] - b[i - 1] - borrow) >> 31;
    return borrow;
}

static int decode_scalar(scalar *out, const byte in[WORD]) {
    return less_than(in, order) && ctt_bn254_snarks_fr_unmarshalBE(out, in, WORD);
}

static int system_random(byte *buf, size_t len) {
    while (len != 0) {
        ssize_t count = getrandom(buf, len, 0);
        if (count < 0 && errno == EINTR)
            continue;
        if (count <= 0)
            return 0;
        buf += count;
        len -= (size_t)count;
    }
    return 1;
}

static int random_scalar(scalar *out) {
    byte buf[WORD];
    int success = 0;
    for (unsigned retry = 0; retry < 128; ++retry) {
        if (!system_random(buf, sizeof(buf)))
            break;
        buf[0] &= 0x3f;
        if (decode_scalar(out, buf) && !ctt_bn254_snarks_fr_is_zero(out)) {
            success = 1;
            break;
        }
    }
    explicit_bzero(buf, sizeof(buf));
    return success;
}

static int decode_point(point *out, const byte in[POINT]) {
    bn254_snarks_g1_aff p;
    if (!less_than(in, modulus) || !less_than(in + WORD, modulus) ||
        !ctt_bn254_snarks_fp_unmarshalBE(&p.x, in, WORD) ||
        !ctt_bn254_snarks_fp_unmarshalBE(&p.y, in + WORD, WORD) ||
        !ctt_bn254_snarks_g1_aff_is_on_curve(&p.x, &p.y))
        return 0;
    ctt_bn254_snarks_g1_jac_from_affine(out, &p);
    return 1;
}

static int encode_point(byte out[POINT], const point *in) {
    bn254_snarks_g1_aff p;
    ctt_bn254_snarks_g1_jac_affine(&p, in);
    int ok = ctt_bn254_snarks_fp_marshalBE(out, WORD, &p.x) &&
             ctt_bn254_snarks_fp_marshalBE(out + WORD, WORD, &p.y);
    explicit_bzero(&p, sizeof(p));
    return ok;
}

API int random420_share_public(const byte in[WORD], byte out[POINT]) {
    int ok = 0;
    scalar s;
    point p;
    if (decode_scalar(&s, in) && decode_point(&p, generator)) {
        ctt_bn254_snarks_g1_jac_scalar_mul_fr_coef(&p, &s);
        ok = encode_point(out, &p);
    }
    explicit_bzero(&s, sizeof(s));
    explicit_bzero(&p, sizeof(p));
    return ok;
}

API int random420_deal(unsigned n, unsigned t, byte *commitments, byte *shares) {
    scalar coefficients[MAX_MEMBERS], index, share;
    byte encoded_index[WORD] = {0};
    point base, commitment;
    int ok = 0;
    if (t < 2 || t > n || n > MAX_MEMBERS || !decode_point(&base, generator))
        return 0;
    for (unsigned j = 0; j < t; ++j) {
        if (!random_scalar(&coefficients[j]))
            goto done;
        commitment = base;
        ctt_bn254_snarks_g1_jac_scalar_mul_fr_coef(&commitment, &coefficients[j]);
        if (!encode_point(commitments + j * POINT, &commitment))
            goto done;
    }
    for (unsigned i = 0; i < n; ++i) {
        encoded_index[WORD - 1] = i + 1;
        if (!decode_scalar(&index, encoded_index))
            goto done;
        share = coefficients[t - 1];
        for (unsigned j = t - 1; j > 0; --j) {
            ctt_bn254_snarks_fr_mul_in_place(&share, &index);
            ctt_bn254_snarks_fr_add_in_place(&share, &coefficients[j - 1]);
        }
        if (!ctt_bn254_snarks_fr_marshalBE(shares + i * WORD, WORD, &share))
            goto done;
    }
    ok = 1;

done:
    explicit_bzero(coefficients, sizeof(coefficients));
    explicit_bzero(&commitment, sizeof(commitment));
    explicit_bzero(&share, sizeof(share));
    if (!ok)
        explicit_bzero(shares, n * WORD);
    return ok;
}

API int random420_finalize(unsigned n, const byte *shares, const byte *expected,
                          byte out[WORD]) {
    scalar aggregate, contribution;
    point base, actual, claimed;
    int ok = 0;
    if (n < 2 || n > MAX_MEMBERS || !decode_point(&base, generator))
        return 0;
    ctt_bn254_snarks_fr_set_zero(&aggregate);
    for (unsigned i = 0; i < n; ++i) {
        static const byte infinity[POINT];
        const byte *encoded = expected + i * POINT;
        if (!decode_scalar(&contribution, shares + i * WORD))
            goto done;
        if (!memcmp(encoded, infinity, POINT))
            ctt_bn254_snarks_g1_jac_set_neutral(&claimed);
        else if (!decode_point(&claimed, encoded))
            goto done;
        actual = base;
        ctt_bn254_snarks_g1_jac_scalar_mul_fr_coef(&actual, &contribution);
        if (!ctt_bn254_snarks_g1_jac_is_eq(&actual, &claimed))
            goto done;
        ctt_bn254_snarks_fr_add_in_place(&aggregate, &contribution);
    }
    ok = !ctt_bn254_snarks_fr_is_zero(&aggregate) &&
         ctt_bn254_snarks_fr_marshalBE(out, WORD, &aggregate);

done:
    explicit_bzero(&aggregate, sizeof(aggregate));
    explicit_bzero(&contribution, sizeof(contribution));
    explicit_bzero(&actual, sizeof(actual));
    if (!ok)
        explicit_bzero(out, WORD);
    return ok;
}

static void reduce_challenge(byte digest[WORD]) {
    while (!less_than(digest, order)) {
        uint32_t borrow = 0;
        for (size_t i = WORD; i > 0; --i) {
            uint32_t difference = (uint32_t)digest[i - 1] - order[i - 1] - borrow;
            digest[i - 1] = (byte)difference;
            borrow = difference >> 31;
        }
    }
}

API int random420_prove(const byte secret[WORD], const byte hash_point[POINT],
                       const byte *prefix, size_t prefix_len, byte out[4 * WORD]) {
    scalar s, nonce, challenge, response;
    point base, h, gamma, u, v;
    byte transcript[10 * WORD + 3 * POINT];
    int ok = 0;
    /* This implementation accepts only the exact, static ABI transcript prefixes
       assembled by the wrapper. The single-provider prefix already includes h. */
    if ((prefix_len != 7 * WORD && prefix_len != 10 * WORD) ||
        !decode_scalar(&s, secret) || ctt_bn254_snarks_fr_is_zero(&s) ||
        !decode_point(&h, hash_point) || !decode_point(&base, generator))
        goto done;
    memcpy(transcript, prefix, prefix_len);
    gamma = h;
    ctt_bn254_snarks_g1_jac_scalar_mul_fr_coef(&gamma, &s);
    if (!encode_point(out, &gamma))
        goto done;
    for (unsigned retry = 0; retry < 128; ++retry) {
        if (!random_scalar(&nonce))
            goto done;
        u = base;
        v = h;
        ctt_bn254_snarks_g1_jac_scalar_mul_fr_coef(&u, &nonce);
        ctt_bn254_snarks_g1_jac_scalar_mul_fr_coef(&v, &nonce);
        memcpy(transcript + prefix_len, out, POINT);
        if (!encode_point(transcript + prefix_len + POINT, &u) ||
            !encode_point(transcript + prefix_len + 2 * POINT, &v))
            goto done;
        ctt_keccak256_hash(out + POINT, transcript, prefix_len + 3 * POINT, 1);
        reduce_challenge(out + POINT);
        if (!decode_scalar(&challenge, out + POINT))
            goto done;
        if (ctt_bn254_snarks_fr_is_zero(&challenge))
            continue;
        ctt_bn254_snarks_fr_prod(&response, &challenge, &s);
        ctt_bn254_snarks_fr_add_in_place(&response, &nonce);
        ok = ctt_bn254_snarks_fr_marshalBE(out + 3 * WORD, WORD, &response);
        break;
    }

done:
    explicit_bzero(&s, sizeof(s));
    explicit_bzero(&nonce, sizeof(nonce));
    explicit_bzero(&response, sizeof(response));
    explicit_bzero(&gamma, sizeof(gamma));
    explicit_bzero(&u, sizeof(u));
    explicit_bzero(&v, sizeof(v));
    explicit_bzero(transcript, sizeof(transcript));
    if (!ok)
        explicit_bzero(out, 4 * WORD);
    return ok;
}
