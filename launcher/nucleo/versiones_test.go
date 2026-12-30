package nucleo

import (
	"encoding/json"
	"os"
	"testing"
)

func TestElegirVersion(t *testing.T) {
	ver := func(n, c string, linea bool) Version {
		v := Version{Nombre: n, Canal: c, Archivos: []Cambio{{Nombre: "GAME.cpk"}}}
		if linea {
			v.Archivos[0].Parche.URL = "x"
		}
		return v
	}
	for _, x := range []struct {
		l                    []Version
		auto, pruebas, vieja string
	}{
		{[]Version{ver("p3", Pre, true), ver("p2", Pre, false)}, "p3", "p3", "p2"},
		{[]Version{ver("2-pre", Pre, true), ver("1.0", Estable, true), ver("p2", Pre, true)}, "1.0", "2-pre", "p2"},
		{[]Version{ver("1.1", Estable, true), ver("1.0", Estable, true), ver("p2", Pre, true)}, "1.1", "1.1", "p2"},
		{[]Version{ver("p4", Pre, false), ver("p2", Pre, true)}, "p2", "p2", "p2"},
	} {
		j := Juego{Versiones: x.l}
		if a, b, c, d := j.Elegir(Automatica).Nombre, j.Elegir(ConPruebas).Nombre, j.Elegir("p2").Nombre, j.Elegir("no existe").Nombre; a != x.auto || b != x.pruebas || c != x.vieja || d != x.auto {
			t.Error(a, b, c, d, x)
		}
	}
}

// Lo guardado por un launcher anterior, que dejaba elegir una versión concreta, no deja a nadie atrás.
func TestValeLoElegido(t *testing.T) {
	c := func(url string) []Cambio { return []Cambio{{Nombre: "GAME.cpk", Parche: Parche{URL: url}}} }
	j := Juego{Versiones: []Version{{Nombre: "2-pre", Canal: Pre, Archivos: c("x")}, {Nombre: "1.0", Canal: Estable, Archivos: c("x")}, {Nombre: "p1", Canal: Pre, Archivos: c("")}}}
	for _, x := range []struct {
		que   string
		tiene bool
		sale  string
	}{{"", false, ""}, {ConPruebas, false, ConPruebas}, {"1.0", true, ""}, {"2-pre", false, ConPruebas}, {"p1", false, ""}, {"p1", true, "p1"}, {"no existe", true, ""}} {
		if s := j.Vale(x.que, func(*Version) bool { return x.tiene }); s != x.sale {
			t.Error(x, s)
		}
	}
}

// Se pasa de una versión a otra, hacia delante y hacia atrás, y se vuelve al japonés.
func TestCambiarDeVersion(t *testing.T) {
	w := monta(t, "PCSG00826", tres...)
	j := w.m.Juego
	uno, dos := Version{Nombre: "Pre-release 1", Canal: Pre}, Version{Nombre: "1.0", Canal: Estable}
	antes := map[string][]byte{}
	for _, a := range j.Archivos {
		dos.Archivos = append(dos.Archivos, Cambio{Nombre: a.Nombre, Resultado: a.Resultado, Parche: a.Parche})
		cola := []byte("CASTELLANO " + a.Nombre) // mide lo mismo que la otra
		x := delta(w.jp[a.Nombre], cola)
		antes[a.Nombre] = append(append([]byte{}, w.jp[a.Nombre]...), cola...)
		os.WriteFile(w.par+"/v1-"+a.Nombre+".xdelta", x, 0o644)
		uno.Archivos = append(uno.Archivos, Cambio{Nombre: a.Nombre, Resultado: hu(antes[a.Nombre]), Parche: Parche{Huella: hu(x), Nombre: "v1-" + a.Nombre + ".xdelta"}})
	}
	j.Versiones = []Version{dos, uno}
	b, _ := json.Marshal(Catalogo{Formato: 1, Juegos: []Juego{*j}})
	c, err := LeerCatalogo(b)
	w.bien(err)
	j = &c.Juegos[0]
	pon := func(v *Version, q map[string][]byte) {
		t.Helper()
		w.m.Juego = j.Con(v)
		w.bien(w.m.Instalar(bg))
		w.es_(q, v.Nombre)
		if p := j.Puesta(w.m.Data); p == nil || p.Nombre != v.Nombre {
			t.Fatal("no reconoce la puesta", p)
		}
		w.estado(Castellano)
	}
	if j.Puesta(w.m.Data) != nil {
		t.Fatal("el japonés no es una versión")
	}
	pon(&j.Versiones[1], antes)
	w.m.Juego = j.Con(&j.Versiones[0])
	w.estado(Anterior)
	pon(&j.Versiones[0], w.es)
	pon(&j.Versiones[1], antes)
	w.bien(w.m.Restaurar(bg))
	w.es_(w.jp, "japonés")
	if !j.MasNueva(&j.Versiones[0], &j.Versiones[1]) {
		t.Fatal("orden")
	}
}

// Una traducción a otro idioma, aunque se llame igual, no se mezcla con las de castellano.
func TestOtroIdioma(t *testing.T) {
	b, _ := os.ReadFile("../web/catalogo.json")
	var c Catalogo
	json.Unmarshal(b, &c)
	n := len(c.Juegos[0].Versiones)
	v := c.Juegos[0].Versiones[0]
	v.Idioma = "en"
	c.Juegos[0].Versiones = append([]Version{v}, c.Juegos[0].Versiones...)
	b, _ = json.Marshal(c)
	d, err := LeerCatalogo(b)
	if err != nil || len(d.Juegos[0].Versiones) != n || d.Juegos[0].Elegir(ConPruebas).Idioma != "" {
		t.Fatal(err)
	}
}
