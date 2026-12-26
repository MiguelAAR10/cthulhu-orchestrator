package cli

import (
	"bytes"
	"context"
	"crypto/sha256"
	_ "embed"
	"errors"
	"flag"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"time"

	"orq/internal/app"
	"orq/internal/identidad"
	"orq/internal/proyectos"
	"orq/internal/state"
)

const usoStudio = `  orq2 studio [--puerto N]                                       misiones en vivo, solo en 127.0.0.1
  orq2 studio enlace [--puerto N]                                el enlace con llave del Studio que ya corre
`

//go:embed studio_misiones.html.tmpl
var misionesPage string

func runStudioVivo(args []string, out, errs io.Writer) int {
	fallo := func(err error) int {
		fmt.Fprintln(errs, identidad.Comando()+" studio:", err)
		return 1
	}
	if len(args) > 0 && args[0] == "datos" {
		return runStudioDatos(args[1:], out, errs)
	}
	if len(args) > 0 && args[0] == "enlace" {
		return runStudioEnlace(args[1:], out, errs)
	}
	fs := flag.NewFlagSet("studio", flag.ContinueOnError)
	fs.SetOutput(errs)
	puerto := fs.Int("puerto", puertoStudio, "puerto local")
	if err := fs.Parse(args); err != nil || fs.NArg() != 0 || *puerto < 0 || *puerto > 65535 {
		fmt.Fprint(errs, usoStudio+usoStudioDatos)
		return 2
	}
	s, err := app.AbrirEncargosDe("")
	if err != nil { // fuera de un proyecto aún se pueden ver los registrados
		if ps, e := proyectos.Listar(); e != nil || len(ps) == 0 {
			return fallo(err)
		}
	}
	ln, err := escucharStudio(*puerto)
	if err != nil {
		return fallo(fmt.Errorf("%w. Prueba otro con --puerto N", err))
	}
	dir, err := os.Getwd()
	if err != nil {
		return fallo(err)
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	atena := nuevoEnvioAtena()
	if err := guardarEnlaceStudio(ln.Addr().String(), atena.enlace(ln.Addr().String())); err != nil {
		ln.Close()
		return fallo(fmt.Errorf("no se pudo guardar el enlace: %w", err))
	}
	srv := &http.Server{Handler: studioHandlerCon(s, filepath.Base(dir), ln.Addr().String(), atena), ReadHeaderTimeout: 5 * time.Second, IdleTimeout: time.Minute}
	go func() {
		<-ctx.Done()
		cierre, cancel := context.WithTimeout(context.Background(), 3*time.Second)
		defer cancel()
		_ = srv.Shutdown(cierre)
	}()
	fmt.Fprintf(out, "Studio en %s · solo lee; escribe a Atena solo cuando pulsas Enviar · Ctrl+C para cerrar\n", atena.enlace(ln.Addr().String()))
	if app.EsEjemplo(s.Raiz()) {
		fmt.Fprintf(out, "%s: ábrelos en http://%s/estudio/?p=%s#llave=%s\n", app.RotuloEjemplo, ln.Addr(), aqui, atena.token)
	}
	if err := srv.Serve(ln); !errors.Is(err, http.ErrServerClosed) {
		return fallo(err)
	}
	return 0
}

// escucharStudio abre el puerto solo en 127.0.0.1: el Studio, y su envío a Atena, no se ven desde
// fuera de esta máquina.
func escucharStudio(puerto int) (net.Listener, error) {
	return net.Listen("tcp4", net.JoinHostPort("127.0.0.1", strconv.Itoa(puerto)))
}

// studioHandler solo lee. Exige el nombre local para que otra web no pueda llegar por DNS.
func studioHandler(s app.Encargos, nombre, addr string) http.Handler {
	return studioHandlerCon(s, nombre, addr, nuevoEnvioAtena())
}

func studioHandlerCon(s app.Encargos, nombre, addr string, atena *envioAtena) http.Handler {
	_, puerto, _ := net.SplitHostPort(addr)
	planos := &planosStudio{}
	var turno sync.Mutex // una lectura a la vez: muchas pestañas no cargan la máquina
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Host != "127.0.0.1:"+puerto && r.Host != "localhost:"+puerto {
			http.Error(w, "solo desde esta máquina", http.StatusForbidden)
			return
		}
		if r.URL.Path == rutaEnvioAtena { // la única escritura: con token, Origin y JSON
			atena.servir(w, r, func() (string, error) {
				turno.Lock()
				defer turno.Unlock()
				v := paginaStudio{Nombre: nombre}
				if !v.elegir(s, nombre, r.URL.Query().Get("p")) || v.Sel.ID == "" || v.Sel.Ruta == "" {
					return "", errors.New("elige un proyecto: el mensaje va a la Atena de uno")
				}
				return v.Sel.Ruta, nil
			})
			return
		}
		if r.Method != http.MethodGet && r.Method != http.MethodHead {
			http.Error(w, "Studio es de solo lectura", http.StatusMethodNotAllowed)
			return
		}
		h := w.Header()
		h.Set("X-Content-Type-Options", "nosniff")
		h.Set("Referrer-Policy", "no-referrer")
		csp := "default-src 'none'; style-src 'self'; script-src 'self'; img-src 'self'; font-src 'self'; connect-src 'self'"
		if archivo, ok := strings.CutPrefix(r.URL.Path, "/web/"); ok {
			raw, err := studioWeb.ReadFile("studio_web/" + archivo)
			if err != nil {
				http.NotFound(w, r)
				return
			}
			h.Set("Cache-Control", "no-cache")
			h.Set("ETag", fmt.Sprintf(`"%x"`, sha256.Sum256(raw)))
			http.ServeContent(w, r, archivo, time.Time{}, bytes.NewReader(raw))
			return
		}
		if r.URL.Path == "/" || r.URL.Path == "/estudio" { // la portada; la Sala de antes sigue en /sala
			http.Redirect(w, r, enlace("/estudio/", "p", r.URL.Query().Get("p")), http.StatusFound)
			return
		}
		if archivo, ok := strings.CutPrefix(r.URL.Path, "/estudio/"); ok {
			raw, nombre, ok := archivoEstudio(archivo)
			if !ok {
				http.NotFound(w, r)
				return
			}
			h.Set("Content-Security-Policy", csp+"; base-uri 'none'; form-action 'none'; frame-ancestors 'none'")
			h.Set("Cache-Control", "no-cache")
			h.Set("ETag", fmt.Sprintf(`"%x"`, sha256.Sum256(raw)))
			http.ServeContent(w, r, nombre, time.Time{}, bytes.NewReader(raw))
			return
		}
		turno.Lock()
		defer turno.Unlock()
		var page, errs bytes.Buffer
		v := paginaStudio{Nombre: nombre, Titulo: nombre, Hora: time.Now().Format("15:04:05"), Cada: 4}
		v.puerto, _ = strconv.Atoi(puerto)
		if !v.elegir(s, nombre, r.URL.Query().Get("p")) {
			http.NotFound(w, r)
			return
		}
		if dato, ok := strings.CutPrefix(r.URL.Path, "/api/"); ok {
			v.servirDato(w, r, dato)
			return
		}
		id, esMision := strings.CutPrefix(r.URL.Path, "/mision/")
		if r.URL.Path != "/sala" && r.URL.Path != "/producto" {
			v.contarPendientes()
		}
		switch {
		case r.URL.Path == "/sala":
			v.Vista = "misiones"
			ms := v.misiones()
			v.repartir(ms)
			v.recuentoStudio = recontar(v.Proyectos, ms)
			v.leerSalas(r.Context(), ms)
		case esMision:
			v.Vista = "mision"
			if !v.mision(id) {
				http.NotFound(w, r)
				return
			}
		case r.URL.Path == "/agentes":
			v.Vista, v.Titulo = "agentes", "Agentes"
			v.leerAgentes(r.Context())
		case r.URL.Path == "/hoy":
			if err := v.pintarHoy(r.Context(), &page, planos); err != nil {
				http.Error(w, err.Error(), http.StatusInternalServerError)
				return
			}
		case r.URL.Path == "/historia":
			v.Vista, v.Titulo, v.Cada = "historia", "Historia", 10
			v.leerHistoria(r.URL.Query().Get("ver"))
		case r.URL.Path == "/conocimiento":
			v.Vista, v.Titulo, v.Cada = "conocimiento", "Producto", 20
			if v.uno() {
				v.Saber = leerSaber(time.Now().Format(time.DateOnly))
				v.Saber.Sitio = v.sitio("/producto")
			}
		case r.URL.Path == "/arquitectura":
			v.Vista, v.Titulo, v.Cada = "arquitectura", "Arquitectura", 60
			if v.uno() {
				v.Plano = planos.leer(r.Context(), v.Sel.Ruta, r.URL.Query().Get("c"))
			}
		case r.URL.Path == "/skills":
			v.Vista, v.Titulo, v.Cada = "skills", "Skills", 20
			v.leerSkills()
		case r.URL.Path == "/ayuda":
			v.Vista, v.Titulo, v.Cada = "ayuda", "Ayuda", 300
		case r.URL.Path == "/producto":
			csp = "default-src 'none'; style-src 'unsafe-inline'"
			if !v.uno() {
				http.Error(w, "elige un proyecto", http.StatusNotFound)
				return
			}
			if runStudio(nil, &page, &errs) != 0 {
				http.Error(w, errs.String(), http.StatusServiceUnavailable)
				return
			}
		default:
			http.NotFound(w, r)
			return
		}
		if v.Vista != "" {
			if err := pantallaTemplate.Execute(&page, v); err != nil {
				http.Error(w, err.Error(), http.StatusInternalServerError)
				return
			}
		}
		h.Set("Content-Type", "text/html; charset=utf-8")
		h.Set("Content-Security-Policy", csp+"; base-uri 'none'; form-action 'none'; frame-ancestors 'none'")
		h.Set("Cache-Control", "no-store")
		_, _ = w.Write(page.Bytes())
	})
}

// archivoEnlaceStudio guarda el enlace con llave de un puerto, en el estado del usuario: fuera del
// clon y de los perfiles que monta la caja del constructor (sandbox/builder.go).
func archivoEnlaceStudio(puerto string) string {
	return filepath.Join(state.Dir(), "studio", "enlace-"+puerto)
}

func guardarEnlaceStudio(addr, url string) error {
	_, puerto, err := net.SplitHostPort(addr)
	if err != nil {
		return err
	}
	ruta := archivoEnlaceStudio(puerto)
	if err := os.MkdirAll(filepath.Dir(ruta), 0o700); err != nil {
		return err
	}
	f, err := os.CreateTemp(filepath.Dir(ruta), "enlace-*.tmp") // 0600
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	if _, err = f.WriteString(url + "\n"); err == nil {
		err = f.Chmod(0o600)
	}
	if e := f.Close(); err == nil {
		err = e
	}
	if err != nil {
		return err
	}
	return os.Rename(f.Name(), ruta)
}

// runStudioEnlace imprime el enlace con llave del Studio que ya corre en ese puerto.
func runStudioEnlace(args []string, out, errs io.Writer) int {
	fs := flag.NewFlagSet("studio enlace", flag.ContinueOnError)
	fs.SetOutput(errs)
	puerto := fs.Int("puerto", puertoStudio, "puerto local")
	if err := fs.Parse(args); err != nil || fs.NArg() != 0 || *puerto <= 0 || *puerto > 65535 {
		fmt.Fprint(errs, usoStudio)
		return 2
	}
	ruta := archivoEnlaceStudio(strconv.Itoa(*puerto))
	info, err := os.Lstat(ruta)
	if err != nil {
		fmt.Fprintln(errs, identidad.Comando()+" studio enlace: no hay un Studio arrancado en el puerto", *puerto)
		return 1
	}
	if !info.Mode().IsRegular() || info.Mode().Perm()&0o077 != 0 {
		fmt.Fprintln(errs, identidad.Comando()+" studio enlace: el archivo del enlace no es privado; arranca el Studio otra vez")
		return 1
	}
	raw, err := readBoundedFile(ruta, 512)
	if err != nil {
		fmt.Fprintln(errs, identidad.Comando()+" studio enlace:", err)
		return 1
	}
	fmt.Fprintln(out, strings.TrimSpace(string(raw)))
	return 0
}
