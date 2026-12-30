#include "consola.h"
#include "../motor/archivos.h"
#include <curl/curl.h>
#include <malloc.h>
#include <psp2/net/net.h>
#include <psp2/net/netctl.h>
#include <psp2/sysmodule.h>
#include <stdio.h>
#include <string.h>

// En Vita3K, inet_pton da un valor negativo con un nombre de dominio y curl lo
// toma por una IP, asi que falla el certificado. Se enlaza con --wrap=inet_pton.
int __real_inet_pton(int af, const char *s, void *d);
int __wrap_inet_pton(int af, const char *s, void *d) { return __real_inet_pton(af, s, d) == 1; }

static char fallo[CURL_ERROR_SIZE + 32];
const char *red_error(void) { return fallo; }

int red_empezar(void) {
  static int listo;
  if (listo) return 0;
  sceSysmoduleLoadModule(SCE_SYSMODULE_NET);
  SceNetInitParam p = {memalign(64, 1 << 20), 1 << 20, 0};
  int r = sceNetInit(&p);
  if (r < 0 && r != (int)0x80410110) return snprintf(fallo, sizeof fallo, "red: %08X", r), -1;
  sceNetCtlInit();
  if (curl_global_init(CURL_GLOBAL_ALL)) return -1;
  listo = 1;
  return 0;
}

typedef struct { int f; int64_t hecho, maximo; int (*seguir)(int64_t); int cortada; } Bajada;

static size_t escribir(void *b, size_t a, size_t n, void *c) {
  Bajada *d = c;
  n *= a;
  if (d->hecho + (int64_t)n > d->maximo || ar_escribir(d->f, b, n) != (int64_t)n) return 0;
  d->hecho += n;
  return n;
}
static int avance(void *c, curl_off_t t, curl_off_t h, curl_off_t ut, curl_off_t uh) {
  Bajada *d = c;
  return d->cortada = d->seguir ? d->seguir(d->hecho) : 0;
}

int red_bajar(const char *url, const char *destino, int64_t maximo, int (*seguir)(int64_t)) {
  fallo[0] = 0;
  if (red_empezar()) return -1;
  Bajada d = {ar_abrir(destino, 1), 0, maximo, seguir, 0};
  if (d.f < 0) return snprintf(fallo, sizeof fallo, "no se puede escribir"), -1;
  CURL *c = curl_easy_init();
  CURLcode r = CURLE_FAILED_INIT;
  long http = 0;
  if (c) {
    curl_easy_setopt(c, CURLOPT_URL, url);
    curl_easy_setopt(c, CURLOPT_USERAGENT, "launcher-vita");
    curl_easy_setopt(c, CURLOPT_CAINFO, "app0:cacert.pem");
    curl_easy_setopt(c, CURLOPT_SSL_VERIFYPEER, 1L);
    curl_easy_setopt(c, CURLOPT_SSL_VERIFYHOST, 2L);
    curl_easy_setopt(c, CURLOPT_PROTOCOLS_STR, "https");
    curl_easy_setopt(c, CURLOPT_REDIR_PROTOCOLS_STR, "https");
    curl_easy_setopt(c, CURLOPT_FOLLOWLOCATION, 1L);
    curl_easy_setopt(c, CURLOPT_MAXREDIRS, 5L);
    curl_easy_setopt(c, CURLOPT_FAILONERROR, 1L);
    curl_easy_setopt(c, CURLOPT_CONNECTTIMEOUT, 20L);
    curl_easy_setopt(c, CURLOPT_LOW_SPEED_LIMIT, 500L);
    curl_easy_setopt(c, CURLOPT_LOW_SPEED_TIME, 60L);
    curl_easy_setopt(c, CURLOPT_BUFFERSIZE, 128L << 10);
    curl_easy_setopt(c, CURLOPT_NOSIGNAL, 1L);
    curl_easy_setopt(c, CURLOPT_ERRORBUFFER, fallo);
    curl_easy_setopt(c, CURLOPT_WRITEFUNCTION, escribir);
    curl_easy_setopt(c, CURLOPT_WRITEDATA, &d);
    curl_easy_setopt(c, CURLOPT_NOPROGRESS, 0L);
    curl_easy_setopt(c, CURLOPT_XFERINFOFUNCTION, avance);
    curl_easy_setopt(c, CURLOPT_XFERINFODATA, &d);
    r = curl_easy_perform(c);
    curl_easy_getinfo(c, CURLINFO_RESPONSE_CODE, &http);
    curl_easy_cleanup(c);
  }
  int k = ar_cerrar(d.f, 1);
  if (r == CURLE_OK && http == 200 && k >= 0) return 0;
  if (!fallo[0]) snprintf(fallo, sizeof fallo, "%s", curl_easy_strerror(r));
  ar_borrar(destino);
  return d.cortada ? 1 : -1;
}
