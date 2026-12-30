#include "vcdiff.h"
#include <stdlib.h>
#include <string.h>

enum { NADA, ADD, RUN, COPIA };
enum { VENTANA_MAX = 32 << 20, BUF = 256 << 10, BLOQUE = 64 << 10, BLOQUES = 32 };

typedef struct { uint8_t tipo, tam, modo; } Instr;

typedef struct {
  int64_t pos; // -1 si esta libre
  int32_t n;
  uint32_t uso;
  uint8_t *b;
} Bloque;

typedef struct {
  const VcEntrada *e;
  Instr tabla[256][2];
  uint8_t *buf;
  int p, n;
  uint8_t *dst, *sec;
  int64_t dst_cap, sec_cap;
  uint8_t *cache;
  Bloque bl[BLOQUES];
  uint32_t reloj;
  int64_t cerca[4], igual[768];
} Vc;

// Tabla de instrucciones por defecto, apartado 5.6 del RFC.
static void crear_tabla(Instr t[256][2]) {
  int i = 0;
  memset(t, 0, 256 * sizeof *t);
  t[i++][0] = (Instr){RUN, 0, 0};
  for (int s = 0; s <= 17; s++) t[i++][0] = (Instr){ADD, s, 0};
  for (int m = 0; m <= 8; m++) {
    t[i++][0] = (Instr){COPIA, 0, m};
    for (int s = 4; s <= 18; s++) t[i++][0] = (Instr){COPIA, s, m};
  }
  for (int m = 0; m <= 8; m++)
    for (int a = 1; a <= 4; a++)
      for (int c = 4; c <= (m < 6 ? 6 : 4); c++) {
        t[i][0] = (Instr){ADD, a, 0};
        t[i++][1] = (Instr){COPIA, c, m};
      }
  for (int m = 0; m <= 8; m++) {
    t[i][0] = (Instr){COPIA, 4, m};
    t[i++][1] = (Instr){ADD, 1, 0};
  }
}

// -1 al acabar el parche, -2 si falla la lectura.
static int octeto(Vc *v) {
  if (v->p == v->n) {
    int64_t k = v->e->parche(v->e->ctx, v->buf, BUF);
    if (k < 0) return -2;
    if (k == 0) return -1;
    v->n = (int)k, v->p = 0;
  }
  return v->buf[v->p++];
}

static int leer(Vc *v, uint8_t *b, int64_t n) {
  while (n > 0) {
    if (v->p == v->n) {
      int c = octeto(v);
      if (c < 0) return c == -1 ? VC_ROTO : VC_LECTURA;
      v->p--;
    }
    int64_t k = v->n - v->p < n ? v->n - v->p : n;
    memcpy(b, v->buf + v->p, k);
    v->p += (int)k, b += k, n -= k;
  }
  return 0;
}

static int numero(Vc *v, int64_t *r) {
  int64_t x = 0;
  for (int i = 0; i < 9; i++) {
    int b = octeto(v);
    if (b < 0) return b == -1 ? VC_ROTO : VC_LECTURA;
    x = x << 7 | (b & 127);
    if (!(b & 128)) return *r = x, 0;
  }
  return VC_ROTO;
}

static int numero_mem(const uint8_t **p, const uint8_t *fin, int64_t *r) {
  int64_t x = 0;
  for (int i = 0; i < 9 && *p < fin; i++) {
    uint8_t b = *(*p)++;
    x = x << 7 | (b & 127);
    if (!(b & 128)) return *r = x, 0;
  }
  return VC_ROTO;
}

static int original(Vc *v, int64_t pos, uint8_t *b, int64_t n) {
  while (n > 0) {
    if (n >= BLOQUE) { // tramo largo: directo
      int64_t k = v->e->original(v->e->ctx, pos, b, n);
      return k == n ? 0 : VC_LECTURA;
    }
    int64_t base = pos - pos % BLOQUE;
    Bloque *q = NULL, *viejo = &v->bl[0];
    for (int i = 0; i < BLOQUES; i++) {
      if (v->bl[i].pos == base) { q = &v->bl[i]; break; }
      if (v->bl[i].uso < viejo->uso) viejo = &v->bl[i];
    }
    if (!q) {
      int64_t quiero = v->e->original_bytes - base < BLOQUE ? v->e->original_bytes - base : BLOQUE;
      q = viejo, q->pos = -1;
      if (v->e->original(v->e->ctx, base, q->b, quiero) != quiero) return VC_LECTURA;
      q->pos = base, q->n = (int32_t)quiero;
    }
    q->uso = ++v->reloj;
    int64_t de = pos - base, k = q->n - de < n ? q->n - de : n;
    if (k <= 0) return VC_LECTURA;
    memcpy(b, q->b + de, k);
    b += k, pos += k, n -= k;
  }
  return 0;
}

static uint32_t adler(const uint8_t *b, int64_t n) {
  uint32_t x = 1, y = 0;
  while (n > 0) {
    int k = n < 5552 ? (int)n : 5552;
    n -= k;
    while (k--) x += *b++, y += x;
    x %= 65521, y %= 65521;
  }
  return y << 16 | x;
}

static int crecer(uint8_t **b, int64_t *cap, int64_t n) {
  if (n <= *cap) return 0;
  free(*b);
  *cap = 0;
  if (!(*b = malloc(n))) return VC_MEMORIA;
  *cap = n;
  return 0;
}

static int ventana(Vc *v, int w) {
  const VcEntrada *e = v->e;
  int64_t src_tam = 0, src_pos = 0, resto, largo, nd, ni, na;
  int r;
  if (w & ~5) return VC_ROTO; // VCD_TARGET no se usa
  if ((w & 1) && ((r = numero(v, &src_tam)) || (r = numero(v, &src_pos)))) return r;
  if ((r = numero(v, &resto)) || (r = numero(v, &largo))) return r;
  if ((r = octeto(v)) != 0) return r == -2 ? VC_LECTURA : VC_ROTO; // secciones comprimidas
  if ((r = numero(v, &nd)) || (r = numero(v, &ni)) || (r = numero(v, &na))) return r;
  if (largo > VENTANA_MAX || nd > VENTANA_MAX || ni > VENTANA_MAX || na > VENTANA_MAX) return VC_ROTO;
  if (src_pos > e->original_bytes || src_tam > e->original_bytes - src_pos) return VC_ORIGINAL;
  uint32_t suma = 0;
  if (w & 4) {
    uint8_t s[4];
    if ((r = leer(v, s, 4))) return r;
    suma = (uint32_t)s[0] << 24 | s[1] << 16 | s[2] << 8 | s[3];
  }
  if ((r = crecer(&v->sec, &v->sec_cap, nd + ni + na + 1)) || (r = crecer(&v->dst, &v->dst_cap, largo + 1))) return r;
  if ((r = leer(v, v->sec, nd + ni + na))) return r;
  const uint8_t *d = v->sec, *dfin = d + nd, *in = dfin, *ifin = in + ni, *ad = ifin, *afin = ad + na;
  memset(v->cerca, 0, sizeof v->cerca);
  memset(v->igual, 0, sizeof v->igual);
  int sig = 0;
  int64_t t = 0;
  while (in < ifin) {
    const Instr *op = v->tabla[*in++];
    for (int i = 0; i < 2; i++) {
      Instr q = op[i];
      if (q.tipo == NADA) continue;
      int64_t k = q.tam;
      if (!k && (r = numero_mem(&in, ifin, &k))) return r;
      if (k > largo - t) return VC_ROTO;
      if (q.tipo == ADD) {
        if (k > dfin - d) return VC_ROTO;
        memcpy(v->dst + t, d, k);
        d += k, t += k;
      } else if (q.tipo == RUN) {
        if (d == dfin) return VC_ROTO;
        memset(v->dst + t, *d++, k);
        t += k;
      } else {
        int64_t aqui = src_tam + t, x;
        if (q.modo < 6) {
          if ((r = numero_mem(&ad, afin, &x))) return r;
          if (q.modo == 1) x = aqui - x;
          else if (q.modo > 1) x += v->cerca[q.modo - 2];
        } else {
          if (ad == afin) return VC_ROTO;
          x = v->igual[(q.modo - 6) * 256 + *ad++];
        }
        if (x < 0 || x >= aqui) return VC_ROTO;
        v->cerca[sig] = x, sig = (sig + 1) & 3;
        v->igual[x % 768] = x;
        if (x < src_tam) {
          int64_t m = src_tam - x < k ? src_tam - x : k;
          if ((r = original(v, src_pos + x, v->dst + t, m))) return r;
          t += m, k -= m, x += m;
        }
        if (k > 0) {
          int64_t o = x - src_tam;
          if (t - o >= k) memcpy(v->dst + t, v->dst + o, k);
          else for (int64_t j = 0; j < k; j++) v->dst[t + j] = v->dst[o + j];
          t += k;
        }
      }
    }
  }
  if (t != largo) return VC_ROTO;
  if ((w & 4) && adler(v->dst, largo) != suma) return VC_ORIGINAL;
  return e->sale(e->ctx, v->dst, largo);
}

int vcdiff_aplicar(const VcEntrada *e) {
  int r = VC_MEMORIA;
  Vc *v = calloc(1, sizeof *v);
  if (!v) return r;
  v->e = e;
  v->buf = malloc(BUF);
  v->cache = malloc((size_t)BLOQUE * BLOQUES);
  if (!v->buf || !v->cache) goto fin;
  for (int i = 0; i < BLOQUES; i++) v->bl[i].pos = -1, v->bl[i].b = v->cache + (size_t)i * BLOQUE;
  crear_tabla(v->tabla);
  uint8_t cab[5];
  if ((r = leer(v, cab, 5))) goto fin;
  // Sin compresor secundario (1) ni tabla propia (2); con datos de la aplicacion (4), se saltan.
  if (memcmp(cab, "\xD6\xC3\xC4\0", 4) || (cab[4] & ~4)) { r = VC_ROTO; goto fin; }
  if (cab[4] & 4) {
    int64_t n;
    if ((r = numero(v, &n))) goto fin;
    while (n-- > 0)
      if ((r = octeto(v)) < 0) { r = r == -1 ? VC_ROTO : VC_LECTURA; goto fin; }
  }
  for (;;) {
    int w = octeto(v);
    if (w == -1) { r = 0; break; }
    if (w == -2) { r = VC_LECTURA; break; }
    if ((r = ventana(v, w))) break;
  }
fin:
  free(v->buf), free(v->cache), free(v->dst), free(v->sec), free(v);
  return r;
}
