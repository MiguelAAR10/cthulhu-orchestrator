// Package codigo indexa un módulo Go y responde preguntas sobre él desde la pregunta, no desde un
// tope: quién llama a una función, a quién llama, qué pruebas la alcanzan y el subgrafo mínimo que
// une unas semillas. Lee el código con go/parser y go/types (solo biblioteca estándar) y pide a
// `go list` dónde están los paquetes y los datos de exportación de las dependencias.
//
// Dos recorridos: el directo sigue solo llamadas resueltas por go/types; el posible sigue además
// referencias (funciones guardadas como valor, literales que no se ven invocar) y marca lo que
// solo él alcanza. Las llamadas por interfaz y la reflexión no se siguen: se cuentan como «sin
// resolver». Si go/types o go list fallan, el índice queda parcial y las respuestas lo dicen.
package codigo

import (
	"context"
	"sort"
	"strconv"
	"strings"
)

// TipoArista distingue cómo se llega de una función a otra.
type TipoArista string

const (
	// Llamada es una llamada directa resuelta por go/types.
	Llamada TipoArista = "llamada"
	// Referencia es una función nombrada sin llamarla: se guarda como valor y se llama después.
	Referencia TipoArista = "referencia"
	// PorInterfaz es una llamada por interfaz que este método podría atender. No se sigue.
	PorInterfaz TipoArista = "interfaz"
)

// Funcion es un nodo del grafo.
type Funcion struct {
	ID      string `json:"id"` // ruta.Func o ruta.Tipo.Metodo
	Paquete string `json:"paquete"`
	Nombre  string `json:"nombre"` // Func o Tipo.Metodo
	Archivo string `json:"archivo"`
	Linea   int    `json:"linea"`
	Prueba  bool   `json:"prueba,omitempty"`
}

// Corto es el nombre legible: último tramo del paquete y nombre.
func (f Funcion) Corto() string {
	p := f.Paquete
	if i := strings.LastIndex(p, "/"); i >= 0 {
		p = p[i+1:]
	}
	return p + "." + f.Nombre
}

// Arista va de quien llama (De) a lo llamado (A).
type Arista struct {
	De      string     `json:"de"`
	A       string     `json:"a"`
	Tipo    TipoArista `json:"tipo"`
	Archivo string     `json:"archivo"`
	Linea   int        `json:"linea"`
}

// SinResolver cuenta las llamadas que el índice no puede seguir.
type SinResolver struct {
	Interfaz  int `json:"interfaz"`
	Valor     int `json:"valor"`
	Reflexion int `json:"reflexion"`
}

// Total suma las tres.
func (s SinResolver) Total() int { return s.Interfaz + s.Valor + s.Reflexion }

func (s *SinResolver) sumar(o SinResolver) {
	s.Interfaz += o.Interfaz
	s.Valor += o.Valor
	s.Reflexion += o.Reflexion
}

// Indice es el grafo de llamadas de un módulo.
type Indice struct {
	Modulo       string
	ErroresTipos int // errores de go/types tolerados al indexar
	Errores      int // todos: tipos, sintaxis, paquetes que go list no encuentra, rutas rechazadas
	avisos       []string
	aristas      int
	sitios       map[[3]string]map[[2]string]bool // arista → sitios (archivo, línea) distintos
	funciones    map[string]Funcion
	salen        map[string][]Arista
	entran       map[string][]Arista
	vistas       map[[3]string]bool
	sinResolver  map[string]SinResolver
}

func nuevoIndice(mod string) *Indice {
	return &Indice{Modulo: mod, funciones: map[string]Funcion{}, salen: map[string][]Arista{},
		entran: map[string][]Arista{}, vistas: map[[3]string]bool{}, sinResolver: map[string]SinResolver{},
		sitios: map[[3]string]map[[2]string]bool{}}
}

// Indexar lee el módulo cuya raíz (la carpeta con go.mod) es dir.
func Indexar(ctx context.Context, dir string) (*Indice, error) { return cargar(ctx, dir) }

func (x *Indice) agregarFuncion(f Funcion) {
	if _, ok := x.funciones[f.ID]; !ok {
		x.funciones[f.ID] = f
	}
}

func (x *Indice) agregarArista(a Arista) {
	if a.De == a.A && a.Tipo != Llamada {
		return
	}
	k := [3]string{a.De, a.A, string(a.Tipo)}
	if a.Tipo != Llamada {
		if x.sitios[k] == nil {
			x.sitios[k] = map[[2]string]bool{}
		}
		x.sitios[k][[2]string{a.Archivo, strconv.Itoa(a.Linea)}] = true
	}
	if x.vistas[k] {
		return
	}
	x.vistas[k] = true
	x.aristas++
	x.salen[a.De] = append(x.salen[a.De], a)
	x.entran[a.A] = append(x.entran[a.A], a)
}

// anotarError cuenta un error del índice y guarda los primeros para mostrarlos.
func (x *Indice) anotarError(msg string) {
	x.Errores++
	if len(x.avisos) < 10 {
		x.avisos = append(x.avisos, msg)
	}
}

// veces da en cuántos sitios distintos aparece la arista (interfaz y referencia).
func (x *Indice) veces(a Arista) int {
	if n := len(x.sitios[[3]string{a.De, a.A, string(a.Tipo)}]); n > 0 {
		return n
	}
	return 1
}

func (x *Indice) anotarSinResolver(de, tipo string) {
	s := x.sinResolver[de]
	switch tipo {
	case "interfaz":
		s.Interfaz++
	case "valor":
		s.Valor++
	case "reflexion":
		s.Reflexion++
	}
	x.sinResolver[de] = s
}

// cerrar ordena las aristas para que todo recorrido sea determinista.
func (x *Indice) cerrar() {
	orden := func(as []Arista, clave func(Arista) string) {
		sort.Slice(as, func(i, j int) bool {
			if clave(as[i]) != clave(as[j]) {
				return clave(as[i]) < clave(as[j])
			}
			return as[i].Tipo < as[j].Tipo
		})
	}
	for _, as := range x.salen {
		orden(as, func(a Arista) string { return a.A })
	}
	for _, as := range x.entran {
		orden(as, func(a Arista) string { return a.De })
	}
	x.vistas = nil
}

// Resumen da el tamaño del índice.
type Resumen struct {
	Funciones   int         `json:"funciones"`
	Pruebas     int         `json:"pruebas"`
	Llamadas    int         `json:"llamadas"`
	Referencias int         `json:"referencias"`
	SinResolver SinResolver `json:"sin_resolver"`
	// Errores > 0: el índice está incompleto y una respuesta vacía no prueba nada.
	ErroresTipos int      `json:"errores_tipos"`
	Errores      int      `json:"errores"`
	Avisos       []string `json:"avisos,omitempty"`
	Parcial      bool     `json:"parcial"`
}

// Resumen cuenta funciones, aristas y lo que quedó sin resolver en todo el módulo.
func (x *Indice) Resumen() Resumen {
	r := Resumen{Funciones: len(x.funciones), ErroresTipos: x.ErroresTipos, Errores: x.Errores,
		Avisos: x.avisos, Parcial: x.Errores > 0}
	for _, f := range x.funciones {
		if f.Prueba {
			r.Pruebas++
		}
	}
	for _, as := range x.salen {
		for _, a := range as {
			switch a.Tipo {
			case Llamada:
				r.Llamadas++
			case Referencia:
				r.Referencias++
			}
		}
	}
	for _, s := range x.sinResolver {
		r.SinResolver.sumar(s)
	}
	return r
}

// Funcion devuelve el nodo con ese id.
func (x *Indice) Funcion(id string) (Funcion, bool) {
	f, ok := x.funciones[id]
	return f, ok
}

// Buscar resuelve un nombre escrito por una persona, de lo más exacto a lo menos: el id completo,
// el nombre corto (paquete.Func, paquete.Tipo.Metodo), Tipo.Metodo o Func, y solo Metodo. Devuelve
// los del primer nivel que encuentre, ordenados; más de uno es ambiguo y hay que precisar.
func (x *Indice) Buscar(nombre string) []string {
	niveles := [4][]string{}
	for id, f := range x.funciones {
		_, metodo, _ := strings.Cut(f.Nombre, ".")
		switch {
		case id == nombre:
			niveles[0] = append(niveles[0], id)
		case f.Corto() == nombre:
			niveles[1] = append(niveles[1], id)
		case f.Nombre == nombre:
			niveles[2] = append(niveles[2], id)
		case metodo == nombre:
			niveles[3] = append(niveles[3], id)
		}
	}
	for _, n := range niveles {
		if len(n) > 0 {
			sort.Strings(n)
			return n
		}
	}
	return nil
}
