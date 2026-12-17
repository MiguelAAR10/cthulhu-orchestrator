package diario

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func TestDiarioEstrictoConservaFilasYBloqueaEscritura(t *testing.T) {
	path := Ruta(filepath.Join(t.TempDir(), ".orq"))
	if _, err := LeerEstricto(path); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("diario ausente: %v", err)
	}
	if _, err := os.Stat(filepath.Dir(path)); !errors.Is(err, os.ErrNotExist) {
		t.Fatal("leer creó una carpeta")
	}
	if err := AnotarSi(path, func(events []Evento) (*Evento, error) {
		if len(events) != 0 {
			t.Fatal(events)
		}
		return &Evento{Tipo: "fase", Paso: "inicio"}, nil
	}); err != nil {
		t.Fatal(err)
	}

	f, err := os.OpenFile(path, os.O_APPEND|os.O_WRONLY, 0600)
	if err != nil {
		t.Fatal(err)
	}
	_, err = f.WriteString("{\"tipo\":\"relevo\",\"op\":\"x\",\"paso\":\"desconocido\",\"datos\":{\"v\":1}}\n{\"tipo\":\"fase\",\"paso\":\"fin\"}\n{\"tipo\":\"fase\",\"paso\":\"cortado\"}")
	if closeErr := f.Close(); err != nil || closeErr != nil {
		t.Fatal(err, closeErr)
	}
	before, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	rows, err := LeerEstricto(path)
	if err == nil || len(rows) != 2 || rows[0].Paso != "inicio" || rows[1].Paso != "fin" {
		t.Fatal(rows, err)
	}
	if err := AnotarSi(path, func([]Evento) (*Evento, error) {
		t.Fatal("el candado entregó un diario dañado para escribir")
		return nil, nil
	}); err == nil {
		t.Fatal("escritura aceptada")
	}
	if after, err := os.ReadFile(path); err != nil || string(after) != string(before) {
		t.Fatal("se cambiaron los bytes originales", err)
	}
}
