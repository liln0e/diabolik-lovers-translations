#include "instalar.h"
#include "archivos.h"
#include "sha256.h"
#include "vcdiff.h"
#include <stdio.h>
#include <stdlib.h>
#include <string.h>

enum { RUTA = 400, MARGEN = 32 << 20 };

static void en_repatch(const Entorno *e, const Juego *j, const char *nombre, const char *cola, char *r) {
  snprintf(r, RUTA, "%s/%s/data/%s%s", e->repatch, j->id, nombre, cola);
}
static void marca(const Entorno *e, const Juego *j, char *r) { snprintf(r, RUTA, "%s/estado/%s.txt", e->datos, j->id); }

// Nombres de archivo que toca la traduccion de un juego, en cualquiera de sus versiones.
static int nombres(const Juego *j, const char *l[], int max) {
  int n = 0;
  for (int i = 0; i < j->n; i++)
    for (int k = 0; k < j->v[i].n; k++) {
      int m = 0;
      while (m < n && strcmp(l[m], j->v[i].a[k].nombre)) m++;
      if (m == n && n < max) l[n++] = j->v[i].a[k].nombre;
    }
  return n;
}

Estado estado(const Entorno *e, const Juego *j, char *version, size_t tam) {
  char r[RUTA], t[64] = "";
  const char *l[8];
  int n = nombres(j, l, 8), hay = 0;
  if (tam) version[0] = 0;
  for (int i = 0; i < n; i++) en_repatch(e, j, l[i], "", r), hay += ar_bytes(r) >= 0;
  if (!hay) return E_JAPONES;
  marca(e, j, r);
  int f = ar_abrir(r, 0);
  if (f >= 0) {
    int64_t k = ar_leer(f, t, sizeof t - 1);
    t[k > 0 ? k : 0] = 0;
    ar_cerrar(f, 0);
  }
  for (int i = 0; i < j->n; i++) {
    const Version *v = &j->v[i];
    if (strcmp(v->nombre, t)) continue;
    int bien = 0;
    for (int k = 0; k < v->n; k++) en_repatch(e, j, v->a[k].nombre, "", r), bien += ar_bytes(r) == v->a[k].resultado.bytes;
    if (bien == v->n) return snprintf(version, tam, "%s", v->nombre), E_NUESTRO;
  }
  return E_OTRO;
}

// 0 bien, 1 no cuadra, 2 cancelado, -1 no se puede leer
static int comprobar(const Entorno *e, const char *ruta, const Huella *h, int avisar) {
  if (ar_bytes(ruta) != h->bytes) return 1;
  int f = ar_abrir(ruta, 0), r = 0;
  if (f < 0) return -1;
  enum { B = 1 << 20 };
  uint8_t *b = malloc(B);
  Sha256 s;
  char hex[65];
  int64_t hecho = 0, k = b ? 1 : -1;
  sha256_empezar(&s);
  while (b && (k = ar_leer(f, b, B)) > 0) {
    sha256_meter(&s, b, k);
    hecho += k;
    if (avisar && e->avance(e->ctx, F_COMPROBAR, hecho, h->bytes)) { r = 2; break; }
  }
  free(b);
  ar_cerrar(f, 0);
  if (r) return r;
  if (k < 0) return -1;
  sha256_acabar(&s, hex);
  return strcmp(hex, h->sha) != 0;
}

// Busca el parche guardado por la persona, o el que ya se descargo.
static int buscar_parche(const Entorno *e, const Archivo *a, char *r, int *guardado) {
  static const char *sitios[] = {"parches", "descargas"};
  for (int i = 0; i < 2; i++) {
    snprintf(r, RUTA, "%s/%s/%s", e->datos, sitios[i], a->parche_nombre);
    if (ar_bytes(r) != a->parche.bytes || comprobar(e, r, &a->parche, 0)) continue;
    if (guardado) *guardado = i == 0;
    return 1;
  }
  return 0; // r queda apuntando a «descargas»
}

int hay_parche(const Entorno *e, const Version *v) {
  char r[RUTA];
  for (int i = 0; i < v->n; i++) {
    snprintf(r, RUTA, "%s/parches/%s", e->datos, v->a[i].parche_nombre);
    if (!v->a[i].url[0] && ar_bytes(r) != v->a[i].parche.bytes) return 0;
  }
  return 1;
}

int64_t hace_falta(const Entorno *e, const Version *v) {
  int64_t t = MARGEN;
  char r[RUTA];
  for (int i = 0; i < v->n; i++) {
    t += v->a[i].resultado.bytes;
    snprintf(r, RUTA, "%s/parches/%s", e->datos, v->a[i].parche_nombre);
    if (ar_bytes(r) != v->a[i].parche.bytes) t += v->a[i].parche.bytes;
  }
  return t;
}

typedef struct { const Entorno *e; int original, parche, salida, cancelado; int64_t hecho, total; } Obra;
static int64_t o_original(void *c, int64_t p, void *b, int64_t n) { return ar_leer_en(((Obra *)c)->original, p, b, n); }
static int64_t o_parche(void *c, void *b, int64_t n) { return ar_leer(((Obra *)c)->parche, b, n); }
static int o_sale(void *c, const void *b, int64_t n) {
  Obra *o = c;
  if (ar_escribir(o->salida, b, n) != n) return VC_ESCRITURA;
  o->hecho += n;
  return (o->cancelado = o->e->avance(o->e->ctx, F_CREAR, o->hecho, o->total)) ? 1 : 0;
}

static Codigo crear(const Entorno *e, const Archivo *a, const char *de, const char *parche, const char *a_donde) {
  Codigo r = I_LECTURA;
  Obra o = {.e = e, .original = ar_abrir(de, 0), .parche = -1, .salida = -1, .total = a->resultado.bytes};
  if (o.original < 0) return I_SIN_ORIGINAL;
  if ((o.parche = ar_abrir(parche, 0)) < 0) goto fin;
  if ((o.salida = ar_abrir(a_donde, 1)) < 0) { r = I_ESCRITURA; goto fin; }
  VcEntrada v = {&o, a->original.bytes, o_original, o_parche, o_sale};
  int k = vcdiff_aplicar(&v);
  r = o.cancelado ? I_CANCELADO : k == 0 ? I_BIEN : k == VC_ORIGINAL ? I_SIN_ORIGINAL : k == VC_ESCRITURA ? I_ESCRITURA
    : k == VC_MEMORIA ? I_MEMORIA : k == VC_LECTURA ? I_LECTURA : I_PARCHE_MAL;
fin:
  ar_cerrar(o.original, 0);
  if (o.parche >= 0) ar_cerrar(o.parche, 0);
  if (o.salida >= 0 && ar_cerrar(o.salida, 1) < 0 && r == I_BIEN) r = I_ESCRITURA;
  return r;
}

int quitar(const Entorno *e, const Juego *j) {
  char r[RUTA];
  const char *l[8];
  int n = nombres(j, l, 8), mal = 0;
  for (int i = 0; i < n; i++) {
    en_repatch(e, j, l[i], "", r);
    if (ar_bytes(r) >= 0 && ar_borrar(r) < 0) mal = -1;
  }
  if (mal) return mal;
  marca(e, j, r), ar_borrar(r);
  // Solo se van si estan vacias: puede haber otros mods.
  snprintf(r, RUTA, "%s/%s/data", e->repatch, j->id), ar_borrar_vacia(r);
  snprintf(r, RUTA, "%s/%s", e->repatch, j->id), ar_borrar_vacia(r);
  return 0;
}

static void restos(const Entorno *e, const Juego *j) {
  char r[RUTA];
  const char *l[8];
  int n = nombres(j, l, 8);
  for (int i = 0; i < n; i++) {
    en_repatch(e, j, l[i], ".tmp", r);
    if (ar_bytes(r) >= 0) ar_borrar(r);
  }
}

void limpiar(const Entorno *e, const Catalogo *c) {
  for (int i = 0; i < c->n; i++) restos(e, &c->j[i]);
}

Codigo instalar(const Entorno *e, const Juego *j, const Version *v, int quitar_antes) {
  char orig[RUTA], de[RUTA + 64], p[MAX_ARCHIVOS][RUTA], t[RUTA], f[RUTA];
  int guardado[MAX_ARCHIVOS] = {0};
  Codigo r = I_BIEN;
  if (e->juego(e->ctx, j->id, orig, sizeof orig)) return I_SIN_JUEGO;
  // El tamano descarta enseguida otra version del juego o un juego ya modificado.
  for (int i = 0; i < v->n; i++) {
    snprintf(de, sizeof de, "%s/data/%s", orig, v->a[i].nombre);
    if (ar_bytes(de) != v->a[i].original.bytes) return I_SIN_ORIGINAL;
  }
  restos(e, j);
  int64_t libre = e->libre(e->ctx), falta = hace_falta(e, v), hay = 0;
  if (libre >= 0 && libre < falta) {
    const char *l[8];
    int n = nombres(j, l, 8);
    for (int i = 0; i < n; i++) {
      en_repatch(e, j, l[i], "", t);
      int64_t k = ar_bytes(t);
      if (k > 0) hay += k;
    }
    if (libre + hay < falta) return I_SIN_SITIO;
    if (!quitar_antes) return I_SITIO_SI_QUITA;
  }
  snprintf(t, RUTA, "%s/descargas", e->datos);
  if (ar_carpeta(t)) return I_ESCRITURA;
  for (int i = 0; i < v->n; i++) {
    if (buscar_parche(e, &v->a[i], p[i], &guardado[i])) continue;
    if (!v->a[i].url[0]) return I_SIN_PARCHE;
    int k = e->bajar(e->ctx, v->a[i].url, p[i], v->a[i].parche.bytes);
    if (k) { ar_borrar(p[i]); return k == 1 ? I_CANCELADO : I_RED; }
    if (comprobar(e, p[i], &v->a[i].parche, 0)) { ar_borrar(p[i]); return I_PARCHE_MAL; }
  }
  // Lo instalado se quita lo mas tarde posible, con los parches ya comprobados.
  if (quitar_antes && quitar(e, j)) return I_ESCRITURA;
  snprintf(t, RUTA, "%s/%s/data", e->repatch, j->id);
  if (ar_carpeta(t)) return I_ESCRITURA;
  for (int i = 0; i < v->n && r == I_BIEN; i++) {
    snprintf(de, sizeof de, "%s/data/%s", orig, v->a[i].nombre);
    en_repatch(e, j, v->a[i].nombre, ".tmp", t);
    if ((r = crear(e, &v->a[i], de, p[i], t)) != I_BIEN) break;
    // Se vuelve a leer de la tarjeta: asi se ve tambien si la tarjeta falla.
    int k = comprobar(e, t, &v->a[i].resultado, 1);
    r = k == 0 ? I_BIEN : k == 2 ? I_CANCELADO : k < 0 ? I_LECTURA : I_RESULTADO_MAL;
  }
  if (r != I_BIEN) {
    restos(e, j);
    snprintf(t, RUTA, "%s/%s/data", e->repatch, j->id), ar_borrar_vacia(t);
    snprintf(t, RUTA, "%s/%s", e->repatch, j->id), ar_borrar_vacia(t);
    return r;
  }
  marca(e, j, f), ar_borrar(f);
  const char *l[8];
  int n = nombres(j, l, 8);
  for (int i = 0; i < n; i++) en_repatch(e, j, l[i], "", f), ar_bytes(f) >= 0 && ar_borrar(f);
  for (int i = 0; i < v->n; i++) {
    en_repatch(e, j, v->a[i].nombre, ".tmp", t), en_repatch(e, j, v->a[i].nombre, "", f);
    if (ar_mover(t, f) < 0) {
      restos(e, j);
      quitar(e, j); // nunca a medias: vuelve al japones
      return I_ESCRITURA;
    }
  }
  for (int i = 0; i < v->n; i++)
    if (!guardado[i]) ar_borrar(p[i]);
  snprintf(t, RUTA, "%s/estado", e->datos), ar_carpeta(t);
  marca(e, j, f);
  int m = ar_abrir(f, 1);
  if (m >= 0) ar_escribir(m, v->nombre, strlen(v->nombre)), ar_cerrar(m, 1);
  return I_BIEN;
}
