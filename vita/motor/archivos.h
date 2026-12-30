// Archivos: una version para la Vita y otra para probar el motor en el PC.
#ifndef ARCHIVOS_H
#define ARCHIVOS_H
#include <stdint.h>
int ar_abrir(const char *ruta, int crear); // < 0 si falla
int64_t ar_leer(int f, void *b, int64_t n);
int64_t ar_leer_en(int f, int64_t pos, void *b, int64_t n);
int64_t ar_escribir(int f, const void *b, int64_t n);
int ar_cerrar(int f, int guardar); // guardar: asegura los datos en la tarjeta
int64_t ar_bytes(const char *ruta); // -1 si no existe o no es un archivo
int ar_borrar(const char *ruta);
int ar_borrar_vacia(const char *carpeta);
int ar_mover(const char *de, const char *a);
int ar_carpeta(const char *ruta); // crea tambien las de encima
#endif
