package main

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	"dlcastellano/nucleo"
)

// Visual C++ es de Microsoft y Vita3K no se abre sin él en Windows. El launcher no lo usa.
// La versión, la dirección y la huella salen del catálogo público de winget.
var (
	urlVC    = "https://api.github.com/repos/microsoft/winget-pkgs/contents/manifests/m/Microsoft/VCRedist/2015%2B/x64"
	manifVC  = "https://raw.githubusercontent.com/microsoft/winget-pkgs/master/manifests/m/Microsoft/VCRedist/2015%2B/x64/"
	origenVC = "https://download.visualstudio.microsoft.com/download/"
	reVC     = regexp.MustCompile(`^14\.[0-9]{1,4}\.[0-9]{1,6}\.[0-9]{1,4}$`)
	reURLVC  = regexp.MustCompile(`(?m)^\s*InstallerUrl:\s*(\S+)\s*$`)
	reSHAVC  = regexp.MustCompile(`(?m)^\s*InstallerSha256:\s*([0-9A-Fa-f]{64})\s*$`)
)

type visualC struct {
	Tienes string `json:"tienes"` // vacío: no está
	Nueva  string `json:"nueva"`  // la última, si se ha podido saber y no es la que hay
	url    string
	sha    string
}

func leer(ctx context.Context, url string) ([]byte, error) {
	r, err := pedir(ctx, url)
	if err != nil {
		return nil, err
	}
	defer r.Close()
	return io.ReadAll(io.LimitReader(r, 1<<20))
}

// buscarVC devuelve nil si no hay nada que decir: otro sistema, o ya está la última.
func buscarVC() *visualC {
	if !hayVC {
		return nil
	}
	v := &visualC{Tienes: versionVC()}
	ctx, fin := context.WithTimeout(context.Background(), 15*time.Second)
	defer fin()
	v.ultima(ctx)
	if v.Tienes != "" && v.Nueva == "" {
		return nil
	}
	return v
}

func (v *visualC) ultima(ctx context.Context) {
	b, err := leer(ctx, urlVC)
	var l []struct {
		Name string `json:"name"`
	}
	if err != nil || json.Unmarshal(b, &l) != nil {
		return
	}
	mejor := ""
	for _, x := range l {
		if reVC.MatchString(x.Name) && (mejor == "" || posterior(x.Name, mejor)) {
			mejor = x.Name
		}
	}
	if mejor == "" || v.Tienes != "" && !posterior(mejor, v.Tienes) {
		return
	}
	b, err = leer(ctx, manifVC+mejor+"/Microsoft.VCRedist.2015%2B.x64.installer.yaml")
	if err != nil {
		return
	}
	u, s := reURLVC.FindSubmatch(b), reSHAVC.FindSubmatch(b)
	if u == nil || s == nil || !strings.HasPrefix(string(u[1]), origenVC) {
		return
	}
	v.Nueva, v.url, v.sha = mejor, string(u[1]), strings.ToLower(string(s[1]))
}

// ponerVC descarga el instalador de Microsoft, comprueba su huella y lo abre. El permiso lo pide Windows.
func ponerVC(ctx context.Context, v *visualC, avance func(string, int)) error {
	if v.url == "" {
		return nucleo.Aviso{Texto: "No he podido preguntar cuál es la última versión. Descárgala desde la página de Microsoft."}
	}
	if err := os.MkdirAll(carpetaCache(), 0o755); err != nil {
		return err
	}
	f, err := bajar(ctx, v.url, nucleo.Huella{Bytes: -1, SHA256: v.sha}, carpetaCache(),
		func(n int64) { avance("Descargando Visual C++", int(min(80, n>>18))) }, "No he podido descargar Visual C++. Comprueba la conexión y prueba otra vez.")
	if err != nil {
		return err
	}
	if ctx.Err() != nil {
		os.Remove(f)
		return ctx.Err()
	}
	exe := filepath.Join(carpetaCache(), "VC_redist.x64.exe")
	defer os.Remove(exe)
	os.Remove(exe)
	if err := os.Rename(f, exe); err != nil {
		os.Remove(f)
		return err
	}
	avance("Instalando Visual C++. Windows te pedirá permiso", 85)
	switch c, err := instalarVC(exe); {
	case errors.Is(err, errSinPermiso) || c == 1602:
		return nucleo.Aviso{Texto: "Cancelado. No he instalado nada."}
	case err != nil:
		return err
	case c == 3010:
		return errReiniciar
	case c != 0 && c != 1638: // 1638: ya había una más nueva
		return nucleo.Aviso{Texto: "El instalador de Microsoft no ha podido terminar. Prueba con el de su página."}
	}
	return nil
}

var (
	errSinPermiso = errors.New("sin permiso")
	errReiniciar  = errors.New("reiniciar")
)
