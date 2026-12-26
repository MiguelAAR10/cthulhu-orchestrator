package discovery

import (
	"cmp"
	"fmt"
	"slices"
	"strings"
)

// Resumen es lo que recibe Atena de un original: propone, no ejecuta.
type Resumen struct {
	Original     Original       `json:"original"`
	Intacto      bool           `json:"intacto"`
	Afirmaciones []Vista        `json:"afirmaciones"`
	PorHorizonte map[string]int `json:"por_horizonte"`
	Afecta       Impacto        `json:"afecta"` // conocimiento: todo lo que toca el original, de cualquier horizonte
	// Ejecucion es el impacto solo de lo que entra en el borrador (ahora, vigente, sin disputa).
	// De aquí salen la función del borrador y la recomendación para ahora.
	Ejecucion     Impacto      `json:"ejecucion"`
	Contradice    []Disputa    `json:"contradice"`
	FaltaSaber    []string     `json:"falta_saber"`
	Descartadas   []Descartada `json:"descartadas"`
	Recomendacion string       `json:"recomendacion"`
}

// Resumir junta qué llegó, qué afecta, qué contradice y qué falta saber, y recomienda un paso.
// La recomendación sale de reglas fijas, no de un modelo.
func (ix *Indice) Resumir(huella string) (Resumen, error) {
	r := Resumen{PorHorizonte: map[string]int{}, Contradice: []Disputa{}, FaltaSaber: []string{}, Descartadas: []Descartada{}}
	hallado := false
	for _, o := range ix.entrada.Originales {
		if o.Huella == huella {
			r.Original, hallado = o, true
		}
	}
	if !hallado {
		return r, fmt.Errorf("no hay un original %s", huella[:min(12, len(huella))])
	}
	r.Intacto = ix.entrada.Intactos[huella]
	r.Afirmaciones = ix.De(huella)
	if r.Afirmaciones == nil {
		r.Afirmaciones = []Vista{}
	}
	for _, x := range ix.entrada.Extracciones {
		if x.Original == huella {
			r.Descartadas = x.Descartadas
		}
	}
	var tocados []string
	for _, v := range r.Afirmaciones {
		r.PorHorizonte[v.Horizonte]++
		if v.Estado != Desactualizado {
			tocados = append(tocados, v.ID)
		}
		if v.Clase == "desconocido" || v.Clase == "hipotesis" || v.Naturaleza == "hipotesis" || v.Naturaleza == "pregunta" {
			r.FaltaSaber = append(r.FaltaSaber, fmt.Sprintf("%s (%s): %s", v.ID, cmp.Or(v.Naturaleza, v.Clase), v.Texto))
		}
	}
	propias := map[string]bool{}
	for _, v := range r.Afirmaciones {
		propias[v.ID] = true
	}
	for _, d := range ix.Disputas {
		if propias[d.Afirmacion] { // por id completo: dos huellas pueden empezar igual
			r.Contradice = append(r.Contradice, d)
		}
	}
	r.Afecta = ix.Impacto(tocados...)
	r.Afecta.Otros = slices.DeleteFunc(r.Afecta.Otros, func(a Afectado) bool { return a.Tipo == "afirmacion" && slices.Contains(tocados, a.ID) })
	var paraAhora []string
	enBorrador := map[string]bool{}
	for _, v := range r.Afirmaciones {
		if entraEnBorrador(v) {
			paraAhora = append(paraAhora, v.ID)
			enBorrador[v.ID] = true
		}
	}
	r.Ejecucion = Impacto{Capacidades: []Afectado{}, Reglas: []Afectado{}, Componentes: []Afectado{}, Otros: []Afectado{}, Incompleto: []string{}}
	if len(paraAhora) > 0 {
		// Ni siquiera de paso: el recorrido no cruza afirmaciones que no entran en el borrador.
		r.Ejecucion = ix.ImpactoSin(func(id string) bool { return ix.Nodos[id].Tipo == "afirmacion" && !enBorrador[id] }, paraAhora...)
	}
	r.FaltaSaber = append(r.FaltaSaber, r.Afecta.Incompleto...)
	if len(r.Descartadas) > 0 {
		r.FaltaSaber = append(r.FaltaSaber, fmt.Sprintf("%d propuestas del Escriba se descartaron por no cuadrar con el original", len(r.Descartadas)))
	}
	r.Recomendacion = r.recomendar()
	return r, nil
}

// disputasParaAhora: las que piden decidir ya. Las de futuro o señal se ven, pero no frenan lo de ahora.
func (r Resumen) disputasParaAhora() int {
	horizonte := map[string]string{}
	for _, v := range r.Afirmaciones {
		horizonte[v.ID] = v.Horizonte
	}
	n := 0
	for _, d := range r.Contradice {
		if h := horizonte[d.Afirmacion]; h == "ahora" || h == "proximo" {
			n++
		}
	}
	return n
}

func nombres(as []Afectado) []string {
	var out []string
	for _, a := range as {
		out = append(out, a.Nombre)
	}
	return out
}

func (r Resumen) recomendar() string {
	switch {
	case !r.Intacto:
		return "El original ya no es el que se subió: sus afirmaciones quedan pendientes. Vuelve a subir el texto correcto antes de usarlo."
	case len(r.Afirmaciones) == 0:
		return "Aún no hay afirmaciones: ejecuta la extracción antes de decidir nada."
	case r.disputasParaAhora() > 0:
		return fmt.Sprintf("Contradice %d decisiones, reglas o código vigentes. Nada cambia solo: decide si alguna se revisa con una nota nueva que la reemplace; mientras, sigue valiendo la actual.", r.disputasParaAhora())
	case r.PorHorizonte["ahora"] > 0 && len(r.Ejecucion.Capacidades) > 0:
		return "Llegó algo para ahora que afecta a «" + strings.Join(nombres(r.Ejecucion.Capacidades[:min(3, len(r.Ejecucion.Capacidades))]), "», «") + "». Prepara una tarjeta y enséñasela al responsable."
	case r.PorHorizonte["ahora"] > 0:
		return "Llegó algo para ahora, pero no se sabe a qué parte del producto afecta: vincúlalo al mapa antes de proponer trabajo."
	}
	return "No pide trabajo ahora: queda como señal para el próximo plan."
}

// entraEnBorrador: solo lo que es para ahora, con su original intacto y sin disputa abierta.
// Sin respaldo de su cita, solo entra si el responsable la adoptó a sabiendas.
func entraEnBorrador(v Vista) bool {
	return v.Horizonte == "ahora" && v.Estado != Desactualizado && v.Estado != EnDisputa && (Respaldada(v.Afirmacion) || v.Estado == Adoptado)
}

// BorradorDe arma una tarjeta a partir de lo que es para ahora. No la propone.
func (r Resumen) BorradorDe() Borrador {
	b := Borrador{Original: r.Original.Huella, Afirmaciones: []string{}}
	for _, v := range r.Afirmaciones {
		if entraEnBorrador(v) {
			b.Afirmaciones = append(b.Afirmaciones, v.ID)
			if b.Titulo == "" {
				b.Titulo = v.Texto
			}
		}
	}
	if len(r.Ejecucion.Capacidades) > 0 {
		b.Funcion = r.Ejecucion.Capacidades[0].ID
	}
	b.ParaQue = fmt.Sprintf("Lo pidió %s %s (%s)", r.Original.Tipo, r.Original.Nombre, r.Original.Huella[:12])
	return b
}

// Panorama es Discovery de un vistazo: para el Studio y para retomar.
type Panorama struct {
	Originales   []OriginalVista    `json:"originales"`
	PorTipo      map[string]int     `json:"por_tipo"`
	PorEtiqueta  map[string]int     `json:"por_etiqueta"`
	PorHorizonte map[string][]Vista `json:"por_horizonte"`
	EnDisputa    []Disputa          `json:"en_disputa"`
	Pendientes   []Vista            `json:"pendientes"` // esperan al responsable o a releer su original
	Incompleto   []string           `json:"incompleto"`
	SinBrain     bool               `json:"sin_brain"` // las listas vacías no son ceros: no hay Brain
}

type OriginalVista struct {
	Original
	Intacto      bool `json:"intacto"`
	Extraido     bool `json:"extraido"`
	Afirmaciones int  `json:"afirmaciones"`
}

func (ix *Indice) Panorama() Panorama {
	p := Panorama{Originales: []OriginalVista{}, PorTipo: map[string]int{}, PorEtiqueta: map[string]int{}, PorHorizonte: map[string][]Vista{}, EnDisputa: ix.Disputas, Pendientes: []Vista{}, Incompleto: ix.Incompleto, SinBrain: ix.SinBrain}
	for _, h := range Horizontes {
		p.PorHorizonte[h] = []Vista{}
	}
	extraidos := map[string]bool{}
	for _, x := range ix.entrada.Extracciones {
		extraidos[x.Original] = true
	}
	for _, o := range ix.entrada.Originales {
		p.PorTipo[o.Tipo]++
		for _, e := range o.Etiquetas {
			p.PorEtiqueta[e]++
		}
		p.Originales = append(p.Originales, OriginalVista{o, ix.entrada.Intactos[o.Huella], extraidos[o.Huella], len(ix.De(o.Huella))})
	}
	for _, v := range ix.Afirmaciones {
		p.PorHorizonte[v.Horizonte] = append(p.PorHorizonte[v.Horizonte], v)
		if v.Estado == Propuesto || v.Estado == Desactualizado {
			p.Pendientes = append(p.Pendientes, v)
		}
	}
	return p
}
