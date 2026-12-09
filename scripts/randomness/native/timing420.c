#define _POSIX_C_SOURCE 200809L
#include <math.h>
#include <stdint.h>
#include <stdio.h>
#include <stdlib.h>
#include <string.h>
#include <time.h>

int random420_share_public(const unsigned char *secret, unsigned char *out);
int random420_prove(const unsigned char *secret, const unsigned char *hash_point,
                    const unsigned char *prefix, size_t prefix_len, unsigned char *out);

enum { SAMPLES = 30000, WARMUP = 1500 };

struct sample {
    double ns;
    unsigned group;
};

struct moments {
    unsigned n;
    double mean;
    double m2;
};

static struct sample samples[SAMPLES];
static double times[SAMPLES];
static uint64_t random_state = UINT64_C(0x83d2e6cf5462c912);

static uint64_t fixture_random(void) {
    random_state ^= random_state << 13;
    random_state ^= random_state >> 7;
    random_state ^= random_state << 17;
    return random_state;
}

static double elapsed(struct timespec before, struct timespec after) {
    return (double)(after.tv_sec - before.tv_sec) * 1e9 +
           (double)(after.tv_nsec - before.tv_nsec);
}

static int compare(const void *a, const void *b) {
    double x = *(const double *)a, y = *(const double *)b;
    return (x > y) - (x < y);
}

static void observe(struct moments *m, double x) {
    double delta = x - m->mean;
    ++m->n;
    m->mean += delta / m->n;
    m->m2 += delta * (x - m->mean);
}

static double statistic(struct moments a, struct moments b) {
    return (a.mean - b.mean) / sqrt(a.m2 / (a.n - 1) / a.n + b.m2 / (b.n - 1) / b.n);
}

static int exercise(int prove) {
    static const unsigned char h[64] = {[31] = 1, [63] = 2};
    static const unsigned char prefix[224] = {[0] = 1};
    struct moments groups[2] = {0}, trimmed[2] = {0};

    for (int i = -WARMUP; i < SAMPLES; ++i) {
        unsigned group = fixture_random() & 1;
        unsigned char secret[32] = {[31] = 1}, out[128];
        if (group) {
            for (size_t j = 0; j < sizeof(secret); j++)
                secret[j] = (unsigned char)fixture_random();
            secret[0] &= 0x1f;
            secret[31] |= 1;
        }
        struct timespec before, after;
        if (clock_gettime(CLOCK_MONOTONIC_RAW, &before) != 0)
            return 0;
        int ok = prove ? random420_prove(secret, h, prefix, sizeof(prefix), out)
                       : random420_share_public(secret, out);
        if (clock_gettime(CLOCK_MONOTONIC_RAW, &after) != 0 || !ok)
            return 0;
        if (i >= 0) {
            times[i] = elapsed(before, after);
            samples[i] = (struct sample){times[i], group};
            observe(&groups[group], times[i]);
        }
    }
    qsort(times, SAMPLES, sizeof(times[0]), compare);
    double cutoff = times[SAMPLES * 99 / 100 - 1];
    for (int i = 0; i < SAMPLES; ++i) {
        if (samples[i].ns <= cutoff)
            observe(&trimmed[samples[i].group], samples[i].ns);
    }
    double raw_t = statistic(groups[0], groups[1]);
    double trimmed_t = statistic(trimmed[0], trimmed[1]);
    printf("%s fixed=%u random=%u raw_t=%.3f trimmed_fixed=%u trimmed_random=%u cutoff_ns=%.0f trimmed_t=%.3f\n",
           prove ? "dleq_proof" : "secret_scalar_multiplication", groups[0].n, groups[1].n,
           raw_t, trimmed[0].n, trimmed[1].n, cutoff, trimmed_t);
    return isfinite(raw_t) && isfinite(trimmed_t) && fabs(raw_t) < 10 && fabs(trimmed_t) < 10;
}

int main(void) {
    int multiplication = exercise(0);
    int proof = exercise(1);
    return !(multiplication && proof);
}
