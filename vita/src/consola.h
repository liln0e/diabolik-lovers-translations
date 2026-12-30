// Lo que solo existe en la consola.
#ifndef CONSOLA_H
#define CONSOLA_H
#include <stddef.h>
#include <stdint.h>
#define DATOS "ux0:data/DLCASTELLANO"

int consola_repatch(void);                 // 1 activado, 0 no, -1 no se puede saber
int consola_tiene(const char *id);         // juego instalado o en cartucho
int consola_montar(const char *id, char *ruta, size_t n);
void consola_desmontar(void);
int64_t consola_libre(void);               // ux0, o -1
void consola_ocupada(int si);              // sin suspender ni salir a medias

int red_empezar(void);
// seguir: != 0 corta la descarga. Devuelve 0 bien, 1 cancelada, -1 error.
int red_bajar(const char *url, const char *destino, int64_t maximo, int (*seguir)(int64_t hecho));
const char *red_error(void);
#endif
