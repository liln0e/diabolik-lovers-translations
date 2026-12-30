#include "archivos.h"
#include <psp2/io/dirent.h>
#include <psp2/io/fcntl.h>
#include <psp2/io/stat.h>
#include <string.h>

enum { TROZO = 1 << 20 };

int ar_abrir(const char *ruta, int crear) {
  return crear ? sceIoOpen(ruta, SCE_O_WRONLY | SCE_O_CREAT | SCE_O_TRUNC, 0777) : sceIoOpen(ruta, SCE_O_RDONLY, 0);
}
int64_t ar_leer(int f, void *b, int64_t n) {
  int64_t t = 0;
  while (t < n) {
    int k = sceIoRead(f, (char *)b + t, n - t < TROZO ? n - t : TROZO);
    if (k < 0) return -1;
    if (!k) break;
    t += k;
  }
  return t;
}
int64_t ar_leer_en(int f, int64_t pos, void *b, int64_t n) {
  return sceIoLseek(f, pos, SCE_SEEK_SET) == pos ? ar_leer(f, b, n) : -1;
}
int64_t ar_escribir(int f, const void *b, int64_t n) {
  int64_t t = 0;
  while (t < n) {
    int k = sceIoWrite(f, (const char *)b + t, n - t < TROZO ? n - t : TROZO);
    if (k <= 0) return -1;
    t += k;
  }
  return t;
}
int ar_cerrar(int f, int guardar) {
  int r = guardar ? sceIoSyncByFd(f, 0) : 0;
  int c = sceIoClose(f);
  return r < 0 ? r : c;
}
int64_t ar_bytes(const char *ruta) {
  SceIoStat s;
  memset(&s, 0, sizeof s);
  return sceIoGetstat(ruta, &s) < 0 || SCE_S_ISDIR(s.st_mode) ? -1 : s.st_size;
}
int ar_borrar(const char *ruta) { return sceIoRemove(ruta); }
int ar_borrar_vacia(const char *carpeta) { return sceIoRmdir(carpeta); }
int ar_mover(const char *de, const char *a) { return sceIoRename(de, a); }
int ar_carpeta(const char *ruta) {
  char p[512];
  SceIoStat s;
  if (strlen(ruta) >= sizeof p) return -1;
  strcpy(p, ruta);
  char *q = strchr(p, ':');
  for (q = q ? q + 1 : p; *q; q++)
    if (*q == '/' && q[-1] != ':') *q = 0, sceIoMkdir(p, 0777), *q = '/';
  sceIoMkdir(p, 0777);
  return sceIoGetstat(ruta, &s) >= 0 && SCE_S_ISDIR(s.st_mode) ? 0 : -1;
}
