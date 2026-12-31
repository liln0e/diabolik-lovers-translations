package nucleo

import (
	"cmp"
	"slices"
	"strings"
)

// Version es una de las traducciones publicadas de un juego.
type Version struct {
	Nombre   string   `json:"nombre"`
	Canal    string   `json:"canal"`
	Idioma   string   `json:"idioma,omitempty"` // vacío, castellano
	Archivos []Cambio `json:"archivos"`
	Sueltos  []Cambio `json:"sueltos,omitempty"` // los launchers anteriores al 1.1.1 no los ven
}

// Cambio es lo que una versión hace con un archivo del juego. El original está en Archivo.
type Cambio struct {
	Nombre    string `json:"nombre"`
	Resultado Huella `json:"resultado"`
	Parche    Parche `json:"parche"`
	AMano     Huella `json:"a-mano,omitzero"` // el .xdelta normal, para quien ya lo tenga descargado
}

const (
	Estable = "estable"
	Pre     = "pre"
)

// Lo que puede elegir cada persona en un juego. Cualquier otra cosa es el nombre de una versión de la que tiene el archivo.
const (
	Automatica = ""        // la estable más reciente o, si no hay, la pre-release más reciente
	ConPruebas = "pruebas" // la más reciente, aunque sea una pre-release
)

// ordenar completa las versiones de un catálogo sin ellas y quita las que no
// tocan los mismos archivos: al cambiar de una a otra quedaría algo mezclado.
func (j *Juego) ordenar() bool {
	if len(j.Archivos) == 0 {
		return len(j.Versiones) == 0
	}
	if len(j.Versiones) == 0 {
		v := Version{Nombre: cmp.Or(j.Version, "Única"), Canal: Estable}
		if strings.HasPrefix(strings.ToLower(v.Nombre), "pre") {
			v.Canal = Pre
		}
		for _, a := range j.Archivos {
			if !a.Suelto {
				v.Archivos = append(v.Archivos, Cambio{Nombre: a.Nombre, Resultado: a.Resultado, Parche: a.Parche})
			}
		}
		j.Versiones = []Version{v}
		return true
	}
	// Este launcher solo sabe de castellano: las traducciones a otros idiomas no se mezclan en la lista.
	j.Versiones = slices.DeleteFunc(slices.Clone(j.Versiones), func(v Version) bool { return v.Idioma != "" && v.Idioma != "es" })
	vistos := map[string]bool{Automatica: true, ConPruebas: true}
	for _, v := range j.Versiones {
		if vistos[v.Nombre] || len(v.Nombre) > 60 || v.Canal != Estable && v.Canal != Pre || len(v.Archivos) == 0 {
			return false
		}
		vistos[v.Nombre] = true
		for _, c := range v.Archivos {
			if !reCpk.MatchString(c.Nombre) || !c.Resultado.bien() || !c.Parche.bien(true) || c.AMano != (Huella{}) && !c.AMano.bien() {
				return false
			}
		}
		for i, c := range v.Sueltos {
			es := func(x Cambio) bool { return x.Nombre == c.Nombre }
			if !slices.ContainsFunc(j.Archivos, func(a Archivo) bool { return a.Suelto && a.Nombre == c.Nombre }) || slices.ContainsFunc(v.Sueltos[:i], es) ||
				!c.Resultado.bien() || !c.Parche.bien(true) || c.AMano != (Huella{}) && !c.AMano.bien() {
				return false
			}
		}
	}
	j.Versiones = slices.DeleteFunc(slices.Clone(j.Versiones), func(v Version) bool { return !j.mismos(&v) })
	return len(j.Versiones) > 0
}

func (j *Juego) mismos(v *Version) bool {
	n := 0
	for i := range j.Archivos {
		if j.Archivos[i].Suelto {
			continue
		}
		if n++; v.cambio(j.Archivos[i].Nombre) == nil {
			return false
		}
	}
	return len(v.Archivos) == n
}

func (v *Version) cambio(archivo string) *Cambio {
	for _, l := range [][]Cambio{v.Archivos, v.Sueltos} {
		for i := range l {
			if l[i].Nombre == archivo {
				return &l[i]
			}
		}
	}
	return nil
}

// Todos son los cambios de la versión, con los archivos sueltos detrás.
func (v *Version) Todos() []Cambio { return slices.Concat(v.Archivos, v.Sueltos) }

func (v *Version) EnLinea() bool {
	return !slices.ContainsFunc(v.Archivos, func(c Cambio) bool { return c.Parche.URL == "" })
}

// Elegir da la versión que toca. Las versiones van de la más nueva a la más vieja.
// Solo se elige sola una que se pueda descargar.
func (j *Juego) Elegir(que string) *Version {
	var primera *Version
	for i := range j.Versiones {
		v := &j.Versiones[i]
		if que != Automatica && v.Nombre == que {
			return v
		}
		if primera == nil && v.EnLinea() {
			primera = v
		}
	}
	if que != ConPruebas {
		for i := range j.Versiones {
			if v := &j.Versiones[i]; v.Canal == Estable && v.EnLinea() {
				return v
			}
		}
	}
	if primera == nil && len(j.Versiones) > 0 {
		primera = &j.Versiones[0]
	}
	return primera
}

// Vale pone al día lo que eligió la persona. Un nombre solo cuenta si no es ya la
// estable ni la beta de ahora, que se siguen actualizando, y si puede ponerse esa versión.
func (j *Juego) Vale(que string, puede func(*Version) bool) string {
	if que == Automatica || que == ConPruebas {
		return que
	}
	v := j.Elegir(que)
	switch {
	case v == nil || v.Nombre != que || v == j.Elegir(Automatica):
		return Automatica
	case v == j.Elegir(ConPruebas):
		return ConPruebas
	case !puede(v):
		return Automatica
	}
	return que
}

// Con da el juego preparado para poner esa versión: las demás cuentan como «anteriores».
func (j *Juego) Con(v *Version) *Juego {
	k := *j
	k.Version, k.Versiones, k.Archivos = v.Nombre, nil, nil
	for _, a := range j.Archivos {
		c := v.cambio(a.Nombre)
		if c == nil { // un archivo suelto que esta versión no cambia
			c = &Cambio{Resultado: a.Original}
		}
		otras := []Huella{}
		mete := func(h Huella) {
			if h != c.Resultado && h != a.Original && !slices.Contains(otras, h) {
				otras = append(otras, h)
			}
		}
		mete(a.Resultado)
		for i := range j.Versiones {
			if x := j.Versiones[i].cambio(a.Nombre); x != nil {
				mete(x.Resultado)
			}
		}
		for _, h := range a.Anteriores {
			mete(h)
		}
		k.Archivos = append(k.Archivos, Archivo{Nombre: a.Nombre, Original: a.Original, Resultado: c.Resultado, Parche: c.Parche, AMano: c.AMano, Anteriores: otras, Suelto: a.Suelto})
	}
	return &k
}

// Puesta dice qué versión hay instalada en una carpeta, o nil si no es ninguna de la lista.
func (j *Juego) Puesta(data string) *Version {
	for i := range j.Versiones {
		v := &j.Versiones[i]
		m := Motor{Juego: j.Con(v), Data: data}
		if e, _ := m.principales(); e == Castellano {
			return v
		}
	}
	return nil
}

// MasNueva dice si a es posterior a b.
func (j *Juego) MasNueva(a, b *Version) bool {
	pos := func(v *Version) int {
		return slices.IndexFunc(j.Versiones, func(x Version) bool { return x.Nombre == v.Nombre })
	}
	return pos(a) < pos(b)
}
