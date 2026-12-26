package codigo

import (
	"context"
	"slices"
	"testing"
)

// Sobre este mismo repositorio: quién reconoce un commit recuperable. commitHecho lo llama
// retomar, y a retomar lo llaman Continuar, Retomar y recuperar.
func TestQuienLlamaCommitHechoEnEsteRepo(t *testing.T) {
	if testing.Short() {
		t.Skip("indexa todo el módulo")
	}
	x, err := Indexar(context.Background(), "../..")
	if err != nil {
		t.Fatal(err)
	}
	semillas := x.Buscar("commitHecho")
	if !slices.Equal(semillas, []string{"orq/internal/app.EstadoEncargo.commitHecho"}) {
		t.Fatalf("commitHecho = %v", semillas)
	}
	distancia := map[string]int{}
	for _, a := range x.Llamadores(semillas, 2) {
		distancia[a.ID] = a.Distancia
	}
	for id, d := range map[string]int{
		"orq/internal/app.Encargos.retomar":   1,
		"orq/internal/app.Encargos.Continuar": 2,
		"orq/internal/app.Encargos.Retomar":   2,
		"orq/internal/app.Encargos.recuperar": 2,
	} {
		if distancia[id] != d {
			t.Errorf("%s a distancia %d, quería %d (llamadores: %v)", id, distancia[id], d, distancia)
		}
	}
	if len(x.PruebasQueCubren(semillas)) == 0 {
		t.Error("ninguna prueba llega a commitHecho")
	}
}
