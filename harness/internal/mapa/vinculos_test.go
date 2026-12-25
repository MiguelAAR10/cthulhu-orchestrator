package mapa

import (
	"os/exec"
	"slices"
	"testing"
)

// Una misión entregada que declara su función se propone por ID estable, y no cuenta en el avance
// (las misiones de la función) hasta que el responsable lo adopta.
func TestElVinculoMisionFuncionSeProponeYNoCuentaSinAdopcion(t *testing.T) {
	t.Setenv("ORQ_STATE", t.TempDir())
	raiz := t.TempDir()
	if b, err := exec.Command("git", "-C", raiz, "init", "-q").CombinedOutput(); err != nil {
		t.Fatal(err, string(b))
	}
	m := Mapa{Funciones: []Funcion{{ID: "subir", Nombre: "Subir reuniones"}, {ID: "otra", Nombre: "Otra", Misiones: []string{"000000000001"}}}}
	const mision = "0123456789ab"
	declaradas := []Declarada{{mision, "subir reuniones"}, {"00000000000f", "No es de este mapa"}}

	vigentes, err := Vinculos(raiz)
	if err != nil || len(vigentes) != 0 {
		t.Fatal(err, vigentes)
	}
	enlazado, propuestos := Enlazar(m, declaradas, vigentes)
	if len(propuestos) != 1 || propuestos[0].Mision != mision || propuestos[0].Funcion != "subir" || propuestos[0].Estado != Propuesto {
		t.Fatalf("%+v", propuestos)
	}
	if len(enlazado.Funciones[0].Misiones) != 0 {
		t.Fatal("un vínculo propuesto ya cuenta:", enlazado.Funciones[0].Misiones)
	}

	if err := AdoptarVinculo(raiz, mision, "subir"); err != nil {
		t.Fatal(err)
	}
	if AdoptarVinculo(raiz, mision, "subir") == nil {
		t.Fatal("adoptó dos veces el mismo vínculo")
	}
	vigentes, _ = Vinculos(raiz)
	enlazado, propuestos = Enlazar(m, declaradas, vigentes)
	if len(propuestos) != 0 || !slices.Equal(enlazado.Funciones[0].Misiones, []string{mision}) || len(m.Funciones[0].Misiones) != 0 {
		t.Fatalf("%+v %+v", propuestos, enlazado.Funciones)
	}
}
