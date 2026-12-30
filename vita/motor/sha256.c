// SHA-256 (FIPS 180-4).
#include "sha256.h"
#include <string.h>

static const uint32_t K[64] = {
  0x428a2f98,0x71374491,0xb5c0fbcf,0xe9b5dba5,0x3956c25b,0x59f111f1,0x923f82a4,0xab1c5ed5,
  0xd807aa98,0x12835b01,0x243185be,0x550c7dc3,0x72be5d74,0x80deb1fe,0x9bdc06a7,0xc19bf174,
  0xe49b69c1,0xefbe4786,0x0fc19dc6,0x240ca1cc,0x2de92c6f,0x4a7484aa,0x5cb0a9dc,0x76f988da,
  0x983e5152,0xa831c66d,0xb00327c8,0xbf597fc7,0xc6e00bf3,0xd5a79147,0x06ca6351,0x14292967,
  0x27b70a85,0x2e1b2138,0x4d2c6dfc,0x53380d13,0x650a7354,0x766a0abb,0x81c2c92e,0x92722c85,
  0xa2bfe8a1,0xa81a664b,0xc24b8b70,0xc76c51a3,0xd192e819,0xd6990624,0xf40e3585,0x106aa070,
  0x19a4c116,0x1e376c08,0x2748774c,0x34b0bcb5,0x391c0cb3,0x4ed8aa4a,0x5b9cca4f,0x682e6ff3,
  0x748f82ee,0x78a5636f,0x84c87814,0x8cc70208,0x90befffa,0xa4506ceb,0xbef9a3f7,0xc67178f2};

#define G(x, n) ((x) >> (n) | (x) << (32 - (n)))

static void bloque(uint32_t *h, const uint8_t *p) {
  uint32_t w[64], a = h[0], b = h[1], c = h[2], d = h[3], e = h[4], f = h[5], g = h[6], z = h[7];
  for (int i = 0; i < 16; i++, p += 4) w[i] = (uint32_t)p[0] << 24 | p[1] << 16 | p[2] << 8 | p[3];
  for (int i = 16; i < 64; i++)
    w[i] = w[i - 16] + w[i - 7] + (G(w[i - 15], 7) ^ G(w[i - 15], 18) ^ w[i - 15] >> 3) + (G(w[i - 2], 17) ^ G(w[i - 2], 19) ^ w[i - 2] >> 10);
  for (int i = 0; i < 64; i++) {
    uint32_t t = z + (G(e, 6) ^ G(e, 11) ^ G(e, 25)) + ((e & f) ^ (~e & g)) + K[i] + w[i];
    uint32_t u = (G(a, 2) ^ G(a, 13) ^ G(a, 22)) + ((a & b) ^ (a & c) ^ (b & c));
    z = g, g = f, f = e, e = d + t, d = c, c = b, b = a, a = t + u;
  }
  h[0] += a, h[1] += b, h[2] += c, h[3] += d, h[4] += e, h[5] += f, h[6] += g, h[7] += z;
}

void sha256_empezar(Sha256 *s) {
  static const uint32_t h[8] = {0x6a09e667,0xbb67ae85,0x3c6ef372,0xa54ff53a,0x510e527f,0x9b05688c,0x1f83d9ab,0x5be0cd19};
  memcpy(s->h, h, sizeof h);
  s->n = 0;
}

void sha256_meter(Sha256 *s, const void *v, size_t n) {
  const uint8_t *p = v;
  size_t u = s->n & 63;
  s->n += n;
  if (u) {
    size_t k = 64 - u < n ? 64 - u : n;
    memcpy(s->b + u, p, k);
    p += k, n -= k;
    if (u + k < 64) return;
    bloque(s->h, s->b);
  }
  for (; n >= 64; p += 64, n -= 64) bloque(s->h, p);
  memcpy(s->b, p, n);
}

void sha256_acabar(Sha256 *s, char hex[65]) {
  uint64_t bits = s->n * 8;
  uint8_t c[8], uno = 0x80, cero = 0;
  for (int i = 0; i < 8; i++) c[i] = bits >> (56 - 8 * i);
  sha256_meter(s, &uno, 1);
  while ((s->n & 63) != 56) sha256_meter(s, &cero, 1);
  sha256_meter(s, c, 8);
  for (int i = 0; i < 32; i++) {
    uint8_t b = s->h[i / 4] >> (24 - 8 * (i % 4));
    hex[2 * i] = "0123456789abcdef"[b >> 4], hex[2 * i + 1] = "0123456789abcdef"[b & 15];
  }
  hex[64] = 0;
}
