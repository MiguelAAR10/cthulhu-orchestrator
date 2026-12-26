package discovery

import (
	"strings"
	"testing"

	"orq/internal/mapa"
)

// Del código a la afirmación: el estado en código de una afirmación sale de las citas del mapa,
// releídas en el commit actual. Si se retira o cambia la prueba, pierde su verde y sigue en el
// Brain con su historial. Si el original dice «incompleto» de algo que tiene código y prueba, queda
// en disputa con las dos fuentes.
func TestLaAfirmacionPierdeSuVerdeCuandoCambiaElCodigo(t *testing.T) {
	m := mapa.Mapa{
		Componentes: []mapa.Componente{{ID: "catalogo", Nombre: "Catálogo"}},
		Funciones: []mapa.Funcion{
			{ID: "filtrar", Nombre: "Filtrar el catálogo", Componentes: []string{"catalogo"}, Codigo: []string{"catalogo.go:3"}, Pruebas: []string{"catalogo_test.go:7"}},
			{ID: "pagar", Nombre: "Pagar", Componentes: []string{"catalogo"}},
		},
	}
	h := strings.Repeat("3", 64)
	filtra := Afirmacion{ID: h[:8] + "-a", Original: h, Texto: "El catálogo se puede filtrar", Clase: "dicho", Naturaleza: "hecho", Horizonte: "ahora",
		Relaciones: []Relacion{{Tipo: "implementa", A: "filtrar"}}}
	incompleto := Afirmacion{ID: h[:8] + "-b", Original: h, Texto: "El filtro del catálogo está incompleto", Clase: "dicho", Naturaleza: "hecho", Horizonte: "ahora",
		Relaciones: []Relacion{{Tipo: "implementa", A: "filtrar"}}}
	paga := Afirmacion{ID: h[:8] + "-c", Original: h, Texto: "Ya se puede pagar", Clase: "dicho", Naturaleza: "hecho", Horizonte: "ahora",
		Relaciones: []Relacion{{Tipo: "implementa", A: "pagar"}}}
	componente := Afirmacion{ID: h[:8] + "-d", Original: h, Texto: "El catálogo existe", Clase: "dicho", Naturaleza: "hecho", Horizonte: "ahora",
		Relaciones: []Relacion{{Tipo: "implementa", A: "catalogo"}}}
	citas := map[string]mapa.Cita{
		"catalogo.go:3":      {Ruta: "catalogo.go", Linea: 3, Estado: mapa.CitaVigente},
		"catalogo_test.go:7": {Ruta: "catalogo_test.go", Linea: 7, Estado: mapa.CitaVigente, Prueba: true, Texto: "func TestFiltrar(t *testing.T) {"},
	}
	e := Entrada{Mapa: m, Adoptado: true, Version: 1, Citas: citas, Originales: []Original{{Huella: h, Tipo: "research"}},
		Extracciones: []Extraccion{{Original: h, Afirmaciones: []Afirmacion{filtra, incompleto, paga, componente}}}, Intactos: map[string]bool{h: true}}
	vistas := func() map[string]Vista {
		ix := Construir(e)
		out := map[string]Vista{}
		for _, v := range ix.Afirmaciones {
			out[v.Texto] = v
		}
		return out
	}
	v := vistas()
	if c := v[filtra.Texto].Codigo; c.Estado != CodigoProbado || !strings.Contains(strings.Join(c.Evidencia, " "), "catalogo_test.go:7") {
		t.Fatalf("con código y prueba vigentes debería estar probado: %+v", c)
	}
	// Un componente es la suma de sus partes: con una función sin código, no está probado.
	if c := v[componente.Texto].Codigo; c.Estado != CodigoParcial {
		t.Errorf("un componente con una parte sin código debería quedar parcial: %+v", c)
	}
	if v[paga.Texto].Codigo.Estado != SinCodigo || v[paga.Texto].Estado != EnDisputa {
		t.Errorf("un hecho sin código detrás debería quedar en disputa: %+v", v[paga.Texto])
	}
	if v[incompleto.Texto].Estado != EnDisputa {
		t.Errorf("«incompleto» frente a código probado debería quedar en disputa: %+v", v[incompleto.Texto])
	}
	// Depender de una función probada no hace verde a quien depende: no la implementa.
	dep := Afirmacion{ID: h[:8] + "-e", Original: h, Texto: "Los informes usan el filtro", Clase: "dicho", Naturaleza: "hecho", Horizonte: "ahora",
		Relaciones: []Relacion{{Tipo: "depende_de", A: "filtrar"}}}
	e.Extracciones[0].Afirmaciones = append(e.Extracciones[0].Afirmaciones, dep)
	if c := vistas()[dep.Texto].Codigo; c.Estado == CodigoProbado {
		t.Errorf("depende_de heredó el verde: %+v", c)
	}
	// Una «prueba» que es un comentario no es una prueba.
	citas["catalogo_test.go:7"] = mapa.Cita{Ruta: "catalogo_test.go", Linea: 7, Estado: mapa.CitaVigente, Prueba: true, Texto: "// aquí irá la prueba del filtro"}
	if c := vistas()[filtra.Texto].Codigo; c.Estado == CodigoProbado {
		t.Errorf("un comentario contó como prueba: %+v", c)
	}
	citas["catalogo_test.go:7"] = mapa.Cita{Ruta: "catalogo_test.go", Linea: 7, Estado: mapa.CitaVigente, Prueba: true, Texto: "func TestFiltrar(t *testing.T) {"}
	// Se retira la prueba: la afirmación pierde su verde, pero sigue en el Brain con su cita.
	citas["catalogo_test.go:7"] = mapa.Cita{Ruta: "catalogo_test.go", Linea: 7, Estado: mapa.CitaCambio, Prueba: true}
	v = vistas()
	if c := v[filtra.Texto].Codigo; c.Estado != CodigoCambio || v[filtra.Texto].Cita != filtra.Cita {
		t.Fatalf("al cambiar la prueba debería perder el verde y conservar su historial: %+v", v[filtra.Texto])
	}
}

// «contradice» contra una función o un componente se evalúa con su código: si lo que se contradice
// tiene código, queda en disputa con las dos fuentes; si no tiene, no hay nada contra qué chocar.
func TestContradecirUnaFuncionConCodigoQuedaEnDisputa(t *testing.T) {
	m := mapa.Mapa{
		Componentes: []mapa.Componente{{ID: "catalogo", Nombre: "Catálogo"}},
		Funciones: []mapa.Funcion{
			{ID: "filtrar", Nombre: "Filtrar", Componentes: []string{"catalogo"}, Codigo: []string{"c.go:3"}},
			{ID: "pagar", Nombre: "Pagar", Componentes: []string{"catalogo"}},
		},
	}
	h := strings.Repeat("7", 64)
	contraFiltrar := Afirmacion{ID: h[:12] + "-a", Original: h, Texto: "El catálogo no se puede filtrar", Horizonte: "ahora", Relaciones: []Relacion{{Tipo: "contradice", A: "filtrar"}}}
	contraPagar := Afirmacion{ID: h[:12] + "-b", Original: h, Texto: "No se puede pagar", Horizonte: "ahora", Relaciones: []Relacion{{Tipo: "contradice", A: "pagar"}}}
	e := Entrada{Mapa: m, Adoptado: true, Version: 1, Originales: []Original{{Huella: h}}, Intactos: map[string]bool{h: true},
		Citas:        map[string]mapa.Cita{"c.go:3": {Estado: mapa.CitaVigente}},
		Extracciones: []Extraccion{{Original: h, Afirmaciones: []Afirmacion{contraFiltrar, contraPagar}}}}
	ix := Construir(e)
	if len(ix.Disputas) != 1 || ix.Disputas[0].Afirmacion != contraFiltrar.ID || ix.Disputas[0].Contra != "filtrar" {
		t.Fatalf("disputas: %+v", ix.Disputas)
	}
	for _, v := range ix.Afirmaciones {
		if (v.ID == contraFiltrar.ID) != (v.Estado == EnDisputa) {
			t.Errorf("%s: %s", v.Texto, v.Estado)
		}
	}
}
