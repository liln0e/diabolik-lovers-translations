package main

import (
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
)

func TestVisualCpp(t *testing.T) {
	for _, k := range []string{"HOME", "LOCALAPPDATA", "XDG_CACHE_HOME"} {
		t.Setenv(k, t.TempDir())
	}
	exe := []byte("instalador")
	m := http.NewServeMux()
	s := httptest.NewServer(m)
	defer s.Close()
	sitio := s.URL + "/x/vc.exe"
	m.HandleFunc("/lista", func(w http.ResponseWriter, _ *http.Request) {
		fmt.Fprint(w, `[{"name":"14.9.35000.0"},{"name":"14.52.37029.0"},{"name":"14.44.1.0"},{"name":"../../x"}]`)
	})
	m.HandleFunc("/m/14.52.37029.0/", func(w http.ResponseWriter, _ *http.Request) {
		fmt.Fprintf(w, "Installers:\r\n- Architecture: x64\r\n  InstallerUrl: %s\r\n  InstallerSha256: %X\r\n", sitio, sha256.Sum256(exe))
	})
	m.HandleFunc("/x/vc.exe", func(w http.ResponseWriter, _ *http.Request) { w.Write(exe) })
	defer func(a, b, c string, d func(string) (uint32, error)) {
		urlVC, manifVC, origenVC, instalarVC = a, b, c, d
	}(urlVC, manifVC, origenVC, instalarVC)
	urlVC, manifVC, origenVC = s.URL+"/lista", s.URL+"/m/", s.URL+"/x/"
	ctx := context.Background()

	for tienes, nueva := range map[string]string{"": "14.52.37029.0", "14.44.35211.00": "14.52.37029.0", "14.52.37029.00": "", "14.60.1.0": ""} {
		v := &visualC{Tienes: tienes}
		if v.ultima(ctx); v.Nueva != nueva {
			t.Errorf("con %q dice %q", tienes, v.Nueva)
		}
	}
	v := &visualC{}
	v.ultima(ctx)
	nada := func(string, int) {}
	abierto := 0
	for _, x := range []struct {
		codigo uint32
		fallo  error
		texto  string
	}{{0, nil, ""}, {1638, nil, ""}, {3010, nil, "reiniciar"}, {1602, nil, "Cancelado"}, {0, errSinPermiso, "Cancelado"}, {1603, nil, "no ha podido terminar"}} {
		instalarVC = func(f string) (uint32, error) {
			abierto++
			if b, _ := os.ReadFile(f); string(b) != string(exe) {
				t.Error("abre otro archivo")
			}
			return x.codigo, x.fallo
		}
		err := ponerVC(ctx, v, nada)
		if (err == nil) != (x.texto == "") || err != nil && !strings.Contains(fmt.Sprintf("%+v", err), x.texto) {
			t.Errorf("%d: %v", x.codigo, err)
		}
	}
	exe = []byte("cambiado")
	if err := ponerVC(ctx, v, nada); err == nil || abierto != 6 {
		t.Error("abre un instalador que no coincide", err)
	}
	if l, _ := os.ReadDir(carpetaCache()); len(l) != 0 {
		t.Error("deja restos", l)
	}
	sitio = "https://example.org/vc.exe"
	v = &visualC{}
	if v.ultima(ctx); v.Nueva != "" || ponerVC(ctx, v, nada) == nil {
		t.Error("acepta otra sitio")
	}
}

// Instala de verdad el paquete de Microsoft. Solo en GitHub Actions.
func TestVisualCppReal(t *testing.T) {
	if os.Getenv("DL_VC_REAL") != "1" {
		t.Skip("solo en un equipo de usar y tirar")
	}
	antes := versionVC()
	v := &visualC{Tienes: "14.0.0.0"}
	if v.ultima(context.Background()); v.Nueva == "" {
		t.Fatal("no encuentra la última versión")
	}
	if err := ponerVC(context.Background(), v, func(string, int) {}); err != nil && !errors.Is(err, errReiniciar) {
		t.Fatal(err)
	}
	if posterior(v.Nueva, versionVC()) {
		t.Fatal("sigue la de antes")
	}
	t.Log("antes", antes, "ahora", versionVC(), "la última", v.Nueva)
}
