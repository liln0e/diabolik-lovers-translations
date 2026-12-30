#ifndef SHA256_H
#define SHA256_H
#include <stddef.h>
#include <stdint.h>
typedef struct { uint32_t h[8]; uint64_t n; uint8_t b[64]; } Sha256;
void sha256_empezar(Sha256 *s);
void sha256_meter(Sha256 *s, const void *b, size_t n);
void sha256_acabar(Sha256 *s, char hex[65]);
#endif
