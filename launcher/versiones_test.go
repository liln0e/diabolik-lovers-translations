package main

import (
	"os"
	"strings"
	"testing"

	"dlcastellano/nucleo"
)

// El catálogo que se publica: lo de arriba, que es lo que leen los launchers
// antiguos, tiene que ser la versión recomendada, y no se puede perder ninguna.
func TestCatalogoReal(t *testing.T) {
	b, _ := os.ReadFile("web/catalogo.json")
	c, err := nucleo.LeerCatalogo(b)
	if err != nil {
		t.Fatal(err)
	}
	for _, j := range c.Juegos {
		if len(j.Archivos) == 0 {
			continue
		}
		v := j.Elegir(nucleo.Automatica)
		k := j.Con(v)
		if j.Version != v.Nombre || !v.EnLinea() || strings.Count(string(b), `"canal"`) != cuenta(c) {
			t.Errorf("%s: arriba está %s y se recomienda %s", j.ID, j.Version, v.Nombre)
		}
		for i, a := range j.Archivos {
			if !a.Suelto && (a.Resultado != k.Archivos[i].Resultado || a.Parche != k.Archivos[i].Parche) {
				t.Errorf("%s: %s no coincide", j.ID, a.Nombre)
			}
		}
	}
}

func cuenta(c *nucleo.Catalogo) (n int) {
	for _, j := range c.Juegos {
		if len(j.Archivos) > 0 {
			n += len(j.Versiones)
		}
	}
	return
}

func TestNovedad(t *testing.T) {
	for _, x := range [][2]string{{"1.1.1", "1.1.0"}, {"1.10.0", "1.9.9"}, {"2.0.0", "1.9.9"}} {
		if !posterior(x[0], x[1]) || posterior(x[1], x[0]) || posterior(x[0], x[0]) {
			t.Error(x)
		}
	}
	h := strings.Repeat("a", 64)
	hace := func(v, pag, nom, url string) string {
		return `{"formato":1,"version":"` + v + `","pagina":"` + pag + `","archivos":{"` + sistema() + `":{"bytes":5,"sha256":"` + h + `","nombre":"` + nom + `","url":"` + url + `"}}}`
	}
	bueno, u := paginas+"tag/x", nucleo.Origen+"x/y"
	n, err := leerNovedad([]byte(hace("1.2.3", bueno, "DL-castellano-Linux", u)))
	if err != nil {
		t.Fatal(err)
	}
	for _, malo := range []string{hace("1.2", bueno, "DL-castellano-Linux", u), hace("1.2.3", "https://example.org/", "DL-castellano-Linux", u),
		hace("1.2.3", bueno, "../DL", u), hace("1.2.3", bueno, "DL-castellano-Linux", "https://example.org/x"), hace("1.2.3", bueno, "DL-castellano-Linux", nucleo.Origen+"../x")} {
		if _, err := leerNovedad([]byte(malo)); err == nil {
			t.Error("acepta", malo)
		}
	}
	if m := n.modo(`C:\Users\x\AppData\Local\Microsoft\WinGet\Packages\liln0e.DLCastellano_x\DL.exe`); os.PathSeparator == '\\' && m != winget {
		t.Error(m)
	}
	n.Archivos = nil
	if n.modo("/x/launcher") != aMano {
		t.Error("sin archivo para este sistema hay que bajarlo a mano")
	}
}
