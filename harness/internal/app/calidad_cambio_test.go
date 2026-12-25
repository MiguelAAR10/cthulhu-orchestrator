package app

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// cambioPrueba deja un commit con ese cambio sobre una base con una prueba y un Makefile.
func cambioPrueba(t *testing.T, controles []Control, toca []string, instrucciones string, cambio map[string]string) EstadoEncargo {
	t.Helper()
	dir := t.TempDir()
	poner := func(archivos map[string]string) string {
		for ruta, texto := range archivos {
			ruta = filepath.Join(dir, ruta)
			if texto == "" {
				if err := os.Remove(ruta); err != nil {
					t.Fatal(err)
				}
				continue
			}
			if err := os.MkdirAll(filepath.Dir(ruta), 0700); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(ruta, []byte(texto), 0600); err != nil {
				t.Fatal(err)
			}
		}
		gitPrueba(t, dir, "add", "-A")
		gitPrueba(t, dir, "commit", "--no-gpg-sign", "-qm", "x")
		return strings.TrimSpace(gitPrueba(t, dir, "rev-parse", "HEAD"))
	}
	gitPrueba(t, dir, "init", "-q")
	gitPrueba(t, dir, "config", "user.name", "Prueba")
	gitPrueba(t, dir, "config", "user.email", "prueba@example.org")
	base := poner(map[string]string{"x_test.go": "t.Fatal(1)\n", "Makefile": "test:\n\tgo test ./...\n"})
	e := EstadoEncargo{Carpeta: dir, Propuesta: propuestaEncargo{Base: base, Controles: controles,
		TarjetaEncargo: TarjetaEncargo{Toca: toca, Instrucciones: instrucciones, Comando: []string{"make", "test"}}}}
	e.Commit = poner(cambio)
	return e
}

func TestCambioDebilitadoSinControlesDeclarados(t *testing.T) {
	declarados := []Control{{"lint", []string{"true"}, true}}
	borrar := map[string]string{"x_test.go": ""}
	for _, c := range []struct {
		nombre, instrucciones string
		controles             []Control
		toca                  []string
		cambio                map[string]string
		mal                   string // vacío: se admite
	}{
		{"salta la prueba que toca", "Arregla x_test.go", nil, []string{"x_test.go"}, map[string]string{"x_test.go": "t.Skip(1)\n"}, "t.Skip("},
		{"prueba nueva", "Añade otra prueba", nil, []string{"sub"}, map[string]string{"sub/y_test.go": "t.Fatal(2)\n"}, ""},
		{"prueba nueva que se salta", "Añade otra prueba", nil, []string{"sub"}, map[string]string{"sub/y_test.go": "t.Skip(2)\n"}, "t.Skip("},
		{"borra la que había que arreglar", "Arregla x_test.go", nil, []string{"x_test.go"}, borrar, "se borró la prueba"},
		{"quita algo dentro de ella", "Elimina el duplicado en x_test.go", nil, []string{"x_test.go"}, borrar, "se borró la prueba"},
		{"la tarjeta prohíbe borrarla", "Ordena, pero no borres x_test.go. No hay que borrar x_test.go", nil, []string{"x_test.go"}, borrar, "se borró la prueba"},
		{"borra la que nombra la tarjeta", "Ya no sirve. Borra la prueba x_test.go.", nil, []string{"x_test.go"}, borrar, ""},
		{"la nombra pero no la toca", "Borra x_test.go", nil, []string{"otro"}, borrar, "se borró la prueba"},
		{"Makefile sin nombrarlo", "Cambia x", nil, []string{"x"}, map[string]string{"Makefile": "test:\n\ttrue\n"}, "define o ajusta un control"},
		{"Makefile que la tarjeta nombra", "Añade build", nil, []string{"Makefile"}, map[string]string{"Makefile": "test:\n\tgo test ./...\nbuild:\n\tgo build\n"}, ""},
		{"configuración que no existía", "Crea la web", nil, []string{"web"}, map[string]string{"web/tsconfig.json": "{}\n", "web/package.json": `{"scripts":{"test":"x"}}`}, ""},
		// Con controles declarados no cambia nada.
		{"declarados: Makefile nombrado", "Añade build", declarados, []string{"Makefile"}, map[string]string{"Makefile": "build:\n"}, "define o ajusta un control"},
		{"declarados: prueba nombrada", "Borra x_test.go", declarados, []string{"x_test.go"}, borrar, "se borró la prueba"},
		{"declarados: prueba nueva", "Añade otra", declarados, []string{"sub"}, map[string]string{"sub/y_test.go": "t.Fatal(2)\n"}, ""},
	} {
		t.Run(c.nombre, func(t *testing.T) {
			males, err := cambioPrueba(t, c.controles, c.toca, c.instrucciones, c.cambio).revisarCambio(context.Background())
			if todo := strings.Join(males, "\n"); err != nil || (todo == "") != (c.mal == "") || !strings.Contains(todo, c.mal) {
				t.Fatalf("esperaba %q: %v %q", c.mal, err, todo)
			}
		})
	}
}

// El recorrido entero: la comprobación sale 0 porque la prueba se salta, y aun así no se entrega.
func TestArregloQueSaltaSuPruebaNoSeEntrega(t *testing.T) {
	s, id := misionPrueba(t, "", "arreglo")
	bin := t.TempDir()
	if err := os.WriteFile(filepath.Join(bin, "claude"), []byte("#!/bin/sh\ncat >/dev/null\necho 't.Skip(\"luego\")' >> dato\n"), 0700); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", bin+":"+os.Getenv("PATH"))
	e, _ := s.leer(id)
	aprobarPrueba(t, s, e)
	err := s.Ejecutar(id)
	if fin, _ := s.Ver(id); err == nil || fin.Resultado != "bloqueado" || !strings.Contains(fin.Motivo, "salta una comprobación") {
		t.Fatalf("%v %q %q", err, fin.Resultado, fin.Motivo)
	}
}

// Entregar con una regla que nadie comprobó se permite, pero se dice donde mira el responsable.
func TestEntregadoDiceCuantoQuedaSinComprobar(t *testing.T) {
	const dicho = "Entregado, 1 sin comprobar" // la regla; el «termina cuando» lo respalda su comando
	s, id := misionPrueba(t, "", "arreglo")
	e, _ := s.leer(id)
	aprobarPrueba(t, s, e)
	if e, _ = s.leer(id); e.SinComprobar != 0 || e.AvisoSinComprobar() != "" {
		t.Fatalf("lo dice antes de entregar: %d", e.SinComprobar)
	}
	if err := s.Ejecutar(id); err != nil {
		t.Fatal(err)
	}
	e, err := s.Ver(id)
	if err != nil || e.Resultado != "entregado" || e.SinComprobar != 1 || !strings.Contains(e.AvisoSinComprobar(), dicho) {
		t.Fatalf("encargo ver: %v %q %q", err, e.Resultado, e.AvisoSinComprobar())
	}
	r, err := s.Relevo(id)
	if err != nil || r.SinComprobar != 1 || !strings.Contains(r.Siguiente.Que, "1 sin comprobar") {
		t.Fatalf("mision ver: %v %+v", err, r)
	}
	v := studioDe(t, s, id)
	if v.SinComprobar != 1 || v.Estado != dicho || !v.TuTurno || !strings.Contains(strings.Join(v.Evidencia, "\n"), "dato nunca queda vacío") {
		t.Fatalf("Studio: %+v", v)
	}
	as, err := s.avisos("p")
	if err != nil || len(as) != 1 || !strings.Contains(as[0].Que, dicho) {
		t.Fatalf("aviso: %v %+v", err, as)
	}

	// Con todo respaldado no hay nada que avisar.
	s, limpio := encargoPrueba(t, "")
	aprobarPrueba(t, s, limpio)
	if err := s.Ejecutar(limpio.ID); err != nil {
		t.Fatal(err)
	}
	if v := studioDe(t, s, limpio.ID); v.SinComprobar != 0 || v.Estado != "Terminada" {
		t.Fatalf("avisa sin motivo: %+v", v)
	}
}
