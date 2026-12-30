#include "catalogo.h"
#include "../terceros/cJSON.h"
#include <string.h>

// Los parches solo se aceptan de las releases del proyecto (nombre nuevo y antiguo del repo).
static const char *ORIGENES[] = {
  "https://github.com/liln0e/diabolik-lovers-translations/releases/download/",
  "https://github.com/liln0e/diabolik-lovers-vita-es/releases/download/",
};

static int texto(const cJSON *o, const char *k, char *b, size_t n, int hace_falta) {
  const char *s = cJSON_GetStringValue(cJSON_GetObjectItemCaseSensitive(o, k));
  b[0] = 0;
  if (!s) return hace_falta ? -1 : 0;
  if (strlen(s) >= n || (hace_falta && !*s)) return -1;
  strcpy(b, s);
  return 0;
}

static int solo(const char *s, const char *permitidos) { return *s && strspn(s, permitidos) == strlen(s); }

static int huella(const cJSON *o, Huella *h) {
  const cJSON *b = cJSON_GetObjectItemCaseSensitive(o, "bytes");
  h->bytes = cJSON_IsNumber(b) && b->valuedouble > 0 && b->valuedouble < 4294967296.0 ? (int64_t)b->valuedouble : 0;
  return !h->bytes || texto(o, "sha256", h->sha, sizeof h->sha, 1) ||
         strlen(h->sha) != 64 || !solo(h->sha, "0123456789abcdef") ? -1 : 0;
}

#define MAYUS "ABCDEFGHIJKLMNOPQRSTUVWXYZ"
#define CIFRAS "0123456789"

static int acaba(const char *s, const char *fin) {
  size_t a = strlen(s), b = strlen(fin);
  return a > b && !strcmp(s + a - b, fin);
}

static int archivo(const cJSON *o, Archivo *a) {
  const cJSON *p = cJSON_GetObjectItemCaseSensitive(o, "parche");
  if (texto(o, "nombre", a->nombre, sizeof a->nombre, 1) || !acaba(a->nombre, ".cpk") || !solo(a->nombre, MAYUS CIFRAS "_.cpk") || strstr(a->nombre, "..")) return -1;
  if (huella(cJSON_GetObjectItemCaseSensitive(o, "resultado"), &a->resultado) || huella(p, &a->parche)) return -1;
  if (texto(p, "nombre", a->parche_nombre, sizeof a->parche_nombre, 1) || !acaba(a->parche_nombre, ".xdelta") ||
      !solo(a->parche_nombre, MAYUS CIFRAS "abcdefghijklmnopqrstuvwxyz._-") || a->parche_nombre[0] == '.') return -1;
  if (texto(p, "url", a->url, sizeof a->url, 0)) return -1;
  if (!a->url[0]) return 0;
  if (strstr(a->url, "..")) return -1;
  for (size_t i = 0; i < sizeof ORIGENES / sizeof *ORIGENES; i++)
    if (!strncmp(a->url, ORIGENES[i], strlen(ORIGENES[i]))) return 0;
  return -1;
}

static int juego(const cJSON *o, Juego *j) {
  j->numero = (int)cJSON_GetNumberValue(cJSON_GetObjectItemCaseSensitive(o, "numero"));
  if (texto(o, "id", j->id, sizeof j->id, 1) || strlen(j->id) != 9 || strncmp(j->id, "PCS", 3) || !solo(j->id + 3, MAYUS CIFRAS)) return -1;
  if (texto(o, "nombre", j->nombre, sizeof j->nombre, 1) || texto(o, "subtitulo", j->subtitulo, sizeof j->subtitulo, 0)) return -1;
  const cJSON *vs = cJSON_GetObjectItemCaseSensitive(o, "versiones"), *base = cJSON_GetObjectItemCaseSensitive(o, "archivos"), *v, *x, *y;
  cJSON_ArrayForEach(v, vs) {
    if (j->n == MAX_VERSIONES) break;
    Version *d = &j->v[j->n];
    char canal[16];
    if (texto(v, "nombre", d->nombre, sizeof d->nombre, 1) || texto(v, "canal", canal, sizeof canal, 1)) return -1;
    d->pre = !strcmp(canal, "pre");
    const cJSON *as = cJSON_GetObjectItemCaseSensitive(v, "archivos");
    if (!cJSON_GetArraySize(as) || cJSON_GetArraySize(as) > MAX_ARCHIVOS) return -1;
    cJSON_ArrayForEach(x, as) {
      Archivo *a = &d->a[d->n++];
      if (archivo(x, a)) return -1;
      // El original solo se describe una vez, en el juego.
      cJSON_ArrayForEach(y, base)
        if (cJSON_IsString(cJSON_GetObjectItemCaseSensitive(y, "nombre")) && !strcmp(cJSON_GetStringValue(cJSON_GetObjectItemCaseSensitive(y, "nombre")), a->nombre) && huella(cJSON_GetObjectItemCaseSensitive(y, "original"), &a->original)) return -1;
      if (!a->original.bytes) return -1;
    }
    j->n++;
  }
  // Catalogos anteriores al launcher 1.1: una sola version, descrita en el juego.
  if (!vs && cJSON_GetArraySize(base)) {
    Version *d = &j->v[0];
    if (texto(o, "version", d->nombre, sizeof d->nombre, 1) || cJSON_GetArraySize(base) > MAX_ARCHIVOS) return -1;
    d->pre = !strncmp(d->nombre, "Pre-release", 11);
    cJSON_ArrayForEach(x, base) {
      Archivo *a = &d->a[d->n++];
      if (archivo(x, a) || huella(cJSON_GetObjectItemCaseSensitive(x, "original"), &a->original)) return -1;
    }
    j->n = 1;
  }
  return 0;
}

int catalogo_leer(const char *t, size_t n, Catalogo *c) {
  cJSON *r = cJSON_ParseWithLength(t, n), *o;
  int mal = -1;
  memset(c, 0, sizeof *c);
  if (!r || cJSON_GetNumberValue(cJSON_GetObjectItemCaseSensitive(r, "formato")) != 1) goto fin;
  cJSON_ArrayForEach(o, cJSON_GetObjectItemCaseSensitive(r, "juegos")) {
    // Los mismos parches valen para la consola y para Vita3K. Lo demas es de otras consolas.
    const char *p = cJSON_GetStringValue(cJSON_GetObjectItemCaseSensitive(o, "plataforma"));
    if (!p || (strcmp(p, "vita3k") && strcmp(p, "vita"))) continue;
    if (c->n == MAX_JUEGOS || juego(o, &c->j[c->n])) goto fin;
    c->n++;
  }
  mal = c->n ? 0 : -1;
fin:
  cJSON_Delete(r);
  return mal;
}

int catalogo_ultima(const Juego *j, int pre) {
  for (int i = 0; i < j->n; i++)
    if (j->v[i].pre == pre) return i;
  return -1;
}
