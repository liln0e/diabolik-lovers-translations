// Lee el mismo catalogo.json que el launcher de PC.
#ifndef CATALOGO_H
#define CATALOGO_H
#include <stddef.h>
#include <stdint.h>
enum { MAX_JUEGOS = 8, MAX_VERSIONES = 12, MAX_ARCHIVOS = 4 };

typedef struct { int64_t bytes; char sha[65]; } Huella;
typedef struct {
  char nombre[48];  // GAME.cpk
  Huella original, resultado, parche;
  char parche_nombre[104], url[256]; // url vacia: ya no se descarga
} Archivo;
typedef struct {
  char nombre[48];
  int pre;
  int n;
  Archivo a[MAX_ARCHIVOS];
} Version;
typedef struct {
  int numero;
  char id[10], nombre[64], subtitulo[64];
  int n; // 0: aun no hay traduccion
  Version v[MAX_VERSIONES]; // de la mas nueva a la mas antigua
} Juego;
typedef struct { int n; Juego j[MAX_JUEGOS]; } Catalogo;

int catalogo_leer(const char *texto, size_t n, Catalogo *c); // 0 si es valido
int catalogo_ultima(const Juego *j, int pre); // indice, o -1
#endif
