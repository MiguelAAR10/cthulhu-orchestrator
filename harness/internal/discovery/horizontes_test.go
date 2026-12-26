package discovery

import (
	"strings"
	"testing"

	"orq/internal/mapa"
)

// Prueba metamórfica: añadir una idea de futuro que no tiene que ver no cambia ni el alcance ni la
// capacidad del borrador, en ningún orden. Lo que se investiga para después no desvía lo de ahora.
func TestUnaIdeaFuturaNoDesviaElBorrador(t *testing.T) {
	m := mapa.Mapa{
		Componentes: []mapa.Componente{{ID: "catalogo", Nombre: "Catálogo"}, {ID: "cobros", Nombre: "Cobros"}},
		Funciones: []mapa.Funcion{
			{ID: "filtrar-catalogo", Nombre: "Filtrar el catálogo", Componentes: []string{"catalogo"}},
			{ID: "aceptar-pagos", Nombre: "Aceptar pagos", Componentes: []string{"cobros"}},
		},
	}
	h := strings.Repeat("d", 64)
	ahora := Afirmacion{ID: h[:8] + "-1", Original: h, Texto: "Corregir el filtro del catálogo", Clase: "dicho", Horizonte: "ahora", Atribucion: Respaldado,
		Relaciones: []Relacion{{Tipo: "implementa", A: "filtrar-catalogo"}}}
	futura := Afirmacion{ID: h[:8] + "-2", Original: h, Texto: "Algún día aceptar pagos", Clase: "hipotesis", Horizonte: "futuro", Atribucion: Respaldado,
		Relaciones: []Relacion{{Tipo: "implementa", A: "aceptar-pagos"}}}
	borrador := func(as ...Afirmacion) (Borrador, Resumen) {
		t.Helper()
		e := Entrada{Mapa: m, Adoptado: true, Version: 1, Originales: []Original{{Huella: h, Tipo: "reunion", Nombre: "reunion.md"}},
			Extracciones: []Extraccion{{Original: h, Afirmaciones: as}}, Intactos: map[string]bool{h: true}}
		r, err := Construir(e).Resumir(h)
		if err != nil {
			t.Fatal(err)
		}
		return r.BorradorDe(), r
	}
	base, _ := borrador(ahora)
	if base.Funcion != "filtrar-catalogo" {
		t.Fatalf("sin la idea futura: %+v", base)
	}
	for _, orden := range [][]Afirmacion{{ahora, futura}, {futura, ahora}} {
		b, r := borrador(orden...)
		if b.Funcion != base.Funcion || strings.Join(b.Afirmaciones, ",") != strings.Join(base.Afirmaciones, ",") {
			t.Errorf("la idea futura desvió el borrador: %+v (base %+v)", b, base)
		}
		if strings.Contains(r.Recomendacion, "Aceptar pagos") {
			t.Errorf("la recomendación para ahora nombra lo de futuro: %s", r.Recomendacion)
		}
		// El conocimiento sí lo guarda todo: el impacto completo sigue viendo los pagos.
		if !strings.Contains(strings.Join(nombres(r.Afecta.Capacidades), ","), "Aceptar pagos") {
			t.Errorf("el impacto de conocimiento perdió lo de futuro: %+v", r.Afecta)
		}
	}
}
