package app

import (
	"cmp"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"syscall"
	"time"

	"orq/internal/canal"
	"orq/internal/diario"
	"orq/internal/identidad"
)

// Respuesta es algo que se preguntó o se decidió. Studio la enseña; se contesta donde dice Orden.
type Respuesta struct {
	ID        string     `json:"id"` // de dónde sale: encargo:, lanzamiento:, mensaje: o nota:
	Tipo      string     `json:"tipo"`
	Estado    string     `json:"estado"`
	De        string     `json:"de"`
	Para      string     `json:"para"`
	Cuando    *time.Time `json:"cuando,omitempty"`
	Que       string     `json:"que"`
	Motivo    string     `json:"motivo,omitempty"`
	Respuesta string     `json:"respuesta,omitempty"`
	Encargo   string     `json:"encargo,omitempty"`
	Titulo    string     `json:"titulo,omitempty"`
	Orden     string     `json:"orden,omitempty"`
}

const (
	RespuestaPendiente = "pendiente"  // espera al responsable
	RespuestaEnEquipo  = "en_equipo"  // espera a otro agente
	RespuestaDada      = "respondida" // o decidida
	RespuestaPropuesta = "propuesta"
	RespuestaVencida   = "vencida"
	RespuestaRetirada  = "retirada"
	RespuestaPerdida   = "perdida" // se contestó, pero su texto cambió o falta
)

// ListaRespuestas lleva primero lo pendiente del responsable. Con algo en Desconocido, una lista
// vacía no quiere decir que no haya preguntas.
type ListaRespuestas struct {
	Respuestas  []Respuesta `json:"respuestas"`
	Pendientes  int         `json:"pendientes"`
	Desconocido []string    `json:"desconocido"`
}

// Anadir suma respuestas de otra fuente y vuelve a ordenar.
func (l *ListaRespuestas) Anadir(rs ...Respuesta) {
	l.Respuestas = append(l.Respuestas, rs...)
	orden := func(r Respuesta) int {
		switch r.Estado {
		case RespuestaPendiente:
			return 0
		case RespuestaPropuesta, RespuestaPerdida:
			return 1
		case RespuestaEnEquipo:
			return 2
		}
		return 3
	}
	slices.SortStableFunc(l.Respuestas, func(a, b Respuesta) int {
		if o := orden(a) - orden(b); o != 0 || a.Cuando == nil || b.Cuando == nil {
			return o
		}
		return b.Cuando.Compare(*a.Cuando)
	})
	l.Pendientes = 0
	for _, r := range l.Respuestas {
		if r.Estado == RespuestaPendiente || r.Estado == RespuestaPropuesta || r.Estado == RespuestaPerdida && r.Para == "responsable" {
			l.Pendientes++
		}
	}
}

// Respuestas junta lo que consta en las misiones, los lanzamientos y el canal. Solo lee.
func (s Encargos) Respuestas() ListaRespuestas {
	l := ListaRespuestas{Respuestas: []Respuesta{}, Desconocido: []string{}}
	cmd := identidad.Comando()
	if EsEjemplo(s.root) {
		l.Desconocido = append(l.Desconocido, "la carpeta es de ejemplo: no hay preguntas ni decisiones reales")
		return l
	}
	es, err := s.Listar()
	if err != nil {
		l.Desconocido = append(l.Desconocido, "misiones: "+err.Error())
	}
	principal := s.principal()
	guardadas, _ := s.propuestas()
	for _, e := range es {
		v := s.vista(e)
		v.integrada(principal, s.root)
		v.sustituida(e, guardadas)
		base := Respuesta{Encargo: e.ID, Titulo: v.Titulo}
		if e.Propuesta.Titulo == "" {
			l.Desconocido = append(l.Desconocido, "no se puede leer el encargo "+e.ID)
			continue
		}
		if a := e.Aprobacion; a != nil {
			r := base
			r.ID, r.Tipo, r.Estado, r.De, r.Para, r.Cuando = "encargo:"+e.ID+":si", "aprobacion", RespuestaDada, "Atena", "responsable", hora(a.Cuando)
			r.Que, r.Respuesta = "¿Hacemos «"+v.Titulo+"»?", cmp.Or(a.Mensaje, "sí")
			l.Respuestas = append(l.Respuestas, r)
		}
		for i, d := range e.Decisiones {
			r := base
			r.ID, r.Tipo, r.Estado, r.De, r.Cuando = "encargo:"+e.ID+":paso:"+strconv.Itoa(i+1), "decision", RespuestaDada, "orquestador", hora(d.Cuando)
			r.Que, r.Motivo = "Siguiente paso: "+cmp.Or(nombreEtapa[d.Paso], d.Paso), d.Motivo
			l.Respuestas = append(l.Respuestas, r)
		}
		r := base
		r.ID, r.De, r.Para, r.Cuando, r.Orden = "encargo:"+e.ID+":ahora", "Cthulhu", "responsable", hora(e.ultimo), cmd+" encargo ver "+e.ID
		motivo, _ := enClaro(v.Bloqueo)
		switch {
		case e.Resultado == descartado || e.Resultado == "cancelado":
			r.Tipo, r.Estado, r.De, r.Para, r.Que, r.Motivo, r.Orden = "decision", RespuestaDada, "", "", v.Estado, e.Motivo, ""
			if e.Resultado == descartado {
				r.De = "responsable"
			} else {
				r.De = Desconocido // el diario no dice quién canceló
			}
		case !v.TuTurno || e.SeRetoma:
			continue
		case e.Resultado == "propuesto":
			r.De, r.Tipo, r.Estado, r.Que, r.Motivo = "Atena", "aprobacion", RespuestaPendiente, "¿Hacemos «"+v.Titulo+"»?", v.ParaQue
			if motivo != "" {
				r.Que, r.Motivo = "¿Ponemos al día «"+v.Titulo+"»?", motivo
			}
		case e.Resultado == "entregado":
			r.Tipo, r.Estado, r.Que = "validacion", RespuestaPendiente, "¿Aceptas la entrega de «"+v.Titulo+"»?"
			r.Orden = cmd + " ficha " + e.ID
		default:
			r.Tipo, r.Estado, r.Que, r.Motivo = "bloqueo", RespuestaPendiente, "Se detuvo «"+v.Titulo+"». ¿Cómo seguimos?", motivo
		}
		l.Respuestas = append(l.Respuestas, r)
	}
	s.preguntasAgentes(&l, es)
	s.preguntasCanal(&l)
	l.Anadir()
	return l
}

func (s Encargos) preguntasAgentes(l *ListaRespuestas, es []EstadoEncargo) {
	runs, err := s.readRuns()
	if err != nil {
		l.Desconocido = append(l.Desconocido, "preguntas de los agentes: "+err.Error())
		return
	}
	ultima := map[string]string{} // el archivo de la pregunta se reutiliza: solo vale para la última
	for _, r := range runs {
		if r.end != nil && r.end.Resultado == "question" {
			ultima[dataString(*r.end, "question")] = r.start.Op
		}
	}
	for _, r := range runs {
		if r.end == nil || r.end.Resultado != "question" {
			continue
		}
		x := Respuesta{ID: "lanzamiento:" + r.start.Op, Tipo: "pregunta", De: "constructor", Para: "planificador", Estado: RespuestaEnEquipo, Cuando: hora(r.end.TS), Titulo: dataString(r.start, "ticket")}
		if i := slices.IndexFunc(es, func(e EstadoEncargo) bool { return e.Huella == dataString(r.start, "encargo") }); i >= 0 {
			x.Encargo, x.Titulo = es[i].ID, es[i].Propuesta.Titulo
		}
		por := "planner"
		if dataString(*r.end, "kind") != "technical" { // cambia lo aprobado: solo contesta el responsable
			por, x.Para, x.Estado = "owner", "responsable", RespuestaPendiente
		}
		x.Orden = identidad.Comando() + " run answer " + r.start.Op + " --by " + por + " --file RUTA"
		if ruta := dataString(*r.end, "question"); ultima[ruta] == r.start.Op {
			x.Que = textoCorto(ruta)
		}
		x.Que = cmp.Or(x.Que, Desconocido)
		if r.answer != nil {
			x.Estado, x.Respuesta = RespuestaPerdida, Desconocido
			if diario.RespuestaIntacta(*r.answer) {
				x.Estado, x.Respuesta, x.Orden = RespuestaDada, cmp.Or(textoCorto(dataString(*r.answer, "file")), Desconocido), ""
			}
		}
		l.Respuestas = append(l.Respuestas, x)
	}
}

func (s Encargos) preguntasCanal(l *ListaRespuestas) {
	ms, err := canal.Load(filepath.Join(s.root, ".orq", "canal.jsonl"))
	if err != nil {
		l.Desconocido = append(l.Desconocido, "mensajes entre agentes: "+err.Error())
		return
	}
	for _, m := range ms {
		if m.Tipo != "pregunta" {
			continue
		}
		x := Respuesta{ID: "mensaje:" + m.ID, Tipo: "pregunta", Estado: RespuestaEnEquipo, De: m.De, Para: m.Para, Cuando: hora(m.TS), Que: m.Texto, Titulo: m.Attempt}
		for _, r := range ms {
			if r.Ref == m.ID && r.Tipo == "respuesta" {
				x.Estado, x.Respuesta = RespuestaDada, r.Texto // la última cuenta
			}
		}
		l.Respuestas = append(l.Respuestas, x)
	}
}

// textoCorto lee un archivo normal de texto, hasta 16 KiB. Vacío si no se puede.
func textoCorto(ruta string) string {
	if ruta == "" {
		return ""
	}
	f, err := os.OpenFile(ruta, os.O_RDONLY|syscall.O_NONBLOCK|syscall.O_NOFOLLOW, 0)
	if err != nil {
		return ""
	}
	defer f.Close()
	if fi, err := f.Stat(); err != nil || !fi.Mode().IsRegular() {
		return ""
	}
	raw, err := io.ReadAll(io.LimitReader(f, 16<<10))
	if err != nil {
		return ""
	}
	return strings.TrimSpace(strings.ToValidUTF8(string(raw), "�"))
}
