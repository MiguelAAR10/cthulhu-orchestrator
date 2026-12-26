package discovery

import (
	"cmp"
	"fmt"
	"maps"
	"slices"
	"strings"

	"orq/internal/mapa"
)

// Decision es una nota adoptada del Brain. Se lee, nunca se cambia desde aquí.
type Decision struct {
	Slug, Titulo, Fuente string
}

// Entrada es todo lo que Go necesita para reconstruir el índice. Los originales mandan.
type Entrada struct {
	Mapa         mapa.Mapa
	Adoptado     bool // hay un mapa vigente
	Version      int
	Decisiones   []Decision
	Originales   []Original
	Extracciones []Extraccion
	Intactos     map[string]bool      // huella → el contenido sigue siendo el de la huella
	Adopciones   map[string]string    // afirmación → huella del original que leyó el responsable
	Citas        map[string]mapa.Cita // citas del mapa vigente releídas en el commit actual
}

type Nodo struct {
	ID     string `json:"id"`
	Tipo   string `json:"tipo"` // componente, regla, funcion, contenedor, decision, afirmacion
	Nombre string `json:"nombre"`
	Fuente string `json:"fuente,omitempty"`
}

type Arista struct {
	De          string `json:"de"`
	Tipo        string `json:"tipo"`
	A           string `json:"a"`
	Procedencia string `json:"procedencia"`
	Estado      string `json:"estado"`
}

type Vista struct {
	Afirmacion
	Estado string   `json:"estado"`
	Tipo   string   `json:"tipo_original"`
	Fuente string   `json:"fuente"` // HUELLA12:Ldesde-hasta
	Tags   []string `json:"etiquetas"`
	// Gobierno es lo único que cambia al adoptar: propuesta, adoptada o en_disputa.
	Gobierno string `json:"gobierno"`
	// Vigencia: vigente o pendiente_revision (su original cambió). Sustituida y vencida: pendiente.
	Vigencia string `json:"vigencia"`
	// Codigo es el estado en código, calculado cada vez desde el mapa: no se guarda.
	Codigo EnCodigo `json:"codigo"`
}

// Disputa enseña las dos fuentes. La decisión o la regla siguen como estaban.
type Disputa struct {
	Afirmacion       string `json:"afirmacion"`
	Texto            string `json:"texto"`
	FuenteAfirmacion string `json:"fuente_afirmacion"`
	Contra           string `json:"contra"`
	ContraTexto      string `json:"contra_texto"`
	FuenteContra     string `json:"fuente_contra"`
	// TeEspera: pide una decisión ya (horizonte ahora o próximo) y el responsable no la ha leído.
	// Una disputa de futuro o de señal queda a la vista, sin prisa.
	TeEspera bool `json:"te_espera"`
}

type Indice struct {
	Nodos        map[string]Nodo `json:"-"`
	Aristas      []Arista        `json:"aristas"`
	Afirmaciones []Vista         `json:"afirmaciones"`
	Disputas     []Disputa       `json:"en_disputa"`
	Incompleto   []string        `json:"incompleto"`
	SinBrain     bool            `json:"sin_brain,omitempty"` // solo con el mapa: sin afirmaciones ni decisiones
	entrada      Entrada
	afectados    map[string][]string // X → lo que cambia si cambia X
}

// Vinculables son los IDs a los que el Escriba puede apuntar, con una etiqueta legible.
func Vinculables(m mapa.Mapa, ds []Decision) map[string]string {
	out := map[string]string{}
	for _, n := range nodos(m, ds) {
		out[n.ID] = n.Tipo + " · " + n.Nombre
	}
	return out
}

func nodos(m mapa.Mapa, ds []Decision) map[string]Nodo {
	out := map[string]Nodo{}
	for _, c := range m.Componentes {
		out[c.ID] = Nodo{c.ID, "componente", c.Nombre, ""}
	}
	for _, r := range m.Reglas {
		out[r.ID] = Nodo{r.ID, "regla", r.Texto, "mapa: " + strings.Join(r.Codigo, ", ")}
	}
	for _, f := range m.Funciones {
		out[f.ID] = Nodo{f.ID, "funcion", f.Nombre, ""}
	}
	for _, c := range m.Contenedores {
		out[c.ID] = Nodo{c.ID, "contenedor", c.Nombre, ""}
	}
	for _, d := range ds {
		out["nota/"+d.Slug] = Nodo{"nota/" + d.Slug, "decision", d.Titulo, "Brain notes/" + d.Slug + ".md · " + d.Fuente}
	}
	return out
}

// Construir rehace el índice desde cero. Es barato: no hay nada que sincronizar.
func Construir(e Entrada) *Indice {
	ix := &Indice{Nodos: nodos(e.Mapa, e.Decisiones), Aristas: []Arista{}, Afirmaciones: []Vista{}, Disputas: []Disputa{}, Incompleto: []string{}, entrada: e, afectados: map[string][]string{}}
	afecta := func(origen, destino string) { // destino cambia si cambia origen
		if !slices.Contains(ix.afectados[origen], destino) {
			ix.afectados[origen] = append(ix.afectados[origen], destino)
		}
	}
	procMapa := fmt.Sprintf("mapa v%d", e.Version)
	arista := func(de, tipo, a string) {
		ix.Aristas = append(ix.Aristas, Arista{de, tipo, a, procMapa, Observado})
		afecta(a, de)
	}
	for _, r := range e.Mapa.Reglas {
		arista(r.ID, "depende_de", r.Componente)
	}
	for _, f := range e.Mapa.Funciones {
		for _, id := range slices.Concat(f.Componentes, f.Reglas, f.Depende) {
			arista(f.ID, "depende_de", id)
		}
	}
	for _, c := range e.Mapa.Contenedores {
		for _, id := range c.Componentes {
			arista(c.ID, "depende_de", id)
		}
		for _, id := range c.Usa {
			if _, ok := ix.Nodos[id]; ok {
				arista(c.ID, "depende_de", id)
			}
		}
	}
	if !e.Adoptado {
		ix.Incompleto = append(ix.Incompleto, "No hay un mapa adoptado: no se sabe qué capacidades, reglas y componentes dependen de qué")
	}
	originales := map[string]Original{}
	for _, o := range e.Originales {
		originales[o.Huella] = o
	}
	pendientes, colgadas, porNodo := 0, []string{}, citasPorNodo(e.Mapa)
	for _, x := range e.Extracciones {
		o := originales[x.Original]
		for _, a := range x.Afirmaciones {
			v := Vista{Afirmacion: a, Estado: Propuesto, Tipo: o.Tipo, Tags: o.Etiquetas, Fuente: fmt.Sprintf("%s:L%d-%d", a.Original[:12], a.Cita.Desde, a.Cita.Hasta)}
			if v.Tags == nil {
				v.Tags = []string{}
			}
			ix.Nodos[a.ID] = Nodo{a.ID, "afirmacion", a.Texto, v.Fuente}
			switch {
			case !e.Intactos[a.Original]:
				v.Estado = Desactualizado
				pendientes++
			case a.Atribucion == Ambiguo || a.Atribucion == Contradicho: // ni la adopción la saca de ahí
				v.Estado = EnDisputa
			case e.Adopciones[a.ID] == ClaveAdopcion(a):
				v.Estado = Adoptado
			}
			for _, r := range a.Relaciones {
				destino, existe := ix.Nodos[r.A]
				estado := v.Estado
				switch {
				case v.Estado == Desactualizado:
				case !existe:
					estado = Desactualizado
					colgadas = append(colgadas, a.ID+" → "+r.A)
				case r.Tipo == "contradice" && (destino.Tipo == "regla" || destino.Tipo == "decision"):
					estado, v.Estado = EnDisputa, EnDisputa
					espera := e.Adopciones[a.ID] != ClaveAdopcion(a) && (a.Horizonte == "ahora" || a.Horizonte == "proximo")
					ix.Disputas = append(ix.Disputas, Disputa{a.ID, a.Texto, "original " + v.Fuente + " «" + a.Cita.Texto + "»", destino.ID, destino.Nombre, destino.Fuente, espera})
				}
				ix.Aristas = append(ix.Aristas, Arista{a.ID, r.Tipo, r.A, r.Procedencia, estado})
				if estado == Desactualizado {
					continue
				}
				switch r.Tipo {
				case "depende_de", "deriva_de", "verifica": // si cambia el destino, hay que revisar la afirmación
					afecta(r.A, a.ID)
				default: // implementa, sustituye, contradice: la afirmación toca el destino
					afecta(a.ID, r.A)
				}
			}
			if v.Estado != Desactualizado {
				var nodo string
				v.Codigo, nodo = enCodigo(a, porNodo, e.Citas)
				if motivo := tensionConCodigo(a, v.Codigo); motivo != "" {
					v.Estado = EnDisputa
					ix.Disputas = append(ix.Disputas, disputaConCodigo(a, v.Fuente, nodo, motivo, e.Version, e.Adopciones[a.ID] == ClaveAdopcion(a)))
				}
				for _, c := range contradiceCodigo(a, porNodo, e.Citas) {
					if t := ix.Nodos[c[0]].Tipo; t != "funcion" && t != "componente" {
						continue // contra una regla ya hay disputa arriba
					}
					v.Estado = EnDisputa
					ix.Disputas = append(ix.Disputas, disputaConCodigo(a, v.Fuente, c[0], c[1], e.Version, e.Adopciones[a.ID] == ClaveAdopcion(a)))
				}
			} else {
				v.Codigo = EnCodigo{Evidencia: []string{}}
			}
			v.Gobierno, v.Vigencia = map[string]string{Adoptado: "adoptada", EnDisputa: "en_disputa"}[v.Estado], "vigente"
			if v.Gobierno == "" {
				v.Gobierno = "propuesta"
			}
			if v.Estado == Desactualizado {
				v.Vigencia = "pendiente_revision"
			}
			ix.Afirmaciones = append(ix.Afirmaciones, v)
		}
	}
	if pendientes > 0 {
		ix.Incompleto = append(ix.Incompleto, fmt.Sprintf("%d afirmaciones pendientes: su original ya no coincide con la huella", pendientes))
	}
	if len(colgadas) > 0 {
		ix.Incompleto = append(ix.Incompleto, "Relaciones con IDs que el mapa ya no tiene: "+strings.Join(colgadas, ", "))
	}
	return ix
}

type Afectado struct {
	ID        string `json:"id"`
	Tipo      string `json:"tipo"`
	Nombre    string `json:"nombre"`
	Distancia int    `json:"distancia"`
}

type Impacto struct {
	Nodo        string     `json:"nodo"`
	Tipo        string     `json:"tipo,omitempty"`
	Nombre      string     `json:"nombre,omitempty"`
	Encontrado  bool       `json:"encontrado"`
	Capacidades []Afectado `json:"capacidades"`
	Reglas      []Afectado `json:"reglas"`
	Componentes []Afectado `json:"componentes"`
	Otros       []Afectado `json:"otros"` // contenedores, afirmaciones, decisiones
	Incompleto  []string   `json:"incompleto"`
}

// Impacto recorre hacia atrás las dependencias desde uno o varios nodos (BFS) y dice qué queda
// afectado. Determinista: mismo índice, misma respuesta.
func (ix *Indice) Impacto(ids ...string) Impacto { return ix.ImpactoSin(nil, ids...) }

// ImpactoSin es Impacto sin pasar por los nodos que excluir rechaza: así el impacto de ejecución no
// cruza afirmaciones que no son para ahora.
func (ix *Indice) ImpactoSin(excluir func(id string) bool, ids ...string) Impacto {
	out := Impacto{Nodo: strings.Join(ids, ","), Capacidades: []Afectado{}, Reglas: []Afectado{}, Componentes: []Afectado{}, Otros: []Afectado{}, Incompleto: slices.Clone(ix.Incompleto)}
	dist := map[string]int{}
	cola := []string{}
	for _, id := range ids {
		if n, ok := ix.Nodos[id]; ok {
			out.Encontrado, out.Tipo, out.Nombre = true, n.Tipo, n.Nombre
			dist[id], cola = 0, append(cola, id)
		} else {
			out.Incompleto = append(out.Incompleto, fmt.Sprintf("%q no está en el grafo", id))
		}
	}
	if len(ids) > 1 {
		out.Tipo, out.Nombre = "", ""
	}
	for len(cola) > 0 {
		id := cola[0]
		cola = cola[1:]
		siguientes := slices.Sorted(slices.Values(ix.afectados[id]))
		for _, s := range siguientes {
			if _, visto := dist[s]; !visto && (excluir == nil || !excluir(s)) {
				dist[s] = dist[id] + 1
				cola = append(cola, s)
			}
		}
	}
	for _, id := range slices.Sorted(maps.Keys(dist)) {
		if dist[id] == 0 {
			continue
		}
		n := ix.Nodos[id]
		a := Afectado{id, n.Tipo, n.Nombre, dist[id]}
		switch n.Tipo {
		case "funcion":
			out.Capacidades = append(out.Capacidades, a)
		case "regla":
			out.Reglas = append(out.Reglas, a)
		case "componente":
			out.Componentes = append(out.Componentes, a)
		default:
			out.Otros = append(out.Otros, a)
		}
	}
	for _, l := range []*[]Afectado{&out.Capacidades, &out.Reglas, &out.Componentes, &out.Otros} {
		slices.SortStableFunc(*l, func(a, b Afectado) int { return cmp.Compare(a.Distancia, b.Distancia) })
	}
	return out
}

func (ix *Indice) De(huella string) []Vista {
	var out []Vista
	for _, v := range ix.Afirmaciones {
		if v.Original == huella {
			out = append(out, v)
		}
	}
	return out
}
