#ifndef INSTALAR_H
#define INSTALAR_H
#include "catalogo.h"

typedef enum { F_DESCARGA, F_CREAR, F_COMPROBAR } Fase;
typedef enum {
  I_BIEN, I_CANCELADO, I_SIN_JUEGO, I_SIN_ORIGINAL, I_SIN_SITIO, I_SITIO_SI_QUITA, I_SIN_PARCHE,
  I_RED, I_PARCHE_MAL, I_LECTURA, I_ESCRITURA, I_MEMORIA, I_RESULTADO_MAL
} Codigo;

typedef struct {
  const char *repatch, *datos; // ux0:rePatch y ux0:data/DLCASTELLANO
  void *ctx;
  // Carpeta donde se leen los archivos del juego sin cifrar. 0 si bien.
  int (*juego)(void *ctx, const char *id, char *ruta, size_t n);
  int (*bajar)(void *ctx, const char *url, const char *destino, int64_t bytes);
  int64_t (*libre)(void *ctx);
  int (*avance)(void *ctx, Fase f, int64_t hecho, int64_t total); // != 0: cancelar
} Entorno;

typedef enum { E_JAPONES, E_NUESTRO, E_OTRO } Estado;
Estado estado(const Entorno *e, const Juego *j, char *version, size_t n);

int hay_parche(const Entorno *e, const Version *v); // descargable o ya guardado
// quitar_antes: borra lo que haya en rePatch antes de empezar, para que quepa.
Codigo instalar(const Entorno *e, const Juego *j, const Version *v, int quitar_antes);
int quitar(const Entorno *e, const Juego *j);
void limpiar(const Entorno *e, const Catalogo *c); // restos de una instalacion cortada
int64_t hace_falta(const Entorno *e, const Version *v);
#endif
