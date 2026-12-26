package app

import (
	"cmp"
	"fmt"
	"os"
	"slices"
	"strings"
	"sync"
	"time"

	"orq/internal/diario"
	"orq/internal/identidad"
	"orq/internal/sysinfo"
)

// Desconocido es lo que Studio enseña cuando nadie ha registrado un dato. Nunca un cero.
const Desconocido = "desconocido"

// Estados de una etapa y de un agente. La pantalla los traduce a palabras y a dibujo.
const (
	EtapaPendiente    = "pendiente"
	EtapaEnCurso      = "curso"
	EtapaEnEspera     = "espera"
	EtapaHecha        = "hecha"
	EtapaFallida      = "fallo"
	EtapaInterrumpida = "interrumpida"

	AgenteTrabaja  = "trabaja"
	AgenteEspera   = "espera"
	AgenteDescansa = "descansa"
	AgenteTermino  = "termino"
	AgenteDetenido = "detenido"
)

// DetalleStudio es lo que permite entender una misión sin preguntar.
type DetalleStudio struct {
	Instrucciones, Fin, Comando        string
	Toca, NoToca                       []string
	Causa, Tecnico                     string // por qué se detuvo: en claro, y tal como se registró
	Siguiente                          string
	Prioridad, Puesto, Minutos         string
	Consumo                            []string      // por modelo; vacío es desconocido
	Pasos                              []PasoStudio  // el camino, de tu sí a la entrega
	Historia                           []EtapaStudio // todo lo que ocurrió, en orden
	Agentes                            []AgenteStudio
	Ordenes                            []OrdenStudio
	Carpeta, Log, Huella               string
	Apartado                           []string
	Creada, Cierre                     time.Time
	Trabajo, Espera                    time.Duration
	Construcciones, Fallos, SinMedir   int
	Detenida, PorTurno, Ilegible, Viva bool
	EsperaIncompleta                   bool   // hubo esperas que nadie anotó
	Proyecto, DeProyecto               string // nombre visible, e ID para los enlaces; los pone la pantalla
}

// Raiz es la carpeta del proyecto. Vacía si no se abrió ninguno.
func (s Encargos) Raiz() string { return s.root }

type PasoStudio struct {
	Clave, Nombre, Estado string
	Veces                 int
}

type EtapaStudio struct {
	Clave, Nombre, Estado string
	Inicio, Fin           time.Time // Fin vacío: sigue, o no se sabe cuándo se cortó
	Espera                time.Duration
	Por                   string // el motivo que escribió quien eligió el paso
	Causa, Tecnico, Log   string
}

// Duracion es cero mientras no se conozca el final.
func (e EtapaStudio) Duracion() time.Duration {
	if e.Fin.IsZero() {
		return 0
	}
	return e.Fin.Sub(e.Inicio)
}

type AgenteStudio struct {
	Rol, Modelo, Estado, Haciendo string
	Desde                         time.Time
}

// OrdenStudio es una frase u orden exacta para copiar. Studio nunca la ejecuta.
type OrdenStudio struct{ Donde, Texto, Para string }

// StudioDe lee una sola misión.
func (s Encargos) StudioDe(id string) (MisionStudio, error) {
	if !idEncargo.MatchString(id) {
		return MisionStudio{}, os.ErrNotExist
	}
	if _, err := os.Lstat(s.dir(id)); err != nil {
		return MisionStudio{}, err
	}
	e, err := s.Ver(id)
	if err != nil {
		e.ID, e.Resultado, e.Motivo = id, "bloqueado", err.Error()
	}
	runs, _ := s.readRuns()
	v := s.vista(e)
	v.integrada(s.principal(), s.root)
	guardadas, _ := s.propuestas()
	v.sustituida(e, guardadas)
	s.detallar(&v, e, runs)
	v.Minutos, v.Consumo = s.minutos(e)
	v.cambios(s.root)
	return v, nil
}

// cola da la prioridad y el puesto que calcula el motor. Un puesto distinto de vacío y de desconocido basta para que Studio enseñe la misión en la cola.
func (s Encargos) cola(e EstadoEncargo) (prioridad, puesto string) {
	if e.Puesto > 0 {
		puesto = fmt.Sprint(e.Puesto)
	}
	return cmp.Or(e.Prioridad, Desconocido), puesto
}

func (v *MisionStudio) encolar(e EstadoEncargo) {
	enCola := v.Puesto != "" && v.Puesto != Desconocido
	v.PorTurno = e.Resultado == esperandoTurno || enCola && !v.Terminada && !v.Detenida
	if v.PorTurno {
		v.Estado = "Espera turno para " + e.Etapa
		switch e.Etapa {
		case "preparar":
			v.Estado = "Espera turno para empezar"
		case "decidir":
			v.Estado = "Espera turno para seguir"
		}
	}
}

func (s Encargos) detallar(v *MisionStudio, e EstadoEncargo, runs []recordedRun) {
	p := e.Propuesta
	v.Instrucciones, v.Fin, v.Comando, v.Toca, v.NoToca = p.Instrucciones, p.TarjetaEncargo.Fin, enTerminal(p.Comando), p.Toca, p.NoToca
	v.Carpeta, v.Log, v.Huella, v.Apartado = e.Carpeta, e.Log, e.Huella, e.Apartado
	v.Prioridad, v.Puesto = s.cola(e)
	v.Minutos = Desconocido
	v.Ilegible = p.Titulo == "" || e.Etapa == ""
	v.Detenida = e.Resultado == "bloqueado"
	if e.SeRetoma { // su motor cayó y Cthulhu lo relanza: no le toca al responsable
		v.TuTurno, v.Detenida, v.Estado, v.Responsable = false, false, "Se cortó y se retoma solo", "Cthulhu"
	}
	v.encolar(e)
	v.Viva = !v.Terminada && !v.TuTurno
	v.Causa, v.Tecnico = enClaro(e.Motivo)
	if e.Resultado == "propuesto" || e.Resultado == "entregado" {
		v.Causa = v.Bloqueo // qué le falta para admitir el sí, o cuál la sustituye
	}
	if e.Resultado == descartado {
		v.Causa, v.Tecnico = e.Motivo, "" // son palabras del responsable
	}
	if !v.Ilegible {
		v.Siguiente = e.siguiente()
		if e.Resultado == "propuesto" && v.Bloqueo != "" {
			v.Siguiente = v.Proxima
		}
		eventos, _ := diario.Leer(diario.Ruta(e.dir))
		v.Historia = historia(eventos, e)
		if n := len(v.Historia); n > 0 && v.Historia[n-1].Estado == EtapaFallida && e.Motivo != "" && !strings.Contains(e.Motivo, "Nadie dirige") && !strings.Contains(e.Motivo, "Se agotaron") {
			v.Causa, v.Tecnico = v.Historia[n-1].Causa, v.Historia[n-1].Tecnico
			if strings.HasPrefix(e.Motivo, "dos fallos seguidos") {
				v.Causa = "Falló dos veces seguidas. " + v.Causa
			}
		}
	}
	v.contar(e)
	v.EsperaIncompleta = e.mision()
	v.Pasos = pasosDe(v.Historia, p.Ruta)
	v.Agentes = s.agentes(e, v, runs)
	v.Ordenes = ordenes(e, *v)
}

var nombreEtapa = map[string]string{"proponer": "Propuesta", "aprobar": "Tu sí", "preparar": "Preparar", "construir": "Construir",
	"reparar": "Corregir", "comprobar": "Comprobar", "revisar": "Revisar", "entregar": "Entregar", "cancelar": "Cancelada"}

// historia proyecta el diario. Un evento que no conoce se salta: no tumba la pantalla.
func historia(eventos []diario.Evento, e EstadoEncargo) []EtapaStudio {
	var out []EtapaStudio
	por := ""
	solo := true             // nadie intervino desde el último corte
	var pide time.Time       // desde cuándo espera sitio en la cola
	var enCola time.Duration // lo que esperó antes de la etapa siguiente
	abierta := func() *EtapaStudio {
		if n := len(out); n > 0 && (out[n-1].Estado == EtapaEnCurso || out[n-1].Estado == EtapaEnEspera) {
			return &out[n-1]
		}
		return nil
	}
	for _, v := range eventos {
		a := abierta()
		switch v.Paso {
		case "aprobar", "continuar", "detener":
			pide = v.TS
		case "entrar":
			if !pide.IsZero() {
				enCola += v.TS.Sub(pide)
			}
			pide = time.Time{}
		}
		switch v.Paso {
		case "proponer":
			out = append(out, EtapaStudio{Clave: "aprobar", Nombre: nombreEtapa["aprobar"], Estado: EtapaEnEspera, Inicio: v.TS})
		case "aprobar":
			if a != nil {
				a.Estado, a.Fin = EtapaHecha, v.TS
			}
		case "elegir":
			por, solo = v.Detalle, false
		case "descartar":
			out = append(out, EtapaStudio{Clave: "cancelar", Nombre: "Descartada", Estado: EtapaHecha, Inicio: v.TS, Fin: v.TS, Causa: v.Detalle})
		case "inicio":
			if n := len(out); n > 0 && solo && out[n-1].Estado == EtapaInterrumpida && out[n-1].Clave == v.De {
				out[n-1].Causa += " Cthulhu lo retomó solo."
			}
			solo = true
			out = append(out, EtapaStudio{Clave: v.De, Nombre: cmp.Or(nombreEtapa[v.De], v.De), Estado: EtapaEnCurso, Inicio: v.TS, Por: por, Log: v.Ruta, Espera: enCola})
			por, enCola = "", 0
		case "espera":
			if a != nil {
				a.Estado = EtapaEnEspera
				a.Causa, a.Tecnico = enClaro(v.Detalle)
			}
		case "turno":
			if a != nil {
				a.Espera, a.Inicio, a.Estado, a.Causa, a.Tecnico = a.Espera+v.TS.Sub(a.Inicio), v.TS, EtapaEnCurso, "", ""
			}
		case "fin":
			if a == nil {
				continue
			}
			if a.Estado == EtapaEnEspera { // no llegó a correr
				a.Espera, a.Inicio = a.Espera+v.TS.Sub(a.Inicio), v.TS
			}
			a.Estado, a.Fin, a.Causa, a.Tecnico = EtapaHecha, v.TS, "", ""
			if v.Resultado == "interrumpido" {
				a.Estado = EtapaInterrumpida
				a.Causa, a.Tecnico = enClaro(v.Detalle)
			} else if v.Resultado != "ok" {
				a.Estado = EtapaFallida
				a.Causa, a.Tecnico = enClaro(v.Detalle)
				if v.De == "revisar" && v.Resultado == "corregir" { // son palabras del revisor, no un motivo del motor
					a.Causa, a.Tecnico = "El revisor pidió cambios: "+v.Detalle, ""
				}
			}
		case "detener":
			solo = false
			if a != nil {
				a.Estado, a.Fin = EtapaInterrumpida, v.TS
				a.Causa, a.Tecnico = enClaro(v.Detalle)
			}
		case "continuar", "cancelar":
			solo = solo && v.Actor == porMotor
			if a != nil { // no consta cuándo se cortó
				a.Estado, a.Causa, a.Tecnico = EtapaInterrumpida, "Se interrumpió. No consta en qué momento.", ""
				if v.Paso == "cancelar" {
					a.Causa, a.Fin = "Se canceló.", v.TS
				}
			}
			if v.Paso == "cancelar" {
				out = append(out, EtapaStudio{Clave: "cancelar", Nombre: nombreEtapa["cancelar"], Estado: EtapaHecha, Inicio: v.TS, Fin: v.TS, Causa: v.Detalle})
			}
		}
	}
	// El diario la da por abierta, pero Ver comprobó que nadie la ejecuta.
	if a := abierta(); a != nil && e.Resultado == "bloqueado" {
		a.Estado = EtapaInterrumpida
		a.Causa, a.Tecnico = enClaro(e.Motivo)
	}
	return out
}

func (v *MisionStudio) contar(e EstadoEncargo) {
	for i, h := range v.Historia {
		if i == 0 {
			v.Creada = h.Inicio
		}
		if h.Clave == "aprobar" || h.Clave == "cancelar" {
			continue
		}
		if h.Clave == "construir" || h.Clave == "reparar" {
			v.Construcciones++
		}
		if h.Estado == EtapaFallida {
			v.Fallos++
		}
		if h.Estado == EtapaInterrumpida && h.Fin.IsZero() {
			v.SinMedir++
		}
		v.Trabajo += h.Duracion()
		v.Espera += h.Espera
	}
	if e.definitivo {
		v.Cierre = e.ultimo
	}
}

func (s Encargos) minutos(e EstadoEncargo) (string, []string) {
	m, err := s.MedirMision(e.ID)
	gasto := consumoTexto(m.Consumo, m.ConsumoParcial)
	switch n := m.Minutos(); {
	case err != nil || n == nil:
		return Desconocido, gasto
	case m.MinutosCorregidos != nil:
		return fmt.Sprintf("%d, corregidos por ti", *n), gasto
	default:
		return fmt.Sprintf("%d, estimados", *n), gasto
	}
}

// pasosDe resume la historia en el camino visible. Volver a construir deja pendiente lo que sigue.
func pasosDe(h []EtapaStudio, ruta string) []PasoStudio {
	claves := []string{"aprobar", "preparar", "construir", "comprobar", "revisar", "entregar"}
	if ruta == rutaArreglo {
		claves = slices.DeleteFunc(claves, func(c string) bool { return c == "revisar" })
	}
	pasos := make([]PasoStudio, len(claves))
	for i, c := range claves {
		pasos[i] = PasoStudio{Clave: c, Nombre: nombreEtapa[c], Estado: EtapaPendiente}
	}
	for _, x := range h {
		clave := x.Clave
		if clave == "reparar" {
			clave = "construir"
		}
		i := slices.Index(claves, clave)
		if i < 0 {
			continue
		}
		pasos[i].Estado = x.Estado
		pasos[i].Veces++
		for j := i + 1; j < len(pasos); j++ {
			pasos[j].Estado = EtapaPendiente
		}
	}
	return pasos
}

// agentes dice quién hace qué. Nadie figura trabajando si su motor no está vivo: eso ya lo miró Ver.
func (s Encargos) agentes(e EstadoEncargo, v *MisionStudio, runs []recordedRun) []AgenteStudio {
	if v.Ilegible {
		return nil
	}
	p := e.Propuesta
	reposo := func(rol, modelo string) AgenteStudio {
		a := AgenteStudio{Rol: rol, Modelo: cmp.Or(modelo, Desconocido), Estado: AgenteDescansa, Haciendo: "Sin tarea ahora"}
		switch {
		case e.Etapa == "aprobar" && !e.definitivo:
			a.Haciendo = "Empieza cuando digas sí"
		case e.definitivo:
			a.Estado, a.Haciendo = AgenteTermino, "Ya no trabaja en esto"
		}
		return a
	}
	activo := func(a *AgenteStudio, haciendo string) {
		if n := len(v.Historia); n > 0 {
			a.Desde = v.Historia[n-1].Inicio
		}
		switch {
		case v.PorTurno:
			a.Estado, a.Haciendo = AgenteEspera, "Espera turno en la máquina"
		case e.Resultado == "en_curso" || e.Resultado == "aprobado":
			a.Estado, a.Haciendo = AgenteTrabaja, haciendo
		case e.Resultado == "bloqueado":
			a.Estado, a.Haciendo, a.Desde = AgenteDetenido, "Se detuvo aquí", time.Time{}
		}
	}
	var out []AgenteStudio
	if e.mision() {
		o := reposo("Orquestador", p.Config.Orquestador.Modelo)
		sesion := slices.ContainsFunc(runs, func(r recordedRun) bool {
			return dataString(r.start, "encargo") == e.Huella && !e.esPaso(r) && r.end == nil && sysinfo.Vivo(r.agent())
		})
		switch {
		case e.definitivo || e.Etapa == "aprobar":
		case sesion && e.Etapa == "decidir":
			o.Estado, o.Haciendo, o.Desde = AgenteTrabaja, "Elige el siguiente paso", e.ultimo
		case sesion:
			o.Estado, o.Haciendo = AgenteTrabaja, "Sigue la misión"
		case s.dirigida(e):
			o.Estado, o.Haciendo = AgenteEspera, "Espera hueco para empezar"
			if e.Etapa == "decidir" { // el motor no anota esta espera ni su motivo
				v.Estado, v.Responsable, v.PorTurno = "Espera hueco en la máquina", "Cthulhu", true
			}
		case v.Detenida:
			o.Estado, o.Haciendo = AgenteDetenido, "Nadie dirige ahora"
		}
		out = append(out, o)
	}
	c := reposo("Constructor", p.Config.Constructor.Modelo)
	if e.Etapa == "construir" || e.Etapa == "reparar" {
		activo(&c, map[string]string{"construir": "Escribe el cambio", "reparar": "Corrige lo que falló"}[e.Etapa])
	}
	out = append(out, c)
	if p.Ruta != rutaArreglo {
		proveedor, cfg := e.revisor()
		modelo := cfg.Modelo
		if proveedor != "claude" {
			modelo = strings.TrimSpace(proveedor + " " + modelo)
		}
		r := reposo("Revisor", modelo)
		if e.Etapa == "revisar" {
			activo(&r, "Busca errores en el cambio")
		}
		out = append(out, r)
	}
	if que := map[string]string{"preparar": "Prepara una copia para trabajar", "comprobar": "Ejecuta la comprobación acordada", "entregar": "Cierra la entrega"}[e.Etapa]; que != "" && !e.definitivo {
		m := AgenteStudio{Rol: "Cthulhu", Modelo: "sin modelo", Estado: AgenteDescansa}
		activo(&m, que)
		out = append(out, m)
	}
	if v.PorTurno && e.Etapa == "preparar" { // en la cola: quien va a empezar es quien espera
		out[0].Estado, out[0].Haciendo = AgenteEspera, "Espera turno en la máquina"
	}
	return out
}

// ordenes da lo que el responsable puede copiar ahora mismo, y nada si no le toca.
func ordenes(e EstadoEncargo, v MisionStudio) []OrdenStudio {
	cmd := identidad.Comando()
	switch {
	case v.Ilegible:
		return []OrdenStudio{{"Terminal", cmd + " encargo ver " + e.ID, "Ver qué le pasa"}}
	case e.definitivo && v.Detenida:
		return []OrdenStudio{{"Chat", "/cthulhu explícame por qué se cerró " + e.ID + " y propón algo más simple", "Si aún hace falta"}}
	case !v.TuTurno:
		return nil
	case e.Resultado == "propuesto" && v.Bloqueo != "":
		return []OrdenStudio{
			{"Chat", "Pon al día la tarjeta " + e.ID + " y muéstramela", "Lo anterior ya está integrado"},
			{"Terminal", cmd + " encargo renovar " + e.ID, "O renuévala tú: sigue sin aprobar"},
		}
	case e.Resultado == "propuesto":
		return []OrdenStudio{
			{"Chat", "Muéstrame la tarjeta " + e.ID, "Lee la tarjeta y, si te convence, responde solo «sí»"},
			{"Terminal", cmd + " encargo aprobar " + e.ID, "O léela y apruébala en tu terminal"},
			{"Terminal", cmd + " mision cancelar " + e.ID, "Si no la quieres"},
		}
	case e.Resultado == "entregado":
		return []OrdenStudio{
			{"Terminal", "git diff " + e.Propuesta.Base[:min(12, len(e.Propuesta.Base))] + " " + e.Commit[:min(12, len(e.Commit))], "Mira el cambio, en la carpeta del proyecto"},
			{"Chat", "Integra la rama " + e.Rama + " en la rama principal", "Si lo aceptas"},
			{"Chat", "Descarta " + e.ID + ", ya no la quiero", "Si ya no la quieres"},
		}
	}
	return []OrdenStudio{
		{"Chat", "/cthulhu retoma " + e.ID, "Que Atena lo explique y siga"},
		{"Terminal", cmd + " encargo continuar " + e.ID, "O continúa tú, cuando el motivo esté resuelto"},
		{"Terminal", cmd + " mision cancelar " + e.ID, "Si ya no hace falta"},
	}
}

// enClaro traduce los motivos que escribe el motor. Lo que no conoce lo deja como está.
func enClaro(motivo string) (claro, tecnico string) {
	motivo = strings.TrimSpace(motivo)
	if motivo == "" {
		return "", ""
	}
	prefijo := ""
	if strings.HasPrefix(motivo, "dos fallos seguidos") {
		prefijo = "Falló dos veces seguidas. "
	}
	for _, t := range [][2]string{
		{"veces seguidas", "El agente se cortó varias veces seguidas."},
		{"algo mató al agente", "Algo cortó al agente a mitad del trabajo."},
		{"plazo agotado", "Se acabó el tiempo previsto para este paso."},
		{"comprobación exit", "La comprobación acordada no pasó."},
		{"cambio fuera de «toca»", "Se cambió algo fuera de lo acordado."},
		{"no dejó cambios", "El constructor terminó sin cambiar nada."},
		{"veredicto ilegible", "El revisor no dio un veredicto claro."},
		{"sin turno en la máquina", "La máquina no tuvo hueco a tiempo."},
		{"el orquestador agotó su plazo", "Quien la dirige agotó el tiempo previsto."},
		{"el orquestador terminó", "Quien la dirige terminó sin cerrar la misión."},
		{"se detuvo en", "El programa que lo llevaba se cortó a mitad."},
		{"Nadie dirige", "Se quedó sin nadie que la dirija."},
		{"Se agotaron los", "Se usaron todos los pasos permitidos sin terminar."},
		{"load ", "La máquina está ocupada."},
		{"carga ", "La máquina está ocupada."},
		{"already live", "Ya trabajan a la vez todos los agentes permitidos."},
		{"huella", "Los archivos de este encargo no coinciden con lo registrado."},
		{"JSON", "Los archivos de este encargo no se pueden leer."},
		{" exit ", "El agente terminó con un error."},
	} {
		if strings.Contains(motivo, t[0]) {
			return prefijo + t[1], motivo
		}
	}
	lineas := strings.SplitN(motivo, "\n", 2)
	if len(lineas) == 1 && prefijo == "" {
		return motivo, ""
	}
	return prefijo + lineas[0], motivo
}

// enTerminal escribe el argv como se teclearía.
func enTerminal(argv []string) string {
	out := make([]string, len(argv))
	for i, a := range argv {
		out[i] = a
		if a == "" || strings.ContainsAny(a, " \t\n\"'\\$`;&|<>()*?[]#~!{}") {
			out[i] = "'" + strings.ReplaceAll(a, "'", `'\''`) + "'"
		}
	}
	return strings.Join(out, " ")
}

// Un cambio entre dos commits no varía: se lee una vez, aunque la pantalla se actualice sola.
var cambiosLeidos sync.Map

func claveCambios(root, base, commit string) string {
	return fmt.Sprintf("%s\x00%s\x00%s", root, base, commit)
}
