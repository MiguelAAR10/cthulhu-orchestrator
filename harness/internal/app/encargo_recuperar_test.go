package app

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"orq/internal/diario"
)

// El motor hace el commit del constructor y se corta antes de anotar el fin. Al retomar no se
// vuelve a contratar al constructor: se anota el fin con ese commit y el relevo lo cuenta,
// también si hay un segundo corte.
func TestRecuperarNoRepiteElCommitHecho(t *testing.T) {
	for _, segundo := range []bool{false, true} {
		t.Run(map[bool]string{false: "un corte", true: "dos cortes"}[segundo], func(t *testing.T) {
			s, e := encargoPrueba(t, "")
			aprobarPrueba(t, s, e)
			e, err := s.leer(e.ID)
			if err != nil {
				t.Fatal(err)
			}
			if err = s.paso(&e); err != nil || e.Etapa != "construir" {
				t.Fatalf("%v %s", err, e.Etapa)
			}
			if err = e.anotar(diario.Evento{Paso: "inicio", Ruta: filepath.Join(e.dir, "01-construir.log")}); err != nil {
				t.Fatal(err)
			}
			if err = os.WriteFile(filepath.Join(e.Carpeta, "dato"), []byte("uno\n"), 0600); err != nil {
				t.Fatal(err)
			}
			sha, err := e.commit(context.Background())
			if err != nil {
				t.Fatal(err)
			}
			// Aquí se corta el motor: el commit está, el fin no.
			if segundo {
				if err = s.retomar(e.ID, porMotor); err != nil {
					t.Fatal(err)
				}
				if e, err = s.leer(e.ID); err != nil || e.Etapa != "comprobar" {
					t.Fatalf("%v %s", err, e.Etapa)
				}
				if err = e.anotar(diario.Evento{Paso: "inicio"}); err != nil {
					t.Fatal(err)
				}
			}
			r, err := s.Relevo(e.ID)
			if hecho := strings.Join(r.Hecho, "\n"); segundo && (err != nil || !strings.Contains(hecho, sha[:12]) || !strings.Contains(hecho, "sin relanzar")) {
				t.Fatalf("el relevo no cuenta el avance recuperado: %v %q", err, hecho)
			}
			if err = s.Ejecutar(e.ID); err != nil {
				t.Fatal(err)
			}
			fin, err := s.Ver(e.ID)
			if err != nil || fin.Resultado != "entregado" || fin.Commit != sha || len(fin.Apartado) != 0 {
				t.Fatalf("%v %s %s, esperaba %s, apartado %q", err, fin.Resultado, fin.Commit, sha, fin.Apartado)
			}
			if r, err = s.Relevo(e.ID); err != nil || !strings.Contains(strings.Join(r.Hecho, "\n"), sha[:12]) {
				t.Fatalf("el relevo no cuenta el avance recuperado: %v %q", err, r.Hecho)
			}
			trazaEncargo(t, "lanzar comprobar revisar")
		})
	}
}
