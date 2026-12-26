package cli

import (
	"strings"
	"testing"

	"orq/internal/discovery"
	"orq/internal/mapa"
)

// Una afirmación respaldada que choca con el código no se rechaza por su cita: se nombra el código.
func TestMotivoDisputaNombraElCodigo(t *testing.T) {
	m := mapa.Mapa{Componentes: []mapa.Componente{{ID: "catalogo", Nombre: "Catálogo"}},
		Funciones: []mapa.Funcion{{ID: "filtrar", Nombre: "Filtrar", Componentes: []string{"catalogo"}, Codigo: []string{"c.go:3"}, Pruebas: []string{"c_test.go:7"}}}}
	h := strings.Repeat("5", 64)
	a := discovery.Afirmacion{ID: h[:8] + "-a", Original: h, Texto: "El filtro está incompleto", Clase: "dicho", Naturaleza: "hecho", Horizonte: "ahora",
		Atribucion: discovery.Respaldado, Relaciones: []discovery.Relacion{{Tipo: "implementa", A: "filtrar"}}}
	e := discovery.Entrada{Mapa: m, Adoptado: true, Version: 1, Originales: []discovery.Original{{Huella: h}}, Intactos: map[string]bool{h: true},
		Extracciones: []discovery.Extraccion{{Original: h, Afirmaciones: []discovery.Afirmacion{a}}},
		Citas:        map[string]mapa.Cita{"c.go:3": {Estado: mapa.CitaVigente}, "c_test.go:7": {Estado: mapa.CitaVigente, Prueba: true, Texto: "func TestFiltrar(t *testing.T) {"}}}
	ix := discovery.Construir(e)
	err := motivoDisputa(ix, ix.Afirmaciones[0])
	if err == nil || strings.Contains(err.Error(), "su cita") || !strings.Contains(err.Error(), "Choca con filtrar") {
		t.Fatalf("motivo equivocado: %v", err)
	}
}
