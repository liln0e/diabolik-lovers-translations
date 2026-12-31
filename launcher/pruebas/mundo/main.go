// Crea juegos de mentira, con sus parches y su catálogo, para probar el launcher
// de principio a fin: mundo <carpeta> <dirección del servidor de parches>
// Con un tercer dato, <sistema>=<archivo>, escribe solo version.json: el launcher nuevo.
package main

import (
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"hash/adler32"
	"math/rand"
	"os"
	"path/filepath"
	"strings"

	n "dlcastellano/nucleo"
)

func num(v int) []byte {
	b := []byte{byte(v & 127)}
	for v >>= 7; v > 0; v >>= 7 {
		b = append([]byte{byte(v&127) | 128}, b...)
	}
	return b
}

// delta crea un VCDIFF con ventanas de 1 MB: copia del original, texto propio y relleno.
func delta(o []byte, texto string) (x, r []byte) {
	x = []byte{0xD6, 0xC3, 0xC4, 0, 0}
	for p := 0; p < len(o); p += 1 << 20 {
		s := o[p:min(p+1<<20, len(o))]
		datos := append([]byte(texto), 'z')
		ins := append(append(append([]byte{19}, num(len(s))...), 1), num(len(texto))...)
		ins = append(append(ins, 0), num(50)...)
		d := append(append([]byte{}, s...), texto...)
		for i := 0; i < 50; i++ {
			d = append(d, 'z')
		}
		c := append(num(len(d)), 0)
		c = append(append(append(c, num(len(datos))...), num(len(ins))...), num(1)...)
		c = binary.BigEndian.AppendUint32(c, adler32.Checksum(d))
		c = append(append(append(c, datos...), ins...), 0)
		x = append(append(append(append(x, 5), num(len(s))...), num(p)...), num(len(c))...)
		x = append(x, c...)
		r = append(r, d...)
	}
	return
}

func hu(b []byte) n.Huella {
	s := sha256.Sum256(b)
	return n.Huella{Bytes: int64(len(b)), SHA256: hex.EncodeToString(s[:])}
}

func main() {
	dir, url := os.Args[1], os.Args[2]
	if len(os.Args) > 3 {
		novedad(dir, url, os.Args[3:])
		return
	}
	r := rand.New(rand.NewSource(7))
	c := n.Catalogo{Formato: 1}
	nombres := []string{"Haunted Dark Bridal", "More, Blood", "Vandead Carnival", "Dark Fate", "Lunatic Parade", "Lost Eden"}
	for i, nom := range nombres {
		j := n.Juego{Numero: i + 1, Plataforma: "vita3k", ID: "PCSG9990" + string(rune('1'+i)), Nombre: nom, Version: "Prueba"}
		l := []string{"GAME.cpk"}
		if i == 4 {
			l = []string{"GAME.cpk", "STORY.cpk", "SYSTEM.cpk"}
		} else if i == 5 {
			l = []string{"STORY.cpk", "SYSTEM.cpk"}
		}
		for k, a := range l {
			o := make([]byte, 5<<20+i*10000+k*777)
			r.Read(o)
			x, es := delta(o, "Castellano: ñ á ¿? "+nom+a)
			p := j.ID + "-" + a + ".xdelta"
			d := filepath.Join(dir, "Vita3K datos", "ux0", "app", j.ID, "data")
			for f, b := range map[string][]byte{filepath.Join(d, a): o, filepath.Join(dir, "esperado", j.ID+a+".jp"): o,
				filepath.Join(dir, "esperado", j.ID+a+".es"): es, filepath.Join(dir, "web", "p", p): x} {
				os.MkdirAll(filepath.Dir(f), 0o755)
				if os.WriteFile(f, b, 0o644) != nil {
					panic(f)
				}
			}
			// El juego 1 tiene una versión vieja que ya no se descarga, y el 2, una pre-release más nueva que la estable.
			if i < 2 {
				y, otra := delta(o, "Otra versión, ñ: "+nom)
				q, mas := "PCSG99901-vieja.xdelta", n.Version{Nombre: "Vieja", Canal: n.Pre}
				esta := n.Version{Nombre: "Prueba", Canal: n.Pre}
				sitio, enlace := filepath.Join(dir, "guardados", "mi parche (1).xdelta"), ""
				if i == 1 {
					q, mas.Nombre, esta.Canal = "PCSG99902-beta.xdelta", "Beta", n.Estable
					sitio, enlace = filepath.Join(dir, "web", "p", q), url+"p/"+q
				}
				os.MkdirAll(filepath.Dir(sitio), 0o755)
				os.WriteFile(sitio, y, 0o644)
				os.WriteFile(filepath.Join(dir, "esperado", j.ID+a+".otra"), otra, 0o644)
				esta.Archivos = []n.Cambio{{Nombre: a, Resultado: hu(es), Parche: n.Parche{Huella: hu(x), Nombre: p, URL: url + "p/" + p}}}
				mas.Archivos = []n.Cambio{{Nombre: a, Resultado: hu(otra), Parche: n.Parche{Huella: hu(y), Nombre: q, URL: enlace}}}
				j.Versiones = []n.Version{esta, mas}
				if i == 1 {
					j.Versiones = []n.Version{mas, esta}
				}
			}
			j.Archivos = append(j.Archivos, n.Archivo{Nombre: a, Original: hu(o), Resultado: hu(es), Parche: n.Parche{Huella: hu(x), Nombre: p, URL: url + "p/" + p}})
		}
		// Los juegos 2 y 4 cambian además un dibujo suelto; la estable del 2 lo deja en japonés.
		if i == 1 || i == 3 {
			a, o := "thumbnail/save_icon_99.png", make([]byte, 14000)
			r.Read(o)
			x, es := delta(o, "Partida nueva, "+nom)
			p := j.ID + "-suelto.xdelta"
			for f, b := range map[string][]byte{filepath.Join(dir, "Vita3K datos", "ux0", "app", j.ID, "thumbnail", "save_icon_99.png"): o,
				filepath.Join(dir, "esperado", j.ID+"suelto.jp"): o, filepath.Join(dir, "esperado", j.ID+"suelto.es"): es, filepath.Join(dir, "web", "p", p): x} {
				os.MkdirAll(filepath.Dir(f), 0o755)
				if os.WriteFile(f, b, 0o644) != nil {
					panic(f)
				}
			}
			j.Sueltos = []n.Archivo{{Nombre: a, Original: hu(o)}}
			if i == 3 {
				g := j.Archivos[0]
				j.Versiones = []n.Version{{Nombre: "Prueba", Canal: n.Estable, Archivos: []n.Cambio{{Nombre: g.Nombre, Resultado: g.Resultado, Parche: g.Parche}}}}
			}
			j.Versiones[0].Sueltos = []n.Cambio{{Nombre: a, Resultado: hu(es), Parche: n.Parche{Huella: hu(x), Nombre: p, URL: url + "p/" + p}}}
		}
		c.Juegos = append(c.Juegos, j)
	}
	b, _ := json.MarshalIndent(c, "", "  ")
	os.WriteFile(filepath.Join(dir, "web", "catalogo.json"), b, 0o644)
}

func novedad(dir, url string, l []string) {
	ar := map[string]n.Parche{}
	for _, x := range l {
		s, f, _ := strings.Cut(x, "=")
		b, err := os.ReadFile(filepath.Join(dir, "web", f))
		if err != nil {
			panic(err)
		}
		ar[s] = n.Parche{Huella: hu(b), Nombre: f, URL: url + f}
	}
	b, _ := json.Marshal(map[string]any{"formato": 1, "version": "9.9.9", "pagina": url + "nueva", "archivos": ar})
	os.WriteFile(filepath.Join(dir, "web", "version.json"), b, 0o644)
}
