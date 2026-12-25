// Package mapa guarda el mapa de un producto: qué es, sus componentes, sus reglas de negocio y sus
// funciones. Lo propone una IA o una persona; Go comprueba que cada cita exista en lo confirmado en
// Git, y solo cuenta cuando el responsable lo adopta. Una cita válida dice dónde mirar, no que funcione.
package mapa

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"path"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"

	"encoding/json"

	"orq/internal/gitx"
)

// Mapa es lo que se propone, tal como se escribe en el JSON.
type Mapa struct {
	Producto     Producto     `json:"producto"`
	Componentes  []Componente `json:"componentes"`
	Reglas       []Regla      `json:"reglas,omitempty"`
	Funciones    []Funcion    `json:"funciones"`
	Personas     []Vecino     `json:"personas,omitempty"`     // C4, contexto: quién lo usa
	Sistemas     []Vecino     `json:"sistemas,omitempty"`     // C4, contexto: con qué otros sistemas habla
	Contenedores []Contenedor `json:"contenedores,omitempty"` // C4: lo que se ejecuta o guarda por separado
}

type Producto struct {
	Nombre    string   `json:"nombre"`
	Que       string   `json:"que"`
	ParaQuien string   `json:"para_quien,omitempty"`
	Citas     []string `json:"citas"`
}

// Componente es una parte del producto. Rutas dice qué carpetas o archivos le pertenecen.
type Componente struct {
	ID        string   `json:"id"`
	Nombre    string   `json:"nombre"`
	Proposito string   `json:"proposito"`
	Rutas     []string `json:"rutas"`
}

type Regla struct {
	ID         string   `json:"id"`
	Texto      string   `json:"texto"`
	Componente string   `json:"componente"`
	Codigo     []string `json:"codigo"`
	Pruebas    []string `json:"pruebas,omitempty"`
}

// Funcion es algo que el producto permite hacer. Sin código citado está solo prevista.
type Funcion struct {
	ID          string   `json:"id"`
	Nombre      string   `json:"nombre"`
	Proposito   string   `json:"proposito"`
	Componentes []string `json:"componentes"`
	Reglas      []string `json:"reglas,omitempty"`
	Depende     []string `json:"depende_de,omitempty"`
	Misiones    []string `json:"misiones,omitempty"`
	Codigo      []string `json:"codigo,omitempty"`
	Pruebas     []string `json:"pruebas,omitempty"`
}

type Vecino struct {
	ID     string   `json:"id"`
	Nombre string   `json:"nombre"`
	Que    string   `json:"que"`
	Citas  []string `json:"citas,omitempty"`
}

type Contenedor struct {
	ID          string   `json:"id"`
	Nombre      string   `json:"nombre"`
	Tecnologia  string   `json:"tecnologia,omitempty"`
	Que         string   `json:"que"`
	Componentes []string `json:"componentes"`
	Usa         []string `json:"usa,omitempty"` // otros contenedores, sistemas
	Citas       []string `json:"citas"`
}

const (
	maxMapa  = 256 << 10
	maxLista = 80
	maxCitas = 12
	maxLeer  = 200 // archivos distintos que se pueden citar
)

var (
	idValido     = regexp.MustCompile(`^[a-z0-9][a-z0-9-]{0,47}$`)
	misionValida = regexp.MustCompile(`^[0-9a-f]{12}$`)
	formaCita    = regexp.MustCompile(`^(.+):([1-9][0-9]{0,6})$`)
)

func leerMapa(raw []byte) (Mapa, error) {
	var m Mapa
	if len(raw) > maxMapa || !utf8.Valid(raw) {
		return m, fmt.Errorf("el mapa debe ser texto UTF-8 de hasta %d KiB", maxMapa>>10)
	}
	d := json.NewDecoder(bytes.NewReader(raw))
	d.DisallowUnknownFields()
	if err := d.Decode(&m); err != nil {
		return m, fmt.Errorf("JSON del mapa inválido: %w", err)
	}
	if d.Decode(new(any)) != io.EOF {
		return m, errors.New("hay algo más después del JSON del mapa")
	}
	return m, nil
}

func partir(cita string) (string, int, error) {
	m := formaCita.FindStringSubmatch(cita)
	if m == nil || !filepath.IsLocal(m[1]) || path.Clean(m[1]) != m[1] || !linea(cita, 300) {
		return "", 0, fmt.Errorf("cita inválida %q, usa ruta:línea", cita)
	}
	n, _ := strconv.Atoi(m[2])
	return m[1], n, nil
}

// linea exige una frase visible de una sola línea.
func linea(s string, max int) bool {
	return strings.TrimSpace(s) != "" && len([]rune(s)) <= max && strings.IndexFunc(s, func(r rune) bool { return unicode.IsControl(r) || unicode.Is(unicode.Cf, r) }) < 0
}

// EsPrueba reconoce un archivo de prueba por su nombre. Es la convención, no una garantía.
func EsPrueba(ruta string) bool {
	r := "/" + strings.ToLower(ruta)
	b := strings.TrimSuffix(path.Base(r), path.Ext(r))
	return strings.Contains(r, "/test/") || strings.Contains(r, "/tests/") || strings.Contains(r, "/__tests__/") || strings.Contains(r, "/e2e/") ||
		strings.HasPrefix(b, "test_") || strings.HasSuffix(b, "_test") || strings.HasSuffix(b, ".test") || strings.HasSuffix(b, ".spec")
}

// revisar comprueba la forma: textos, identificadores y referencias entre partes.
func (m Mapa) revisar() error {
	if !linea(m.Producto.Nombre, 80) || !linea(m.Producto.Que, 400) || m.Producto.ParaQuien != "" && !linea(m.Producto.ParaQuien, 400) {
		return errors.New("producto: faltan nombre y qué es, cada uno en una línea")
	}
	if len(m.Componentes) == 0 || len(m.Componentes) > maxLista || len(m.Reglas) > maxLista || len(m.Funciones) > maxLista || len(m.Personas)+len(m.Sistemas)+len(m.Contenedores) > maxLista {
		return fmt.Errorf("hace falta al menos un componente y como mucho %d elementos de cada tipo", maxLista)
	}
	tipo := map[string]string{} // cada ID es único en todo el mapa
	alta := func(id, que string, textos ...string) error {
		if !idValido.MatchString(id) {
			return fmt.Errorf("%s: id inválido %q, usa minúsculas, números y guiones", que, id)
		}
		if tipo[id] != "" {
			return fmt.Errorf("el id %q está repetido", id)
		}
		tipo[id] = que
		for _, t := range textos {
			if !linea(t, 400) {
				return fmt.Errorf("%s %s: cada texto va en una línea de hasta 400 caracteres", que, id)
			}
		}
		return nil
	}
	var fallos []error
	for _, c := range m.Componentes {
		fallos = append(fallos, alta(c.ID, "componente", c.Nombre, c.Proposito))
	}
	for _, r := range m.Reglas {
		fallos = append(fallos, alta(r.ID, "regla", r.Texto))
	}
	for _, f := range m.Funciones {
		fallos = append(fallos, alta(f.ID, "función", f.Nombre, f.Proposito))
	}
	for _, v := range m.Personas {
		fallos = append(fallos, alta(v.ID, "persona", v.Nombre, v.Que))
	}
	for _, v := range m.Sistemas {
		fallos = append(fallos, alta(v.ID, "sistema", v.Nombre, v.Que))
	}
	for _, c := range m.Contenedores {
		fallos = append(fallos, alta(c.ID, "contenedor", c.Nombre, c.Que))
	}
	if err := errors.Join(fallos...); err != nil {
		return err
	}
	apunta := func(de string, ids []string, tipos ...string) {
		visto := map[string]bool{}
		for _, id := range ids {
			if id == de || visto[id] || !slices.Contains(tipos, tipo[id]) {
				fallos = append(fallos, fmt.Errorf("%s nombra %q, que no es %s de este mapa o está repetido", de, id, strings.Join(tipos, " ni ")))
			}
			visto[id] = true
		}
	}
	dueno := map[string]string{}
	for _, c := range m.Componentes {
		if len(c.Rutas) == 0 || len(c.Rutas) > maxCitas {
			fallos = append(fallos, fmt.Errorf("%s: di de 1 a %d rutas", c.ID, maxCitas))
		}
		for _, r := range c.Rutas {
			if !filepath.IsLocal(r) || path.Clean(r) != r || !linea(r, 300) {
				fallos = append(fallos, fmt.Errorf("%s: ruta inválida %q", c.ID, r))
			} else if dueno[r] != "" {
				fallos = append(fallos, fmt.Errorf("%s: la ruta %s ya es de %s", c.ID, r, dueno[r]))
			}
			dueno[r] = c.ID
		}
	}
	for _, r := range m.Reglas {
		apunta(r.ID, []string{r.Componente}, "componente")
		if len(r.Codigo) == 0 {
			fallos = append(fallos, fmt.Errorf("regla %s: cita el código que la hace cumplir", r.ID))
		}
	}
	for _, f := range m.Funciones {
		if len(f.Componentes) == 0 {
			fallos = append(fallos, fmt.Errorf("función %s: di a qué componente pertenece", f.ID))
		}
		apunta(f.ID, f.Componentes, "componente")
		apunta(f.ID, f.Reglas, "regla")
		apunta(f.ID, f.Depende, "función")
		for _, id := range f.Misiones {
			if !misionValida.MatchString(id) {
				fallos = append(fallos, fmt.Errorf("función %s: misión inválida %q", f.ID, id))
			}
		}
	}
	for _, c := range m.Contenedores {
		apunta(c.ID, c.Componentes, "componente")
		apunta(c.ID, c.Usa, "contenedor", "sistema")
		if c.Tecnologia != "" && !linea(c.Tecnologia, 80) {
			fallos = append(fallos, fmt.Errorf("contenedor %s: tecnología inválida", c.ID))
		}
	}
	if err := errors.Join(fallos...); err != nil {
		return err
	}
	return m.sinCiclos()
}

func (m Mapa) sinCiclos() error {
	depende := map[string][]string{}
	for _, f := range m.Funciones {
		depende[f.ID] = f.Depende
	}
	estado := map[string]int{}
	var mirar func(string) error
	mirar = func(id string) error {
		switch estado[id] {
		case 1:
			return fmt.Errorf("la función %s acaba dependiendo de sí misma", id)
		case 2:
			return nil
		}
		estado[id] = 1
		for _, d := range depende[id] {
			if err := mirar(d); err != nil {
				return err
			}
		}
		estado[id] = 2
		return nil
	}
	for _, f := range m.Funciones {
		if err := mirar(f.ID); err != nil {
			return err
		}
	}
	return nil
}

// citada dice de quién es cada cita y si debe ser una prueba.
type citada struct {
	de, cita string
	prueba   bool
	codigo   bool
}

func (m Mapa) citas() []citada {
	var out []citada
	pon := func(de string, citas []string, codigo, prueba bool) {
		for _, c := range citas {
			out = append(out, citada{de, c, prueba, codigo})
		}
	}
	pon("producto", m.Producto.Citas, false, false)
	for _, r := range m.Reglas {
		pon(r.ID, r.Codigo, true, false)
		pon(r.ID, r.Pruebas, false, true)
	}
	for _, f := range m.Funciones {
		pon(f.ID, f.Codigo, true, false)
		pon(f.ID, f.Pruebas, false, true)
	}
	for _, v := range slices.Concat(m.Personas, m.Sistemas) {
		pon(v.ID, v.Citas, false, false)
	}
	for _, c := range m.Contenedores {
		pon(c.ID, c.Citas, false, false)
	}
	return out
}

// lector lee archivos de un commit concreto, cada uno una sola vez.
type lector struct {
	ctx       context.Context
	raiz, sha string
	archivos  map[string]string // ruta → objeto
	lineas    map[string][]string
}

func nuevoLector(ctx context.Context, raiz, sha string) (*lector, error) {
	raw, err := gitx.Bytes(ctx, raiz, "ls-tree", "--full-tree", "-r", "-z", sha)
	if err != nil {
		return nil, err
	}
	l := &lector{ctx, raiz, sha, map[string]string{}, map[string][]string{}}
	for e := range strings.SplitSeq(string(raw), "\x00") {
		meta, ruta, ok := strings.Cut(e, "\t")
		if f := strings.Fields(meta); ok && len(f) == 3 && strings.HasPrefix(f[0], "100") { // ni enlaces ni submódulos
			l.archivos[ruta] = f[2]
		}
	}
	return l, nil
}

func (l *lector) leer(ruta string) ([]string, error) {
	if v, ok := l.lineas[ruta]; ok {
		return v, nil
	}
	oid, ok := l.archivos[ruta]
	if !ok {
		return nil, fmt.Errorf("%s no está confirmado en Git", ruta)
	}
	if len(l.lineas) >= maxLeer {
		return nil, fmt.Errorf("el mapa cita más de %d archivos", maxLeer)
	}
	tam, err := gitx.Principal(l.ctx, l.raiz, "cat-file", "-s", oid)
	if n, e := strconv.Atoi(tam); err != nil || e != nil || n > 1<<20 {
		return nil, fmt.Errorf("%s es demasiado grande para citarlo", ruta)
	}
	raw, err := gitx.Bytes(l.ctx, l.raiz, "cat-file", "blob", oid)
	if err != nil {
		return nil, err
	}
	if bytes.IndexByte(raw, 0) >= 0 || !utf8.Valid(raw) {
		return nil, fmt.Errorf("%s no es texto", ruta)
	}
	v := strings.Split(strings.TrimSuffix(string(raw), "\n"), "\n")
	l.lineas[ruta] = v
	return v, nil
}

func (l *lector) carpeta(ruta string) bool {
	if ruta == "." || l.archivos[ruta] != "" {
		return true
	}
	for r := range l.archivos {
		if strings.HasPrefix(r, ruta+"/") {
			return true
		}
	}
	return false
}

// comprobar exige que cada cita y cada ruta existan en ese commit. Devuelve el texto de cada línea
// citada, para saber más adelante si sigue diciendo lo mismo.
func (m Mapa) comprobar(l *lector) (map[string]string, error) {
	textos, cuantas := map[string]string{}, map[string]int{}
	var fallos []error
	if len(m.Producto.Citas) == 0 {
		fallos = append(fallos, errors.New("producto: cita de dónde sale lo que es"))
	}
	for _, c := range m.Contenedores {
		if len(c.Citas) == 0 {
			fallos = append(fallos, fmt.Errorf("contenedor %s: cita de dónde sale", c.ID))
		}
	}
	for _, c := range m.citas() {
		if cuantas[c.de]++; cuantas[c.de] == maxCitas+1 {
			fallos = append(fallos, fmt.Errorf("%s: como mucho %d citas", c.de, maxCitas))
		}
		ruta, n, err := partir(c.cita)
		var ls []string
		if err == nil {
			ls, err = l.leer(ruta)
		}
		switch {
		case err != nil:
		case n > len(ls):
			err = fmt.Errorf("%s solo tiene %d líneas", ruta, len(ls))
		case strings.TrimSpace(ls[n-1]) == "":
			err = fmt.Errorf("%s está vacía", c.cita)
		case c.prueba && !EsPrueba(ruta):
			err = fmt.Errorf("%s no parece una prueba", ruta)
		case c.codigo && EsPrueba(ruta):
			err = fmt.Errorf("%s es una prueba: va en «pruebas»", ruta)
		default:
			textos[c.cita] = ls[n-1]
		}
		if err != nil {
			fallos = append(fallos, fmt.Errorf("%s: %w", c.de, err))
		}
	}
	for _, c := range m.Componentes {
		for _, r := range c.Rutas {
			if !l.carpeta(r) {
				fallos = append(fallos, fmt.Errorf("%s: la ruta %s no está confirmada en Git", c.ID, r))
			}
		}
	}
	return textos, errors.Join(fallos...)
}
