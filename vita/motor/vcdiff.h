// Aplica parches VCDIFF (RFC 3284) sin compresion secundaria, como los que crea
// xdelta3 con «-S none -A». Lee el original a saltos: no lo carga en memoria.
#ifndef VCDIFF_H
#define VCDIFF_H
#include <stdint.h>

enum { VC_BIEN = 0, VC_ROTO = -1, VC_LECTURA = -2, VC_ESCRITURA = -3, VC_MEMORIA = -4, VC_ORIGINAL = -5 };

typedef struct {
  void *ctx;
  int64_t original_bytes;
  // Devuelven los bytes tratados. «original» lee en una posicion; «parche», seguido.
  int64_t (*original)(void *ctx, int64_t pos, void *b, int64_t n);
  int64_t (*parche)(void *ctx, void *b, int64_t n);
  int (*sale)(void *ctx, const void *b, int64_t n); // 0 si bien; otro valor se devuelve tal cual
} VcEntrada;

// VC_ORIGINAL: el parche se entiende, pero el resultado no cuadra con el original leido.
int vcdiff_aplicar(const VcEntrada *e);
#endif
