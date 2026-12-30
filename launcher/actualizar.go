package main

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"strconv"
	"strings"
	"time"

	"dlcastellano/nucleo"
)

// Version del launcher. Va aparte de las traducciones: solo cambia cuando cambia el programa.
var Version = "1.1.0"

const idWinget = "liln0e.DLCastellano"

var (
	urlVersion = "https://liln0e.github.io/diabolik-lovers-translations/launcher/version.json"
	paginas    = "https://github.com/liln0e/diabolik-lovers-translations/releases/"
	yo         = donde()
	reBinario  = regexp.MustCompile(`^DL-castellano-[A-Za-z0-9.-]{1,60}$`)
	reVersion  = regexp.MustCompile(`^[0-9]{1,4}\.[0-9]{1,4}\.[0-9]{1,4}$`)
)

const viejo = ".viejo" // el launcher anterior, hasta que se puede borrar

// Se mira una vez al empezar: después el archivo puede cambiar de nombre.
func donde() string {
	f, err := os.Executable()
	if err != nil {
		return ""
	}
	if r, err := filepath.EvalSymlinks(f); err == nil { // winget lo abre con un enlace
		f = r
	}
	return f
}

// novedad es version.json: la última versión del launcher y sus archivos.
type novedad struct {
	Formato  int                      `json:"formato"`
	Version  string                   `json:"version"`
	Pagina   string                   `json:"pagina"`
	Archivos map[string]nucleo.Parche `json:"archivos"` // sistema -> archivo
}

func leerNovedad(b []byte) (*novedad, error) {
	var n novedad
	if err := json.Unmarshal(b, &n); err != nil {
		return nil, err
	}
	mal := errors.New("version.json no válido")
	if n.Formato != 1 || !reVersion.MatchString(n.Version) || !strings.HasPrefix(n.Pagina, paginas) {
		return nil, mal
	}
	for _, a := range n.Archivos {
		if !reBinario.MatchString(a.Nombre) || len(a.SHA256) != 64 || a.Bytes < 1 || a.Bytes > 1<<28 ||
			!strings.HasPrefix(a.URL, nucleo.Origen) || strings.Contains(a.URL, "..") {
			return nil, mal
		}
	}
	return &n, nil
}

func posterior(a, b string) bool {
	x, y := strings.Split(a, "."), strings.Split(b, ".")
	for i := range min(len(x), len(y)) {
		m, _ := strconv.Atoi(x[i])
		n, _ := strconv.Atoi(y[i])
		if m != n {
			return m > n
		}
	}
	return false
}

func sistema() string {
	if runtime.GOOS == "darwin" {
		return "darwin" // la misma app vale para Apple e Intel
	}
	return runtime.GOOS + "-" + runtime.GOARCH
}

// buscarNovedad devuelve nil si este launcher ya es el último.
func buscarNovedad() *novedad {
	ctx, fin := context.WithTimeout(context.Background(), 15*time.Second)
	defer fin()
	r, err := pedir(ctx, urlVersion)
	if err != nil {
		return nil
	}
	defer r.Close()
	b, err := io.ReadAll(io.LimitReader(r, 1<<20))
	if err != nil {
		return nil
	}
	n, err := leerNovedad(b)
	if err != nil || !posterior(n.Version, Version) {
		return nil
	}
	return n
}

// Formas de actualizarse, según cómo esté instalado.
const (
	solo   = "solo"   // cambia su propio archivo
	winget = "winget" // lo cambia winget; si se cambiara solo, winget lo daría por modificado
	aMano  = "mano"   // hay que descargarlo
)

func (n *novedad) modo(exe string) string {
	x := strings.ToLower(filepath.ToSlash(exe))
	switch _, hay := n.Archivos[sistema()]; {
	case strings.Contains(x, "/winget/packages/"):
		return winget
	case !hay || exe == "" || strings.Contains(x, "/apptranslocation/") || runtime.GOOS == "darwin" && paquete(exe) == "":
		return aMano
	}
	return solo
}

// paquete da la carpeta .app que contiene el programa, en macOS.
func paquete(exe string) string {
	if d := filepath.Dir(filepath.Dir(filepath.Dir(exe))); strings.HasSuffix(d, ".app") {
		return d
	}
	return ""
}

// ponerNuevo descarga el launcher nuevo, lo pone en el sitio de este y lo abre.
// Devuelve la dirección de su página. Si no llega a abrirse, vuelve el de antes.
func ponerNuevo(ctx context.Context, n *novedad, exe string, avance func(string, int)) (string, error) {
	a := n.Archivos[sistema()]
	viejoEs, dir := exe, filepath.Dir(exe)
	if p := paquete(exe); runtime.GOOS == "darwin" && p != "" {
		viejoEs, dir = p, filepath.Dir(p)
	}
	tmp, err := bajar(ctx, a.URL, a.Huella, dir, func(k int64) { avance("Descargando el launcher", int(90*k/a.Bytes)) },
		"No he podido descargar el launcher. Comprueba la conexión y prueba otra vez. Sigues con el que tenías.")
	if err != nil {
		return "", err
	}
	defer os.Remove(tmp)
	avance("Cambiando el launcher", 92)
	nuevo := tmp
	if viejoEs != exe {
		d, err := os.MkdirTemp(dir, ".dl-nuevo-*")
		if err != nil {
			return "", err
		}
		defer os.RemoveAll(d)
		if err := exec.Command("ditto", "-x", "-k", tmp, d).Run(); err != nil {
			return "", err
		}
		l, _ := filepath.Glob(filepath.Join(d, "*.app"))
		if len(l) != 1 {
			return "", errors.New("zip sin app")
		}
		nuevo = l[0]
	} else if err := os.Chmod(tmp, 0o755); err != nil {
		return "", err
	}
	os.RemoveAll(viejoEs + viejo)
	if err := os.Rename(viejoEs, viejoEs+viejo); err != nil {
		return "", err
	}
	vuelve := func() {
		os.RemoveAll(viejoEs)
		os.Rename(viejoEs+viejo, viejoEs)
	}
	if err := os.Rename(nuevo, viejoEs); err != nil {
		vuelve()
		return "", err
	}
	avance("Abriendo el launcher nuevo", 96)
	u, err := arrancar(exe)
	if err != nil {
		vuelve()
		return "", nucleo.Aviso{Texto: "El launcher nuevo no se ha abierto, así que he dejado el que tenías. Puedes descargarlo a mano desde su página."}
	}
	return u, nil
}

// arrancar abre un launcher sin ventana y espera a que diga su dirección.
func arrancar(exe string) (string, error) {
	c := exec.Command(exe, "-sin-navegador")
	sale, err := c.StdoutPipe()
	if err != nil {
		return "", err
	}
	if err := c.Start(); err != nil {
		return "", err
	}
	linea := make(chan string, 1)
	go func() { s, _ := bufio.NewReader(sale).ReadString('\n'); linea <- strings.TrimSpace(s) }()
	select {
	case u := <-linea:
		if strings.HasPrefix(u, "http://127.0.0.1:") {
			return u, c.Process.Release()
		}
	case <-time.After(30 * time.Second):
	}
	c.Process.Kill()
	c.Wait()
	return "", errors.New("no arranca")
}

// limpiarViejo borra el launcher anterior cuando termina de cerrarse.
func limpiarViejo() {
	f := yo + viejo
	if p := paquete(yo); runtime.GOOS == "darwin" && p != "" {
		f = p + viejo
	}
	for range 30 {
		if _, err := os.Lstat(f); err != nil || os.RemoveAll(f) == nil {
			return
		}
		time.Sleep(2 * time.Second)
	}
}

// ---- winget -----------------------------------------------------------------

var ordenWinget = []string{"winget", "upgrade", "--id", idWinget, "--exact", "--silent", "--disable-interactivity"}

// dejarAWinget abre una copia del launcher que espera a que este se cierre,
// porque winget no puede cambiar un programa abierto.
func dejarAWinget(exe string) error {
	if err := os.MkdirAll(carpetaCache(), 0o755); err != nil {
		return err
	}
	b, err := os.ReadFile(exe)
	if err != nil {
		return err
	}
	copia := filepath.Join(carpetaCache(), "dl-actualizador"+filepath.Ext(exe))
	if err := os.WriteFile(copia, b, 0o755); err != nil {
		return err
	}
	c := exec.Command(copia, "-tras-winget", exe)
	if err := c.Start(); err != nil {
		return err
	}
	return c.Process.Release()
}

func trasWinget(exe string) int {
	for range 40 {
		if f, err := os.OpenFile(exe, os.O_WRONLY, 0); err == nil {
			f.Close()
			break
		}
		time.Sleep(500 * time.Millisecond)
	}
	c := exec.Command(ordenWinget[0], ordenWinget[1:]...)
	esconder(c)
	args := []string{}
	if c.Run() != nil {
		args = append(args, "-winget-no")
	}
	if exec.Command(exe, args...).Start() != nil {
		return 1
	}
	return 0
}
