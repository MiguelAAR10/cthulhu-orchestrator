package discovery

import (
	"strings"
	"testing"

	"orq/internal/mapa"
)

// Sin respaldo no se ejecuta: una afirmación para ahora cuya cita el juez no sostuvo (insuficiente)
// o no llegó a juzgar (pendiente) no entra en el borrador ni fija su función. Solo entra si el
// responsable la adoptó a sabiendas.
func TestSinRespaldoNoEntraEnElBorrador(t *testing.T) {
	m := mapa.Mapa{Componentes: []mapa.Componente{{ID: "catalogo", Nombre: "Catálogo"}},
		Funciones: []mapa.Funcion{{ID: "filtrar", Nombre: "Filtrar", Componentes: []string{"catalogo"}}}}
	h := strings.Repeat("4", 64)
	for _, atrib := range []string{Insuficiente, Pendiente, ""} {
		a := Afirmacion{ID: h[:8] + "-x", Original: h, Texto: "Corregir el filtro", Cita: Cita{1, 1, "corregir el filtro"}, Clase: "dicho", Naturaleza: "requisito",
			Horizonte: "ahora", Atribucion: atrib, Relaciones: []Relacion{{Tipo: "implementa", A: "filtrar"}}}
		a.Version = VersionDe(a)
		e := Entrada{Mapa: m, Adoptado: true, Version: 1, Originales: []Original{{Huella: h, Tipo: "reunion", Nombre: "r.md"}},
			Extracciones: []Extraccion{{Original: h, Afirmaciones: []Afirmacion{a}}}, Intactos: map[string]bool{h: true}, Adopciones: map[string]string{}}
		r, _ := Construir(e).Resumir(h)
		if b := r.BorradorDe(); len(b.Afirmaciones) != 0 || b.Funcion != "" {
			t.Errorf("%q entró en el borrador sin respaldo: %+v", atrib, b)
		}
		e.Adopciones[a.ID] = ClaveAdopcion(a)
		r, _ = Construir(e).Resumir(h)
		if b := r.BorradorDe(); len(b.Afirmaciones) != 1 || b.Funcion != "filtrar" {
			t.Errorf("%q adoptada por el responsable debería entrar: %+v", atrib, b)
		}
	}
}
