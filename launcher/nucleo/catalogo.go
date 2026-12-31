// Paquete nucleo instala y quita los parches de los juegos del catálogo.
package nucleo

import (
	"encoding/json"
	"errors"
	"regexp"
	"strings"
)

type Huella struct {
	Bytes  int64  `json:"bytes"`
	SHA256 string `json:"sha256"`
}

type Parche struct {
	Huella
	Nombre string `json:"nombre"`
	URL    string `json:"url"`
}

type Archivo struct {
	Nombre     string   `json:"nombre"`
	Original   Huella   `json:"original"`
	Resultado  Huella   `json:"resultado"`
	Parche     Parche   `json:"parche"`
	AMano      Huella   `json:"a-mano,omitzero"`
	Anteriores []Huella `json:"anteriores,omitempty"`
	// Suelto: no está en data, sino donde diga Nombre, dentro de la carpeta del juego.
	// Si no se puede cambiar, se avisa y lo demás sigue.
	Suelto bool `json:"suelto,omitempty"`
}

// Juego lleva en Version y Archivos la versión recomendada, que es lo único que
// entienden los launchers anteriores al 1.1. Versiones tiene la lista completa.
type Juego struct {
	Numero     int       `json:"numero"`
	Plataforma string    `json:"plataforma"`
	ID         string    `json:"id"`
	Nombre     string    `json:"nombre"`
	Subtitulo  string    `json:"subtitulo,omitempty"`
	Tipo       string    `json:"tipo,omitempty"` // historia principal, fandisk o spin-off
	Version    string    `json:"version,omitempty"`
	Archivos   []Archivo `json:"archivos,omitempty"`
	Versiones  []Version `json:"versiones,omitempty"`
	Sueltos    []Archivo `json:"sueltos,omitempty"` // al leer el catálogo pasan a Archivos
}

type Catalogo struct {
	Formato int     `json:"formato"`
	Juegos  []Juego `json:"juegos"`
}

// Plataformas que sabe manejar este launcher, con la forma de sus identificadores.
// Para otra consola se añade aquí, y en buscar.go dónde guarda su emulador los juegos.
var plataformas = map[string]*regexp.Regexp{
	"vita3k": regexp.MustCompile(`^PCS[A-Z][0-9]{5}$`),
}

// Origen es el único sitio del que se aceptan parches.
var Origen = "https://github.com/liln0e/diabolik-lovers-translations/releases/download/"

var (
	reSuelto  = regexp.MustCompile(`^([A-Za-z0-9_-]{1,40}/){0,4}[A-Za-z0-9_-]{1,40}\.[a-z0-9]{1,5}$`)
	reCpk     = regexp.MustCompile(`^[A-Z0-9_]{1,40}\.cpk$`)
	reParche  = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._-]{0,99}\.xdelta$`)
	reAnuncio = regexp.MustCompile(`^[a-z][a-z-]{0,39}$`)
	reSHA     = regexp.MustCompile(`^[0-9a-f]{64}$`)
)

func (h Huella) bien() bool { return h.Bytes > 0 && h.Bytes < 1<<33 && reSHA.MatchString(h.SHA256) }

// Un parche sin dirección ya no se descarga: vale solo si la persona lo tiene guardado.
func (p Parche) bien(sinDireccion bool) bool {
	return p.Huella.bien() && reParche.MatchString(p.Nombre) &&
		(p.URL == "" && sinDireccion || strings.HasPrefix(p.URL, Origen) && !strings.Contains(p.URL, ".."))
}

// Los .cpk van siempre en Archivos, y la licencia del juego no se toca.
func sueltoBien(n string) bool {
	m := strings.ToLower(n)
	return reSuelto.MatchString(n) && !strings.HasSuffix(m, ".cpk") && !strings.HasPrefix(m, "sce_sys/package/")
}

// quieto dice si la versión elegida deja este archivo como el original.
func (a *Archivo) quieto() bool { return a.Suelto && a.Resultado == a.Original }

func (a *Archivo) bien() bool {
	if a.Suelto && !sueltoBien(a.Nombre) || !a.Suelto && !reCpk.MatchString(a.Nombre) {
		return false
	}
	for _, h := range a.Anteriores {
		if !h.bien() {
			return false
		}
	}
	return a.Original.bien() && a.Resultado.bien() && (a.Parche.bien(true) || a.quieto() && a.Parche == Parche{}) && (a.AMano == Huella{} || a.AMano.bien())
}

// LeerCatalogo rechaza cualquier dato raro: el catálogo puede venir de internet.
func LeerCatalogo(b []byte) (*Catalogo, error) {
	var c Catalogo
	if err := json.Unmarshal(b, &c); err != nil {
		return nil, err
	}
	mal := errors.New("catálogo no válido")
	if c.Formato != 1 || len(c.Juegos) == 0 {
		return nil, mal
	}
	ids := map[string]bool{}
	var conocidos []Juego
	for _, j := range c.Juegos {
		reID := plataformas[j.Plataforma]
		if reID == nil {
			// De otra consola solo se enseña que existe. Si ya tiene traducción, es de una versión más nueva del launcher.
			if len(j.Archivos) == 0 && len(j.Versiones) == 0 && reAnuncio.MatchString(j.ID) && !ids[j.ID] && j.Nombre != "" {
				ids[j.ID] = true
				conocidos = append(conocidos, j)
			}
			continue
		}
		if !reID.MatchString(j.ID) || ids[j.ID] || j.Nombre == "" {
			return nil, mal
		}
		ids[j.ID] = true
		for _, a := range j.Sueltos {
			j.Archivos = append(j.Archivos, Archivo{Nombre: a.Nombre, Original: a.Original, Resultado: a.Original, Suelto: true})
		}
		j.Sueltos = nil
		nombres := map[string]bool{}
		for _, a := range j.Archivos {
			if n := strings.ToLower(a.Nombre); nombres[n] || !a.bien() {
				return nil, mal
			}
			nombres[strings.ToLower(a.Nombre)] = true
		}
		if !j.ordenar() {
			return nil, mal
		}
		conocidos = append(conocidos, j)
	}
	if c.Juegos = conocidos; len(conocidos) == 0 {
		return nil, mal
	}
	return &c, nil
}

func (c *Catalogo) Juego(id string) *Juego {
	for i := range c.Juegos {
		if c.Juegos[i].ID == id {
			return &c.Juegos[i]
		}
	}
	return nil
}
