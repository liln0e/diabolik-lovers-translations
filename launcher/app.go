package main

import (
	"context"
	"crypto/rand"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
	"sync"
	"time"

	"dlcastellano/nucleo"
)

type vistaJuego struct {
	ID         string        `json:"id"`
	Numero     int           `json:"numero"`
	Nombre     string        `json:"nombre"`
	Subtitulo  string        `json:"subtitulo"`
	Tipo       string        `json:"tipo,omitempty"`
	Version    string        `json:"version"`
	Estado     nucleo.Estado `json:"estado"`
	Elegida    string        `json:"elegida"` // lo que ha pedido la persona; vacío, automática
	Puesta     string        `json:"puesta"`  // la que hay instalada
	Versiones  []vistaVer    `json:"versiones"`
	Originales bool          `json:"originales"`
	Ruta       string        `json:"ruta"`
	Rutas      []string      `json:"rutas"`
}

type vistaVer struct {
	Nombre  string `json:"nombre"`
	Canal   string `json:"canal"`
	EnLinea bool   `json:"enLinea"`
	Local   bool   `json:"local"`
}

type vistaLauncher struct {
	Version string `json:"version"`
	Nueva   string `json:"nueva,omitempty"`
	Pagina  string `json:"pagina,omitempty"`
	Modo    string `json:"modo,omitempty"`
}

type trabajo struct {
	ID     string `json:"id"`
	Accion string `json:"accion"`
	Paso   string `json:"paso"`
	Pct    int    `json:"pct"`
}

type resultado struct {
	Bien  bool   `json:"bien"`
	Texto string `json:"texto,omitempty"`
	Ir    string `json:"ir,omitempty"`    // página del launcher recién actualizado
	Admin bool   `json:"admin,omitempty"` // se puede repetir con permiso de administrador
}

type vista struct {
	Modo     string        `json:"modo"`
	Sistema  string        `json:"sistema"`
	Buscando bool          `json:"buscando"`
	Juegos   []vistaJuego  `json:"juegos"`
	Trabajo  *trabajo      `json:"trabajo"`
	Nota     string        `json:"nota,omitempty"`
	Launcher vistaLauncher `json:"launcher"`
	VC       *visualC      `json:"vc,omitempty"`
}

type app struct {
	sync.Mutex
	cat      *nucleo.Catalogo
	pagina   fs.FS
	rutas    map[string][]string // la primera es la elegida
	elegidos map[string][]string
	ajustes  ajustes
	nueva    *novedad // launcher más nuevo que este
	vc       *visualC // Visual C++ que falta o se ha quedado atrás
	nota     string
	fin      bool
	buscando bool
	trabajo  *trabajo
	para     context.CancelFunc
	encargos map[string]*encargo
	oyentes  map[chan struct{}]bool
	alguien  time.Time // última vez que hubo una página abierta
	clave    string
	host     string
}

func nuevaApp(c *nucleo.Catalogo, pagina fs.FS) *app {
	return &app{cat: c, pagina: pagina, rutas: map[string][]string{}, elegidos: map[string][]string{}, buscando: true, ajustes: leerAjustes(),
		encargos: map[string]*encargo{}, oyentes: map[chan struct{}]bool{}, alguien: time.Now(), clave: rand.Text()}
}

func (a *app) avisar() {
	a.Lock()
	defer a.Unlock()
	for c := range a.oyentes {
		select {
		case c <- struct{}{}:
		default:
		}
	}
}

func (a *app) vista() vista {
	a.Lock()
	v := vista{Modo: "app", Sistema: runtime.GOOS, Buscando: a.buscando, Nota: a.nota, Launcher: vistaLauncher{Version: Version}, VC: a.vc}
	if a.nueva != nil {
		v.Launcher.Nueva, v.Launcher.Pagina, v.Launcher.Modo = a.nueva.Version, a.nueva.Pagina, a.nueva.modo(yo)
	}
	if a.trabajo != nil {
		t := *a.trabajo
		v.Trabajo = &t
	}
	cat := a.cat
	quiere := map[string]string{}
	for k, x := range a.ajustes.Versiones {
		quiere[k] = x
	}
	rutas := map[string][]string{}
	for k, l := range a.rutas {
		rutas[k] = append([]string{}, l...)
	}
	a.Unlock()
	for i := range cat.Juegos {
		j := &cat.Juegos[i]
		w := vistaJuego{ID: j.ID, Numero: j.Numero, Nombre: j.Nombre, Subtitulo: j.Subtitulo, Tipo: j.Tipo, Version: j.Version, Estado: nucleo.Falta, Rutas: append([]string{}, rutas[j.ID]...)}
		if len(j.Archivos) == 0 {
			w.Estado = nucleo.SinParche
		} else {
			mirarVersiones(&w, j, quiere[j.ID])
		}
		if len(w.Rutas) > 0 {
			w.Ruta = w.Rutas[0]
		}
		v.Juegos = append(v.Juegos, w)
	}
	return v
}

// elegida dice qué vale de lo que eligió la persona: una versión suya cuenta si tiene el archivo o si ya la tiene puesta.
func elegida(j *nucleo.Juego, quiere string, rutas []string) string {
	return j.Vale(quiere, func(v *nucleo.Version) bool {
		return guardada(v) || len(rutas) > 0 && j.Puesta(rutas[0]) == v
	})
}

// mirarVersiones completa la vista de un juego con la versión que toca y la que hay puesta.
func mirarVersiones(w *vistaJuego, j *nucleo.Juego, quiere string) {
	w.Elegida = elegida(j, quiere, w.Rutas)
	v := j.Elegir(w.Elegida)
	w.Version = v.Nombre
	for i := range j.Versiones {
		x := &j.Versiones[i]
		if y := (vistaVer{x.Nombre, x.Canal, x.EnLinea(), guardada(x)}); y.EnLinea || y.Local || x == v {
			w.Versiones = append(w.Versiones, y)
		}
	}
	if len(w.Rutas) == 0 {
		return
	}
	w.Estado, w.Originales = (&nucleo.Motor{Juego: j.Con(v), Data: w.Rutas[0]}).Mirar()
	switch w.Estado {
	case nucleo.Castellano:
		w.Puesta = v.Nombre
	case nucleo.AMedias:
		if p := j.Puesta(w.Rutas[0]); p != nil { // solo le faltan archivos sueltos
			w.Puesta = p.Nombre
		}
	case nucleo.Anterior:
		if p := j.Puesta(w.Rutas[0]); p != nil {
			w.Puesta = p.Nombre
			if j.MasNueva(p, v) {
				w.Estado = nucleo.Posterior
			}
		}
	}
}

func (a *app) anadir(id, data string, primera bool) {
	a.Lock()
	l := []string{}
	for _, x := range a.rutas[id] {
		if x != data {
			l = append(l, x)
		} else if !primera {
			a.Unlock()
			return
		}
	}
	if primera {
		l = append([]string{data}, l...)
	} else {
		l = append(l, data)
	}
	a.rutas[id] = l
	a.Unlock()
	a.avisar()
}

// preparar busca los juegos y mira si hay un catálogo más nuevo.
func (a *app) preparar() {
	var g sync.WaitGroup
	g.Go(func() {
		if c, err := catalogoNuevo(); err == nil {
			a.Lock()
			if a.trabajo == nil {
				a.cat = c
			}
			c = a.cat
			a.Unlock()
			buscarParches(c)
			a.avisar()
		}
	})
	g.Go(func() {
		if n := buscarNovedad(); n != nil {
			a.Lock()
			a.nueva = n
			a.Unlock()
			a.avisar()
		}
	})
	g.Go(func() {
		if v := buscarVC(); v != nil {
			a.Lock()
			if v.Tienes == "" || v.Nueva != a.ajustes.SinVC {
				a.vc = v
			}
			a.Unlock()
			a.avisar()
		}
	})
	a.Lock()
	c := a.cat
	a.Unlock()
	buscarParches(c)
	c.Buscar(20*time.Second, func(id, data string) { a.anadir(id, data, false) })
	g.Wait()
	a.Lock()
	a.buscando = false
	a.Unlock()
	a.avisar()
}

func (a *app) motor(id string) (*nucleo.Motor, error) {
	a.Lock()
	defer a.Unlock()
	j := a.cat.Juego(id)
	if j == nil || len(a.rutas[id]) == 0 {
		return nil, nucleo.Aviso{Texto: "Primero dime dónde está el juego."}
	}
	if len(j.Versiones) > 0 {
		j = j.Con(j.Elegir(elegida(j, a.ajustes.Versiones[id], a.rutas[id])))
	}
	return &nucleo.Motor{Juego: j, Data: a.rutas[id][0], Elegidos: a.elegidos[id], Parche: func(ctx context.Context, p nucleo.Parche, av func(int64)) (string, error) {
		for i := range j.Archivos {
			if j.Archivos[i].Parche == p {
				return conseguir(ctx, &j.Archivos[i], av)
			}
		}
		return parche(ctx, p, av)
	}}, nil
}

func (a *app) progreso(paso string, pct int) {
	a.Lock()
	cambia := a.trabajo != nil && (a.trabajo.Paso != paso || a.trabajo.Pct != pct)
	if cambia {
		a.trabajo.Paso, a.trabajo.Pct = paso, pct
	}
	a.Unlock()
	if cambia {
		a.avisar()
	}
}

func hacer(ctx context.Context, m *nucleo.Motor, accion string) error {
	if accion == "restaurar" {
		return m.Restaurar(ctx)
	}
	return m.Instalar(ctx)
}

// empezar apunta el trabajo en marcha. Solo hay uno a la vez: si ya lo hay, ctx es nil.
func (a *app) empezar(t trabajo) (context.Context, func()) {
	ctx, para := context.WithCancel(context.Background())
	a.Lock()
	if a.trabajo != nil || a.fin {
		a.Unlock()
		para()
		return nil, nil
	}
	t.Paso = "Preparando"
	a.trabajo, a.para = &t, para
	a.Unlock()
	a.avisar()
	return ctx, func() {
		para()
		a.Lock()
		a.trabajo, a.para = nil, nil
		a.Unlock()
		a.avisar()
	}
}

func (a *app) trabajar(id, accion string, admin bool) resultado {
	m, err := a.motor(id)
	if err != nil {
		return resultado{Texto: nucleo.Explicar(err)}
	}
	ctx, fin := a.empezar(trabajo{ID: id, Accion: accion})
	if ctx == nil {
		return resultado{Texto: "Ya hay un trabajo en marcha."}
	}
	defer fin()
	m.Avance = a.progreso
	if admin && puedeElevar {
		return a.conPermiso(ctx, m, accion)
	}
	return contarDe(m, hacer(ctx, m, accion))
}

// elegirVersion guarda qué versión quiere la persona en un juego.
func (a *app) elegirVersion(id, que string) resultado {
	a.Lock()
	defer func() { a.Unlock(); a.avisar() }()
	j := a.cat.Juego(id)
	if a.trabajo != nil || j == nil || len(j.Versiones) == 0 || que != nucleo.Automatica && que != nucleo.ConPruebas && j.Elegir(que).Nombre != que {
		return resultado{Texto: "Ahora no puedo cambiar de versión."}
	}
	if que = elegida(j, que, nil); que == nucleo.Automatica {
		delete(a.ajustes.Versiones, id)
	} else {
		a.ajustes.Versiones[id] = que
	}
	a.ajustes.guardar() // si falla, vale hasta cerrar el launcher
	return resultado{Bien: true}
}

// parcheElegido mira de qué versión es un .xdelta elegido a mano y la deja elegida.
func (a *app) parcheElegido(id, f string) resultado {
	a.Lock()
	c := a.cat
	a.Unlock()
	h := reconocer(f, huellasDe(c))
	for i := range c.Juegos {
		j := &c.Juegos[i]
		for _, v := range j.Versiones {
			for _, x := range v.Todos() {
				if h == "" || h != x.Parche.SHA256 && h != x.AMano.SHA256 {
					continue
				}
				if j.ID != id {
					return resultado{Texto: "Ese parche es de otro juego: " + j.Nombre + "."}
				}
				r := a.elegirVersion(id, v.Nombre)
				if r.Bien {
					r.Texto = "Es la " + v.Nombre + "."
				}
				return r
			}
		}
	}
	return resultado{Texto: "No reconozco ese parche: no es de ninguna versión publicada o está dañado. No lo uso, porque podría estropear el juego."}
}

// actualizar cambia el propio launcher por el nuevo.
func (a *app) actualizar() resultado {
	a.Lock()
	n := a.nueva
	a.Unlock()
	mal := resultado{Texto: "Ahora no puedo actualizar el launcher."}
	if n == nil {
		return mal
	}
	ctx, fin := a.empezar(trabajo{Accion: "launcher"})
	if ctx == nil {
		return mal
	}
	defer fin()
	switch n.modo(yo) {
	case solo:
		u, err := ponerNuevo(ctx, n, yo, a.progreso)
		if err == nil {
			a.Lock()
			a.fin = true
			a.Unlock()
			return resultado{Bien: true, Ir: u}
		}
		var av nucleo.Aviso
		switch {
		case errors.As(err, &av):
			return resultado{Texto: av.Texto}
		case errors.Is(err, context.Canceled):
			return resultado{Texto: "Cancelado. Sigues con el launcher que tenías."}
		}
		return resultado{Texto: "No puedo cambiar el launcher en la carpeta donde está. Descárgalo desde su página y ponlo en lugar de este."}
	case winget:
		if err := dejarAWinget(yo); err != nil {
			return resultado{Texto: "No he podido llamar a winget. Cierra el launcher y escribe en una terminal: " + strings.Join(ordenWinget[:5], " ")}
		}
		a.Lock()
		a.fin = true
		a.Unlock()
		return resultado{Bien: true}
	}
	return resultado{Texto: "Descárgalo desde su página y ponlo en lugar de este."}
}

// visualCpp instala Visual C++ o, si se le dice, deja de avisar de esa versión.
func (a *app) visualCpp(callar bool) resultado {
	a.Lock()
	v := a.vc
	if v != nil && callar && v.Tienes != "" {
		a.ajustes.SinVC, a.vc = v.Nueva, nil
		a.ajustes.guardar()
		a.Unlock()
		a.avisar()
		return resultado{Bien: true}
	}
	a.Unlock()
	mal := resultado{Texto: "Ahora no puedo instalar Visual C++."}
	if v == nil || callar {
		return mal
	}
	ctx, fin := a.empezar(trabajo{Accion: "vc"})
	if ctx == nil {
		return mal
	}
	defer fin()
	err := ponerVC(ctx, v, a.progreso)
	var av nucleo.Aviso
	switch {
	case errors.As(err, &av):
		return resultado{Texto: av.Texto}
	case errors.Is(err, context.Canceled):
		return resultado{Texto: "Cancelado. No he instalado nada."}
	case err != nil && !errors.Is(err, errReiniciar):
		return resultado{Texto: "No he podido abrir el instalador de Microsoft. Prueba con el de su página."}
	}
	a.Lock()
	a.vc = nil
	a.Unlock()
	if err != nil {
		return resultado{Bien: true, Texto: "Ya está. Reinicia Windows antes de abrir Vita3K."}
	}
	return resultado{Bien: true, Texto: "Ya está. Vita3K ya tiene lo que necesita."}
}

func contarDe(m *nucleo.Motor, err error) resultado {
	r := contar(err)
	if r.Bien {
		r.Texto = m.Nota
	}
	return r
}

func contar(err error) resultado {
	if err == nil {
		return resultado{Bien: true}
	}
	r := resultado{Texto: nucleo.Explicar(err)}
	if errors.Is(err, fs.ErrPermission) {
		if puedeElevar {
			r.Admin = true
			r.Texto = "Esa carpeta está protegida por Windows. Puedo seguir si me das permiso de administrador."
		} else {
			r.Texto = "Tu usuario no puede escribir en la carpeta del juego. Cambia los permisos de esa carpeta o mueve el juego a una tuya, y prueba otra vez."
		}
	}
	return r
}

// ---- página -----------------------------------------------------------------

func (a *app) servir() (string, error) {
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return "", err
	}
	a.host = l.Addr().String()
	m := http.NewServeMux()
	m.HandleFunc("GET /{$}", a.archivo("index.html"))
	m.HandleFunc("GET /estilo.css", a.archivo("estilo.css"))
	m.HandleFunc("GET /interfaz.js", a.archivo("interfaz.js"))
	m.HandleFunc("GET /motor.js", a.archivo("motor-app.js"))
	m.HandleFunc("GET /licencias.txt", a.archivo("licencias.txt"))
	m.HandleFunc("GET /eventos", a.eventos)
	m.HandleFunc("POST /hacer", func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		if ac := q.Get("accion"); ac == "instalar" || ac == "restaurar" {
			responder(w, a.trabajar(q.Get("id"), ac, q.Get("admin") == "1"))
		}
	})
	m.HandleFunc("POST /version", func(w http.ResponseWriter, r *http.Request) {
		responder(w, a.elegirVersion(r.URL.Query().Get("id"), r.URL.Query().Get("que")))
	})
	m.HandleFunc("POST /parche", func(w http.ResponseWriter, r *http.Request) {
		responder(w, a.parcheElegido(r.URL.Query().Get("id"), r.URL.Query().Get("dir")))
	})
	m.HandleFunc("POST /actualizar", func(w http.ResponseWriter, _ *http.Request) { responder(w, a.actualizar()) })
	m.HandleFunc("POST /vc", func(w http.ResponseWriter, r *http.Request) {
		responder(w, a.visualCpp(r.URL.Query().Get("callar") == "1"))
	})
	m.HandleFunc("POST /cancelar", func(w http.ResponseWriter, _ *http.Request) {
		a.Lock()
		if a.para != nil {
			a.para()
		}
		a.Unlock()
		responder(w, resultado{Bien: true})
	})
	m.HandleFunc("POST /listar", func(w http.ResponseWriter, r *http.Request) {
		responder(w, a.listar(r.URL.Query().Get("dir"), r.URL.Query().Get("id"), r.URL.Query().Get("parches") == "1"))
	})
	m.HandleFunc("POST /carpeta", func(w http.ResponseWriter, r *http.Request) { responder(w, a.carpeta(r.URL.Query().Get("dir"))) })
	m.HandleFunc("POST /original", func(w http.ResponseWriter, r *http.Request) {
		responder(w, a.original(r.URL.Query().Get("id"), r.URL.Query().Get("dir")))
	})
	m.HandleFunc("POST /encargo", a.darEncargo)
	m.HandleFunc("POST /encargo/avance", a.avanceEncargo)
	base := "/" + a.clave
	todo := http.StripPrefix(base, m)
	go http.Serve(l, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Ninguna otra web puede hablar con el launcher: hace falta la clave,
		// la dirección exacta y, para actuar, una cabecera propia.
		if r.Host != a.host || !strings.HasPrefix(r.URL.Path, base+"/") || r.Method != "GET" && r.Header.Get("X-DL") != "1" {
			http.Error(w, "no", http.StatusForbidden)
			return
		}
		h := w.Header()
		h.Set("Content-Security-Policy", "default-src 'none'; script-src 'self'; style-src 'self'; connect-src 'self'; img-src 'self' data:; base-uri 'none'; form-action 'none'; frame-ancestors 'none'")
		h.Set("Referrer-Policy", "no-referrer")
		h.Set("X-Content-Type-Options", "nosniff")
		h.Set("Cache-Control", "no-store")
		todo.ServeHTTP(w, r)
	}))
	return "http://" + a.host + base + "/", nil
}

func responder(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(v)
}

func (a *app) archivo(n string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		b, err := fs.ReadFile(a.pagina, n)
		if err != nil {
			http.NotFound(w, r)
			return
		}
		tipos := map[string]string{".html": "text/html", ".css": "text/css", ".js": "text/javascript", ".txt": "text/plain"}
		w.Header().Set("Content-Type", tipos[filepath.Ext(n)]+"; charset=utf-8")
		w.Write(b)
	}
}

func (a *app) eventos(w http.ResponseWriter, r *http.Request) {
	c := make(chan struct{}, 1)
	c <- struct{}{}
	a.Lock()
	a.oyentes[c] = true
	a.Unlock()
	defer func() {
		a.Lock()
		delete(a.oyentes, c)
		a.alguien = time.Now()
		a.Unlock()
	}()
	w.Header().Set("Content-Type", "text/event-stream")
	f := w.(http.Flusher)
	for {
		select {
		case <-r.Context().Done():
			return
		case <-c:
		case <-time.After(15 * time.Second):
		}
		b, _ := json.Marshal(a.vista())
		if _, err := fmt.Fprintf(w, "data: %s\n\n", b); err != nil {
			return
		}
		f.Flush()
	}
}

// esperar termina el programa cuando ya no queda ninguna página abierta.
func (a *app) esperar(primera time.Duration) {
	limite, relevo := primera, 0
	for {
		time.Sleep(time.Second)
		a.Lock()
		if len(a.oyentes) > 0 {
			limite = 8 * time.Second
			a.alguien = time.Now()
		}
		fin := a.trabajo == nil && time.Since(a.alguien) > limite
		if a.fin { // otro launcher ocupa su lugar: da tiempo a que la página lo sepa y termina
			if relevo++; relevo > 3 {
				fin = true
			}
		}
		a.Unlock()
		if fin {
			return
		}
	}
}

// ---- elegir carpeta u original ----------------------------------------------

type lista struct {
	Dir      string   `json:"dir"`
	Padre    string   `json:"padre"`
	Carpetas []string `json:"carpetas"`
	Archivos []string `json:"archivos"` // originales posibles, al elegir uno
	Sitios   []string `json:"sitios"`
	Texto    string   `json:"texto,omitempty"`
}

func (a *app) listar(dir, id string, parches bool) lista {
	casa, _ := os.UserHomeDir()
	if dir == "" {
		dir = casa
	}
	l := lista{Dir: filepath.Clean(dir), Sitios: append([]string{casa}, nucleo.Unidades()...)}
	if p := filepath.Dir(l.Dir); p != l.Dir {
		l.Padre = p
	}
	d, err := os.ReadDir(l.Dir)
	if err != nil {
		l.Texto = "No puedo abrir esa carpeta."
	}
	a.Lock()
	j := a.cat.Juego(id)
	a.Unlock()
	for _, x := range d {
		f := filepath.Join(l.Dir, x.Name())
		i, err := os.Stat(f)
		if err != nil {
			continue
		}
		if i.IsDir() {
			if !strings.HasPrefix(x.Name(), "$") {
				l.Carpetas = append(l.Carpetas, x.Name())
			}
		} else if parches {
			if strings.EqualFold(filepath.Ext(x.Name()), extParche) {
				l.Archivos = append(l.Archivos, x.Name())
			}
		} else if j != nil {
			for _, y := range j.Archivos {
				if !y.Suelto && i.Size() == y.Original.Bytes {
					l.Archivos = append(l.Archivos, x.Name())
					break
				}
			}
		}
	}
	sort.Slice(l.Carpetas, func(i, k int) bool { return strings.ToLower(l.Carpetas[i]) < strings.ToLower(l.Carpetas[k]) })
	return l
}

func (a *app) carpeta(dir string) resultado {
	a.Lock()
	c := a.cat
	a.Unlock()
	r := c.DesdeCarpeta(dir)
	if len(r) == 0 {
		return resultado{Texto: "Ahí no hay ningún juego de la saga. Elige la carpeta de datos de Vita3K, la que tiene dentro «ux0»."}
	}
	for id, d := range r {
		a.anadir(id, d, true)
	}
	return resultado{Bien: true}
}

func (a *app) original(id, f string) resultado {
	a.Lock()
	a.elegidos[id] = append([]string{f}, a.elegidos[id]...)
	a.Unlock()
	return a.trabajar(id, "instalar", false)
}
