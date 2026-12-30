package main

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"time"

	"dlcastellano/nucleo"
)

var (
	urlCatalogo = "https://liln0e.github.io/diabolik-lovers-translations/launcher/catalogo.json"
	cliente     = &http.Client{Transport: &http.Transport{Proxy: http.ProxyFromEnvironment, TLSHandshakeTimeout: 20 * time.Second, ResponseHeaderTimeout: 30 * time.Second}}
)

func catalogoNuevo() (*nucleo.Catalogo, error) {
	ctx, fin := context.WithTimeout(context.Background(), 15*time.Second)
	defer fin()
	r, err := pedir(ctx, urlCatalogo)
	if err != nil {
		return nil, err
	}
	defer r.Close()
	b, err := io.ReadAll(io.LimitReader(r, 1<<20))
	if err != nil {
		return nil, err
	}
	return nucleo.LeerCatalogo(b)
}

func pedir(ctx context.Context, url string) (io.ReadCloser, error) {
	q, err := http.NewRequestWithContext(ctx, "GET", url, nil)
	if err != nil {
		return nil, err
	}
	q.Header.Set("User-Agent", "launcher")
	r, err := cliente.Do(q)
	if err != nil {
		return nil, err
	}
	if r.StatusCode != 200 {
		r.Body.Close()
		return nil, errors.New(r.Status)
	}
	return r.Body, nil
}

func correcto(f string, h nucleo.Huella) bool {
	r, err := os.Open(f)
	if err != nil {
		return false
	}
	defer r.Close()
	if i, err := r.Stat(); err != nil || i.Size() != h.Bytes {
		return false
	}
	s := sha256.New()
	io.Copy(s, r)
	return hex.EncodeToString(s.Sum(nil)) == h.SHA256
}

// parche da la ruta de un parche ya comprobado: guardado de otra vez o recién descargado.
func parche(ctx context.Context, p nucleo.Parche, avance func(int64)) (string, error) {
	fin := filepath.Join(carpetaCache(), p.Nombre)
	if correcto(fin, p.Huella) {
		avance(p.Bytes)
		return fin, nil
	}
	if p.URL == "" {
		return "", nucleo.Aviso{Texto: "Esa versión ya no se descarga y no encuentro su parche en tu ordenador. Pon su .xdelta junto al launcher o elige otra versión. El juego sigue como estaba."}
	}
	if err := os.MkdirAll(carpetaCache(), 0o755); err != nil {
		return "", err
	}
	f, err := bajar(ctx, p.URL, p.Huella, carpetaCache(), avance, "No he podido descargar el parche. Comprueba la conexión y prueba otra vez. El juego sigue como estaba.")
	if err != nil {
		return "", err
	}
	os.Remove(fin)
	return fin, os.Rename(f, fin)
}

// bajar descarga un archivo en dir, con un nombre provisional, y comprueba su huella.
func bajar(ctx context.Context, url string, quiero nucleo.Huella, dir string, avance func(int64), sinRed string) (string, error) {
	f, err := os.CreateTemp(dir, ".dl-descarga-*")
	if err != nil {
		return "", err
	}
	bien := false
	defer func() {
		f.Close()
		if !bien {
			os.Remove(f.Name())
		}
	}()
	falla := func() error {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		return nucleo.Aviso{Texto: sinRed}
	}
	r, err := pedir(ctx, url)
	if err != nil {
		return "", falla()
	}
	defer r.Close()
	// Si la conexión se queda parada un minuto, se abandona.
	reloj := time.AfterFunc(time.Minute, func() { r.Close() })
	defer reloj.Stop()
	h, b := sha256.New(), make([]byte, 256<<10)
	tope := quiero.Bytes
	if tope < 0 { // no se sabe cuánto ocupa: basta la huella
		tope = 1 << 26
	}
	var n int64
	for {
		k, err := r.Read(b)
		reloj.Reset(time.Minute)
		if k > 0 {
			h.Write(b[:k])
			if _, err := f.Write(b[:k]); err != nil {
				return "", err
			}
			if n += int64(k); n > tope {
				break
			}
			avance(n)
		}
		if err == io.EOF {
			break
		}
		if err != nil {
			return "", falla()
		}
	}
	if quiero.Bytes >= 0 && n != quiero.Bytes || hex.EncodeToString(h.Sum(nil)) != quiero.SHA256 {
		return "", nucleo.Aviso{Texto: "El archivo no se ha descargado bien. Prueba otra vez dentro de un rato. Todo sigue como estaba."}
	}
	if err := f.Close(); err != nil {
		return "", err
	}
	bien = true
	return f.Name(), nil
}
