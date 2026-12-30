#define _FILE_OFFSET_BITS 64
#include "archivos.h"
#include <fcntl.h>
#include <stdio.h>
#include <string.h>
#include <sys/stat.h>
#include <unistd.h>
#ifdef _WIN32
#include <io.h>
#define MKDIR(p) mkdir(p)
#define SEEK _lseeki64
typedef struct _stat64 St;
#define STAT _stat64
#else
#define MKDIR(p) mkdir(p, 0777)
#define SEEK lseek
#define O_BINARY 0
typedef struct stat St;
#define STAT stat
#endif

int ar_abrir(const char *r, int crear) { return open(r, O_BINARY | (crear ? O_WRONLY | O_CREAT | O_TRUNC : O_RDONLY), 0666); }
int64_t ar_leer(int f, void *b, int64_t n) {
  int64_t t = 0;
  while (t < n) {
    int64_t k = read(f, (char *)b + t, n - t < 1 << 20 ? n - t : 1 << 20);
    if (k < 0) return -1;
    if (!k) break;
    t += k;
  }
  return t;
}
int64_t ar_leer_en(int f, int64_t pos, void *b, int64_t n) { return SEEK(f, pos, SEEK_SET) == pos ? ar_leer(f, b, n) : -1; }
int64_t ar_escribir(int f, const void *b, int64_t n) {
  int64_t t = 0;
  while (t < n) {
    int64_t k = write(f, (const char *)b + t, n - t < 1 << 20 ? n - t : 1 << 20);
    if (k <= 0) return -1;
    t += k;
  }
  return t;
}
int ar_cerrar(int f, int guardar) { (void)guardar; return close(f); }
int64_t ar_bytes(const char *r) { St s; return STAT(r, &s) || !S_ISREG(s.st_mode) ? -1 : s.st_size; }
int ar_borrar(const char *r) { return remove(r); }
int ar_borrar_vacia(const char *r) { return rmdir(r); }
int ar_mover(const char *de, const char *a) { return rename(de, a); }
int ar_carpeta(const char *ruta) {
  char p[512];
  St s;
  if (strlen(ruta) >= sizeof p) return -1;
  strcpy(p, ruta);
  for (char *q = p + 1; *q; q++)
    if (*q == '/') *q = 0, MKDIR(p), *q = '/';
  MKDIR(p);
  return STAT(ruta, &s) || !S_ISDIR(s.st_mode) ? -1 : 0;
}
