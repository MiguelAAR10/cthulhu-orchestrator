package codigo

import "sort"

// Alcance es una función encontrada al recorrer el grafo desde unas semillas.
type Alcance struct {
	Funcion
	Distancia int        `json:"distancia"`
	Via       string     `json:"via"`  // id del vecino más cercano a la semilla
	Tipo      TipoArista `json:"tipo"` // llamada o referencia
	// Posible: solo se llega pasando por una referencia (una función guardada como valor o un
	// literal que no se ve invocar). Puede que nunca se ejecute: no es cobertura demostrada.
	Posible bool `json:"posible,omitempty"`
}

// sigue dice si un recorrido atraviesa la arista. El directo solo sigue llamadas; el posible
// también referencias. Las aristas por interfaz no las sigue ninguno.
func sigue(a Arista, posible bool) bool { return a.Tipo == Llamada || posible && a.Tipo == Referencia }

// bfs recorre por anchura desde las semillas; prof <= 0 es sin límite. Las semillas no salen.
func (x *Indice) bfs(semillas []string, prof int, inverso, posible bool) []Alcance {
	vistos := map[string]bool{}
	frente := append([]string{}, semillas...)
	sort.Strings(frente)
	for _, s := range frente {
		vistos[s] = true
	}
	var out []Alcance
	for d := 1; len(frente) > 0 && (prof <= 0 || d <= prof); d++ {
		var siguiente []string
		for _, id := range frente {
			as := x.salen[id]
			if inverso {
				as = x.entran[id]
			}
			for _, a := range as {
				otro := a.A
				if inverso {
					otro = a.De
				}
				if !sigue(a, posible) || vistos[otro] {
					continue
				}
				vistos[otro] = true
				f, ok := x.funciones[otro]
				if !ok {
					f = Funcion{ID: otro, Nombre: otro}
				}
				out = append(out, Alcance{Funcion: f, Distancia: d, Via: id, Tipo: a.Tipo})
				siguiente = append(siguiente, otro)
			}
		}
		sort.Strings(siguiente)
		frente = siguiente
	}
	return out
}

// recorrer junta el recorrido directo y, marcado como posible, lo que solo alcanza el que pasa
// por referencias. Primero lo directo; dentro de cada grupo, por distancia e id.
func (x *Indice) recorrer(semillas []string, prof int, inverso bool) []Alcance {
	directos := x.bfs(semillas, prof, inverso, false)
	visto := map[string]bool{}
	for _, a := range directos {
		visto[a.ID] = true
	}
	out := directos
	for _, a := range x.bfs(semillas, prof, inverso, true) {
		if !visto[a.ID] {
			a.Posible = true
			out = append(out, a)
		}
	}
	sort.SliceStable(out, func(i, j int) bool {
		if out[i].Posible != out[j].Posible {
			return !out[i].Posible
		}
		if out[i].Distancia != out[j].Distancia {
			return out[i].Distancia < out[j].Distancia
		}
		return out[i].ID < out[j].ID
	})
	return out
}

// Llamadores: quién llega a las semillas, hasta prof saltos (0 = todos). Posible marca a los que
// solo llegan a través de una referencia.
func (x *Indice) Llamadores(semillas []string, prof int) []Alcance {
	return x.recorrer(semillas, prof, true)
}

// Llamadas: a quién llegan las semillas, hasta prof saltos (0 = todos).
func (x *Indice) Llamadas(semillas []string, prof int) []Alcance {
	return x.recorrer(semillas, prof, false)
}

// PruebasQueCubren da las pruebas Test* que alcanzan alguna semilla: primero las directas (solo
// llamadas) y luego las posibles, cada grupo con la más cercana primero.
func (x *Indice) PruebasQueCubren(semillas []string) []Alcance {
	var out []Alcance
	for _, a := range x.recorrer(semillas, 0, true) {
		if a.Prueba {
			out = append(out, a)
		}
	}
	return out
}

// Ocultos cuenta, por sitios, lo que podría llegar a estas funciones sin que el recorrido directo
// lo siga: llamadas por interfaz que su tipo atiende y sitios donde se guardan como valor (el
// recorrido posible sí los sigue). Reflexión: total del módulo.
func (x *Indice) Ocultos(ids []string) SinResolver {
	var s SinResolver
	for _, id := range ids {
		for _, a := range x.entran[id] {
			switch a.Tipo {
			case PorInterfaz:
				s.Interfaz += x.veces(a)
			case Referencia:
				s.Valor += x.veces(a)
			}
		}
	}
	for _, r := range x.sinResolver {
		s.Reflexion += r.Reflexion
	}
	return s
}

// Subgrafo es la parte mínima del grafo que une unas semillas.
type Subgrafo struct {
	Funciones   []Funcion   `json:"funciones"`
	Aristas     []Arista    `json:"aristas"`
	SinResolver SinResolver `json:"sin_resolver"` // llamadas dentro de estas funciones que no se siguen
}

// Subgrafo devuelve las semillas y toda función que esté en un camino de una semilla a otra
// (alcanzable desde alguna y que alcanza alguna), con las aristas entre ellas. Ordenado. Sigue
// llamadas y referencias; cada arista lleva su tipo para distinguirlas.
func (x *Indice) Subgrafo(semillas []string) Subgrafo {
	desde, hacia := map[string]bool{}, map[string]bool{}
	for _, a := range x.bfs(semillas, 0, false, true) {
		desde[a.ID] = true
	}
	for _, a := range x.bfs(semillas, 0, true, true) {
		hacia[a.ID] = true
	}
	// Una semilla que está en un ciclo también se alcanza a sí misma; no hace falta tratarla aparte.
	nodos := map[string]bool{}
	for _, s := range semillas {
		if _, ok := x.funciones[s]; ok {
			nodos[s] = true
		}
	}
	for id := range desde {
		if hacia[id] {
			nodos[id] = true
		}
	}
	var g Subgrafo
	for id := range nodos {
		g.Funciones = append(g.Funciones, x.funciones[id])
		g.SinResolver.sumar(x.sinResolver[id])
		for _, a := range x.salen[id] {
			if sigue(a, true) && nodos[a.A] {
				g.Aristas = append(g.Aristas, a)
			}
		}
	}
	sort.Slice(g.Funciones, func(i, j int) bool { return g.Funciones[i].ID < g.Funciones[j].ID })
	sort.Slice(g.Aristas, func(i, j int) bool {
		a, b := g.Aristas[i], g.Aristas[j]
		if a.De != b.De {
			return a.De < b.De
		}
		if a.A != b.A {
			return a.A < b.A
		}
		return a.Tipo < b.Tipo
	})
	return g
}
