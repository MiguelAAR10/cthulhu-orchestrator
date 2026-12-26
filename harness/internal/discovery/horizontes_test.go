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

// Contaminación indirecta: una idea de futuro que depende de la función de ahora e implementa otra
// no abre un camino desde lo de ahora hasta esa otra. Y una disputa de futuro no tapa la
// recomendación de lo que es para ahora.
func TestUnaIdeaFuturaNoDesviaNiPorCaminoIndirecto(t *testing.T) {
	m := mapa.Mapa{
		Componentes: []mapa.Componente{{ID: "catalogo", Nombre: "Catálogo"}, {ID: "cobros", Nombre: "Cobros"}},
		Reglas:      []mapa.Regla{{ID: "pago-con-tarjeta", Texto: "Solo tarjeta", Componente: "cobros"}},
		Funciones: []mapa.Funcion{
			{ID: "filtrar-catalogo", Nombre: "Filtrar el catálogo", Componentes: []string{"catalogo"}},
			{ID: "aceptar-pagos", Nombre: "Aceptar pagos", Componentes: []string{"cobros"}},
		},
	}
	h := strings.Repeat("6", 64)
	ahora := Afirmacion{ID: h[:12] + "-1", Original: h, Texto: "Corregir el filtro del catálogo", Clase: "dicho", Horizonte: "ahora", Atribucion: Respaldado,
		Relaciones: []Relacion{{Tipo: "implementa", A: "filtrar-catalogo"}}}
	puente := Afirmacion{ID: h[:12] + "-2", Original: h, Texto: "Algún día, pagos desde el catálogo filtrado", Clase: "dicho", Horizonte: "futuro", Atribucion: Respaldado,
		Relaciones: []Relacion{{Tipo: "depende_de", A: "filtrar-catalogo"}, {Tipo: "implementa", A: "aceptar-pagos"}}}
	disputa := Afirmacion{ID: h[:12] + "-3", Original: h, Texto: "Algún día aceptar efectivo", Clase: "dicho", Horizonte: "futuro", Atribucion: Respaldado,
		Relaciones: []Relacion{{Tipo: "contradice", A: "pago-con-tarjeta"}}}
	e := Entrada{Mapa: m, Adoptado: true, Version: 1, Originales: []Original{{Huella: h, Tipo: "reunion", Nombre: "r.md"}},
		Extracciones: []Extraccion{{Original: h, Afirmaciones: []Afirmacion{ahora, puente, disputa}}}, Intactos: map[string]bool{h: true}}
	r, err := Construir(e).Resumir(h)
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range r.Ejecucion.Capacidades {
		if c.ID == "aceptar-pagos" {
			t.Errorf("el impacto de ejecución llegó a lo de futuro por un camino indirecto: %+v", r.Ejecucion.Capacidades)
		}
	}
	if b := r.BorradorDe(); b.Funcion != "filtrar-catalogo" {
		t.Errorf("borrador desviado: %+v", b)
	}
	if !strings.Contains(r.Recomendacion, "Filtrar el catálogo") {
		t.Errorf("una disputa de futuro tapó la recomendación para ahora: %s", r.Recomendacion)
	}
	if len(r.Contradice) != 1 {
		t.Errorf("el conocimiento debe seguir mostrando la disputa de futuro: %+v", r.Contradice)
	}
}
