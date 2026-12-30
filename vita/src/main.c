// DL en castellano para PS Vita: descarga la traduccion y la monta en rePatch a
// partir del juego instalado. Nunca escribe en la carpeta del juego.
#include "consola.h"
#include "../motor/archivos.h"
#include "../motor/instalar.h"
#include <psp2/apputil.h>
#include <psp2/ctrl.h>
#include <psp2/kernel/processmgr.h>
#include <psp2/kernel/threadmgr.h>
#include <psp2/power.h>
#include <psp2/system_param.h>
#include <stdarg.h>
#include <stdio.h>
#include <stdlib.h>
#include <string.h>
#include <vita2d.h>

int _newlib_heap_size_user = 96 << 20;
unsigned int sceUserMainThreadStackSize = 1 << 20;

#define C(r, g, b) RGBA8(r, g, b, 255)
#define FONDO C(27, 16, 41)
#define PANEL C(59, 26, 92)
#define ELEGIDO C(122, 42, 110)
#define ROSA C(255, 122, 182)
#define LILA C(199, 125, 255)
#define BLANCO C(255, 255, 255)
#define GRIS C(200, 185, 215)

static const char *URLS[] = {
  "https://liln0e.github.io/diabolik-lovers-translations/launcher/catalogo.json",
  "https://liln0e.github.io/diabolik-lovers-vita-es/launcher/catalogo.json",
};

static Catalogo cat;
static unsigned aceptar = SCE_CTRL_CROSS, volver = SCE_CTRL_CIRCLE;
static const char *b_ok = "X", *b_no = "O";
static int rp, sin_red;

typedef struct { int tiene; Estado e; char version[48]; } Ficha;
static Ficha fichas[MAX_JUEGOS];

// ---------- dibujo ----------
// Una fuente por tamano y grosor: vita2d reescala las letras ya dibujadas a otro
// tamano y salen borrosas o con trazos de menos.
static vita2d_font *fuente(int t, int negrita) {
  static vita2d_font *f[2][32];
  static const char *l[] = {"app0:Lato-Regular.ttf", "app0:Lato-Bold.ttf"};
  if (!f[negrita][t]) f[negrita][t] = vita2d_load_font_file(l[negrita]);
  return f[negrita][t];
}
static void letra(int x, int y, unsigned c, int t, int negrita, const char *f, ...) {
  char s[600];
  va_list a;
  va_start(a, f), vsnprintf(s, sizeof s, f, a), va_end(a);
  vita2d_font_draw_text(fuente(t, negrita), x, y, c, t, s);
}
// Parte el texto por palabras. Devuelve la y siguiente.
static int parrafo(int x, int y, int ancho, unsigned c, int t, const char *s) {
  char l[400] = "";
  while (*s) {
    size_t k = strcspn(s, " \n"), n = strlen(l);
    if (n + k + 2 > sizeof l) break;
    char antes[400];
    strcpy(antes, l);
    if (n) strcat(l, " ");
    strncat(l, s, k);
    if (n && vita2d_font_text_width(fuente(t, 0), t, l) > ancho) {
      letra(x, y, c, t, 0, "%s", antes), y += t * 3 / 2;
      snprintf(l, sizeof l, "%.*s", (int)k, s);
    }
    s += k;
    if (*s == '\n') letra(x, y, c, t, 0, "%s", l), y += t * 3 / 2, l[0] = 0;
    if (*s) s++;
  }
  if (l[0]) letra(x, y, c, t, 0, "%s", l), y += t * 3 / 2;
  return y;
}
static void empezar(const char *titulo) {
  vita2d_start_drawing();
  vita2d_clear_screen();
  vita2d_draw_rectangle(0, 0, 960, 64, PANEL);
  letra(32, 43, BLANCO, 28, 1, "%s", titulo);
}
static void pie(const char *f, ...) {
  char s[200];
  va_list a;
  va_start(a, f), vsnprintf(s, sizeof s, f, a), va_end(a);
  vita2d_draw_rectangle(0, 504, 960, 40, PANEL);
  letra(32, 531, GRIS, 19, 0, "%s", s);
}
static void acabar(void) { vita2d_end_drawing(), vita2d_swap_buffers(); }

static unsigned pulsado(void) {
  static unsigned antes = ~0u;
  SceCtrlData d;
  sceCtrlPeekBufferPositive(0, &d, 1);
  unsigned b = d.buttons;
  if (d.ly < 40) b |= SCE_CTRL_UP;
  if (d.ly > 215) b |= SCE_CTRL_DOWN;
  unsigned n = b & ~antes;
  antes = b;
  return n;
}

static const char *gb(int64_t n, char *s) {
  if (n >= 1000000000) sprintf(s, "%lld,%02lld GB", n / 1000000000, n / 10000000 % 100);
  else sprintf(s, "%lld MB", (n + 999999) / 1000000);
  return s;
}

// Devuelve 1 si acepta. Sin «si», solo es un aviso.
static int mensaje(const char *titulo, const char *texto, const char *si) {
  for (;;) {
    unsigned p = pulsado();
    empezar(titulo);
    parrafo(48, 130, 864, BLANCO, 24, texto);
    if (si) pie("%s  %s        %s  Cancelar", b_ok, si, b_no); else pie("%s  Vale", b_ok);
    acabar();
    if (p & aceptar) return 1;
    if (p & volver) return 0;
  }
}

// ---------- trabajo en segundo plano ----------
static struct {
  const Juego *j;
  const Version *v;
  int quitar_antes;
  volatile int cancelar, fin, fase;
  volatile int64_t hecho, total;
  int64_t bajar_total;
  Codigo r;
} obra;

static int avance(void *c, Fase f, int64_t h, int64_t t) {
  obra.fase = f, obra.total = t, obra.hecho = h;
  sceKernelPowerTick(SCE_KERNEL_POWER_TICK_DISABLE_AUTO_SUSPEND);
  return obra.cancelar;
}
static int seguir(int64_t h) { return avance(NULL, F_DESCARGA, h, obra.bajar_total); }
static int bajar(void *c, const char *url, const char *d, int64_t n) { return obra.bajar_total = n, red_bajar(url, d, n, seguir); }
static int montar(void *c, const char *id, char *r, size_t n) { return consola_montar(id, r, n); }
static int64_t libre(void *c) { return consola_libre(); }
static const Entorno E = {"ux0:rePatch", DATOS, NULL, montar, bajar, libre, avance};

static int hilo(SceSize n, void *a) {
  obra.r = instalar(&E, obra.j, obra.v, obra.quitar_antes);
  consola_desmontar();
  obra.fin = 1;
  return sceKernelExitDeleteThread(0);
}

static Codigo trabajar(const Juego *j, const Version *v, int quitar_antes) {
  static const char *que[] = {"Descargando la traducción", "Preparando el juego en castellano", "Comprobando que está bien"};
  memset(&obra, 0, sizeof obra);
  obra.j = j, obra.v = v, obra.quitar_antes = quitar_antes;
  SceUID h = sceKernelCreateThread("instalar", hilo, 0x10000100, 256 << 10, 0, 0, NULL);
  if (h < 0) return I_MEMORIA;
  consola_ocupada(1);
  sceKernelStartThread(h, 0, NULL);
  while (!obra.fin) {
    char a[24], b[24];
    int64_t t = obra.total, k = obra.hecho;
    if (pulsado() & volver) obra.cancelar = 1;
    empezar(j->nombre);
    letra(48, 200, BLANCO, 26, 1, "%s", obra.cancelar ? "Cancelando..." : que[obra.fase]);
    vita2d_draw_rectangle(48, 240, 864, 24, PANEL);
    if (t > 0) {
      vita2d_draw_rectangle(48, 240, 864.f * k / t, 24, ROSA);
      letra(48, 300, GRIS, 21, 0, "%s de %s", gb(k, a), gb(t, b));
    }
    parrafo(48, 380, 864, GRIS, 21, "Puede tardar varios minutos. No apagues la consola ni saques la tarjeta. El juego original no se toca.");
    pie("%s  Cancelar", b_no);
    acabar();
  }
  consola_ocupada(0);
  return obra.r;
}

static const char *explicar(Codigo r, const Version *v) {
  static char s[500];
  char a[24], b[24];
  switch (r) {
  case I_BIEN: return "Listo. Abre el juego como siempre: ya está en castellano.";
  case I_CANCELADO: return "Cancelado. No ha quedado nada a medias.";
  case I_SIN_JUEGO: return "No encuentro el juego en esta consola.";
  case I_SIN_ORIGINAL: return "El juego instalado no es el original japonés que necesita esta traducción, o ya está modificado. No he cambiado nada en él.";
  case I_SIN_SITIO:
    snprintf(s, sizeof s, "No hay sitio en la tarjeta. Hacen falta %s y quedan %s.", gb(hace_falta(&E, v), a), gb(consola_libre(), b));
    return s;
  case I_SIN_PARCHE: return "Esta versión ya no se descarga. Puedes usarla si copias su archivo .xdelta en " DATOS "/parches.";
  case I_RED:
    snprintf(s, sizeof s, "No he podido descargar la traducción. Mira la conexión y que la fecha de la consola sea la correcta.\n(%s)", red_error());
    return s;
  case I_PARCHE_MAL: return "La traducción no se ha descargado bien. Prueba otra vez dentro de un rato.";
  case I_LECTURA: return "No he podido leer de la tarjeta.";
  case I_ESCRITURA: return "No he podido escribir en la tarjeta. Comprueba que en los ajustes de HENkaku estén permitidas las aplicaciones no seguras.";
  case I_MEMORIA: return "No hay memoria suficiente. Reinicia la consola y prueba otra vez.";
  default: return "El resultado no es correcto, así que lo he borrado. Puede ser un fallo de la tarjeta.";
  }
}

static void mirar(void) {
  for (int i = 0; i < cat.n; i++) {
    fichas[i].tiene = consola_tiene(cat.j[i].id);
    fichas[i].e = estado(&E, &cat.j[i], fichas[i].version, sizeof fichas[i].version);
  }
}

// ---------- pantallas ----------
static void poner(const Juego *j, const Version *v) {
  Ficha *f = &fichas[j - cat.j];
  char t[500], a[24];
  if (rp != 1 && !mensaje(rp ? "¿Tienes rePatch?" : "Falta rePatch", rp ? "No puedo saber si tienes rePatch, porque la consola no me deja leer su configuración. Sin él, el juego seguirá en japonés." :
                          "No veo rePatch en la configuración de la consola. Sin él, el juego seguirá en japonés. Puedes instalar rePatch reLoaded con AutoPlugin 2.", "Seguir igualmente")) return;
  if (f->e == E_OTRO && !mensaje("Ya hay otro parche", "Este juego ya tiene un parche en rePatch que no reconozco. Si sigues, se sustituye por el nuestro.", "Sustituirlo")) return;
  snprintf(t, sizeof t, "%s, %s.\nOcupa %s en la tarjeta. El juego original no se toca y puedes volver al japonés cuando quieras.", j->nombre, v->nombre, gb(hace_falta(&E, v), a));
  if (!mensaje("Instalar la traducción", t, "Instalar")) return;
  Codigo r = trabajar(j, v, 0);
  if (r == I_SITIO_SI_QUITA) {
    if (!mensaje("Falta sitio", "No caben a la vez la traducción que tienes y la nueva. Puedo quitar primero la que hay. Si luego algo falla, el juego se queda en japonés.", "Quitarla y seguir")) return;
    r = trabajar(j, v, 1);
  }
  mirar();
  mensaje(r == I_BIEN ? "Instalada" : r == I_CANCELADO ? "Cancelado" : "No se ha podido", explicar(r, v), NULL);
}

static const Version *elegir_version(const Juego *j) {
  int s = 0;
  for (;;) {
    unsigned p = pulsado();
    if (p & SCE_CTRL_DOWN) s = (s + 1) % j->n;
    if (p & SCE_CTRL_UP) s = (s + j->n - 1) % j->n;
    empezar("Elegir versión");
    for (int i = 0; i < j->n; i++) {
      int y = 84 + 34 * i;
      if (i == s) vita2d_draw_rectangle(24, y, 912, 34, ELEGIDO);
      letra(40, y + 24, BLANCO, 21, 0, "%s", j->v[i].nombre);
      letra(480, y + 24, GRIS, 19, 0, "%s", !hay_parche(&E, &j->v[i]) ? "Solo si tienes su .xdelta" : j->v[i].pre ? "En pruebas" : "Estable");
    }
    pie("%s  Elegir        %s  Volver", b_ok, b_no);
    acabar();
    if (p & aceptar) return &j->v[s];
    if (p & volver) return NULL;
  }
}

static void ficha(int i) {
  const Juego *j = &cat.j[i];
  int s = 0;
  for (;;) {
    const Ficha *f = &fichas[i];
    const char *op[4];
    int que[4], n = 0, est = catalogo_ultima(j, 0), pre = catalogo_ultima(j, 1);
    char t1[96], t2[96];
    if (f->tiene && est >= 0) snprintf(t1, sizeof t1, "Instalar la última estable (%s)", j->v[est].nombre), op[n] = t1, que[n++] = 0;
    if (f->tiene && pre >= 0) snprintf(t2, sizeof t2, "Instalar la última en pruebas (%s)", j->v[pre].nombre), op[n] = t2, que[n++] = 1;
    if (f->tiene && j->n > 1) op[n] = "Elegir otra versión", que[n++] = 2;
    if (f->e != E_JAPONES) op[n] = "Volver al japonés", que[n++] = 3;
    if (s >= n) s = 0;
    unsigned p = pulsado();
    if (n && (p & SCE_CTRL_DOWN)) s = (s + 1) % n;
    if (n && (p & SCE_CTRL_UP)) s = (s + n - 1) % n;
    empezar(j->nombre);
    letra(40, 104, GRIS, 21, 0, "%s%s%s", j->subtitulo, j->subtitulo[0] ? "  ·  " : "", j->id);
    letra(40, 148, LILA, 24, 1, "%s%s", !f->tiene ? "No está en esta consola" : f->e == E_JAPONES ? "En japonés" : f->e == E_OTRO ? "Con otro parche en rePatch" : "En castellano: ", f->tiene && f->e == E_NUESTRO ? f->version : "");
    if (!j->n) parrafo(40, 200, 880, GRIS, 22, "Todavía no hay traducción para este juego. Saldrá aquí cuando se publique.");
    else if (!f->tiene) parrafo(40, 200, 880, GRIS, 22, "Hace falta tu copia original del juego, instalada o en cartucho.");
    for (int k = 0; k < n; k++) {
      int y = 190 + 52 * k;
      if (k == s) vita2d_draw_rectangle(24, y, 912, 46, ELEGIDO);
      letra(48, y + 31, BLANCO, 23, 0, "%s", op[k]);
    }
    pie(n ? "%s  Elegir        %s  Volver" : "%s / %s  Volver", b_ok, b_no);
    acabar();
    if ((p & volver) || (!n && (p & aceptar))) return;
    if (n && (p & aceptar)) {
      if (que[s] == 3) {
        if (mensaje("Volver al japonés", "Borro la traducción de rePatch. El juego y tus partidas no se tocan.", "Volver al japonés")) {
          int r = quitar(&E, j);
          mirar();
          mensaje(r ? "No se ha podido" : "Hecho", r ? "No he podido borrar la traducción de la tarjeta." : "El juego vuelve a estar en japonés.", NULL);
        }
      } else {
        const Version *v = que[s] == 2 ? elegir_version(j) : &j->v[que[s] ? pre : est];
        if (v) poner(j, v);
      }
    }
  }
}

static int leer_catalogo(const char *ruta) {
  static Catalogo c;
  int64_t n = ar_bytes(ruta);
  int f = n > 0 && n < 1 << 20 ? ar_abrir(ruta, 0) : -1, r = -1;
  if (f < 0) return -1;
  char *t = malloc(n);
  if (t && ar_leer(f, t, n) == n && !(r = catalogo_leer(t, n, &c))) cat = c;
  free(t);
  ar_cerrar(f, 0);
  return r;
}

static void actualizar(void) {
  empezar("DL en castellano");
  letra(48, 280, BLANCO, 24, 0, "Buscando versiones nuevas...");
  acabar();
  const char *nuevo = DATOS "/catalogo.nuevo", *guardado = DATOS "/catalogo.json";
  sin_red = 1;
  for (int i = 0; i < 2 && sin_red; i++)
    if (!red_bajar(URLS[i], nuevo, 1 << 20, NULL) && !leer_catalogo(nuevo)) {
      ar_borrar(guardado), ar_mover(nuevo, guardado);
      sin_red = 0;
    }
  ar_borrar(nuevo);
  mirar();
}

int main(void) {
  int s = 0, v = 1;
  sceAppUtilInit(&(SceAppUtilInitParam){0}, &(SceAppUtilBootParam){0});
  sceAppUtilSystemParamGetInt(SCE_SYSTEM_PARAM_ID_ENTER_BUTTON, &v);
  if (v == SCE_SYSTEM_PARAM_ENTER_BUTTON_CIRCLE) aceptar = SCE_CTRL_CIRCLE, volver = SCE_CTRL_CROSS, b_ok = "O", b_no = "X";
  sceCtrlSetSamplingMode(SCE_CTRL_MODE_ANALOG);
  scePowerSetArmClockFrequency(444);
  vita2d_init();
  vita2d_set_clear_color(FONDO);
  int puede = !ar_carpeta(DATOS "/parches");
  if (leer_catalogo(DATOS "/catalogo.json")) leer_catalogo("app0:catalogo.json");
  rp = consola_repatch();
  if (!puede) mensaje("Faltan permisos", "No puedo escribir en la tarjeta. Activa las aplicaciones no seguras en Ajustes, HENkaku, y vuelve a abrir la aplicación.", NULL);
  limpiar(&E, &cat);
  actualizar();
  for (;;) {
    unsigned p = pulsado();
    if (p & SCE_CTRL_DOWN) s = (s + 1) % cat.n;
    if (p & SCE_CTRL_UP) s = (s + cat.n - 1) % cat.n;
    empezar("DL en castellano");
    char a[24];
    int64_t l = consola_libre();
    if (l >= 0) letra(690, 42, GRIS, 19, 0, "Libre: %s", gb(l, a));
    for (int i = 0; i < cat.n; i++) {
      const Juego *j = &cat.j[i];
      const Ficha *f = &fichas[i];
      int y = 76 + 62 * i, u = catalogo_ultima(j, 0);
      if (u < 0) u = catalogo_ultima(j, 1);
      if (i == s) vita2d_draw_rectangle(24, y, 912, 56, ELEGIDO);
      letra(40, y + 36, f->tiene ? BLANCO : GRIS, 24, 1, "%d. %s", j->numero, j->nombre);
      const char *t = !j->n ? "Sin traducción todavía" : !f->tiene ? "No está en esta consola" : f->e == E_JAPONES ? "En japonés" : f->e == E_OTRO ? "Con otro parche" :
                      strcmp(f->version, j->v[u].nombre) ? "Hay otra versión" : "En castellano";
      letra(620, y + 36, f->e == E_NUESTRO ? ROSA : LILA, 21, 0, "%s", t);
    }
    if (rp == 0) letra(40, 482, ROSA, 19, 0, "Falta rePatch: sin él, los juegos seguirán en japonés.");
    else if (sin_red) letra(40, 482, GRIS, 19, 0, "Sin conexión: uso la última lista guardada.");
    pie("%s  Abrir        Triángulo  Actualizar la lista        START  Salir", b_ok);
    acabar();
    if (p & aceptar) ficha(s);
    if (p & SCE_CTRL_TRIANGLE) actualizar(), s = 0;
    if (p & SCE_CTRL_START) break;
  }
  vita2d_fini();
  sceKernelExitProcess(0);
  return 0;
}
