// Launcher del parche en castellano de Diabolik Lovers: abre una página en el
// navegador, servida solo a este equipo, y hace el trabajo con los archivos.
package main

import (
	"embed"
	"flag"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"time"

	"dlcastellano/nucleo"
)

//go:embed web/index.html web/estilo.css web/interfaz.js web/motor-app.js web/catalogo.json web/licencias.txt
var web embed.FS

func main() {
	ayuda := flag.String("ayudante", "", "uso interno")
	solo := flag.Bool("sin-navegador", false, "no abre el navegador; escribe la dirección")
	espera := flag.String("tras-winget", "", "uso interno")
	sinWinget := flag.Bool("winget-no", false, "uso interno")
	cual := flag.Bool("version", false, "escribe la versión")
	flag.Parse()
	if *cual {
		fmt.Println(Version)
		return
	}
	if *espera != "" {
		os.Exit(trasWinget(*espera))
	}
	if *ayuda != "" {
		os.Exit(ayudante(*ayuda))
	}
	b, _ := web.ReadFile("web/catalogo.json")
	c, err := nucleo.LeerCatalogo(b)
	if err != nil {
		panic(err)
	}
	pagina, _ := fs.Sub(web, "web")
	a := nuevaApp(c, pagina)
	if *sinWinget {
		a.nota = "winget no ha podido actualizar el launcher. Si la versión acaba de salir, puede tardar unos días en llegar a winget. Mientras tanto, este sigue funcionando."
	}
	url, err := a.servir()
	if err != nil {
		fmt.Fprintln(os.Stderr, "No puedo abrir el launcher:", err)
		os.Exit(1)
	}
	if *solo {
		fmt.Println(url)
	} else if abrir(url) != nil {
		fmt.Println("Abre esta dirección en tu navegador:", url)
	}
	go a.preparar()
	go limpiarViejo()
	a.esperar(3 * time.Minute)
}

func carpetaCache() string {
	d, err := os.UserCacheDir()
	if err != nil {
		d = os.TempDir()
	}
	return filepath.Join(d, "dl-castellano")
}
