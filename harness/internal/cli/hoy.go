package cli

import (
	"cmp"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"maps"
	"slices"
	"strings"
	"time"

	"orq/internal/app"
	"orq/internal/identidad"
)

const usoHoy = `  orq2 hoy [--json]                                             qué te espera, qué corre, qué se paró y qué decisiones vencen, en todos tus proyectos
`

const diasAviso = 30 // una decisión que vence dentro de este plazo ya merece una mirada

// CosaHoy es una línea de «hoy». Orden es lo que se puede escribir para verla o resolverla.
type CosaHoy struct {
	Proyecto   string `json:"proyecto"`
	DeProyecto string `json:"id_proyecto"`
	Cita       string `json:"cita"` // encargo:ID o nota:NOMBRE
	Titulo     string `json:"titulo"`
	Estado     string `json:"estado"`
	Orden      string `json:"orden,omitempty"`
	mision     string
	vence      string
}

// Mision es el ID para enlazar con su detalle en Studio. Vacío si no es una misión.
func (c CosaHoy) Mision() string { return c.mision }

// Hoy junta los proyectos. Lo que no se pudo leer va en Desconocido, nunca se cuenta como cero.
type Hoy struct {
	Fecha       string    `json:"fecha"`
	Proyectos   int       `json:"proyectos"`
	Deciden     []CosaHoy `json:"esperan_decision"`
	Corren      []CosaHoy `json:"corren"`
	Paradas     []CosaHoy `json:"paradas"`
	Vencen      []CosaHoy `json:"decisiones_que_vencen"`
	Desconocido []string  `json:"desconocido"`
	SinLeer     int       `json:"proyectos_sin_decisiones_leidas"`
}

// leerHoy recorre lo que eligió la página: un proyecto o todos. Solo lee. Cambia de carpeta, así
// que quien lo llama tiene el turno de Studio o es una orden que termina después.
func (p *paginaStudio) leerHoy(ahora time.Time) Hoy {
	h := Hoy{Fecha: ahora.Format(time.DateOnly), Deciden: []CosaHoy{}, Corren: []CosaHoy{}, Paradas: []CosaHoy{}, Vencen: []CosaHoy{}, Desconocido: []string{}}
	if p.FalloLista != "" {
		h.Desconocido = append(h.Desconocido, "registro de proyectos: "+p.FalloLista)
	}
	cmd := identidad.Comando()
	leidas := map[string]bool{} // proyectos cuyas decisiones se leyeron enteras
	p.cada(func(x *proyectoStudio, s app.Encargos) error {
		ms, _, err := s.Studio()
		for _, m := range ms {
			c := CosaHoy{Proyecto: x.Nombre, DeProyecto: x.ID, Cita: "encargo:" + m.ID, Titulo: m.Titulo, Estado: m.Estado, Orden: cmd + " encargo ver " + m.ID, mision: m.ID}
			switch {
			case m.Ilegible:
				h.Desconocido = append(h.Desconocido, x.Nombre+": no se puede leer el encargo "+m.ID)
			case m.Detenida && !m.Terminada:
				c.Estado = cmp.Or(m.Causa, m.Bloqueo, m.Estado)
				h.Paradas = append(h.Paradas, c)
			case m.TuTurno:
				h.Deciden = append(h.Deciden, c)
			case !m.Terminada:
				h.Corren = append(h.Corren, c)
			}
		}
		propuestas, vencen, falla := decisionesHoy(ahora)
		for _, c := range append(propuestas, vencen...) {
			c.Proyecto, c.DeProyecto = x.Nombre, x.ID
			if c.vence == "" {
				h.Deciden = append(h.Deciden, c)
			} else {
				h.Vencen = append(h.Vencen, c)
			}
		}
		if falla != "" {
			h.Desconocido = append(h.Desconocido, x.Nombre+": "+falla)
		} else {
			leidas[x.ID] = true
		}
		return err
	})
	for _, x := range p.Proyectos {
		if x.Leido {
			h.Proyectos++
			if !leidas[x.ID] {
				h.SinLeer++
			}
		}
		if x.Fallo != "" {
			h.Desconocido = append(h.Desconocido, x.Nombre+": "+x.Fallo)
		}
	}
	slices.SortStableFunc(h.Vencen, func(a, b CosaHoy) int { return strings.Compare(a.vence, b.vence) })
	return h
}

// decisionesHoy lee el Brain del proyecto de la carpeta actual: lo que espera adopción y lo
// adoptado que venció o está por vencer.
func decisionesHoy(ahora time.Time) (propuestas, vencen []CosaHoy, falla string) {
	vinculo, err := brainArgs("brain")
	if err != nil {
		return nil, nil, "decisiones: " + err.Error()
	}
	if len(vinculo) == 0 {
		return nil, nil, "decisiones: no tiene Brain"
	}
	b, err := abrirBrain()
	if err != nil {
		return nil, nil, "decisiones: " + err.Error()
	}
	defer b.root.Close()
	notas, malas, err := b.notas()
	if err != nil {
		return nil, nil, "decisiones: " + err.Error()
	}
	if len(malas) > 0 {
		falla = plural(len(malas), "nota de Brain ilegible", "notas de Brain ilegibles")
	}
	hoy, tope := ahora.Format(time.DateOnly), ahora.AddDate(0, 0, diasAviso).Format(time.DateOnly)
	cmd := identidad.Comando()
	for _, nombre := range slices.Sorted(maps.Keys(notas)) {
		m := notas[nombre]
		vence := m["stale_after"]
		if _, err := time.Parse(time.DateOnly, vence); err != nil {
			vence = ""
		}
		c := CosaHoy{Cita: "nota:" + nombre, Titulo: cmp.Or(m["title"], nombre), Orden: cmd + " brain ver " + nombre}
		switch {
		case m["status"] == "proposed" && vence > hoy:
			c.Estado = "Decisión propuesta, falta que la adoptes"
			propuestas = append(propuestas, c)
		case (m["status"] == "adopt" || m["status"] == "adopted") && vence != "" && vence <= tope:
			c.vence, c.Estado = vence, "Vence el "+vence
			if vence <= hoy {
				c.Estado = "Venció el " + vence + ", ya no cuenta como vigente"
			}
			vencen = append(vencen, c)
		}
	}
	return propuestas, vencen, falla
}

const lineasHoy = 10

// lineas resume en diez líneas. Cada grupo dice cuántas tiene aunque no quepan todas.
func (h Hoy) lineas() []string {
	grupos := []struct {
		nombre string
		cosas  []CosaHoy
	}{{"👉 Esperan tu decisión", h.Deciden}, {"⛔ Se pararon", h.Paradas}, {"▶  En marcha", h.Corren}, {"📅 Decisiones que vencen", h.Vencen}}
	caben := lineasHoy - len(grupos)
	if len(h.Desconocido) > 0 {
		caben--
	}
	ver := make([]int, len(grupos))
	for hubo := true; caben > 0 && hubo; { // una por grupo y vuelta: ninguno tapa a otro
		hubo = false
		for i, g := range grupos {
			if caben > 0 && ver[i] < len(g.cosas) {
				ver[i]++
				caben--
				hubo = true
			}
		}
	}
	var out []string
	for i, g := range grupos {
		cabeza := fmt.Sprintf("%s: %d", g.nombre, len(g.cosas))
		if i == 3 && h.SinLeer > 0 { // un cero sin haber leído no es un cero
			cabeza += " conocidas, " + plural(h.SinLeer, "proyecto sin leer del todo", "proyectos sin leer del todo")
		}
		if n := len(g.cosas) - ver[i]; n > 0 {
			cabeza += fmt.Sprintf(" (faltan %d por enseñar)", n)
		}
		out = append(out, cabeza)
		for _, c := range g.cosas[:ver[i]] {
			out = append(out, fmt.Sprintf("   %s · %s · %s · %s", unaLinea(c.Proyecto, 30), unaLinea(c.Titulo, 60), unaLinea(c.Estado, 70), c.Cita))
		}
	}
	if len(h.Desconocido) > 0 {
		out = append(out, "❔ Desconocido: "+unaLinea(strings.Join(h.Desconocido, " · "), 200))
	}
	return out
}

// unaLinea deja un texto ajeno en una línea corta que no mueve la terminal.
func unaLinea(s string, tope int) string {
	r := []rune(strings.Join(strings.Fields(strings.Map(func(r rune) rune {
		if raro(r) {
			return ' '
		}
		return r
	}, s)), " "))
	if len(r) > tope {
		r = append(r[:tope-1], '…')
	}
	return string(r)
}

func runHoy(args []string, out, errs io.Writer) int {
	enJSON := slices.Equal(args, []string{"--json"})
	err := noEsResponsable() // un agente trabaja en un solo proyecto y no sabe de los demás
	if len(args) > 0 && !enJSON {
		err = errors.New("solo admite --json")
	}
	if err == nil {
		var p paginaStudio
		p.elegir(app.Encargos{}, "", "") // sin carpeta actual: solo los dados de alta
		h := p.leerHoy(time.Now())
		switch {
		case enJSON:
			enc := json.NewEncoder(out)
			enc.SetEscapeHTML(false)
			enc.SetIndent("", "  ")
			err = enc.Encode(h)
		case len(p.Proyectos) == 0 && p.FalloLista == "":
			fmt.Fprintln(out, "No hay proyectos dados de alta. Desde la carpeta de uno: "+identidad.Comando()+" proyecto alta --nombre N --proposito P")
		default:
			fmt.Fprintln(out, strings.Join(h.lineas(), "\n"))
		}
	}
	if err != nil {
		fmt.Fprintln(errs, identidad.Comando()+" hoy:", err)
		return 1
	}
	return 0
}
