// Programa que ocupa el sitio del launcher al probar la actualización con
// winget: solo deja escrito que lo han abierto y con qué opciones.
package main

import (
	"os"
	"strings"
)

func main() {
	os.WriteFile(os.Args[0]+".abierto", []byte(strings.Join(os.Args[1:], " ")), 0o644)
}
