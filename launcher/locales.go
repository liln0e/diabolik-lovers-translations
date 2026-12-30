package main

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"sync"

	"dlcastellano/nucleo"
)

// ---- parches que la persona ya tiene ----------------------------------------

// Parches reconocidos en el ordenador: SHA-256 -> ruta. Da igual cómo se llamen.
var (
	locales   = map[string]string{}
	cerroLoc  sync.Mutex
	extParche = ".xdelta"
)

// Al lado del launcher, en su carpeta «parches», los que él guardó y donde se suele descargar.
func carpetasDeParches() []string {
	l := []string{filepath.Dir(yo), filepath.Join(filepath.Dir(yo), "parches"), carpetaCache()}
	casa, err := os.UserHomeDir()
	if err != nil {
		return l
	}
	for _, r := range []string{casa, filepath.Join(casa, "OneDrive")} {
		for _, n := range []string{"Downloads", "Descargas", "Desktop", "Escritorio", "Documents", "Documentos"} {
			l = append(l, filepath.Join(r, n))
		}
	}
	return l
}

func huellasDe(c *nucleo.Catalogo) map[int64][]nucleo.Huella {
	h := map[int64][]nucleo.Huella{}
	for _, j := range c.Juegos {
		for _, v := range j.Versiones {
			for _, a := range v.Archivos {
				h[a.Parche.Bytes] = append(h[a.Parche.Bytes], a.Parche.Huella)
				if a.AMano.Bytes > 0 {
					h[a.AMano.Bytes] = append(h[a.AMano.Bytes], a.AMano)
				}
			}
		}
	}
	return h
}

// reconocer apunta un archivo si es un parche del catálogo. Solo calcula la
// huella de los que miden lo mismo que uno conocido.
func reconocer(f string, conocidas map[int64][]nucleo.Huella) string {
	i, err := os.Stat(f)
	if err != nil || i.IsDir() {
		return ""
	}
	for _, h := range conocidas[i.Size()] {
		if correcto(f, h) {
			cerroLoc.Lock()
			locales[h.SHA256] = f
			cerroLoc.Unlock()
			return h.SHA256
		}
	}
	return ""
}

func buscarParches(c *nucleo.Catalogo) {
	h := huellasDe(c)
	for _, d := range carpetasDeParches() {
		l, _ := os.ReadDir(d)
		for _, x := range l {
			if strings.EqualFold(filepath.Ext(x.Name()), extParche) {
				reconocer(filepath.Join(d, x.Name()), h)
			}
		}
	}
}

func local(h nucleo.Huella) string {
	cerroLoc.Lock()
	defer cerroLoc.Unlock()
	return locales[h.SHA256]
}

// guardada dice si están en el ordenador todos los parches de una versión.
func guardada(v *nucleo.Version) bool {
	for _, a := range v.Archivos {
		if local(a.Parche.Huella) == "" && (a.AMano.Bytes == 0 || local(a.AMano) == "") {
			return false
		}
	}
	return true
}

// conseguir da la ruta de un parche ya comprobado: el que haya en el ordenador o, si no, el de internet.
func conseguir(ctx context.Context, a *nucleo.Archivo, avance func(int64)) (string, error) {
	for _, h := range []nucleo.Huella{a.Parche.Huella, a.AMano} {
		if f := local(h); h.Bytes > 0 && f != "" && correcto(f, h) {
			avance(a.Parche.Bytes)
			return f, nil
		}
	}
	return parche(ctx, a.Parche, avance)
}

// ---- lo que ha elegido cada persona -----------------------------------------

type ajustes struct {
	Versiones map[string]string `json:"versiones"`       // juego -> versión elegida
	SinVC     string            `json:"sinVC,omitempty"` // versión de Visual C++ de la que no se quiere otro aviso
}

func rutaAjustes() string {
	d, err := os.UserConfigDir()
	if err != nil {
		return ""
	}
	return filepath.Join(d, "dl-castellano", "ajustes.json")
}

func leerAjustes() ajustes {
	var a ajustes
	if b, err := os.ReadFile(rutaAjustes()); err == nil {
		json.Unmarshal(b, &a)
	}
	if a.Versiones == nil {
		a.Versiones = map[string]string{}
	}
	return a
}

func (a ajustes) guardar() error {
	f := rutaAjustes()
	if err := os.MkdirAll(filepath.Dir(f), 0o755); err != nil {
		return err
	}
	b, _ := json.MarshalIndent(a, "", "  ")
	if err := os.WriteFile(f+".nuevo", b, 0o644); err != nil {
		return err
	}
	return os.Rename(f+".nuevo", f)
}
