#include "consola.h"
#include "../motor/archivos.h"
#include <ctype.h>
#include <psp2/appmgr.h>
#include <psp2/io/stat.h>
#include <psp2/shellutil.h>
#include <stdio.h>
#include <stdlib.h>
#include <string.h>

static char montado[32];

int consola_repatch(void) {
  // taiHEN usa el primer config.txt que encuentra, en este orden.
  static const char *l[] = {"ux0:tai/config.txt", "ur0:tai/config.txt"};
  for (int i = 0; i < 2; i++) {
    int64_t n = ar_bytes(l[i]);
    int f = n >= 0 && n < 1 << 20 ? ar_abrir(l[i], 0) : -1;
    if (f < 0) continue;
    char *t = calloc(1, n + 1);
    int hay = 0;
    if (t && ar_leer(f, t, n) == n)
      for (char *p = strtok(t, "\r\n"); p; p = strtok(NULL, "\r\n")) {
        while (isspace((unsigned char)*p)) p++;
        for (char *q = p; *q; q++) *q = tolower((unsigned char)*q);
        if (*p != '#' && strstr(p, "repatch") && strstr(p, ".skprx")) hay = 1;
      }
    free(t);
    ar_cerrar(f, 0);
    return hay;
  }
  return -1;
}

static int carpeta(const char *id, char *r, size_t n) {
  static const char *sitios[] = {"ux0:app", "gro0:app"};
  SceIoStat s;
  for (int i = 0; i < 2; i++) {
    snprintf(r, n, "%s/%s", sitios[i], id);
    if (sceIoGetstat(r, &s) >= 0) return 0;
  }
  return -1;
}

int consola_tiene(const char *id) {
  char r[64];
  return !carpeta(id, r, sizeof r);
}

int consola_montar(const char *id, char *ruta, size_t n) {
  char r[64];
  consola_desmontar();
  if (carpeta(id, r, sizeof r)) return -1;
  // La consola descifra el juego con su propia licencia y lo deja en solo lectura.
  if (sceAppMgrGameDataMount(r, NULL, NULL, montado) >= 0 && montado[0]) return snprintf(ruta, n, "%s", montado), 0;
  montado[0] = 0;
  // Copias que ya estan sin cifrar (y Vita3K): se leen tal cual. Si no lo
  // estuvieran, el tamano o el parche no cuadrarian y no se instalaria nada.
  return snprintf(ruta, n, "%s", r), 0;
}

void consola_desmontar(void) {
  if (montado[0]) sceAppMgrUmount(montado);
  montado[0] = 0;
}

int64_t consola_libre(void) {
  uint64_t todo = 0, libre = 0;
  return sceAppMgrGetDevInfo("ux0:", &todo, &libre) < 0 ? -1 : (int64_t)libre;
}

void consola_ocupada(int si) {
  static int listo;
  if (!listo) sceShellUtilInitEvents(0), listo = 1;
  int que = SCE_SHELL_UTIL_LOCK_TYPE_PS_BTN | SCE_SHELL_UTIL_LOCK_TYPE_QUICK_MENU | SCE_SHELL_UTIL_LOCK_TYPE_USB_CONNECTION;
  if (si) sceShellUtilLock(que); else sceShellUtilUnlock(que);
}
