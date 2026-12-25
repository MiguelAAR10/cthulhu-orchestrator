package cli

import (
	"cmp"
	"embed"
	"fmt"
	"html/template"
	"maps"
	"regexp"
	"slices"
	"strings"
	"time"

	"orq/internal/app"
	"orq/internal/habilidades"
	"orq/internal/identidad"
)

// Todo lo que pide la página sale del binario: ni red, ni archivos del proyecto.
//
//go:embed studio_web
var studioWeb embed.FS

type paginaStudio struct {
	Vista, Nombre, Titulo, Hora, Error string
	Cada                               int // segundos entre lecturas
	Titular                            string
	Cuenta                             []string
	Esperan, Vivas, Cerradas           []app.MisionStudio
	Omitidas                           int
	Vacio                              bool
	Pendientes                         int
	SinContar                          bool // algún proyecto no se pudo leer
	Salas                              []salaStudio
	M                                  app.MisionStudio
	Saber                              saberStudio
	proyectosStudio
	Equipos       []equipoStudio
	Sesiones      []sesionStudio
	SinHerdr      string
	Filtro        string
	Filtros       []filtroStudio
	Sucesos       []sucesoStudio
	Mas           int
	Plano         planoStudio
	Skills        []skillsStudio
	Personales    []habilidades.Habilidad
	PersonalesMal int
}

func plural(n int, uno, varios string) string {
	if n == 1 {
		return "1 " + uno
	}
	return fmt.Sprintf("%d %s", n, varios)
}

// repartir ordena la vista general: lo que espera al responsable, lo vivo y lo terminado.
func (p *paginaStudio) repartir(ms []app.MisionStudio) {
	trabajan, turno, paradas := 0, 0, 0
	for _, m := range ms {
		switch {
		case m.TuTurno:
			p.Esperan = append(p.Esperan, m)
		case m.Terminada:
			p.Cerradas = append(p.Cerradas, m)
		default:
			p.Vivas = append(p.Vivas, m)
		}
		if m.Detenida && !m.Terminada {
			paradas++
		}
		if m.PorTurno {
			turno++
		}
		for _, a := range m.Agentes {
			if a.Estado == app.AgenteTrabaja && a.Rol != "Cthulhu" {
				trabajan++
			}
		}
	}
	// Lo detenido no avanza sin él, lo propuesto no empieza y lo entregado ya está a salvo.
	urge := func(m app.MisionStudio) int {
		switch {
		case m.Detenida:
			return 0
		case !m.Terminada:
			return 1
		}
		return 2
	}
	slices.SortStableFunc(p.Esperan, func(a, b app.MisionStudio) int { return urge(a) - urge(b) })
	p.Vacio = len(ms) == 0
	switch {
	case p.Vacio:
		p.Titular = "Aún no hay misiones"
		return
	case len(p.Esperan) > 0:
		p.Titular = plural(len(p.Esperan), "cosa espera tu decisión", "cosas esperan tu decisión")
	case len(p.Vivas) > 0:
		p.Titular = "Nada espera tu decisión"
	default:
		p.Titular = "Todo está cerrado"
	}
	p.Cuenta = append(p.Cuenta, plural(len(p.Vivas), "misión en marcha", "misiones en marcha"), plural(trabajan, "agente trabajando", "agentes trabajando"))
	if turno > 0 {
		p.Cuenta = append(p.Cuenta, plural(turno, "espera turno", "esperan turno"))
	}
	if paradas > 0 {
		p.Cuenta = append(p.Cuenta, plural(paradas, "detenida", "detenidas"))
	}
}

type pulpoStudio struct {
	Gesto, Talla string
	Quieto       bool
}

// retrato elige el gesto por lo que hace y el tamaño por su modelo.
func retrato(a app.AgenteStudio) pulpoStudio {
	p := pulpoStudio{Gesto: map[string]string{"Orquestador": "walk", "Constructor": "build", "Revisor": "think"}[a.Rol], Talla: "m", Quieto: a.Estado != app.AgenteTrabaja}
	p.Gesto = cmp.Or(p.Gesto, "walk")
	if a.Estado == app.AgenteDetenido {
		p.Gesto = "glitch"
	}
	for _, t := range [][2]string{{"sin modelo", "s"}, {"haiku", "s"}, {"sonnet", "m"}, {"opus", "l"}, {"fable", "xl"}} {
		if strings.Contains(strings.ToLower(a.Modelo), t[0]) {
			p.Talla = t[1]
		}
	}
	return p
}

var verboEtapa = map[string]string{"En preparar": "Preparando", "En construir": "Construyendo", "En reparar": "Corrigiendo", "En comprobar": "Comprobando",
	"En revisar": "Revisando", "En entregar": "Entregando"}

// palabra resume una misión en lenguaje cotidiano.
func palabra(m app.MisionStudio) string {
	switch {
	case m.Ilegible:
		return "No se puede leer"
	case m.Detenida && m.Terminada:
		return "Se cerró sin terminar"
	case m.Detenida:
		return "Se detuvo y te necesita"
	case m.Terminada && m.TuTurno:
		return "Terminada, falta que la aceptes"
	case m.TuTurno:
		return "Espera tu sí"
	}
	if verbo := verboEtapa[m.Estado]; verbo != "" {
		return verbo
	}
	return m.Estado
}

func tono(m app.MisionStudio) string {
	switch {
	case m.Detenida || m.Ilegible:
		return app.EtapaFallida
	case m.Terminada && m.Commit != "" && (m.Estado == "Descartada" || m.Estado == "Se volvió a proponer" || strings.HasPrefix(m.Estado, "Cancelada")):
		return ""
	case m.Terminada && m.Commit != "":
		return app.EtapaHecha
	case m.Terminada:
		return ""
	case m.TuTurno || m.PorTurno:
		return app.EtapaEnEspera
	}
	return app.EtapaEnCurso
}

func palabraEstado(e string) string {
	return cmp.Or(map[string]string{app.EtapaPendiente: "Falta", app.EtapaEnCurso: "En curso", app.EtapaEnEspera: "En espera", app.EtapaHecha: "Hecho",
		app.EtapaFallida: "No pasó", app.EtapaInterrumpida: "Se cortó"}[e], app.Desconocido)
}

var evidenciaClara = strings.NewReplacer("Comprobación: exit 0 · ", "La comprobación acordada pasó: ", "Comprobación: falló · ", "La comprobación acordada no pasó: ",
	"Revisión: aprobar", "El revisor aprobó el cambio", "Revisión: corregir", "El revisor pidió cambios")

// turno suma lo esperado. En una misión, el motor no anota lo que espera el orquestador.
func turno(m app.MisionStudio) string {
	switch {
	case !m.EsperaIncompleta:
		return dura(m.Espera)
	case m.Espera > 0 && m.Espera < 500*time.Millisecond:
		return dura(m.Espera) + ", que conste"
	case m.Espera > 0:
		return "al menos " + dura(m.Espera)
	}
	return app.Desconocido
}

func cuando(t time.Time) string {
	if t.IsZero() {
		return app.Desconocido
	}
	t = t.Local()
	if t.Format(time.DateOnly) == time.Now().Format(time.DateOnly) {
		return "hoy a las " + t.Format("15:04")
	}
	return "el " + t.Format("02/01 a las 15:04")
}

func dura(d time.Duration) string {
	s := int(d.Round(time.Second).Seconds())
	switch {
	case d <= 0:
		return "nada"
	case s < 1:
		return "menos de 1 s"
	case s < 60:
		return fmt.Sprintf("%d s", s)
	case s < 3600:
		return fmt.Sprintf("%d min %d s", s/60, s%60)
	case s < 86400:
		return fmt.Sprintf("%d h %d min", s/3600, s%3600/60)
	}
	return fmt.Sprintf("%d d %d h", s/86400, s%86400/3600)
}

var totalDiff = regexp.MustCompile(`(\d+) files? changed(?:, (\d+) insertions?\(\+\))?(?:, (\d+) deletions?\(-\))?\s*$`)

// resumenDiff traduce la última línea de «git diff --stat».
func resumenDiff(stat string) string {
	m := totalDiff.FindStringSubmatch(stat)
	if m == nil {
		return cmp.Or(stat, "Sin diferencias con el punto de partida.")
	}
	out := m[1] + " archivos"
	if m[1] == "1" {
		out = "1 archivo"
	}
	return fmt.Sprintf("%s, %s líneas nuevas y %s quitadas.", out, cmp.Or(m[2], "0"), cmp.Or(m[3], "0"))
}

var pantallaTemplate = template.Must(template.New("studio").Funcs(template.FuncMap{
	"palabra": palabra, "turno": turno, "claro": evidenciaClara.Replace, "tono": tono, "estado": palabraEstado, "cuando": cuando, "dura": dura, "resumen": resumenDiff, "retrato": retrato,
	"lleva": func(t time.Time) string { return dura(max(time.Since(t), time.Millisecond)) },
	"pulpo": func(gesto, talla string, quieto bool) pulpoStudio { return pulpoStudio{gesto, talla, quieto} },
	"orden": func(donde, texto, para string) app.OrdenStudio {
		return app.OrdenStudio{Donde: donde, Texto: texto, Para: para}
	},
	"plural":     plural,
	"ruta":       func(ruta, p string) string { return enlace(ruta, "p", p) },
	"afirmacion": func(estado string) string { return cmp.Or(studioMap{}.StateLabel(estado), "Sin determinar") },
}).Parse(misionesPage))

type notaStudio struct {
	Nota, Titulo, Texto, Fuente, Porque string
	Orden                               app.OrdenStudio
}

type saberStudio struct {
	Sitio                         string // enlace a la ficha técnica de este proyecto
	SinBrain                      bool
	Crear                         app.OrdenStudio
	FalloBrain, FalloMapa         string
	Vigentes, Propuestas, Pasadas []notaStudio
	Ilegibles                     []string
	Mapa                          []studioSection
	Pendientes                    int
}

// leerSaber junta lo que ya guardan Brain y el lector de producto. Una nota vencida o a la que le
// falta un dato no se presenta como vigente: decide el mismo filtro que usan los agentes.
func leerSaber(hoy string) saberStudio {
	var v saberStudio
	cmd := identidad.Comando()
	if vinculo, err := brainArgs("brain"); err != nil {
		v.FalloBrain = err.Error()
	} else if len(vinculo) == 0 {
		v.SinBrain = true
		v.Crear = app.OrdenStudio{Donde: "Terminal", Texto: cmd + " brain crear mi-proyecto", Para: "Créalo una vez, con el nombre que quieras"}
	} else if b, err := abrirBrain(); err != nil {
		v.FalloBrain = err.Error()
	} else {
		defer b.root.Close()
		notas, malas, err := b.notas()
		if err != nil {
			v.FalloBrain = err.Error()
		}
		v.Ilegibles = malas
		for _, nota := range slices.Sorted(maps.Keys(notas)) {
			m := notas[nota]
			n := notaStudio{Nota: nota, Titulo: cmp.Or(m["title"], nota), Texto: m["context"], Fuente: cmp.Or(m["source"], app.Desconocido)}
			vence := cmp.Or(m["stale_after"], app.Desconocido)
			switch {
			case currentCard(m, "", hoy):
				n.Porque = "vale hasta " + vence
				v.Vigentes = append(v.Vigentes, n)
			case m["status"] == "proposed" && vence > hoy:
				n.Porque = "valdría hasta " + vence
				n.Orden = app.OrdenStudio{Donde: "Terminal", Texto: cmd + " brain adoptar " + nota, Para: "Si es tu decisión, adóptala"}
				v.Propuestas = append(v.Propuestas, n)
			default:
				n.Porque = "Le falta un dato para contar como vigente"
				if m["status"] == "superseded" {
					n.Porque = "Retirada"
				} else if vence <= hoy {
					n.Porque = "Venció el " + vence
				}
				v.Pasadas = append(v.Pasadas, n)
			}
		}
	}
	mapa, err := resumeProduct("")
	if err != nil {
		v.FalloMapa = err.Error()
		return v
	}
	v.Mapa, v.Pendientes = studioMap{ProductReport: mapa}.Sections(), len(mapa.Pending)
	return v
}
