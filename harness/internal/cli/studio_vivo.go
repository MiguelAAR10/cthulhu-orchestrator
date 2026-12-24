package cli

import (
	"bytes"
	"context"
	_ "embed"
	"errors"
	"flag"
	"fmt"
	"html/template"
	"io"
	"net"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"strconv"
	"sync"
	"syscall"
	"time"

	"orq/internal/app"
	"orq/internal/identidad"
)

const usoStudio = `  orq2 studio [--puerto N]                                       misiones en vivo, solo en 127.0.0.1
`

//go:embed studio_misiones.html.tmpl
var misionesPage string
var misionesTemplate = template.Must(template.Must(studioTemplate.Clone()).New("misiones").Parse(misionesPage))

func runStudioVivo(args []string, out, errs io.Writer) int {
	fallo := func(err error) int {
		fmt.Fprintln(errs, identidad.Comando()+" studio:", err)
		return 1
	}
	fs := flag.NewFlagSet("studio", flag.ContinueOnError)
	fs.SetOutput(errs)
	puerto := fs.Int("puerto", 13150, "puerto local")
	if err := fs.Parse(args); err != nil || fs.NArg() != 0 || *puerto < 0 || *puerto > 65535 {
		fmt.Fprint(errs, usoStudio)
		return 2
	}
	s, err := app.AbrirEncargosDe("")
	if err != nil {
		return fallo(err)
	}
	ln, err := net.Listen("tcp4", net.JoinHostPort("127.0.0.1", strconv.Itoa(*puerto)))
	if err != nil {
		return fallo(fmt.Errorf("%w. Prueba otro con --puerto N", err))
	}
	dir, err := os.Getwd()
	if err != nil {
		return fallo(err)
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	srv := &http.Server{Handler: studioHandler(s, filepath.Base(dir), ln.Addr().String()), ReadHeaderTimeout: 5 * time.Second, IdleTimeout: time.Minute}
	go func() {
		<-ctx.Done()
		cierre, cancel := context.WithTimeout(context.Background(), 3*time.Second)
		defer cancel()
		_ = srv.Shutdown(cierre)
	}()
	fmt.Fprintf(out, "Studio en http://%s · solo lectura · Ctrl+C para cerrar\n", ln.Addr())
	if err := srv.Serve(ln); !errors.Is(err, http.ErrServerClosed) {
		return fallo(err)
	}
	return 0
}

// studioHandler solo lee. Exige el nombre local para que otra web no pueda llegar por DNS.
func studioHandler(s app.Encargos, nombre, addr string) http.Handler {
	_, puerto, _ := net.SplitHostPort(addr)
	var turno sync.Mutex // una lectura a la vez: muchas pestañas no cargan la máquina
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Host != "127.0.0.1:"+puerto && r.Host != "localhost:"+puerto {
			http.Error(w, "solo desde esta máquina", http.StatusForbidden)
			return
		}
		if r.Method != http.MethodGet && r.Method != http.MethodHead {
			http.Error(w, "Studio es de solo lectura", http.StatusMethodNotAllowed)
			return
		}
		turno.Lock()
		defer turno.Unlock()
		var page, errs bytes.Buffer
		switch r.URL.Path {
		case "/":
			v := struct {
				Nombre, Hora, Error string
				Misiones            []app.MisionStudio
				Esperan, Omitidas   int
			}{Nombre: nombre, Hora: time.Now().Format("15:04:05")}
			var err error
			if v.Misiones, v.Omitidas, err = s.Studio(); err != nil {
				v.Error = err.Error()
			}
			for _, m := range v.Misiones {
				if m.TuTurno {
					v.Esperan++
				}
			}
			if err := misionesTemplate.Execute(&page, v); err != nil {
				http.Error(w, err.Error(), http.StatusInternalServerError)
				return
			}
		case "/producto":
			if runStudio(nil, &page, &errs) != 0 {
				http.Error(w, errs.String(), http.StatusServiceUnavailable)
				return
			}
		default:
			http.NotFound(w, r)
			return
		}
		h := w.Header()
		h.Set("Content-Type", "text/html; charset=utf-8")
		h.Set("Content-Security-Policy", "default-src 'none'; style-src 'unsafe-inline'; base-uri 'none'; form-action 'none'; frame-ancestors 'none'")
		h.Set("X-Content-Type-Options", "nosniff")
		h.Set("Referrer-Policy", "no-referrer")
		h.Set("Cache-Control", "no-store")
		_, _ = w.Write(page.Bytes())
	})
}
