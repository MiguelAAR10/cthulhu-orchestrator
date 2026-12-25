package app

import (
	"bufio"
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"time"

	"orq/internal/diario"
	"orq/internal/orqdir"
	"orq/internal/sysinfo"
)

// La medición no añade registros al motor: lee el diario de cada misión, los lanzamientos y los
// logs. Todo puntero nulo es «desconocido». Nunca se rellena con cero.

const (
	pausaActiva  = 10 * time.Minute
	margenActivo = 2 * time.Minute
	pocosCasos   = 5
)

// ReglaMinutos se enseña siempre junto a la estimación.
const ReglaMinutos = "tus mensajes con menos de 10 minutos entre uno y otro forman un rato; cada rato dura del primero al último, más 2 minutos"

type MedicionMision struct {
	ID         string     `json:"id"`
	Titulo     string     `json:"titulo"`
	Resultado  string     `json:"resultado"`
	Aceptacion string     `json:"aceptacion"` // integrada | aceptada | pendiente | no | desconocida
	Problema   string     `json:"problema,omitempty"`
	Abierta    bool       `json:"abierta"`
	SinAprobar bool       `json:"sin_aprobar"`
	Incompleta bool       `json:"incompleta"` // un corte dejó pasos sin hora de fin: los tiempos son un mínimo
	Propuesta  *time.Time `json:"propuesta"`

	TotalMin       *float64 `json:"total_min"` // de la tarjeta al cierre, o hasta ahora si sigue abierta
	AgentesMin     *float64 `json:"agentes_min"`
	ComprobarMin   *float64 `json:"comprobar_min"`
	OrquestadorMin *float64 `json:"orquestador_min"` // incluye lo que espera a los demás
	EsperaTurnoMin *float64 `json:"espera_turno_min"`
	EsperaTuSiMin  *float64 `json:"espera_tu_si_min"`
	DetenidaMin    *float64 `json:"detenida_min"`

	Intentos     *int `json:"intentos"`     // veces que alguien construyó o reparó
	Correcciones *int `json:"correcciones"` // pedidas por el revisor
	Paradas      *int `json:"paradas"`      // veces que se detuvo hasta que alguien la retomó
	Preguntas    *int `json:"preguntas"`    // solo si algún agente dejó una registrada

	Mensajes          *int   `json:"mensajes"`
	MinutosEstimados  *int   `json:"minutos_estimados"`
	MinutosCorregidos *int   `json:"minutos_corregidos"`
	CorregidosPor     string `json:"corregidos_por,omitempty"`
	AManoMin          *int   `json:"a_mano_min"`
	AManoTarea        string `json:"a_mano_tarea,omitempty"`

	Consumo        []ConsumoModelo `json:"consumo"`
	ConsumoParcial bool            `json:"consumo_parcial"` // hubo agentes que no lo dejaron escrito

	aprobada bool
	pasos    int // de agentes, según el diario
}

type ConsumoModelo struct {
	Modelo  string   `json:"modelo"`
	Entrada int64    `json:"tokens_entrada"` // con lo leído y escrito en caché
	Salida  int64    `json:"tokens_salida"`
	USD     *float64 `json:"usd"` // nulo si no lo dijo en todas sus respuestas

	gastado float64 // lo que sí consta, aunque alguna respuesta no lo dijera: es lo que mira el tope
}

// Minutos da la cifra corregida o, si no hay, la estimada.
func (m MedicionMision) Minutos() *int { return cmp.Or(m.MinutosCorregidos, m.MinutosEstimados) }

type MedicionProyecto struct {
	Regla    string           `json:"regla_minutos"`
	Resumen  ResumenMedicion  `json:"resumen"`
	Misiones []MedicionMision `json:"misiones"` // la más reciente primero
}

type ResumenMedicion struct {
	Aceptadas  int `json:"aceptadas"`
	ConMinutos int `json:"aceptadas_con_minutos"`
	// MinutosPropiosPorAceptada solo mira los minutos de cada aceptada: no cuenta lo fallido ni lo cancelado.
	MinutosPropiosPorAceptada *float64 `json:"minutos_propios_por_aceptada"`
	// MinutosTotalesPorAceptada reparte entre lo aceptado todos tus minutos: también los de lo que
	// falló, se canceló o no se sabe de qué misión es.
	MinutosTotalesPorAceptada *float64 `json:"minutos_totales_por_aceptada"`
	OtrasMin                  *int     `json:"minutos_en_otras"`     // en lo que no se aceptó
	SinAsignar                int      `json:"mensajes_sin_asignar"` // se referían a más de una misión
	SinAsignarMin             *int     `json:"minutos_sin_asignar"`
	SinSaber                  int      `json:"aceptacion_desconocida"`
	Comparadas                int      `json:"comparadas"` // aceptadas, con sus minutos y los de hacerlo a mano
	ConCthulhuMin             *int     `json:"con_cthulhu_min"`
	AManoMin                  *int     `json:"a_mano_min"`
	Nota                      string   `json:"nota"`
}

// Medicion es lo que lee Studio: una llamada, sin cambiar ninguna misión.
func (s Encargos) Medicion() (MedicionProyecto, error) {
	out := MedicionProyecto{Regla: ReglaMinutos, Misiones: []MedicionMision{}}
	ds, err := os.ReadDir(s.dir(""))
	if err != nil && !os.IsNotExist(err) {
		return out, err
	}
	b, err := s.medidor()
	if err != nil {
		return out, err
	}
	for _, d := range ds {
		if d.IsDir() && idEncargo.MatchString(d.Name()) {
			out.Misiones = append(out.Misiones, b.medir(d.Name()))
		}
	}
	slices.SortStableFunc(out.Misiones, func(a, b MedicionMision) int {
		switch {
		case a.Propuesta == nil && b.Propuesta == nil:
			return 0
		case a.Propuesta == nil:
			return 1
		case b.Propuesta == nil:
			return -1
		}
		return b.Propuesta.Compare(*a.Propuesta)
	})
	out.Resumen = resumir(out.Misiones, b.mensajes[""])
	return out, nil
}

func (s Encargos) MedirMision(id string) (MedicionMision, error) {
	if _, err := s.leer(id); err != nil {
		return MedicionMision{}, err
	}
	b, err := s.medidor()
	if err != nil {
		return MedicionMision{}, err
	}
	return b.medir(id), nil
}

func resumir(ms []MedicionMision, sinAsignar []time.Time) ResumenMedicion {
	var r ResumenMedicion
	suma, total, hayTotal := 0, 0, false
	if len(sinAsignar) > 0 {
		n := minutosActivos(sinAsignar)
		r.SinAsignar, r.SinAsignarMin = len(sinAsignar), &n
		total, hayTotal = n, true
	}
	sumar := func(p **int, n int) {
		if *p == nil {
			*p = new(int)
		}
		**p += n
	}
	for _, m := range ms {
		n := m.Minutos()
		if n != nil {
			total, hayTotal = total+*n, true
		}
		switch m.Aceptacion {
		case "integrada", "aceptada":
			r.Aceptadas++
			if n != nil {
				r.ConMinutos++
				suma += *n
				if m.AManoMin != nil {
					r.Comparadas++
					sumar(&r.ConCthulhuMin, *n)
					sumar(&r.AManoMin, *m.AManoMin)
				}
			}
			continue
		case "desconocida":
			r.SinSaber++
		}
		if n != nil {
			sumar(&r.OtrasMin, *n)
		}
	}
	if r.ConMinutos > 0 {
		v := math.Round(float64(suma)/float64(r.ConMinutos)*10) / 10
		r.MinutosPropiosPorAceptada = &v
	}
	if r.Aceptadas > 0 && hayTotal {
		v := math.Round(float64(total)/float64(r.Aceptadas)*10) / 10
		r.MinutosTotalesPorAceptada = &v
	}
	switch {
	case r.Aceptadas == 0:
		r.Nota = "Aún no hay cambios aceptados. Entregado no es aceptado."
	case r.ConMinutos < pocosCasos:
		r.Nota = fmt.Sprintf("Pocos casos (%d de al menos %d): todavía no dice si ahorra tiempo.", r.ConMinutos, pocosCasos)
	case r.Comparadas < pocosCasos:
		r.Nota = fmt.Sprintf("Pocos casos comparados con hacerlo a mano (%d de al menos %d): no se puede decir cuánto ahorra.", r.Comparadas, pocosCasos)
	default:
		r.Nota = fmt.Sprintf("En %d tareas comparadas: %d minutos tuyos con Cthulhu y %d a mano.", r.Comparadas, *r.ConCthulhuMin, *r.AManoMin)
	}
	return r
}

// medidor reúne lo que comparten todas las misiones para leerlo una vez.
type medidor struct {
	Encargos
	runs      []recordedRun
	eventos   []diario.Evento
	mensajes  map[string][]time.Time
	principal ramaPrincipal
	fallo     error
	ahora     time.Time
}

func (s Encargos) medidor() (medidor, error) {
	b := medidor{Encargos: s, ahora: time.Now()}
	var err error
	if b.eventos, err = diario.Leer(s.journal()); err != nil {
		return b, err
	}
	b.runs = recordedRuns(b.eventos)
	b.mensajes = s.horas()
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	b.principal, b.fallo = buscarPrincipal(ctx, s.root)
	return b, nil
}

func enMinutos(d time.Duration) *float64 {
	v := math.Round(d.Minutes()*1000) / 1000
	return &v
}

func (b medidor) medir(id string) MedicionMision {
	m := MedicionMision{ID: id, Titulo: "Encargo ilegible", Resultado: "desconocido", Aceptacion: "desconocida"}
	e, err := b.leer(id)
	if err != nil {
		m.Problema = err.Error()
		return m
	}
	m.Titulo = e.Propuesta.Titulo
	// Ver distingue lo que corre de lo que se cortó.
	m.Resultado, m.Abierta = e.Resultado, !e.definitivo
	if v, err := b.Ver(id); err == nil && !e.definitivo {
		m.Resultado = v.Resultado
	}
	if err = b.tiempos(&m, e); err != nil {
		m.Problema = err.Error()
	}
	b.lanzamientos(&m, e)
	b.aceptacion(&m, e)
	b.anotado(&m, e)
	if horas := b.mensajes[id]; len(horas) > 0 {
		n, activos := len(horas), minutosActivos(horas)
		m.Mensajes, m.MinutosEstimados = &n, &activos
	}
	m.Consumo, m.ConsumoParcial = consumo(e.dir, max(m.pasos, b.agentes(e)))
	return m
}

// tiempos vuelve a aplicar el diario con las reglas del motor y suma lo que hay entre sus horas.
func (b medidor) tiempos(m *MedicionMision, e EstadoEncargo) error {
	eventos, err := diario.Leer(diario.Ruta(e.dir))
	if err != nil {
		return err
	}
	var intentos, comprobaciones, correcciones, paradas int
	var agentes, comprobar, turno, detenida time.Duration
	var hayAgentes, hayComprobar, enEspera bool
	var desde, parada time.Time
	estado := EstadoEncargo{Propuesta: e.Propuesta}
	for _, v := range eventos {
		etapa, pedia := estado.Etapa, estado.espera
		if err = estado.aplicar(v); err != nil {
			return err
		}
		switch v.Paso {
		case "proponer":
			m.Propuesta = &v.TS
		case "aprobar":
			m.aprobada = true
			if m.Propuesta != nil {
				m.EsperaTuSiMin = enMinutos(v.TS.Sub(*m.Propuesta))
			}
		case "entrar":
			turno += v.TS.Sub(pedia) // en la cola del proyecto
		case "inicio":
			desde, enEspera = v.TS, false
			if etapa == "construir" || etapa == "reparar" {
				intentos++
			} else if etapa == "comprobar" {
				comprobaciones++
			}
		case "espera":
			enEspera = true
		case "turno":
			turno += v.TS.Sub(desde)
			desde, enEspera = v.TS, false
		case "continuar", "cancelar", "detener":
			if !desde.IsZero() { // no se sabe cuándo se paró
				m.Incompleta = true
			}
			desde = time.Time{}
		case "fin":
			d := v.TS.Sub(desde)
			desde = time.Time{}
			switch {
			case enEspera:
				turno += d
			case etapa == "construir" || etapa == "reparar" || etapa == "revisar":
				agentes, hayAgentes = agentes+d, true
				m.pasos++
			case etapa == "comprobar":
				comprobar, hayComprobar = comprobar+d, true
			}
			enEspera = false
			if etapa == "revisar" && v.Resultado == "corregir" {
				correcciones++
			}
		}
		sumarParada(&parada, &detenida, &paradas, v.TS, estado.Resultado == "bloqueado" && !estado.definitivo)
	}
	m.SinAprobar = !m.aprobada
	if m.Propuesta != nil {
		fin := e.ultimo
		if m.Abierta {
			fin = b.ahora
		}
		m.TotalMin = enMinutos(fin.Sub(*m.Propuesta))
	}
	if !parada.IsZero() {
		detenida += b.ahora.Sub(parada)
	}
	m.Intentos, m.Correcciones, m.Paradas = &intentos, &correcciones, &paradas
	m.EsperaTurnoMin, m.DetenidaMin = enMinutos(turno), enMinutos(detenida)
	// Sin ningún paso medido, cero solo es verdad si tampoco hubo intentos.
	if hayAgentes || intentos == 0 {
		m.AgentesMin = enMinutos(agentes)
	}
	if hayComprobar || comprobaciones == 0 {
		m.ComprobarMin = enMinutos(comprobar)
	}
	return nil
}

// sumarParada cuenta una vez cada parada, aunque mientras dura se anoten otras cosas.
func sumarParada(desde *time.Time, total *time.Duration, veces *int, ahora time.Time, parada bool) {
	switch {
	case parada && desde.IsZero():
		*desde = ahora
		*veces++
	case !parada && !desde.IsZero():
		*total += ahora.Sub(*desde)
		*desde = time.Time{}
	}
}

func (b medidor) agentes(e EstadoEncargo) int {
	n := 0
	for _, r := range b.runs {
		if dataString(r.start, "encargo") == e.Huella && dataString(r.start, "role") != "exam" {
			n++
		}
	}
	return n
}

func (b medidor) lanzamientos(m *MedicionMision, e EstadoEncargo) {
	var orquestador time.Duration
	var hay bool
	preguntas := 0
	for _, r := range b.runs {
		if dataString(r.start, "encargo") != e.Huella {
			continue
		}
		if r.end != nil && r.end.Resultado == "question" {
			preguntas++
		}
		if dataString(r.start, "role") != rolOrquestador {
			continue
		}
		if r.end == nil || r.end.Resultado == "desconocido" {
			// Al entregar, el orquestador aún se despide unos segundos: eso no es un corte.
			m.Incompleta = m.Incompleta || !m.Abierta && !(r.end == nil && sysinfo.Vivo(r.agent()))
			continue
		}
		orquestador, hay = orquestador+r.end.TS.Sub(r.start.TS), true
	}
	if hay || !e.mision() {
		m.OrquestadorMin = enMinutos(orquestador)
	}
	if preguntas > 0 {
		m.Preguntas = &preguntas
	}
}

func (b medidor) aceptacion(m *MedicionMision, e EstadoEncargo) {
	if e.Commit != "" {
		if b.fallo == nil {
			ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
			defer cancel()
			if dentro, err := b.principal.integra(ctx, b.root, e.Commit); err == nil {
				m.Aceptacion = "pendiente"
				if dentro {
					m.Aceptacion = "integrada"
					return
				}
			}
		}
		if slices.ContainsFunc(b.eventos, func(v diario.Evento) bool {
			return v.Tipo == "medicion" && v.Op == e.Huella && v.Paso == "aceptar" && dataString(v, "commit") == e.Commit
		}) {
			m.Aceptacion = "aceptada"
			return
		}
	} else {
		m.Aceptacion = "pendiente"
	}
	if e.definitivo && e.Resultado != "entregado" && m.Aceptacion == "pendiente" {
		m.Aceptacion = "no"
	}
}

func (b medidor) anotado(m *MedicionMision, e EstadoEncargo) {
	for _, v := range b.eventos {
		if v.Tipo != "medicion" || v.Op != e.Huella {
			continue
		}
		n, ok := v.Datos["minutos"].(float64)
		minutos := int(n)
		switch {
		case ok && v.Paso == "minutos":
			m.MinutosCorregidos, m.CorregidosPor = &minutos, v.Actor
		case ok && v.Paso == "a_mano":
			m.AManoMin, m.AManoTarea = &minutos, v.Detalle
		}
	}
}

// CorregirMinutos guarda la cifra del responsable. La estimada no se toca.
func (s Encargos) CorregirMinutos(id string, minutos int, terminal bool) error {
	return s.anotarMedicion(id, "minutos", "", minutos, terminal)
}

// AnotarAMano guarda cuánto llevó una tarea equivalente sin Cthulhu.
func (s Encargos) AnotarAMano(id string, minutos int, tarea string, terminal bool) error {
	return s.anotarMedicion(id, "a_mano", tarea, minutos, terminal)
}

func (s Encargos) anotarMedicion(id, paso, detalle string, minutos int, terminal bool) error {
	if minutos < 0 || minutos > 100000 {
		return errors.New("los minutos van de 0 a 100000")
	}
	e, err := s.leer(id)
	if err != nil {
		return err
	}
	actor := "el chat"
	if terminal {
		actor = "ti"
	}
	return diario.Anotar(s.journal(), diario.Evento{Tipo: "medicion", Op: e.Huella, Paso: paso, Actor: actor, Detalle: detalle, Datos: map[string]any{"minutos": minutos}})
}

// Aceptar es la palabra expresa del responsable sobre un commit entregado que no se integró tal cual.
func (s Encargos) Aceptar(id string) error {
	e, err := s.leer(id)
	if err != nil {
		return err
	}
	if e.Resultado != "entregado" || e.Commit == "" {
		return fmt.Errorf("solo se acepta algo entregado, esta misión está en «%s»", e.Resultado)
	}
	return diario.Anotar(s.journal(), diario.Evento{Tipo: "medicion", Op: e.Huella, Paso: "aceptar", Actor: "owner", Datos: map[string]any{"commit": e.Commit}})
}

func minutosActivos(horas []time.Time) int {
	horas = slices.Clone(horas)
	slices.SortFunc(horas, time.Time.Compare)
	var total time.Duration
	for i, h := range horas {
		if i > 0 && h.Sub(horas[i-1]) < pausaActiva {
			total += h.Sub(horas[i-1])
		} else {
			total += margenActivo
		}
	}
	return int(math.Ceil(total.Minutes()))
}

// consumo lee lo que los agentes dejaron en sus logs. Claude lo escribe al terminar, si responde en
// JSON: de uno al que mataron no se sabe. El log de la comprobación no cuenta, es del proyecto.
func consumo(dir string, agentes int) ([]ConsumoModelo, bool) {
	logs, _ := filepath.Glob(filepath.Join(dir, "*.log"))
	porModelo := map[string]ConsumoModelo{}
	con := 0
	for _, log := range logs {
		if strings.HasSuffix(log, "-comprobar.log") {
			continue
		}
		f, err := os.Open(log)
		if err != nil {
			continue
		}
		sc := bufio.NewScanner(f)
		sc.Buffer(make([]byte, 64*1024), 4*1024*1024)
		for sc.Scan() {
			var sobre struct {
				Uso map[string]struct {
					Entrada  int64    `json:"inputTokens"`
					Salida   int64    `json:"outputTokens"`
					Leida    int64    `json:"cacheReadInputTokens"`
					Guardada int64    `json:"cacheCreationInputTokens"`
					USD      *float64 `json:"costUSD"`
				} `json:"modelUsage"`
			}
			if !strings.HasPrefix(sc.Text(), "{") || json.Unmarshal(sc.Bytes(), &sobre) != nil || len(sobre.Uso) == 0 {
				continue
			}
			con++
			for modelo, u := range sobre.Uso {
				c, visto := porModelo[modelo]
				usd := u.USD
				gastado := c.gastado
				if u.USD != nil {
					gastado += *u.USD
				}
				if visto && (usd == nil || c.USD == nil) {
					usd = nil
				} else if visto {
					suma := *c.USD + *u.USD
					usd = &suma
				}
				porModelo[modelo] = ConsumoModelo{modelo, c.Entrada + u.Entrada + u.Leida + u.Guardada, c.Salida + u.Salida, usd, gastado}
			}
		}
		f.Close()
	}
	if len(porModelo) == 0 {
		return nil, agentes > 0
	}
	out := []ConsumoModelo{}
	for _, c := range porModelo {
		out = append(out, c)
	}
	slices.SortFunc(out, func(a, b ConsumoModelo) int { return strings.Compare(a.Modelo, b.Modelo) })
	return out, con < agentes
}

// Las horas de los mensajes salen de la conversación de Claude, que marca cuáles tecleó una
// persona. Se guarda la hora, el identificador y la misión, nunca el texto.
type sesionHoras struct {
	Transcripcion string        `json:"transcripcion"`
	Mensajes      []horaMensaje `json:"mensajes"`
}

type horaMensaje struct {
	ID      string    `json:"id"`
	Cuando  time.Time `json:"cuando"`
	Mision  string    `json:"mision,omitempty"`
	Ambiguo bool      `json:"ambiguo,omitempty"` // se refería a más de una misión: no es de ninguna
}

var (
	sesionID  = regexp.MustCompile(`^[0-9A-Za-z-]{1,64}$`)
	posibleID = regexp.MustCompile(`\b[0-9a-f]{12}\b`)
)

// AnotarHoras la llama el hook en cada mensaje. No falla hacia fuera: medir nunca estorba.
func AnotarHoras(p PromptChat) {
	if p.Evento != "UserPromptSubmit" || p.AgentID != "" || !sesionID.MatchString(p.Sesion) || p.Transcripcion == "" {
		return
	}
	s, err := AbrirEncargos()
	if err != nil {
		return
	}
	if _, err = os.Stat(s.dir("")); err == nil {
		s.sincronizar(p.Sesion, p.Transcripcion)
	}
}

// sincronizar relee la conversación entera, así recoge también lo que un aviso anterior no vio
// escrito todavía. Lo ya guardado se conserva aunque Claude borre la conversación.
func (s Encargos) sincronizar(sesion, transcripcion string) sesionHoras {
	dir := filepath.Join(s.root, ".orq", "medicion")
	path := filepath.Join(dir, sesion+".json")
	h := sesionHoras{Transcripcion: transcripcion}
	antes, errAntes := os.ReadFile(path)
	if errAntes == nil {
		_ = json.Unmarshal(antes, &h)
		h.Transcripcion = cmp.Or(transcripcion, h.Transcripcion)
	}
	filas, err := leerChat(h.Transcripcion)
	if err != nil {
		return h
	}
	vistos := map[string]int{}
	for i, m := range h.Mensajes {
		vistos[m.ID] = i
	}
	// Un mensaje es de la misión a la que se refiere lo dicho desde el anterior, él incluido, solo
	// si es una. Si son varias es ambiguo, no se elige por el orden. Si no nombra ninguna, sigue
	// con la de antes, también si aquella era ambigua.
	var orden []int
	actual, ambiguo := "", false
	citadas := map[string]bool{}
	for _, f := range filas {
		for _, id := range posibleID.FindAllString(f.texto(), -1) {
			if _, err := os.Stat(filepath.Join(s.dir(id), "propuesta.json")); err == nil {
				citadas[id] = true
			}
		}
		hora, _ := f.Cuando.(string)
		cuando, err := time.Parse(time.RFC3339, hora)
		if f.PromptID == "" || !f.humana() || !f.entra() || err != nil {
			continue
		}
		switch len(citadas) {
		case 0:
		case 1:
			for id := range citadas {
				actual, ambiguo = id, false
			}
		default:
			actual, ambiguo = "", true
		}
		clear(citadas)
		i, ok := vistos[f.PromptID]
		if !ok {
			i = len(h.Mensajes)
			vistos[f.PromptID] = i
			h.Mensajes = append(h.Mensajes, horaMensaje{ID: f.PromptID, Cuando: cuando.UTC()})
		}
		if ambiguo {
			h.Mensajes[i].Mision, h.Mensajes[i].Ambiguo = "", true
		} else {
			h.Mensajes[i].Mision, h.Mensajes[i].Ambiguo = cmp.Or(actual, h.Mensajes[i].Mision), false
		}
		orden = append(orden, i)
	}
	// Lo hablado antes de la primera tarjeta es de esa tarjeta, si no era ambiguo.
	siguiente := ""
	for _, i := range slices.Backward(orden) {
		if h.Mensajes[i].Mision == "" && !h.Mensajes[i].Ambiguo {
			h.Mensajes[i].Mision = siguiente
		}
		siguiente = h.Mensajes[i].Mision
	}
	if raw, err := json.Marshal(h); err == nil && string(raw) != string(antes) && os.MkdirAll(dir, 0700) == nil {
		_ = orqdir.WriteAtomic(path, raw)
	}
	return h
}

// horas junta los mensajes de cada misión, también de las sesiones que dieron un sí antes de que
// existiera esta medición.
func (s Encargos) horas() map[string][]time.Time {
	sesiones := map[string]string{}
	guardadas, _ := filepath.Glob(filepath.Join(s.root, ".orq", "medicion", "*.json"))
	for _, p := range guardadas {
		sesiones[strings.TrimSuffix(filepath.Base(p), ".json")] = ""
	}
	chats, _ := filepath.Glob(filepath.Join(s.dir("*"), "chat.json"))
	for _, p := range chats {
		var si siChat
		if raw, err := os.ReadFile(p); err == nil && json.Unmarshal(raw, &si) == nil && si.Transcripcion != "" && sesionID.MatchString(si.Sesion) {
			sesiones[si.Sesion] = si.Transcripcion
		}
	}
	out, vistos := map[string][]time.Time{}, map[string]bool{}
	for sesion, transcripcion := range sesiones {
		if !sesionID.MatchString(sesion) {
			continue
		}
		for _, m := range s.sincronizar(sesion, transcripcion).Mensajes {
			if (m.Mision != "" || m.Ambiguo) && !vistos[m.ID] { // una sesión bifurcada repite los suyos
				vistos[m.ID] = true
				out[m.Mision] = append(out[m.Mision], m.Cuando) // "" son los sin asignar
			}
		}
	}
	return out
}
