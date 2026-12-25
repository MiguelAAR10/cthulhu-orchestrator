package app

import (
	"cmp"
	"fmt"
	"path"
	"slices"
	"strings"
	"time"

	"orq/internal/arquitectura"
)

// Columnas del tablero, en el orden en que avanza una tarjeta. Salen del diario, no se guardan.
const (
	ColPropuesta   = "propuesta" // sin tu sí
	ColCola        = "en_cola"
	ColCurso       = "en_curso"
	ColRevision    = "en_revision" // se comprueba o la mira el revisor
	ColParada      = "parada"
	ColEntregada   = "entregada" // terminada, sin integrar
	ColIntegrada   = "integrada"
	ColCerrada     = "cerrada" // cancelada, descartada o fallida sin arreglo
	ColDesconocida = "desconocido"
)

var ColumnasTablero = []string{ColPropuesta, ColCola, ColCurso, ColRevision, ColParada, ColEntregada, ColIntegrada, ColCerrada, ColDesconocida}

// Tablero reúne el trabajo de un proyecto. Cada tarjeta es una necesidad: sus versiones van dentro.
type Tablero struct {
	Ejemplo  bool           `json:"datos_de_ejemplo"`
	Cuenta   map[string]int `json:"cuenta"` // por columna
	Tarjetas []TarjetaTabla `json:"tarjetas"`
	// La evolución solo cuenta lo que está en la rama principal, lo más reciente primero.
	Evolucion []HitoProducto `json:"evolucion"`
	Avisos    []string       `json:"avisos"`
}

type TarjetaTabla struct {
	ID            string `json:"id"`
	Titulo        string `json:"titulo"`
	ParaQue       string `json:"para_que"`
	Prioridad     string `json:"prioridad"`      // P0, P1 o P2
	PrioridadDada bool   `json:"prioridad_dada"` // falso: nadie la eligió y queda en P1
	Columna       string `json:"columna"`
	Estado        string `json:"estado"` // en palabras
	TeToca        bool   `json:"te_toca"`
	Espera        string `json:"espera,omitempty"` // qué le falta o por qué se paró
	Puesto        string `json:"puesto_en_cola,omitempty"`

	Funcion     string   `json:"funcion"`     // la que dice la tarjeta, o desconocido
	Componentes []string `json:"componentes"` // deducidos de las rutas que toca; nulo si no se sabe

	Plan      string           `json:"plan,omitempty"`
	Orden     string           `json:"orden_en_el_plan,omitempty"`
	Motivo    string           `json:"motivo_del_orden,omitempty"`
	Fuente    string           `json:"fuente,omitempty"` // el issue del que sale
	DependeDe []EnlaceTablero  `json:"depende_de"`
	Bloquea   []EnlaceTablero  `json:"bloquea"`
	Versiones []VersionTarjeta `json:"versiones"` // la última primero
	Creada    *time.Time       `json:"creada"`
	Cierre    *time.Time       `json:"cierre"`
	raiz      string
	puesto    int
	previas   []Previa
}

type EnlaceTablero struct {
	ID      string `json:"id"`
	Titulo  string `json:"titulo"`
	Columna string `json:"columna"`
}

// VersionTarjeta es una vez que se propuso lo mismo. Cambios dice qué varió respecto a la anterior.
type VersionTarjeta struct {
	N       int        `json:"n"`
	ID      string     `json:"id"`
	Creada  *time.Time `json:"creada"`
	Estado  string     `json:"estado"`
	Motivo  string     `json:"motivo,omitempty"`
	Cambios []string   `json:"cambios"`
	Vigente bool       `json:"vigente"`
}

type HitoProducto struct {
	N           int        `json:"n"`
	ID          string     `json:"id"`
	Titulo      string     `json:"titulo"`
	ParaQue     string     `json:"para_que"`
	Entregado   *time.Time `json:"entregado"` // cuándo terminó la misión; cuándo se integró no consta
	Commit      string     `json:"commit"`
	Cambio      string     `json:"cambio"` // git diff --stat
	Funcion     string     `json:"funcion"`
	Componentes []string   `json:"componentes"`
	Antes       string     `json:"antes"` // resumen de lo integrado hasta entonces
}

func hora(t time.Time) *time.Time {
	if t.IsZero() {
		return nil
	}
	return &t
}

func nivelPrioridad(p string) string {
	return cmp.Or(map[string]string{"alta": "P0", "normal": "P1", "baja": "P2"}[p], Desconocido)
}

func columna(m MisionStudio, etapa string) string {
	if etapa == "" { // las misiones de ejemplo no tienen diario
		etapa = strings.TrimPrefix(m.Estado, "En ")
	}
	switch {
	case m.Ilegible:
		return ColDesconocida
	case m.Terminada && strings.HasPrefix(m.Estado, "Integrada"):
		return ColIntegrada
	case m.Terminada && m.TuTurno:
		return ColEntregada
	case m.Terminada:
		return ColCerrada
	case m.Detenida:
		return ColParada
	case m.TuTurno || etapa == "aprobar":
		return ColPropuesta
	case m.PorTurno:
		return ColCola
	case etapa == "comprobar" || etapa == "revisar":
		return ColRevision
	}
	return ColCurso
}

// componentesDe busca a qué partes del código pertenecen unas rutas. Nulo si no hay mapa o si
// ninguna encaja: no es lo mismo que no tocar nada.
func componentesDe(toca []string, m *arquitectura.Mapa) []string {
	if m == nil {
		return nil
	}
	var out []string
	poner := func(r string) {
		if !slices.Contains(out, r) {
			out = append(out, r)
		}
	}
	for _, t := range toca {
		mejor := ""
		for _, c := range m.Componentes {
			switch {
			case c.Ruta == ".":
				if path.Dir(t) == "." && path.Ext(t) != "" && mejor == "" {
					mejor = "."
				}
			case t == c.Ruta || strings.HasPrefix(t, c.Ruta+"/"):
				if mejor == "." || len(c.Ruta) > len(mejor) {
					mejor = c.Ruta
				}
			case strings.HasPrefix(c.Ruta, t+"/"): // la tarjeta abarca la carpeta entera
				poner(c.Ruta)
			}
		}
		if mejor != "" {
			poner(mejor)
		}
	}
	return out
}

// Tablero no cambia nada. Sin mapa de arquitectura, los componentes quedan sin saber.
func (s Encargos) Tablero(mapa *arquitectura.Mapa) (Tablero, error) {
	t := Tablero{Cuenta: map[string]int{}, Tarjetas: []TarjetaTabla{}, Evolucion: []HitoProducto{}, Avisos: []string{}}
	if EsEjemplo(s.root) {
		t.Ejemplo = true
		for _, m := range MisionesEjemplo() {
			c := tarjetaTabla(m, EstadoEncargo{Prioridad: m.Prioridad}, mapa)
			c.Funcion = funcionEjemplo(m.ID)
			t.Tarjetas = append(t.Tarjetas, c)
			if c.Columna == ColIntegrada {
				t.Evolucion = append(t.Evolucion, HitoProducto{ID: c.ID, Titulo: c.Titulo, ParaQue: c.ParaQue, Entregado: c.Cierre, Commit: m.Commit, Cambio: m.Cambios, Funcion: c.Funcion, Componentes: c.Componentes})
			}
		}
		t.cerrar(nil)
		return t, nil
	}
	lista, err := s.Listar()
	if err != nil {
		return t, err
	}
	principal := s.principal()
	if principal.Nombre == "" {
		t.Avisos = append(t.Avisos, "No se sabe cuál es la rama principal: nada figura como integrado")
	}
	if mapa == nil {
		t.Avisos = append(t.Avisos, "Sin mapa de la arquitectura: los componentes son desconocidos")
	}
	runs, _ := s.readRuns()
	guardadas, _ := s.propuestas()
	padre, grupos, orden := map[string]string{}, map[string][]EstadoEncargo{}, []string{}
	for _, e := range lista {
		padre[e.ID] = e.Propuesta.Renueva
	}
	raiz := func(id string) string {
		for range lista { // con tope: un registro alterado no lo deja dando vueltas
			p := padre[id]
			if _, ok := padre[p]; p == "" || !ok {
				break
			}
			id = p
		}
		return id
	}
	vistas := map[string]MisionStudio{}
	for _, e := range lista {
		if e.Propuesta.Titulo == "" {
			leido, _ := s.leer(e.ID)
			e.Propuesta = leido.Propuesta
		}
		m := s.vista(e)
		m.integrada(principal, s.root)
		m.sustituida(e, guardadas)
		s.detallar(&m, e, runs)
		vistas[e.ID] = m
		r := raiz(e.ID)
		if grupos[r] == nil {
			orden = append(orden, r)
		}
		grupos[r] = append(grupos[r], e)
	}
	for _, r := range orden {
		g := grupos[r]
		slices.SortStableFunc(g, func(a, b EstadoEncargo) int { return vistas[a.ID].Creada.Compare(vistas[b.ID].Creada) })
		// Manda la última que sigue viva o dio resultado: si se canceló la nueva, vuelve la anterior.
		i := len(g) - 1
		for i > 0 && !g[i].cuenta() {
			i--
		}
		if !g[i].cuenta() {
			i = len(g) - 1
		}
		m := vistas[g[i].ID]
		c := tarjetaTabla(m, g[i], mapa)
		c.raiz, c.Versiones = r, versiones(g, vistas, g[i].ID)
		if c.Columna == ColIntegrada {
			m.cambios(s.root)
			t.Evolucion = append(t.Evolucion, HitoProducto{ID: c.ID, Titulo: c.Titulo, ParaQue: c.ParaQue, Entregado: c.Cierre, Commit: m.Commit,
				Cambio: cmp.Or(m.Cambios, Desconocido), Funcion: c.Funcion, Componentes: c.Componentes})
		}
		t.Tarjetas = append(t.Tarjetas, c)
	}
	t.cerrar(raiz)
	return t, nil
}

func tarjetaTabla(m MisionStudio, e EstadoEncargo, mapa *arquitectura.Mapa) TarjetaTabla {
	p := e.Propuesta
	c := TarjetaTabla{ID: m.ID, Titulo: m.Titulo, ParaQue: m.ParaQue, Prioridad: nivelPrioridad(m.Prioridad), PrioridadDada: p.Prioridad != "" || m.Prioridad != "normal",
		Columna: columna(m, e.Etapa), Estado: m.Estado, TeToca: m.TuTurno, Espera: cmp.Or(m.Causa, m.Bloqueo), Funcion: cmp.Or(p.Funcion, Desconocido), Componentes: componentesDe(m.Toca, mapa),
		Plan: p.Plan, Motivo: p.Motivo, DependeDe: []EnlaceTablero{}, Bloquea: []EnlaceTablero{}, Creada: hora(m.Creada), Cierre: hora(m.Cierre), raiz: m.ID, puesto: e.Puesto, previas: p.Despues,
		Versiones: []VersionTarjeta{{N: 1, ID: m.ID, Creada: hora(m.Creada), Estado: m.Estado, Cambios: []string{}, Vigente: true}}}
	if e.Puesto > 0 {
		c.Puesto = fmt.Sprint(e.Puesto)
	}
	if p.Plan != "" {
		c.Orden = fmt.Sprintf("%d de %d", p.Orden, p.Total)
	}
	if p.Fuente != nil {
		c.Fuente = p.Fuente.URL
	}
	return c
}

// versiones da la última primero, con lo que cambió en cada una.
func versiones(g []EstadoEncargo, vistas map[string]MisionStudio, vigente string) []VersionTarjeta {
	out := []VersionTarjeta{}
	for i, e := range g {
		m := vistas[e.ID]
		v := VersionTarjeta{N: i + 1, ID: e.ID, Creada: hora(m.Creada), Estado: m.Estado, Motivo: cmp.Or(m.Causa, m.Bloqueo), Cambios: []string{}, Vigente: e.ID == vigente}
		if i > 0 {
			v.Cambios = queCambio(g[i-1].Propuesta, e.Propuesta)
		}
		out = append(out, v)
	}
	slices.Reverse(out)
	return out
}

func queCambio(a, b propuestaEncargo) []string {
	out := []string{}
	mira := func(nombre string, igual bool) {
		if !igual {
			out = append(out, nombre)
		}
	}
	mira("el título", mismoTexto(a.Titulo, b.Titulo))
	mira("para qué sirve", mismoTexto(a.ParaQue, b.ParaQue))
	mira("qué hay que hacer", mismoTexto(a.Instrucciones, b.Instrucciones))
	mira("las reglas", slices.Equal(a.Reglas, b.Reglas))
	mira("qué toca", slices.Equal(a.Toca, b.Toca))
	mira("qué no toca", slices.Equal(a.NoToca, b.NoToca))
	mira("cuándo termina", mismoTexto(a.Fin, b.Fin))
	mira("cómo se comprueba", slices.Equal(a.Comando, b.Comando) && a.Clase == b.Clase)
	mira("el código de partida", a.Base == b.Base)
	return out
}

// cerrar enlaza dependencias, ordena, cuenta y numera la evolución.
func (t *Tablero) cerrar(raiz func(string) string) {
	donde := map[string]int{}
	for i, c := range t.Tarjetas {
		donde[c.raiz] = i
		t.Cuenta[c.Columna]++
	}
	enlace := func(c TarjetaTabla) EnlaceTablero { return EnlaceTablero{c.ID, c.Titulo, c.Columna} }
	for i := range t.Tarjetas {
		c := &t.Tarjetas[i]
		for _, d := range c.previas {
			j, ok := donde[raiz(d.ID)]
			if !ok {
				c.DependeDe = append(c.DependeDe, EnlaceTablero{d.ID, d.Titulo, ColDesconocida})
				continue
			}
			c.DependeDe = append(c.DependeDe, enlace(t.Tarjetas[j]))
			if c.Columna != ColIntegrada && c.Columna != ColCerrada && t.Tarjetas[j].Columna != ColIntegrada {
				t.Tarjetas[j].Bloquea = append(t.Tarjetas[j].Bloquea, enlace(*c))
			}
		}
	}
	momento := func(c TarjetaTabla) time.Time {
		if c.Creada == nil {
			return time.Time{}
		}
		return *c.Creada
	}
	slices.SortStableFunc(t.Tarjetas, func(a, b TarjetaTabla) int {
		return cmp.Or(slices.Index(ColumnasTablero, a.Columna)-slices.Index(ColumnasTablero, b.Columna), a.puesto-b.puesto,
			strings.Compare(a.Prioridad, b.Prioridad), momento(a).Compare(momento(b)))
	})
	slices.SortStableFunc(t.Evolucion, func(a, b HitoProducto) int {
		x, y := time.Time{}, time.Time{}
		if a.Entregado != nil {
			x = *a.Entregado
		}
		if b.Entregado != nil {
			y = *b.Entregado
		}
		return x.Compare(y)
	})
	for i := range t.Evolucion {
		h := &t.Evolucion[i]
		h.N, h.Antes = i+1, "Es el primer cambio integrado con Cthulhu"
		if i > 0 {
			h.Antes = fmt.Sprintf("Antes había %d integrados. El anterior: %s", i, t.Evolucion[i-1].Titulo)
		}
	}
	slices.Reverse(t.Evolucion)
}
