package cli

import (
	"bytes"
	"cmp"
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"time"

	"orq/internal/app"
	"orq/internal/identidad"
)

// consultaStudio es lo que recibe quien prepara un dato. Con un proyecto elegido, ya se está
// dentro de su carpeta y Encargos es el suyo.
type consultaStudio struct {
	Ctx      context.Context
	Pagina   *paginaStudio
	Encargos app.Encargos
	Resto    []string // lo que sigue al nombre en la ruta: ficha/ID/negocio da [ID negocio]
}

// Proyecto es el elegido; vacío si se miran todos.
func (c consultaStudio) Proyecto() proyectoStudio { return c.Pagina.Sel }

// datoStudio es una lectura con nombre. Cada una vive en su archivo y se apunta desde su init:
//
//	func init() {
//		apuntarDato(datoStudio{Nombre: "mapa", Que: "mapa del producto", UnProyecto: true, Leer: leerMapa})
//	}
//
// Sale por /api/NOMBRE y por «studio datos NOMBRE». Solo lee.
type datoStudio struct {
	Nombre, Que string
	UnProyecto  bool // no se puede responder mezclando proyectos
	Leer        func(consultaStudio) (any, error)
}

var datosStudio = map[string]datoStudio{}

var nombreDato = regexp.MustCompile(`^[a-z][a-z-]{0,30}$`)

func apuntarDato(d datoStudio) {
	if _, hay := datosStudio[d.Nombre]; hay || !nombreDato.MatchString(d.Nombre) || d.Leer == nil {
		panic("dato de Studio repetido o mal puesto: " + d.Nombre)
	}
	datosStudio[d.Nombre] = d
}

// rutaStudio es una vista de la navegación aprobada. Su dato puede no existir todavía.
type rutaStudio struct {
	Grupo   string   `json:"grupo"`
	Ancla   string   `json:"ancla"`
	Nombre  string   `json:"nombre"`
	Dato    string   `json:"dato"`
	Dentro  []string `json:"dentro,omitempty"` // segundo nivel: ancla/NIVEL
	Lista   bool     `json:"lista"`            // hay quien responda su dato
	Porque  string   `json:"porque,omitempty"`
	Enlazar string   `json:"api"`
}

// Las seis vistas de un ticket, por orden.
var vistasFicha = []string{"negocio", "arquitectura", "ejecucion", "entrega", "validar", "historia"}

var rutasStudio = []rutaStudio{
	{Grupo: "producto", Ancla: "atlas", Nombre: "Producto", Dato: "producto", Dentro: []string{"contexto", "contenedores", "componentes"}},
	{Grupo: "producto", Ancla: "map", Nombre: "Mapa", Dato: "mapa"},
	{Grupo: "producto", Ancla: "board", Nombre: "Tablero", Dato: "tablero"},
	{Grupo: "producto", Ancla: "time", Nombre: "Evolución", Dato: "evolucion"},
	{Grupo: "ejecucion", Ancla: "team", Nombre: "Ejecución", Dato: "equipo"},
	{Grupo: "ejecucion", Ancla: "answers", Nombre: "Respuestas", Dato: "respuestas"},
	{Grupo: "taller", Ancla: "integraciones", Nombre: "Integraciones", Dato: "integraciones"},
	{Grupo: "taller", Ancla: "skills", Nombre: "Skills", Dato: "skills"},
	{Grupo: "ticket", Ancla: "ID", Nombre: "Ticket", Dato: "ficha", Dentro: vistasFicha},
}

func init() {
	apuntarDato(datoStudio{Nombre: "rutas", Que: "la navegación, y qué vistas tienen ya datos", Leer: func(consultaStudio) (any, error) {
		out := slices.Clone(rutasStudio)
		for i := range out {
			r := &out[i]
			_, r.Lista = datosStudio[r.Dato]
			r.Enlazar = "/api/" + r.Dato
			if !r.Lista {
				r.Porque = "Nadie prepara todavía este dato."
			}
		}
		return out, nil
	}})
	apuntarDato(datoStudio{Nombre: "proyectos", Que: "los proyectos y cuánto espera en cada uno", Leer: leerProyectosAPI})
	apuntarDato(datoStudio{Nombre: "estado", Que: "la revisión de lo que hay, para no releer sin cambios", Leer: func(c consultaStudio) (any, error) {
		rev, err := revisionStudio(c.Pagina, time.Now())
		return map[string]string{"revision": rev}, err
	}})
}

type proyectoAPI struct {
	ID         string `json:"id"`
	Nombre     string `json:"nombre"`
	Proposito  string `json:"proposito,omitempty"`
	DadoDeAlta bool   `json:"dado_de_alta"`
	Ejemplo    bool   `json:"ejemplo"`
	Elegido    bool   `json:"elegido"`
	// Sin número: no se pudo leer. Nunca es un cero.
	Decisiones *int   `json:"decisiones"`
	Frentes    *int   `json:"frentes"`
	Backlog    *int   `json:"backlog"`
	Fallo      string `json:"fallo,omitempty"`
}

func leerProyectosAPI(c consultaStudio) (any, error) {
	p := *c.Pagina // copia: la lista sale entera aunque haya uno elegido
	p.Proyectos, p.Sel = slices.Clone(c.Pagina.Proyectos), proyectoStudio{}
	ms := p.misiones()
	out := []proyectoAPI{}
	for _, x := range p.Proyectos {
		a := proyectoAPI{ID: x.ID, Nombre: x.Nombre, Proposito: x.Proposito, DadoDeAlta: x.Registrado, Ejemplo: x.Ejemplo, Elegido: x.ID == c.Pagina.Sel.ID, Fallo: x.Fallo}
		if x.Fallo == "" {
			var suyas []app.MisionStudio
			for _, m := range ms {
				if m.DeProyecto == x.ID {
					suyas = append(suyas, m)
				}
			}
			r := recontar(nil, suyas)
			a.Decisiones, a.Frentes, a.Backlog = &r.Pendientes, &r.Frentes, &r.Backlog
		}
		out = append(out, a)
	}
	return out, nil
}

// revisionStudio cambia cuando cambia un diario, una tarjeta o la rama. Un motor que muere no
// escribe nada: por eso también cambia cada medio minuto. No abre ningún archivo.
func revisionStudio(p *paginaStudio, ahora time.Time) (string, error) {
	h := sha256.New()
	fmt.Fprintln(h, p.Sel.ID, ahora.Unix()/30)
	for _, x := range p.Proyectos {
		if p.Sel.ID != "" && !x.Elegido {
			continue
		}
		fmt.Fprintln(h, x.ID, x.Ruta)
		for _, patron := range []string{".git/HEAD", ".git/logs/HEAD", ".orq/diario.jsonl", ".orq/encargos/*/diario.jsonl", ".orq/encargos/*/propuesta.json"} {
			rutas, err := filepath.Glob(filepath.Join(literalGlob(x.Ruta), patron))
			if err != nil {
				return "", err
			}
			for _, r := range rutas {
				if i, err := os.Lstat(r); err == nil {
					fmt.Fprintln(h, r, i.Size(), i.ModTime().UnixNano())
				}
			}
		}
	}
	return fmt.Sprintf("%x", h.Sum(nil)[:12]), nil
}

// literalGlob evita que una carpeta con corchetes o asteriscos se lea como un patrón.
func literalGlob(ruta string) string {
	return strings.NewReplacer(`\`, `\\`, `*`, `\*`, `?`, `\?`, `[`, `\[`).Replace(ruta)
}

var errSinDato = errors.New("ese dato no existe")

// sobreStudio envuelve toda respuesta: de quién es, de cuándo y si falló. Datos nulos con Fallo
// quiere decir «desconocido», no «vacío».
type sobreStudio struct {
	Dato     string `json:"dato"`
	Proyecto string `json:"proyecto,omitempty"`
	Ejemplo  bool   `json:"ejemplo,omitempty"`
	Datos    any    `json:"datos"`
	Fallo    string `json:"fallo,omitempty"`
}

// responder lee un dato. Quien llama tiene el turno: leer un proyecto cambia de carpeta.
func (p *paginaStudio) responder(ctx context.Context, ruta string) (sobreStudio, error) {
	partes := strings.Split(strings.Trim(ruta, "/"), "/")
	d, hay := datosStudio[partes[0]]
	s := sobreStudio{Dato: partes[0], Proyecto: p.Sel.ID, Ejemplo: p.Sel.Ejemplo}
	if !hay {
		return s, errSinDato
	}
	c := consultaStudio{Ctx: ctx, Pagina: p, Resto: partes[1:]}
	if d.UnProyecto && p.Sel.ID == "" {
		s.Fallo = "Elige un proyecto: este dato no mezcla varios."
		return s, nil
	}
	if d.UnProyecto {
		e, err := p.Sel.abrir()
		if err != nil {
			s.Fallo = err.Error()
			return s, nil
		}
		c.Encargos = e
	}
	datos, err := d.Leer(c)
	if errors.Is(err, os.ErrNotExist) {
		return s, errSinDato
	}
	if err != nil {
		s.Fallo = err.Error()
		return s, nil
	}
	s.Datos = datos
	return s, nil
}

// servirDato contesta /api/…. Sin cambios responde 304 y ningún cuerpo.
func (p *paginaStudio) servirDato(w http.ResponseWriter, r *http.Request, ruta string) {
	if nodo := r.URL.Query().Get("nodo"); nodo != "" && !strings.Contains(nodo, "/") { // /api/impacto?nodo=ID
		ruta = strings.TrimSuffix(ruta, "/") + "/" + nodo
	}
	s, err := p.responder(r.Context(), ruta)
	if err != nil {
		http.Error(w, err.Error(), http.StatusNotFound)
		return
	}
	raw, err := json.Marshal(s) // escapa <, > y &: tampoco es HTML si alguien lo abre a mano
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	h := w.Header()
	h.Set("Content-Type", "application/json; charset=utf-8")
	h.Set("Content-Security-Policy", "default-src 'none'; frame-ancestors 'none'")
	h.Set("Cache-Control", "no-cache")
	h.Set("ETag", fmt.Sprintf(`"%x"`, sha256.Sum256(raw)))
	http.ServeContent(w, r, "", time.Time{}, bytes.NewReader(raw))
}

// archivoEstudio da un archivo del estudio aprobado. Falso mientras no esté dentro del binario.
func archivoEstudio(ruta string) ([]byte, string, bool) {
	ruta = "studio_web/estudio/" + cmp.Or(ruta, "index.html")
	if !fs.ValidPath(ruta) {
		return nil, "", false
	}
	raw, err := studioWeb.ReadFile(ruta)
	return raw, filepath.Base(ruta), err == nil
}

const usoStudioDatos = `  studio datos [NOMBRE[/RESTO]] [PROYECTO]                       lo mismo que enseña Studio, en JSON
`

// runStudioDatos enseña un dato en la terminal, sin abrir ningún puerto.
func runStudioDatos(args []string, out, errs io.Writer) int {
	fallo := func(err error) int {
		fmt.Fprintln(errs, identidad.Comando()+" studio datos:", err)
		return 1
	}
	if len(args) > 2 || slices.ContainsFunc(args, func(a string) bool { return strings.HasPrefix(a, "-") }) {
		fmt.Fprint(errs, usoStudioDatos)
		return 2
	}
	if len(args) == 0 {
		for _, n := range slices.Sorted(func(yield func(string) bool) {
			for n := range datosStudio {
				if !yield(n) {
					return
				}
			}
		}) {
			fmt.Fprintf(out, "%-15s %s\n", n, datosStudio[n].Que)
		}
		return 0
	}
	id := ""
	if len(args) == 2 {
		id = args[1]
	}
	dir, err := os.Getwd()
	if err != nil {
		return fallo(err)
	}
	e, _ := app.AbrirEncargosDe("") // fuera de un proyecto valen los dados de alta
	var p paginaStudio
	if !p.elegir(e, filepath.Base(dir), id) {
		return fallo(errors.New("no hay ningún proyecto con ese ID"))
	}
	s, err := p.responder(context.Background(), args[0])
	if err != nil {
		return fallo(err)
	}
	enc := json.NewEncoder(out)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", "  ")
	if err := enc.Encode(s); err != nil {
		return fallo(err)
	}
	if s.Fallo != "" {
		return 1
	}
	return 0
}
