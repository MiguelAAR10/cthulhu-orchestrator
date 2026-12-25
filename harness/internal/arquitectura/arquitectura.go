// Package arquitectura dibuja un proyecto desde lo confirmado en Git: componentes, relaciones y
// funciones con ruta y línea. Solo lee texto, nunca ejecuta código del proyecto. Lo que no analiza
// o recorta lo dice en Omitido.
package arquitectura

import (
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"path"
	"slices"
	"strconv"
	"strings"
	"unicode"

	"orq/internal/gitx"
)

type Funcion struct {
	Nombre, Ruta, Doc string
	Linea             int
}

type Componente struct {
	ID, Nombre, Capa, Proposito, Ruta string
	Archivos, Lineas                  int
	Funciones                         []Funcion
}

type Relacion struct{ De, A string }

type Mapa struct {
	Revision    string
	Componentes []Componente
	Relaciones  []Relacion
	Omitido     []string
}

const (
	maxArchivos    = 5000
	maxArchivo     = 512 << 10
	maxTotal       = 48 << 20
	maxComponentes = 200
	maxFunciones   = 15
)

type archivo struct {
	ruta, sha, texto string
}

// hallado es lo que un analizador saca de un archivo.
type hallado struct {
	proposito string
	entrada   bool // tiene main
	funciones []funcion
	imports   []string // como los escribe el lenguaje
}

type funcion struct {
	Funcion
	peso int
}

var ajenas = []string{"node_modules", "vendor", "third_party", "dist", ".next", "testdata", "__pycache__", ".venv", "venv"}

var otros = map[string]string{".rs": "Rust", ".java": "Java", ".kt": "Kotlin", ".rb": "Ruby", ".php": "PHP", ".c": "C", ".h": "C", ".cc": "C++", ".cpp": "C++", ".cs": "C#",
	".swift": "Swift", ".scala": "Scala", ".ex": "Elixir", ".dart": "Dart", ".sh": "Shell", ".sql": "SQL", ".vue": "Vue", ".svelte": "Svelte", ".lua": "Lua"}

func lenguaje(ruta string) string {
	switch ext := path.Ext(ruta); ext {
	case ".go":
		return "go"
	case ".py":
		return "py"
	case ".js", ".jsx", ".mjs", ".cjs", ".ts", ".tsx", ".mts", ".cts":
		return "js"
	default:
		return otros[ext]
	}
}

func esPrueba(ruta string) bool {
	b := path.Base(ruta)
	return strings.HasSuffix(b, "_test.go") || strings.HasPrefix(b, "test_") || strings.HasSuffix(b, "_test.py") || strings.Contains(b, ".test.") || strings.Contains(b, ".spec.") ||
		slices.ContainsFunc(strings.Split(path.Dir(ruta), "/"), func(p string) bool { return p == "tests" || p == "__tests__" })
}

// Leer analiza el último commit de la rama actual. Lo que no está confirmado no aparece.
func Leer(ctx context.Context, raiz string) (Mapa, error) {
	m := Mapa{Componentes: []Componente{}, Relaciones: []Relacion{}, Omitido: []string{}}
	top, err := gitx.Principal(ctx, raiz, "rev-parse", "--show-toplevel")
	if err != nil {
		return m, fmt.Errorf("no es un proyecto de Git: %w", err)
	}
	if m.Revision, err = gitx.Principal(ctx, top, "rev-parse", "--verify", "HEAD^{commit}"); err != nil {
		return m, fmt.Errorf("el proyecto no tiene commits: %w", err)
	}
	omitir := &cuenta{}
	archivos, err := leerArchivos(ctx, top, m.Revision, omitir)
	if err != nil {
		return m, err
	}

	r := resolvedor{archivos: map[string]bool{}, carpetas: map[string]bool{}, modulos: map[string]string{}, paquetes: map[string]string{}}
	propositos := map[string]string{}
	for _, a := range archivos {
		dir := path.Dir(a.ruta)
		switch path.Base(a.ruta) {
		case "go.mod":
			if mod := moduloGo(a.texto); mod != "" {
				r.modulos[mod] = dir
			}
			continue
		case "package.json":
			var p struct{ Name, Description string }
			if json.Unmarshal([]byte(a.texto), &p) == nil {
				if p.Name != "" {
					r.paquetes[p.Name] = dir
				}
				propositos[dir] = cmp.Or(limpio(p.Description), propositos[dir])
			}
			continue
		case "README.md":
			propositos[dir] = cmp.Or(propositos[dir], primerParrafo(a.texto))
			continue
		}
		r.archivos[a.ruta], r.carpetas[dir] = true, true
	}

	porID := map[string]*Componente{}
	funciones := map[string][]funcion{}
	codigo := map[string]string{}
	entradas := map[string]bool{}
	type enlace struct{ de, a string }
	enlaces := map[enlace]bool{}
	for _, a := range archivos {
		if !r.archivos[a.ruta] {
			continue
		}
		dir := path.Dir(a.ruta)
		c := porID[dir]
		if c == nil {
			c = &Componente{ID: dir, Nombre: path.Base(dir), Ruta: dir}
			if dir == "." {
				c.Nombre = "raíz"
			}
			porID[dir] = c
		}
		c.Archivos++
		c.Lineas += strings.Count(a.texto, "\n")
		if a.texto != "" && !strings.HasSuffix(a.texto, "\n") {
			c.Lineas++
		}
		if esPrueba(a.ruta) {
			continue // cuenta como parte del componente, no como su función
		}
		var h hallado
		switch l := lenguaje(a.ruta); l {
		case "go":
			if h, err = leerGo(a); err != nil {
				omitir.sumar("archivos Go que no se pueden analizar", a.ruta)
				continue
			}
		case "py":
			h = leerPython(a)
		case "js":
			h = leerJS(a)
		default:
			omitir.sumar("archivos de "+l+" contados sin leer funciones ni relaciones", a.ruta)
			continue
		}
		if h.proposito != "" && (codigo[dir] == "" || principalDe(a.ruta)) {
			codigo[dir] = h.proposito
		}
		entradas[dir] = entradas[dir] || h.entrada
		funciones[dir] = append(funciones[dir], h.funciones...)
		for _, i := range h.imports {
			if destino, ok := r.resolver(a.ruta, i); ok && destino != dir {
				enlaces[enlace{dir, destino}] = true
			}
		}
	}

	for dir, c := range porID {
		c.Proposito = cmp.Or(codigo[dir], propositos[dir])
		c.Capa = capaDe(dir, entradas[dir])
		fs := funciones[dir]
		slices.SortFunc(fs, func(a, b funcion) int {
			return cmp.Or(b.peso-a.peso, strings.Compare(a.Ruta, b.Ruta), a.Linea-b.Linea)
		})
		if len(fs) > maxFunciones {
			omitir.n(fmt.Sprintf("funciones públicas, por mostrar solo las %d principales de cada componente", maxFunciones), len(fs)-maxFunciones, "")
			fs = fs[:maxFunciones]
		}
		c.Funciones = make([]Funcion, 0, len(fs))
		for _, f := range fs {
			c.Funciones = append(c.Funciones, f.Funcion)
		}
		m.Componentes = append(m.Componentes, *c)
	}
	if len(m.Componentes) > maxComponentes {
		slices.SortFunc(m.Componentes, func(a, b Componente) int { return cmp.Or(b.Lineas-a.Lineas, strings.Compare(a.ID, b.ID)) })
		omitir.n(fmt.Sprintf("componentes, por mostrar solo los %d mayores", maxComponentes), len(m.Componentes)-maxComponentes, m.Componentes[maxComponentes].ID)
		m.Componentes = m.Componentes[:maxComponentes]
	}
	slices.SortFunc(m.Componentes, func(a, b Componente) int { return strings.Compare(a.ID, b.ID) })
	visibles := map[string]bool{}
	for _, c := range m.Componentes {
		visibles[c.ID] = true
	}
	for e := range enlaces {
		if visibles[e.de] && visibles[e.a] {
			m.Relaciones = append(m.Relaciones, Relacion{e.de, e.a})
		}
	}
	slices.SortFunc(m.Relaciones, func(a, b Relacion) int { return cmp.Or(strings.Compare(a.De, b.De), strings.Compare(a.A, b.A)) })
	m.Omitido = append(m.Omitido, omitir.lista()...)
	return m, nil
}

// leerArchivos trae el código y los tres archivos que describen el proyecto, con topes.
func leerArchivos(ctx context.Context, top, revision string, omitir *cuenta) ([]archivo, error) {
	raw, err := gitx.Bytes(ctx, top, "ls-tree", "-r", "-l", "-z", "--full-tree", revision)
	if err != nil {
		return nil, err
	}
	var out []archivo
	var pide strings.Builder
	total := 0
	for _, linea := range strings.Split(string(raw), "\x00") {
		datos, ruta, ok := strings.Cut(linea, "\t")
		campos := strings.Fields(datos)
		if !ok || len(campos) != 4 || !strings.HasPrefix(campos[0], "100") { // ni enlaces ni submódulos
			continue
		}
		if b := path.Base(ruta); lenguaje(ruta) == "" && b != "go.mod" && b != "package.json" && b != "README.md" {
			continue
		}
		tam, _ := strconv.Atoi(campos[3])
		switch {
		case slices.ContainsFunc(strings.Split(path.Dir(ruta), "/"), func(p string) bool { return slices.Contains(ajenas, p) }):
			omitir.sumar("archivos en carpetas de terceros, generadas o de datos de prueba", ruta)
		case tam > maxArchivo:
			omitir.sumar("archivos de más de 512 kB", ruta)
		case len(out) >= maxArchivos || total+tam > maxTotal:
			omitir.sumar("archivos por encima del tope de lectura", ruta)
		default:
			total += tam
			out = append(out, archivo{ruta: ruta, sha: campos[2]})
			pide.WriteString(campos[2] + "\n")
		}
	}
	if len(out) == 0 {
		return nil, nil
	}
	todo, err := gitx.ConEntrada(ctx, top, []byte(pide.String()), "cat-file", "--batch")
	if err != nil {
		return nil, err
	}
	for i := range out {
		cabeza, resto, _ := strings.Cut(todo, "\n")
		campos := strings.Fields(cabeza)
		if len(campos) != 3 || campos[0] != out[i].sha || campos[1] != "blob" {
			return nil, errors.New("respuesta inesperada de git cat-file en " + out[i].ruta)
		}
		tam, err := strconv.Atoi(campos[2])
		if err != nil {
			return nil, err
		}
		// ConEntrada quita los espacios del final, que solo afectan al último archivo.
		out[i].texto = resto[:min(tam, len(resto))]
		todo = resto[min(tam+1, len(resto)):]
	}
	return out, nil
}

type cuenta struct {
	orden []string
	veces map[string]int
	caso  map[string]string
}

func (c *cuenta) sumar(motivo, ejemplo string) { c.n(motivo, 1, ejemplo) }

func (c *cuenta) n(motivo string, n int, ejemplo string) {
	if c.veces == nil {
		c.veces, c.caso = map[string]int{}, map[string]string{}
	}
	if c.veces[motivo] == 0 {
		c.orden = append(c.orden, motivo)
		c.caso[motivo] = ejemplo
	}
	c.veces[motivo] += n
}

func (c *cuenta) lista() []string {
	var out []string
	for _, m := range c.orden {
		v := fmt.Sprintf("%d %s", c.veces[m], m)
		if c.caso[m] != "" {
			v += ", por ejemplo " + limpio(c.caso[m])
		}
		out = append(out, v)
	}
	slices.Sort(out)
	return out
}

// capas por nombre de carpeta. Es una pista, no un hecho: sin nombre conocido queda sin clasificar.
var capas = []struct {
	capa    string
	nombres []string
}{
	{"pruebas", []string{"test", "tests", "__tests__", "e2e", "evals", "testing"}},
	{"entrada", []string{"cmd", "cli", "api", "routes", "routers", "handlers", "controllers", "server", "bin", "pages"}},
	{"interfaz", []string{"ui", "web", "frontend", "components", "views", "templates", "tui", "hooks", "styles"}},
	{"datos", []string{"db", "database", "store", "storage", "repository", "repositories", "models", "migrations", "schema", "schemas"}},
	{"integraciones", []string{"adapters", "clients", "integrations", "providers", "infra", "infrastructure"}},
	{"negocio", []string{"domain", "core", "services", "service", "usecases", "business", "features"}},
	{"herramientas", []string{"tools", "scripts", "utils", "util", "lib", "helpers", "common", "shared"}},
}

func capaDe(dir string, entrada bool) string {
	if entrada {
		return "entrada"
	}
	partes := strings.Split(strings.ToLower(dir), "/")
	for _, p := range slices.Backward(partes) {
		for _, c := range capas {
			if slices.Contains(c.nombres, p) {
				return c.capa
			}
		}
	}
	return "sin clasificar"
}

func principalDe(ruta string) bool {
	b := strings.TrimSuffix(path.Base(ruta), path.Ext(ruta))
	return b == "__init__" || b == "index" || b == "doc" || b == "main" || b == path.Base(path.Dir(ruta))
}

// limpio deja una frase en una línea, sin caracteres que una terminal interprete.
func limpio(s string) string {
	s = strings.Join(strings.Fields(strings.Map(func(r rune) rune {
		if unicode.IsSpace(r) {
			return ' '
		}
		if unicode.IsControl(r) || unicode.Is(unicode.Cf, r) {
			return -1
		}
		return r
	}, s)), " ")
	if i := strings.Index(s, ". "); i > 0 {
		s = s[:i+1]
	}
	if r := []rune(s); len(r) > 200 {
		s = string(r[:199]) + "…"
	}
	return s
}

func primerParrafo(md string) string {
	for _, p := range strings.Split(strings.ReplaceAll(md, "\r\n", "\n"), "\n\n") {
		p = strings.TrimSpace(p)
		if p != "" && !strings.ContainsAny(p[:1], "#<![|`-*>") {
			return limpio(p)
		}
	}
	return ""
}
