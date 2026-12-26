// Package codigo indexa un módulo Go y responde preguntas sobre él desde la pregunta, no desde un
// tope: quién llama a una función, a quién llama, qué pruebas la alcanzan y el subgrafo mínimo que
// une unas semillas. Lee el código con go/parser y go/types (solo biblioteca estándar) y pide a
// `go list` dónde están los paquetes y los datos de exportación de las dependencias.
//
// Límites declarados: no se siguen las llamadas por interfaz, las funciones guardadas como valor
// ni la reflexión. Se cuentan como «sin resolver» y las respuestas lo dicen.
package codigo

import (
	"context"
	"sort"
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
	funciones    map[string]Funcion
	salen        map[string][]Arista
	entran       map[string][]Arista
	vistas       map[[3]string]bool
	sinResolver  map[string]SinResolver
}

func nuevoIndice(mod string) *Indice {
	return &Indice{Modulo: mod, funciones: map[string]Funcion{}, salen: map[string][]Arista{},
		entran: map[string][]Arista{}, vistas: map[[3]string]bool{}, sinResolver: map[string]SinResolver{}}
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
	if x.vistas[k] {
		return
	}
	x.vistas[k] = true
	x.salen[a.De] = append(x.salen[a.De], a)
	x.entran[a.A] = append(x.entran[a.A], a)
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
}

// Resumen cuenta funciones, aristas y lo que quedó sin resolver en todo el módulo.
func (x *Indice) Resumen() Resumen {
	r := Resumen{Funciones: len(x.funciones)}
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

// Buscar resuelve un nombre escrito por una persona: el id completo, el nombre corto
// (paquete.Func, paquete.Tipo.Metodo), Tipo.Metodo o solo Func/Metodo. Devuelve ids ordenados.
func (x *Indice) Buscar(nombre string) []string {
	var out []string
	for id, f := range x.funciones {
		_, metodo, _ := strings.Cut(f.Nombre, ".")
		if id == nombre || f.Corto() == nombre || f.Nombre == nombre || metodo == nombre {
			out = append(out, id)
		}
	}
	sort.Strings(out)
	return out
}
