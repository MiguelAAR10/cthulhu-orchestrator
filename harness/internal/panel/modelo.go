// Package panel builds a read-only board of a project's slices from what is already in .orq/.
// Construir is pure (no I/O, no clock, no env); Leer is the only reader of disk; the text and
// HTML outputs render the same Vista that --json prints, so there is one data path.
package panel

import (
	"fmt"
	"regexp"
	"sort"
	"strings"
	"time"

	"orq/internal/diario"
	"orq/internal/plan"
	"orq/internal/slice"
)

// Esquema is the version of the --json contract. Bump it on any breaking change to Vista.
const Esquema = 1

// SinDato is what every output prints for a Dato that is not known. A missing number is never 0.
const SinDato = "sin dato"

// Column ids, in board order. A card is in exactly one.
const (
	ColHistoria     = "historia"
	ColAprobacion   = "aprobacion"
	ColConstruccion = "construccion"
	ColBloqueado    = "bloqueado"
	ColDecision     = "decision"
	ColCerrando     = "cerrando"
	ColCerrado      = "cerrado"
	ColSinDato      = "sin_dato"
)

// MaxCerrados is how many closed cards the board shows; the rest are counted in Columna.Mas.
const MaxCerrados = 30

// MaxEventos is how many journal events a card keeps.
const MaxEventos = 5

// Dato is an optional value: Sabe=false means nobody recorded it, and outputs print SinDato.
type Dato struct {
	Valor string `json:"valor"`
	Sabe  bool   `json:"sabe"`
}

func si(v string) Dato { return Dato{Valor: v, Sabe: true} }

var sinDato = Dato{}

// Texto is the value, or SinDato when it is not known.
func (d Dato) Texto() string {
	if !d.Sabe {
		return SinDato
	}
	return d.Valor
}

// Vista is the --json contract (esquema 1). Every field is a string, a bool, a list or a Dato.
type Vista struct {
	Esquema   int        `json:"esquema"`
	Generado  string     `json:"generado"` // RFC 3339
	Binario   string     `json:"binario"`
	Proyectos []Proyecto `json:"proyectos"` // one element today
}

type Proyecto struct {
	Slug        string    `json:"slug"`
	Pausado     bool      `json:"pausado"`
	PausaMotivo string    `json:"pausa_motivo,omitempty"`
	Avisos      []string  `json:"avisos"`
	Columnas    []Columna `json:"columnas"`
}

type Columna struct {
	ID       string    `json:"id"`
	Titulo   string    `json:"titulo"`
	Pista    string    `json:"pista"`
	Tono     string    `json:"tono"` // todo|you|doing|later|done|never (colour family)
	Tarjetas []Tarjeta `json:"tarjetas"`
	Mas      int       `json:"mas"` // cards not shown (only Cerrado); a count, not a measurement
}

type Tarjeta struct {
	ID         string    `json:"id"` // S-NN
	NN         string    `json:"nn"`
	Titulo     string    `json:"titulo"`
	Columna    string    `json:"columna"`
	Orden      string    `json:"orden"` // "#NN", opening order (no priority field exists)
	Tipo       string    `json:"tipo"`  // slice|fix|historia
	Ascendido  bool      `json:"ascendido"`
	Resultado  string    `json:"resultado,omitempty"` // aceptado|rechazado (closed)
	Fase       string    `json:"fase,omitempty"`
	Motivo     string    `json:"motivo,omitempty"`
	Dificultad Dato      `json:"dificultad"` // max over the plan's tasks
	Tiempo     Dato      `json:"tiempo"`     // elapsed: "lleva 2h05m" or "tomó 1h10m"
	Estimado   Dato      `json:"estimado"`   // no estimate is recorded today
	Datos      Dato      `json:"datos"`      // receipt counts, or "sin recibo"
	Historia   Grupo     `json:"historia"`
	Que        []string  `json:"que"`
	PorQue     Dato      `json:"por_que"`
	Fuera      []string  `json:"fuera"`
	Preguntas  []string  `json:"preguntas"`
	Pasos      []Paso    `json:"pasos"`
	Tareas     []Tarea   `json:"tareas"`
	Evidencia  Evidencia `json:"evidencia"`
	Eventos    []Evento  `json:"eventos"`
	Comandos   []string  `json:"comandos"`
}

type Grupo struct {
	ID      string `json:"id"` // "" = sin historia
	Titulo  Dato   `json:"titulo"`
	Pausada bool   `json:"pausada"`
}

// Paso estado: ok (done), now (the first known step not done), no (not done, or unknown: Nota says sin dato).
type Paso struct {
	Nombre string `json:"nombre"`
	Estado string `json:"estado"`
	Nota   string `json:"nota,omitempty"`
}

type Tarea struct {
	ID         string `json:"id"`
	Zona       string `json:"zona"`
	Dificultad Dato   `json:"dificultad"`
	Estado     string `json:"estado"`
	Worker     Dato   `json:"worker"`
	Que        string `json:"que,omitempty"`
}

type Evidencia struct {
	Test    Dato     `json:"test"`
	SHARojo Dato     `json:"sha_rojo"`
	Reporte Dato     `json:"reporte"`
	Recibo  *Recibo  `json:"recibo"`
	Demo    []string `json:"demo"`
}

type Recibo struct {
	Cmd        string `json:"cmd"`
	Exit       Dato   `json:"exit"`
	Resultado  string `json:"resultado"`
	Ejecutados Dato   `json:"ejecutados"`
	Fallidos   Dato   `json:"fallidos"`
	TS         string `json:"ts"`
	Head       string `json:"head"`
	Salida     string `json:"salida"` // first line only
}

type Evento struct {
	TS        string `json:"ts"`
	Tipo      string `json:"tipo"`
	Paso      string `json:"paso,omitempty"`
	Resultado string `json:"resultado,omitempty"`
	Detalle   string `json:"detalle,omitempty"`
}

// LineaCanal is the part of a canal.jsonl line the panel uses.
type LineaCanal struct {
	Tipo    string    `json:"tipo"`
	Attempt string    `json:"attempt"`
	Texto   string    `json:"texto"`
	TS      time.Time `json:"ts"`
}

// Fuentes is plain data already read from .orq/. Construir turns it into a Vista.
type Fuentes struct {
	Binario     string
	Slug        string
	Pausado     bool
	PausaMotivo string
	Slices      []slice.Estado
	Registros   []slice.Registro
	Historias   map[string]slice.Historia
	Planes      map[string]plan.Plan
	Canal       []LineaCanal
	Eventos     []diario.Evento
	Reportes    map[string]bool // NN → reportes/sNN.xml exists
	Avisos      []string
}

var columnas = []Columna{
	{ID: ColHistoria, Titulo: "Historia acordada", Pista: "sin slice abierto todavía", Tono: "todo"},
	{ID: ColAprobacion, Titulo: "Tu aprobación", Pista: "la tarjeta espera tu sí", Tono: "you"},
	{ID: ColConstruccion, Titulo: "En construcción", Pista: "agentes trabajando", Tono: "doing"},
	{ID: ColBloqueado, Titulo: "Bloqueado", Pista: "vuelve al Orquestador", Tono: "later"},
	{ID: ColDecision, Titulo: "Tu decisión", Pista: "verificado: aceptar o rechazar", Tono: "you"},
	{ID: ColCerrando, Titulo: "Cerrando", Pista: "integrando y limpiando", Tono: "doing"},
	{ID: ColCerrado, Titulo: "Cerrado", Pista: "con registro", Tono: "done"},
	{ID: ColSinDato, Titulo: "Sin dato", Pista: "fase desconocida", Tono: "never"},
}

var nnRe = regexp.MustCompile(`\bS-(\d{2,})\b`)

// Construir builds the board. It reads nothing but f and now.
func Construir(f Fuentes, now time.Time) Vista {
	bin := f.Binario
	if bin == "" {
		bin = "orq2"
	}
	cols := make([]Columna, len(columnas))
	copy(cols, columnas)
	idx := map[string]int{}
	for i, c := range cols {
		idx[c.ID] = i
		cols[i].Tarjetas = []Tarjeta{}
	}
	abiertos := map[string]bool{}
	for _, e := range f.Slices {
		abiertos[e.NN] = true
	}
	// Closed: the latest record per NN, unless the slice is open again.
	ultimo := map[string]slice.Registro{}
	for _, r := range f.Registros {
		if abiertos[r.NN] {
			continue
		}
		if v, ok := ultimo[r.NN]; !ok || !r.Cerrado.Before(v.Cerrado) {
			ultimo[r.NN] = r
		}
	}
	historiaDe := map[string]LineaCanal{}
	for _, l := range f.Canal {
		if l.Tipo != "historia" {
			continue
		}
		nn := nnDe(l)
		if nn == "" {
			continue
		}
		if _, ok := historiaDe[nn]; !ok {
			historiaDe[nn] = l
		}
	}

	for _, e := range f.Slices {
		t := tarjetaAbierta(f, e, historiaDe, bin, now)
		cols[idx[t.Columna]].Tarjetas = append(cols[idx[t.Columna]].Tarjetas, t)
	}
	for _, r := range ultimo {
		t := tarjetaCerrada(f, r, historiaDe)
		cols[idx[ColCerrado]].Tarjetas = append(cols[idx[ColCerrado]].Tarjetas, t)
	}
	for nn, l := range historiaDe {
		if abiertos[nn] {
			continue
		}
		if _, ok := ultimo[nn]; ok {
			continue
		}
		cols[idx[ColHistoria]].Tarjetas = append(cols[idx[ColHistoria]].Tarjetas, tarjetaHistoria(nn, l))
	}

	for i := range cols {
		ts := cols[i].Tarjetas
		if cols[i].ID == ColCerrado {
			sort.SliceStable(ts, func(a, b int) bool {
				ra, rb := ultimo[ts[a].NN], ultimo[ts[b].NN]
				if !ra.Cerrado.Equal(rb.Cerrado) {
					return ra.Cerrado.After(rb.Cerrado)
				}
				return ts[a].NN < ts[b].NN
			})
			if len(ts) > MaxCerrados {
				cols[i].Mas = len(ts) - MaxCerrados
				ts = ts[:MaxCerrados]
			}
		} else {
			sort.SliceStable(ts, func(a, b int) bool { return ts[a].NN < ts[b].NN })
		}
		cols[i].Tarjetas = ts
	}
	// Column 8 is hidden when empty.
	var visibles []Columna
	for _, c := range cols {
		if c.ID == ColSinDato && len(c.Tarjetas) == 0 {
			continue
		}
		visibles = append(visibles, c)
	}
	avisos := f.Avisos
	if avisos == nil {
		avisos = []string{}
	}
	return Vista{
		Esquema:  Esquema,
		Generado: now.Format(time.RFC3339),
		Binario:  bin,
		Proyectos: []Proyecto{{
			Slug: f.Slug, Pausado: f.Pausado, PausaMotivo: f.PausaMotivo,
			Avisos: avisos, Columnas: visibles,
		}},
	}
}

func nnDe(l LineaCanal) string {
	if m := nnRe.FindStringSubmatch(l.Attempt); m != nil {
		return m[1]
	}
	if m := nnRe.FindStringSubmatch(l.Texto); m != nil {
		return m[1]
	}
	return ""
}

// columnaDe is the table in panel-plan.md §3.
func columnaDe(e slice.Estado) string {
	switch e.Fase {
	case slice.Implementando:
		if e.Ruta != "fix" && e.Tarjeta != nil && !e.Tarjeta.Lista.IsZero() && e.Tarjeta.Aprobada.IsZero() {
			return ColAprobacion
		}
		return ColConstruccion
	case slice.Bloqueado:
		return ColBloqueado
	case slice.Verificado:
		return ColDecision
	case slice.Integrando, slice.Cerrando:
		return ColCerrando
	}
	return ColSinDato
}

func comandos(col, bin, nn string) []string {
	switch col {
	case ColAprobacion:
		return []string{bin + " slice aprobar " + nn}
	case ColConstruccion:
		return []string{bin + " slice estado"}
	case ColDecision:
		return []string{bin + " slice decidir " + nn, bin + " slice cerrar --slice " + nn + " --aceptado"}
	}
	return []string{}
}

func tipoDe(ruta string) string {
	if ruta == "fix" {
		return "fix"
	}
	return "slice"
}

var rangoDificultad = map[string]int{"baja": 1, "media": 2, "alta": 3}

func dificultad(p *plan.Plan) Dato {
	if p == nil {
		return sinDato
	}
	best := ""
	for _, t := range p.Tareas {
		if rangoDificultad[t.Dificultad] > rangoDificultad[best] {
			best = t.Dificultad
		}
	}
	if best == "" {
		return sinDato
	}
	return si(best)
}

// Duracion prints d as 2h05m, 45m or 3d04h.
func Duracion(d time.Duration) string {
	if d < 0 {
		d = 0
	}
	m := int(d.Minutes())
	switch {
	case m < 60:
		return fmt.Sprintf("%dm", m)
	case m < 48*60:
		return fmt.Sprintf("%dh%02dm", m/60, m%60)
	}
	return fmt.Sprintf("%dd%02dh", m/(24*60), (m/60)%24)
}

func grupo(f Fuentes, id string) Grupo {
	if id == "" {
		return Grupo{Titulo: si("sin historia")}
	}
	h, ok := f.Historias[id]
	if !ok || h.Titulo == "" {
		return Grupo{ID: id, Titulo: sinDato, Pausada: ok && h.Pausada}
	}
	return Grupo{ID: id, Titulo: si(h.Titulo), Pausada: h.Pausada}
}

func primeraLinea(s string) string {
	l, _, _ := strings.Cut(strings.TrimSpace(s), "\n")
	return l
}

func corto(s string, n int) string {
	r := []rune(s)
	if len(r) <= n {
		return s
	}
	return string(r[:n]) + "…"
}

func lista(s []string) []string {
	if s == nil {
		return []string{}
	}
	return append([]string{}, s...)
}

func eventos(f Fuentes, nn string) []Evento {
	var out []Evento
	for i := len(f.Eventos) - 1; i >= 0 && len(out) < MaxEventos; i-- {
		e := f.Eventos[i]
		if e.Slice != nn {
			continue
		}
		out = append(out, Evento{TS: e.TS.Format(time.RFC3339), Tipo: e.Tipo, Paso: e.Paso, Resultado: e.Resultado, Detalle: corto(primeraLinea(e.Detalle), 200)})
	}
	if out == nil {
		out = []Evento{}
	}
	return out
}

func tareas(p *plan.Plan) []Tarea {
	out := []Tarea{}
	if p == nil {
		return out
	}
	for _, t := range p.Tareas {
		tv := Tarea{ID: t.ID, Zona: t.Zona, Estado: t.Estado, Que: corto(t.Que, 200)}
		if tv.Estado == "" {
			tv.Estado = "pendiente"
		}
		if t.Dificultad != "" {
			tv.Dificultad = si(t.Dificultad)
		}
		if t.Worker != "" {
			tv.Worker = si(t.Worker)
		}
		out = append(out, tv)
	}
	return out
}

func recibo(r *slice.Recibo) *Recibo {
	if r == nil {
		return nil
	}
	v := &Recibo{Cmd: r.Cmd, Exit: si(fmt.Sprint(r.Exit)), Resultado: r.Resultado, TS: r.TS.Format(time.RFC3339), Head: r.Head, Salida: corto(primeraLinea(r.Salida), 200)}
	if r.Contado {
		v.Ejecutados, v.Fallidos = si(fmt.Sprint(r.Ejecutados)), si(fmt.Sprint(r.Fallidos))
	}
	return v
}

func datosRecibo(e slice.Estado) Dato {
	r := e.Recibo
	switch {
	case r == nil:
		return si("sin recibo")
	case r.Contado:
		return si(fmt.Sprintf("%d ejecutados · %d fallidos", r.Ejecutados, r.Fallidos))
	}
	return si("sin conteo · " + e.Test)
}

func opcional(s string) Dato {
	if s == "" {
		return sinDato
	}
	return si(s)
}

func pasos(f Fuentes, nn string, e *slice.Estado, p *plan.Plan, tieneHistoria, cerrado bool) []Paso {
	ps := []Paso{
		{Nombre: "Historia"}, {Nombre: "Plan debatido"}, {Nombre: "Examen en rojo"}, {Nombre: "Tarjeta lista"},
		{Nombre: "Tu aprobación"}, {Nombre: "Workers"}, {Nombre: "Verificación"}, {Nombre: "Tu decisión"},
	}
	hecho := make([]bool, len(ps))
	nota := make([]string, len(ps))
	hecho[0] = tieneHistoria
	if !tieneHistoria {
		nota[0] = SinDato
	}
	if e != nil {
		fix := e.Ruta == "fix"
		avanzado := e.Fase == slice.Verificado || e.Fase == slice.Integrando || e.Fase == slice.Cerrando
		switch {
		case fix:
			hecho[1], nota[1] = true, "un fix no lleva plan"
		case p == nil:
			nota[1] = SinDato
		default:
			hecho[1] = p.Debatido
		}
		hecho[2] = e.SHARojo != ""
		t := e.Tarjeta
		switch {
		case fix:
			hecho[3], nota[3] = true, "un fix no la pide"
			hecho[4], nota[4] = true, "un fix no la pide"
		case t == nil && avanzado:
			nota[3], nota[4] = SinDato, SinDato
		default:
			hecho[3] = t != nil && !t.Lista.IsZero()
			hecho[4] = t.EstaAprobada()
		}
		switch {
		case p != nil && len(p.Tareas) > 0:
			n := 0
			for _, x := range p.Tareas {
				if x.Estado == "hecha" {
					n++
				}
			}
			hecho[5] = n == len(p.Tareas) || avanzado
			nota[5] = fmt.Sprintf("%d/%d hechas", n, len(p.Tareas))
		case avanzado:
			hecho[5] = true
		case fix:
			nota[5] = "un worker"
		default:
			nota[5] = SinDato
		}
		if e.Recibo != nil {
			hecho[6] = e.Recibo.Resultado == "paso"
			if !hecho[6] {
				nota[6] = "último recibo: " + e.Recibo.Resultado
			}
		}
	} else if cerrado { // a closed record keeps no step data
		for i := 1; i < 7; i++ {
			nota[i] = SinDato
		}
	}
	hecho[7] = cerrado
	puesto := false
	for i := range ps {
		ps[i].Nota = nota[i]
		switch {
		case hecho[i]:
			ps[i].Estado = "ok"
		case !puesto && !cerrado && nota[i] != SinDato:
			ps[i].Estado, puesto = "now", true
		default:
			ps[i].Estado = "no"
		}
	}
	return ps
}

func planDe(f Fuentes, nn string) *plan.Plan {
	if p, ok := f.Planes[nn]; ok {
		return &p
	}
	return nil
}

func tarjetaAbierta(f Fuentes, e slice.Estado, historiaDe map[string]LineaCanal, bin string, now time.Time) Tarjeta {
	col := columnaDe(e)
	p := planDe(f, e.NN)
	if e.Ruta == "fix" {
		p = nil
	}
	canal, enCanal := historiaDe[e.NN]
	t := Tarjeta{
		ID: e.ID(), NN: e.NN, Titulo: e.Titulo, Columna: col, Orden: "#" + e.NN,
		Tipo: tipoDe(e.Ruta), Ascendido: e.Ascendido, Fase: e.Fase, Motivo: e.Motivo,
		Dificultad: dificultad(p), Estimado: sinDato, Datos: datosRecibo(e),
		Historia: grupo(f, e.Historia), PorQue: sinDato,
		Que: []string{}, Fuera: []string{}, Preguntas: []string{},
		Tareas:   tareas(p),
		Eventos:  eventos(f, e.NN),
		Comandos: comandos(col, bin, e.NN),
		Evidencia: Evidencia{
			Test: opcional(e.Test), SHARojo: opcional(e.SHARojo), Recibo: recibo(e.Recibo), Demo: lista(e.Demo),
		},
	}
	if f.Reportes[e.NN] {
		t.Evidencia.Reporte = si("reportes/s" + e.NN + ".xml")
	}
	if !e.Abierto.IsZero() {
		t.Tiempo = si("lleva " + Duracion(now.Sub(e.Abierto)))
	}
	if e.Tarjeta != nil {
		t.Que, t.Fuera, t.Preguntas = lista(e.Tarjeta.Historia), lista(e.Tarjeta.Fuera), lista(e.Tarjeta.Preguntas)
	}
	if len(t.Que) == 0 && enCanal {
		t.Que = []string{corto(strings.TrimSpace(canal.Texto), 600)}
	}
	t.Pasos = pasos(f, e.NN, &e, p, enCanal || (e.Tarjeta != nil && len(e.Tarjeta.Historia) > 0), false)
	return t
}

func tarjetaCerrada(f Fuentes, r slice.Registro, historiaDe map[string]LineaCanal) Tarjeta {
	canal, enCanal := historiaDe[r.NN]
	t := Tarjeta{
		ID: "S-" + r.NN, NN: r.NN, Titulo: r.Titulo, Columna: ColCerrado, Orden: "#" + r.NN,
		Tipo: tipoDe(r.Ruta), Ascendido: r.Ascendido, Resultado: r.Result, Motivo: r.Motivo,
		Dificultad: dificultad(planDe(f, r.NN)), Estimado: sinDato, Datos: sinDato,
		Historia: grupo(f, r.Historia), PorQue: sinDato,
		Que: []string{}, Fuera: []string{}, Preguntas: []string{},
		Tareas: tareas(planDe(f, r.NN)), Eventos: eventos(f, r.NN), Comandos: []string{},
		Evidencia: Evidencia{Test: sinDato, SHARojo: sinDato, Demo: []string{}},
	}
	if f.Reportes[r.NN] {
		t.Evidencia.Reporte = si("reportes/s" + r.NN + ".xml")
	}
	if !r.Abierto.IsZero() && !r.Cerrado.IsZero() {
		t.Tiempo = si("tomó " + Duracion(r.Cerrado.Sub(r.Abierto)))
	}
	if enCanal {
		t.Que = []string{corto(strings.TrimSpace(canal.Texto), 600)}
	}
	t.Pasos = pasos(f, r.NN, nil, nil, enCanal, true)
	return t
}

func tarjetaHistoria(nn string, l LineaCanal) Tarjeta {
	titulo := corto(primeraLinea(l.Texto), 120)
	t := Tarjeta{
		ID: "S-" + nn, NN: nn, Titulo: titulo, Columna: ColHistoria, Orden: "#" + nn, Tipo: "historia",
		Dificultad: sinDato, Estimado: sinDato, Datos: si("sin recibo"),
		Historia: Grupo{Titulo: si("sin historia")}, PorQue: sinDato,
		Que: []string{corto(strings.TrimSpace(l.Texto), 600)}, Fuera: []string{}, Preguntas: []string{},
		Tareas: []Tarea{}, Eventos: []Evento{}, Comandos: []string{},
		Evidencia: Evidencia{Test: sinDato, SHARojo: sinDato, Demo: []string{}},
	}
	t.Pasos = pasos(Fuentes{}, nn, nil, nil, true, false)
	return t
}
