package app

import (
	"context"
	"math"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"orq/internal/diario"
	"orq/internal/sysinfo"
	"orq/internal/terminal/herdr"
)

// La ejecución enseña quién trabaja en cada misión. Todo sale del diario y del registro de
// lanzamientos; un puntero nulo o «desconocido» es que nadie lo registró. No lee conversaciones.

type Ejecucion struct {
	Leido      time.Time         `json:"leido"`
	Momento    string            `json:"momento"` // dia | noche, según la hora de esta máquina
	Ejemplo    bool              `json:"datos_de_ejemplo"`
	Activos    int               `json:"agentes_activos"`
	EnMarcha   int               `json:"misiones_en_marcha"`
	EnParalelo bool              `json:"en_paralelo"` // ahora mismo trabajan dos o más
	Misiones   []EjecucionMision `json:"misiones"`
	Antiguas   int               `json:"antiguas_sin_mostrar"`
	Avisos     []string          `json:"desconocido"`
	Sesiones   []SesionEjecucion `json:"sesiones"` // Atena y trabajadores en su terminal
}

// SesionEjecucion es una sesión abierta en Herdr de la que el aviso de Cthulhu midió el contexto.
type SesionEjecucion struct {
	Nombre   string    `json:"nombre"`
	Estado   string    `json:"estado"` // como lo da Herdr
	Contexto *Contexto `json:"contexto"`
	Medido   time.Time `json:"medido"`
	Relevo   bool      `json:"dejo_relevo"`
}

type EjecucionMision struct {
	ID          string            `json:"id"`
	Titulo      string            `json:"titulo"`
	ParaQue     string            `json:"para_que"`
	Estado      string            `json:"estado"`
	TuTurno     bool              `json:"te_toca"`
	Terminada   bool              `json:"terminada"`
	Causa       string            `json:"causa,omitempty"`
	PasosHechos int               `json:"pasos_hechos"`
	PasosTotal  int               `json:"pasos_total"`
	Pasos       []PasoEjecucion   `json:"pasos"`
	Equipo      []RolEjecucion    `json:"equipo"`
	Linea       []TramoEjecucion  `json:"linea_de_tiempo"`
	ALaVez      int               `json:"maximo_a_la_vez"` // agentes, sin contar a quien dirige
	Revision    RevisionEjecucion `json:"revision"`
	Pruebas     PruebasEjecucion  `json:"pruebas"`
	Consumo     []string          `json:"consumo"`
	Tokens      *int64            `json:"tokens"` // de entrada y salida; nulo si falta el de algún agente
}

type PasoEjecucion struct {
	Clave  string `json:"clave"`
	Nombre string `json:"nombre"`
	Estado string `json:"estado"`
}

type RolEjecucion struct {
	Rol          string     `json:"rol"`
	Hace         string     `json:"que_hace"`
	Ahora        string     `json:"ahora"`
	Estado       string     `json:"estado"` // trabaja | espera | descansa | termino | detenido | no participa | desconocido
	Modelo       string     `json:"modelo"`
	Desde        *time.Time `json:"desde"`
	Segundos     *float64   `json:"segundos"`           // de lo que tiene inicio y fin, más lo que lleva ahora
	Veces        int        `json:"veces"`              // que se lanzó
	SinMedir     int        `json:"veces_sin_medir"`    // cortes sin hora de fin
	Herramientas []string   `json:"herramientas"`       // las que se le permitieron, no las que usó
	Criterio     []string   `json:"criterio,omitempty"` // solo del arquitecto: lo acordado en la tarjeta
	Contexto     *Contexto  `json:"contexto"`           // de su última sesión, nulo si no la hubo
	Renovaciones int        `json:"renovaciones"`       // sesiones que se cambiaron por otra al llenarse
}

type TramoEjecucion struct {
	Rol      string     `json:"rol"`
	Intento  int        `json:"intento"`
	Inicio   time.Time  `json:"inicio"`
	Fin      *time.Time `json:"fin"`
	Estado   string     `json:"estado"` // trabaja | termino | fallo | cortado | desconocido
	Segundos *float64   `json:"segundos"`
	Contexto *Contexto  `json:"contexto"` // nulo si no es un modelo
	Renovada bool       `json:"renovada"` // se llenó y otra siguió desde el diario
}

type RevisionEjecucion struct {
	Veces     int             `json:"veces"`
	Errores   *int            `json:"errores"` // que marcó el revisor en total
	Rondas    []RondaRevision `json:"rondas"`
	Veredicto string          `json:"veredicto"`
}

type RondaRevision struct {
	Cuando    time.Time `json:"cuando"`
	Resultado string    `json:"resultado"` // aprobada | pidió cambios | sin veredicto | en curso
	Errores   *int      `json:"errores"`
	Texto     string    `json:"texto,omitempty"`
}

type PruebasEjecucion struct {
	Comando  string `json:"comando"`
	Pasadas  int    `json:"veces_que_pasaron"`
	Fallidas int    `json:"veces_que_fallaron"`
	Ultima   string `json:"ultima"` // pasó | falló | en curso | pendiente | desconocido
	Salida   string `json:"ultimas_lineas,omitempty"`
}

const (
	noParticipa  = "no participa"
	tramoFallo   = "fallo"
	tramoCortado = "cortado"
)

// Ejecucion lee un proyecto. Las sesiones de Herdr son opcionales: sin ellas, de Atena no se sabe.
func (s Encargos) Ejecucion(sesiones []herdr.Agente) (Ejecucion, error) {
	ahora := time.Now()
	out := Ejecucion{Leido: ahora, Momento: "noche", Ejemplo: EsEjemplo(s.root), Misiones: []EjecucionMision{}, Avisos: []string{}, Sesiones: s.sesionesMedidas(sesiones)}
	if h := ahora.Hour(); h >= 7 && h < 19 {
		out.Momento = "dia"
	}
	ms, antiguas, err := s.Studio()
	if err != nil {
		return out, err
	}
	if out.Ejemplo {
		ms = MisionesEjemplo()
	}
	out.Antiguas = antiguas
	runs, err := s.readRuns()
	if err != nil {
		out.Avisos = append(out.Avisos, "el registro de agentes no se puede leer: "+err.Error())
	}
	atena := s.atena(sesiones)
	for _, m := range ms {
		x := s.ejecucionDe(m, runs, atena, ahora)
		for _, t := range x.Linea {
			if t.Estado == AgenteTrabaja {
				out.Activos++
			}
		}
		if m.Viva {
			out.EnMarcha++
		}
		out.Misiones = append(out.Misiones, x)
	}
	out.EnParalelo = out.Activos > 1
	return out, nil
}

// EjecucionMisionDe lee una sola.
func (s Encargos) EjecucionMisionDe(id string, sesiones []herdr.Agente) (EjecucionMision, error) {
	m, err := s.StudioDe(id)
	if err != nil {
		return EjecucionMision{}, err
	}
	runs, err := s.readRuns()
	return s.ejecucionDe(m, runs, s.atena(sesiones), time.Now()), err
}

func (s Encargos) atena(sesiones []herdr.Agente) RolEjecucion {
	r := RolEjecucion{Rol: "Atena", Estado: Desconocido, Modelo: Desconocido, Ahora: "Su sesión no está a la vista", Contexto: &Contexto{}}
	medidas := sesionesContexto(s.root)
	for _, a := range sesiones {
		if !strings.HasPrefix(strings.ToLower(a.Nombre), "atena") || !relativeTo(a.Carpeta, s.root) {
			continue
		}
		switch a.Estado {
		case "working":
			r.Estado, r.Ahora = AgenteTrabaja, "Trabaja en su sesión"
		case "blocked":
			r.Estado, r.Ahora = AgenteEspera, "Espera una respuesta tuya"
		case "idle", "done":
			r.Estado, r.Ahora = AgenteDescansa, "Su sesión está abierta, sin tarea"
		}
		v := enPanel(medidas, a)
		r.Contexto = &v.Contexto
		if r.Estado == AgenteTrabaja {
			break
		}
	}
	return r
}

func (s Encargos) ejecucionDe(m MisionStudio, runs []recordedRun, atena RolEjecucion, ahora time.Time) EjecucionMision {
	x := EjecucionMision{ID: m.ID, Titulo: m.Titulo, ParaQue: m.ParaQue, Estado: m.Estado, TuTurno: m.TuTurno, Terminada: m.Terminada, Causa: m.Causa,
		Pasos: []PasoEjecucion{}, Equipo: []RolEjecucion{}, Linea: []TramoEjecucion{}, Consumo: []string{},
		Revision: RevisionEjecucion{Veredicto: Desconocido, Rondas: []RondaRevision{}}, Pruebas: PruebasEjecucion{Comando: m.Comando, Ultima: Desconocido}}
	if m.Ilegible {
		return x
	}
	for _, p := range m.Pasos {
		x.Pasos = append(x.Pasos, PasoEjecucion{p.Clave, p.Nombre, p.Estado})
		x.PasosTotal++
		if p.Estado == EtapaHecha {
			x.PasosHechos++
		}
	}
	herramientas := map[string][]string{}
	for _, r := range runs {
		if dataString(r.start, "encargo") != m.Huella {
			continue
		}
		rol := rolVisible(dataString(r.start, "role"))
		t := tramo(rol, r, ahora)
		t.Contexto, t.Renovada = s.contextoDe(r), r.renovada()
		x.Linea = append(x.Linea, t)
		if h := herramientasDe(r.start); len(h) > 0 {
			herramientas[rol] = h
		}
	}
	if EsEjemplo(s.root) {
		x.Linea = lineaEjemplo(m, ahora)
	}
	x.ALaVez = maximoALaVez(x.Linea, ahora)
	agentes := 0
	for _, t := range x.Linea {
		if t.Rol != "Cthulhu" { // las pruebas no gastan modelo
			agentes++
		}
	}
	cs, parcial := consumo(s.dir(m.ID), agentes)
	x.Consumo = append(x.Consumo, consumoTexto(cs, parcial)...)
	if len(cs) > 0 && !parcial {
		var n int64
		for _, c := range cs {
			n += c.Entrada + c.Salida
		}
		x.Tokens = &n
	}
	s.revisionYPruebas(&x, m)

	atena.Hace = "Entiende lo que necesitas y te propone la tarjeta."
	x.Equipo = append(x.Equipo, atena)
	hace := map[string]string{"Orquestador": "Elige el siguiente paso entre los que permite Cthulhu.", "Constructor": "Escribe el cambio en una copia aparte.",
		"Revisor": "Busca errores en el cambio antes de entregarlo.", "Cthulhu": "Prepara la copia, corre las pruebas y cierra la entrega."}
	vistos := map[string]bool{}
	for _, a := range m.Agentes {
		vistos[a.Rol] = true
		r := RolEjecucion{Rol: a.Rol, Hace: hace[a.Rol], Ahora: a.Haciendo, Estado: a.Estado, Modelo: a.Modelo, Herramientas: herramientas[a.Rol]}
		if !a.Desde.IsZero() {
			r.Desde = &a.Desde
		}
		x.Equipo = append(x.Equipo, r)
	}
	for _, rol := range []string{"Orquestador", "Revisor"} {
		if !vistos[rol] {
			x.Equipo = append(x.Equipo, RolEjecucion{Rol: rol, Hace: hace[rol], Estado: noParticipa, Modelo: Desconocido, Ahora: "Los arreglos pequeños van sin " + strings.ToLower(rol)})
		}
	}
	if !vistos["Cthulhu"] {
		x.Equipo = append(x.Equipo, RolEjecucion{Rol: "Cthulhu", Hace: hace["Cthulhu"], Estado: AgenteDescansa, Modelo: "sin modelo", Ahora: "Sin tarea ahora"})
	}
	// Cthulhu no lanza un arquitecto: el criterio técnico es el que quedó acordado en la tarjeta.
	x.Equipo = append(x.Equipo, RolEjecucion{Rol: "Arquitecto", Hace: "Fija el criterio técnico.", Estado: noParticipa, Modelo: Desconocido,
		Ahora: "Aún no hay un arquitecto aparte. El criterio está en la tarjeta", Criterio: m.Reglas})
	hizo := map[string]int{"Constructor": m.Construcciones, "Revisor": x.Revision.Veces, "Cthulhu": x.Pruebas.Pasadas + x.Pruebas.Fallidas}
	orden := []string{"Atena", "Orquestador", "Arquitecto", "Constructor", "Cthulhu", "Revisor"}
	slices.SortStableFunc(x.Equipo, func(a, b RolEjecucion) int { return slices.Index(orden, a.Rol) - slices.Index(orden, b.Rol) })
	for i := range x.Equipo {
		x.Equipo[i].medir(x.Linea)
		// El diario dice que ese papel actuó, pero no queda su lanzamiento: es desconocido, no cero.
		if n := hizo[x.Equipo[i].Rol]; x.Equipo[i].Veces == 0 && n > 0 {
			x.Equipo[i].Veces, x.Equipo[i].SinMedir, x.Equipo[i].Segundos = n, n, nil
		}
		if x.Equipo[i].Herramientas == nil {
			x.Equipo[i].Herramientas = []string{}
		}
	}
	return x
}

func rolVisible(rol string) string {
	switch rol {
	case rolOrquestador:
		return "Orquestador"
	case "build":
		return "Constructor"
	case "exam":
		return "Cthulhu"
	case "review":
		return "Revisor"
	}
	return Desconocido
}

func enSegundos(d time.Duration) *float64 {
	v := math.Round(d.Seconds()*10) / 10
	return &v
}

func tramo(rol string, r recordedRun, ahora time.Time) TramoEjecucion {
	t := TramoEjecucion{Rol: rol, Intento: r.start.Intento, Inicio: r.start.TS, Estado: Desconocido}
	switch {
	case r.end != nil && r.end.Resultado == "desconocido":
	case r.end != nil:
		t.Fin, t.Segundos = &r.end.TS, enSegundos(r.end.TS.Sub(r.start.TS))
		switch codigo, consta := r.end.Datos["exit_code"].(float64); {
		case r.renovada():
			t.Estado = AgenteTermino
		case r.cancelled || dataInt(r.end.Datos, "signal") != 0 || codigo > 128:
			t.Estado = tramoCortado
		case r.end.Resultado == "ok" || consta && codigo == 0:
			t.Estado = AgenteTermino
		default:
			t.Estado = tramoFallo
		}
	case sysinfo.Vivo(r.agent()):
		t.Estado, t.Segundos = AgenteTrabaja, enSegundos(ahora.Sub(r.start.TS))
	}
	return t
}

// medir suma los tramos de su rol. Un corte sin hora de fin se cuenta aparte, no como cero.
func (r *RolEjecucion) medir(linea []TramoEjecucion) {
	total := 0.0
	for _, t := range linea {
		if t.Rol != r.Rol {
			continue
		}
		r.Veces++
		r.Contexto = t.Contexto
		if t.Renovada {
			r.Renovaciones++
		}
		if t.Segundos == nil {
			r.SinMedir++
			continue
		}
		total += *t.Segundos
	}
	if r.Veces > r.SinMedir || r.Veces == 0 && r.Estado != Desconocido && r.Estado != noParticipa && r.Rol != "Atena" {
		r.Segundos = &total
	}
}

// maximoALaVez cuenta solapes entre quienes hacen pasos. El orquestador siempre solapa: no cuenta.
func maximoALaVez(linea []TramoEjecucion, ahora time.Time) int {
	mayor := 0
	for _, a := range linea {
		n := 0
		for _, b := range linea {
			fin := ahora
			if b.Fin != nil {
				fin = *b.Fin
			} else if b.Estado != AgenteTrabaja {
				continue // no consta hasta cuándo
			}
			if b.Rol != "Orquestador" && !b.Inicio.After(a.Inicio) && fin.After(a.Inicio) {
				n++
			}
		}
		mayor = max(mayor, n)
	}
	return mayor
}

// herramientasDe lee las que se permitieron en la orden registrada.
func herramientasDe(v diario.Evento) []string {
	cmd, _ := v.Datos["cmd"].([]any)
	for i, a := range cmd {
		if a == "--tools" && i+1 < len(cmd) {
			lista, _ := cmd[i+1].(string)
			return strings.FieldsFunc(lista, func(r rune) bool { return r == ',' })
		}
	}
	return nil
}

func (s Encargos) revisionYPruebas(x *EjecucionMision, m MisionStudio) {
	eventos, _ := diario.Leer(diario.Ruta(s.dir(m.ID)))
	cuenta := map[time.Time]*int{} // por la hora de fin de cada revisión
	for _, v := range eventos {
		if v.Paso == "fin" && v.De == "revisar" {
			if n, ok := v.Datos["errores"].(float64); ok {
				k := int(n)
				cuenta[v.TS] = &k
			}
		}
	}
	suma, sabe := 0, true
	cerradas := 0
	pasada := func(estado string) string {
		return map[string]string{EtapaHecha: "pasó", EtapaFallida: "falló", EtapaEnCurso: "en curso", EtapaEnEspera: "pendiente"}[estado]
	}
	x.Pruebas.Ultima = "pendiente"
	ultimoLog := ""
	for _, h := range m.Historia {
		switch h.Clave {
		case "construir", "reparar": // el cambio es otro: lo anterior ya no vale para él
			x.Pruebas.Ultima, x.Revision.Veredicto = "pendiente", "pendiente"
		case "comprobar":
			if h.Estado == EtapaHecha {
				x.Pruebas.Pasadas++
			} else if h.Estado == EtapaFallida {
				x.Pruebas.Fallidas++
			}
			x.Pruebas.Ultima, ultimoLog = pasada(h.Estado), h.Log
			if x.Pruebas.Ultima == "" {
				x.Pruebas.Ultima = Desconocido
			}
		case "revisar":
			r := RondaRevision{Cuando: h.Inicio, Resultado: "sin veredicto"}
			pidio, texto := strings.CutPrefix(h.Causa, "El revisor pidió cambios: ")
			switch {
			case h.Estado == EtapaHecha:
				r.Resultado, r.Errores = "aprobada", new(int)
			case h.Estado == EtapaFallida && texto:
				r.Resultado, r.Texto, r.Errores = "pidió cambios", pidio, cuenta[h.Fin]
			case h.Estado == EtapaEnCurso || h.Estado == EtapaEnEspera:
				r.Resultado = "en curso"
			}
			x.Revision.Veces++
			x.Revision.Veredicto = r.Resultado
			if r.Resultado == "aprobada" || r.Resultado == "pidió cambios" {
				cerradas++
				if r.Errores == nil {
					sabe = false
				} else {
					suma += *r.Errores
				}
			}
			x.Revision.Rondas = append(x.Revision.Rondas, r)
		}
	}
	if x.Revision.Veces == 0 {
		x.Revision.Veredicto = "pendiente"
	}
	if sabe && cerradas > 0 {
		x.Revision.Errores = &suma
	}
	if ultimoLog != "" && filepath.Dir(ultimoLog) == filepath.Clean(s.dir(m.ID)) {
		x.Pruebas.Salida = ultimasLineas(colaLog(ultimoLog), 3)
	}
}

func ultimasLineas(texto string, n int) string {
	var ls []string
	for _, l := range strings.Split(texto, "\n") {
		if l = strings.TrimSpace(l); l != "" {
			ls = append(ls, l)
		}
	}
	return strings.Join(ls[max(0, len(ls)-n):], "\n")
}

// SesionesParaEjecucion no falla: sin Herdr, de Atena no se sabe y punto.
func SesionesParaEjecucion() []herdr.Agente {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	lista, _ := SesionesHerdr(ctx)
	return lista
}
