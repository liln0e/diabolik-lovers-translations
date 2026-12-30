// Prueba el motor en el PC con juegos de mentira. Ver prueba.sh.
#include "../motor/archivos.h"
#include "../motor/instalar.h"
#include <assert.h>
#include <stdio.h>
#include <stdlib.h>
#include <string.h>

static char mundo[256];
static int64_t sitio = 1LL << 40;
static int cancelar_en = -1, bajadas, red_rota;

static int copiar(const char *a, const char *b, int danar) {
  char buf[4096];
  int f = ar_abrir(a, 0), g = ar_abrir(b, 1), primero = 1;
  int64_t n;
  if (f < 0 || g < 0) return -1;
  while ((n = ar_leer(f, buf, sizeof buf)) > 0) {
    if (danar && primero) buf[n / 2] ^= 1, primero = 0;
    ar_escribir(g, buf, n);
  }
  ar_cerrar(f, 0), ar_cerrar(g, 0);
  return 0;
}
static int juego(void *c, const char *id, char *r, size_t n) {
  snprintf(r, n, "%s/app/%s", mundo, id);
  return 0;
}
static int bajar(void *c, const char *url, const char *d, int64_t n) {
  char r[512];
  bajadas++;
  if (red_rota == 1) return -1;
  snprintf(r, sizeof r, "%s/red/%s", mundo, strrchr(url, '/') + 1);
  return copiar(r, d, red_rota == 2);
}
static int64_t libre(void *c) { return sitio; }
static int avance(void *c, Fase f, int64_t h, int64_t t) { assert(h <= t); return (int)f == cancelar_en; }

static int64_t bytes(const char *r) { char p[512]; snprintf(p, sizeof p, "%s/%s", mundo, r); return ar_bytes(p); }

#define VER(que) do { if (!(que)) { printf("MAL  %s (linea %d)\n", #que, __LINE__); return 1; } printf("bien %s\n", #que); } while (0)

int main(int argc, char **argv) {
  static Catalogo c;
  static char t[1 << 20];
  char rp[300], da[300], p[600], q[600], ver[48];
  snprintf(mundo, sizeof mundo, "%s", argv[1]);
  snprintf(rp, sizeof rp, "%s/rePatch", mundo), snprintf(da, sizeof da, "%s/datos", mundo);
  Entorno e = {rp, da, NULL, juego, bajar, libre, avance};
  int f = ar_abrir(argv[2], 0);
  int64_t n = ar_leer(f, t, sizeof t);
  VER(catalogo_leer(t, n, &c) == 0);
  if (argc > 3) { // juego real: prueba <mundo> <catalogo> <ID>
    for (int i = 0; i < c.n; i++)
      if (!strcmp(c.j[i].id, argv[3])) {
        int k = catalogo_ultima(&c.j[i], 1);
        Codigo r = instalar(&e, &c.j[i], &c.j[i].v[k], 0);
        printf("%s %s: codigo %d\n", argv[3], c.j[i].v[k].nombre, r);
        return r;
      }
    return 1;
  }
  Juego *j = &c.j[0];
  Version *v = &j->v[catalogo_ultima(j, 1)];
  VER(catalogo_ultima(j, 0) == -1);
  VER(estado(&e, j, ver, sizeof ver) == E_JAPONES);
  VER(instalar(&e, j, v, 0) == I_BIEN);
  VER(estado(&e, j, ver, sizeof ver) == E_NUESTRO && !strcmp(ver, v->nombre));
  VER(bytes("rePatch/PCSG00001/data/STORY.cpk") == v->a[1].resultado.bytes);
  VER(bytes("rePatch/PCSG00001/data/GAME.cpk.tmp") < 0);
  VER(bytes("datos/descargas/uno.xdelta") < 0);
  sitio = v->a[0].resultado.bytes + v->a[1].resultado.bytes; // cabe solo si se quita lo de antes
  VER(instalar(&e, j, v, 0) == I_SITIO_SI_QUITA);
  VER(estado(&e, j, ver, sizeof ver) == E_NUESTRO);
  VER(instalar(&e, j, v, 1) == I_BIEN);
  sitio = 1000;
  VER(quitar(&e, j) == 0 && estado(&e, j, ver, sizeof ver) == E_JAPONES);
  VER(instalar(&e, j, v, 0) == I_SIN_SITIO);
  sitio = 1LL << 40;
  for (cancelar_en = F_CREAR; cancelar_en <= F_COMPROBAR; cancelar_en++) {
    VER(instalar(&e, j, v, 0) == I_CANCELADO);
    VER(bytes("rePatch/PCSG00001/data/GAME.cpk.tmp") < 0 && estado(&e, j, ver, sizeof ver) == E_JAPONES);
  }
  cancelar_en = -1;
  snprintf(p, sizeof p, "%s/descargas/uno.xdelta", da), ar_borrar(p);
  snprintf(p, sizeof p, "%s/descargas/dos.xdelta", da), ar_borrar(p);
  red_rota = 1;
  VER(instalar(&e, j, v, 0) == I_RED);
  red_rota = 2;
  VER(instalar(&e, j, v, 0) == I_PARCHE_MAL);
  // Parche guardado a mano: no usa la red y no se borra.
  snprintf(p, sizeof p, "%s/parches", da), ar_carpeta(p);
  for (int i = 0; i < 2; i++) {
    snprintf(p, sizeof p, "%s/red/%s", mundo, v->a[i].parche_nombre), snprintf(q, sizeof q, "%s/parches/%s", da, v->a[i].parche_nombre);
    copiar(p, q, 0);
  }
  red_rota = 1, bajadas = 0;
  VER(instalar(&e, j, v, 0) == I_BIEN && bajadas == 0);
  VER(bytes("datos/parches/uno.xdelta") > 0);
  // Otro mod en la carpeta: quitar no lo toca.
  snprintf(p, sizeof p, "%s/PCSG00001/data/otro.bin", rp), copiar(q, p, 0);
  VER(quitar(&e, j) == 0 && bytes("rePatch/PCSG00001/data/otro.bin") > 0);
  // Parche de otra persona.
  snprintf(p, sizeof p, "%s/PCSG00001/data/GAME.cpk", rp), copiar(q, p, 0);
  VER(estado(&e, j, ver, sizeof ver) == E_OTRO);
  VER(quitar(&e, j) == 0);
  // Original del mismo tamano con un byte cambiado, y de otro tamano.
  snprintf(p, sizeof p, "%s/app/PCSG00001/data/GAME.cpk", mundo), snprintf(q, sizeof q, "%s/copia", mundo);
  copiar(p, q, 0), copiar(q, p, 1);
  Codigo r = instalar(&e, j, v, 0);
  VER(r == I_SIN_ORIGINAL || r == I_RESULTADO_MAL);
  VER(estado(&e, j, ver, sizeof ver) == E_JAPONES);
  f = ar_abrir(p, 1), ar_escribir(f, "x", 1), ar_cerrar(f, 0);
  VER(instalar(&e, j, v, 0) == I_SIN_ORIGINAL);
  copiar(q, p, 0);
  VER(instalar(&e, j, v, 0) == I_BIEN);
  // Catalogos raros.
  VER(catalogo_leer("{}", 2, &c) != 0);
  for (char *mal = t; (mal = strstr(mal, "github.com/liln0e")); mal++) memcpy(mal, "github.com/xxxxxx", 17);
  VER(catalogo_leer(t, n, &c) != 0);
  puts("TODO BIEN");
  return 0;
}
