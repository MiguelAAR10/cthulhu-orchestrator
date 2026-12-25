package app

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"orq/internal/diario"
	"orq/internal/gitx"
)

func gitPrueba(t *testing.T, dir string, args ...string) string {
	t.Helper()
	out, err := gitx.Principal(context.Background(), dir, args...)
	if err != nil {
		t.Fatal(err)
	}
	return out
}

// entregadaPrueba deja una misión terminada con las transiciones del motor, sin lanzar agentes.
func entregadaPrueba(t *testing.T) (Encargos, EstadoEncargo) {
	t.Helper()
	s, e := encargoPrueba(t, "")
	gitPrueba(t, s.root, "branch", "-M", "main")
	return s, entregarPrueba(t, s, e)
}

func entregarPrueba(t *testing.T, s Encargos, e EstadoEncargo) EstadoEncargo {
	t.Helper()
	aprobarPrueba(t, s, e)
	e, err := s.leer(e.ID)
	if err != nil {
		t.Fatal(err)
	}
	if err = s.paso(&e); err != nil || e.Etapa != "construir" {
		t.Fatal(err, e.Motivo)
	}
	for !e.definitivo {
		fin := diario.Evento{Paso: "fin", Resultado: "ok"}
		if e.Etapa == "construir" {
			if err = os.WriteFile(filepath.Join(e.Carpeta, "dato"), []byte("uno\n"), 0600); err != nil {
				t.Fatal(err)
			}
			sha, err := e.commit(context.Background())
			if err != nil {
				t.Fatal(err)
			}
			fin.Datos = map[string]any{"commit": sha}
		}
		if err = errors.Join(e.anotar(diario.Evento{Paso: "inicio"}), e.anotar(fin)); err != nil {
			t.Fatal(err)
		}
	}
	return e
}

func integradaPrueba(t *testing.T) (Encargos, EstadoEncargo) {
	t.Helper()
	s, e := entregadaPrueba(t)
	gitPrueba(t, s.root, "merge", "-q", "--no-edit", "--no-ff", e.Rama)
	return s, e
}

func borrables(t *testing.T, s Encargos) (Limpieza, []string) {
	t.Helper()
	l, err := s.Limpieza()
	if err != nil {
		t.Fatal(err)
	}
	var out []string
	for _, v := range l.Elementos {
		if v.Borrable {
			out = append(out, v.Tipo)
		} else if v.Motivo == "" {
			t.Errorf("%s se conserva sin explicar por qué", v.Nombre)
		}
	}
	return l, out
}

func si(Limpieza) error { return nil }

func existe(path string) bool { _, err := os.Lstat(path); return err == nil }

func ramaExiste(s Encargos, rama string) bool {
	_, err := gitx.Principal(context.Background(), s.root, "rev-parse", "--verify", "-q", "refs/heads/"+rama)
	return err == nil
}

func TestLimpiarBorraSoloLoIntegrado(t *testing.T) {
	s, e := integradaPrueba(t)
	gitPrueba(t, s.root, "branch", "encargo/0123456789ab")
	gitPrueba(t, s.root, "branch", "laptop/encargo")
	l, tipos := borrables(t, s)
	if strings.Join(tipos, " ") != "carpeta rama" || !existe(e.Carpeta) {
		t.Fatalf("candidatos %v", tipos)
	}
	if _, err := s.LimpiarAplicar(l.Huella, func(Limpieza) error { return errors.New("no") }); err == nil || !existe(e.Carpeta) {
		t.Fatal("borró sin el sí")
	}
	r, err := s.LimpiarAplicar(l.Huella, si)
	if err != nil || len(r) != 2 || existe(e.Carpeta) || ramaExiste(s, e.Rama) {
		t.Fatalf("%v %+v", err, r)
	}
	if !ramaExiste(s, "encargo/0123456789ab") || !ramaExiste(s, "laptop/encargo") {
		t.Fatal("borró una rama ajena")
	}
	raw, _ := os.ReadFile(s.journal())
	if strings.Count(string(raw), `"resultado":"borrado"`) != 2 || !strings.Contains(string(raw), e.Commit) {
		t.Fatal("el diario no permite recuperarlo")
	}
	if fin, err := s.Ver(e.ID); err != nil || fin.Resultado != "entregado" {
		t.Fatalf("la misión limpiada ya no se lee: %v", err)
	}
	if _, tipos = borrables(t, s); len(tipos) != 0 {
		t.Fatal(tipos)
	}
}

// Cada caso parte de una misión integrada, que sin el riesgo se podría borrar.
func TestLimpiarConservaAnteLaDuda(t *testing.T) {
	escribe := func(path string) func(*testing.T, Encargos, EstadoEncargo) {
		return func(t *testing.T, _ Encargos, e EstadoEncargo) {
			if err := os.WriteFile(filepath.Join(e.Carpeta, path), []byte("mío\n"), 0600); err != nil {
				t.Fatal(err)
			}
		}
	}
	for nombre, c := range map[string]struct {
		motivo string
		riesgo func(*testing.T, Encargos, EstadoEncargo)
	}{
		"cambio sin guardar": {"sin guardar", escribe("dato")},
		"archivo nuevo":      {"sin guardar", escribe("nuevo")},
		"archivo ignorado":   {"sin guardar", escribe("clave.local")},
		"cambio escondido a Git": {"escondidos", func(t *testing.T, s Encargos, e EstadoEncargo) {
			gitPrueba(t, e.Carpeta, "update-index", "--assume-unchanged", "dato")
			escribe("dato")(t, s, e)
		}},
		"commit propio": {"commit", func(t *testing.T, s Encargos, e EstadoEncargo) {
			gitPrueba(t, e.Carpeta, "commit", "--no-gpg-sign", "--allow-empty", "-m", "mío")
		}},
		"commit descartado": {"commits que no están", func(t *testing.T, s Encargos, e EstadoEncargo) {
			gitPrueba(t, e.Carpeta, "commit", "--no-gpg-sign", "--allow-empty", "-m", "mío")
			gitPrueba(t, e.Carpeta, "reset", "-q", "--hard", e.Commit)
		}},
		"proceso dentro": {"proceso", func(t *testing.T, s Encargos, e EstadoEncargo) {
			vivo := exec.Command("sleep", "60")
			vivo.Dir = e.Carpeta
			if err := vivo.Start(); err != nil {
				t.Fatal(err)
			}
			t.Cleanup(func() { _ = vivo.Process.Kill(); _ = vivo.Wait() })
		}},
		"bloqueada en Git": {"bloqueada", func(t *testing.T, s Encargos, e EstadoEncargo) {
			gitPrueba(t, s.root, "worktree", "lock", e.Carpeta)
		}},
		"sin registro": {"registro", func(t *testing.T, s Encargos, e EstadoEncargo) {
			if err := os.Remove(rutaRegistro(e.ID)); err != nil {
				t.Fatal(err)
			}
		}},
		"sin rama principal": {"principal", func(t *testing.T, s Encargos, e EstadoEncargo) {
			gitPrueba(t, s.root, "branch", "-M", "otra")
		}},
	} {
		t.Run(nombre, func(t *testing.T) {
			s, e := integradaPrueba(t)
			antes, tipos := borrables(t, s)
			if len(tipos) != 2 {
				t.Fatalf("el caso no parte de algo borrable: %v", tipos)
			}
			c.riesgo(t, s, e)
			l, tipos := borrables(t, s)
			if len(tipos) != 0 {
				t.Errorf("ofrece borrar %v", tipos)
			}
			var motivos string
			for _, v := range l.Elementos {
				motivos += v.Motivo + "\n"
			}
			if !strings.Contains(motivos, c.motivo) {
				t.Errorf("motivo %q", motivos)
			}
			if _, err := s.LimpiarAplicar(antes.Huella, si); err == nil {
				t.Error("aceptó una huella vieja")
			}
			if !existe(e.Carpeta) || !ramaExiste(s, e.Rama) {
				t.Fatal("se perdió trabajo")
			}
		})
	}
}

func TestLimpiarNoTocaLoAbiertoNiLoEntregadoSinIntegrar(t *testing.T) {
	s, e := entregadaPrueba(t)
	// Subirla no es integrarla.
	gitPrueba(t, s.root, "update-ref", "refs/remotes/origin/"+e.Rama, e.Commit)
	if l, tipos := borrables(t, s); len(tipos) != 0 || !strings.Contains(l.texto(), "no está integrado") {
		t.Fatalf("entregada sin integrar: %v %s", tipos, l.texto())
	}
	viva, err := s.Proponer("entrada.json")
	if err != nil {
		t.Fatal(err)
	}
	aprobarPrueba(t, s, viva)
	viva, _ = s.leer(viva.ID)
	if err = s.paso(&viva); err != nil { // su rama aún es igual a main
		t.Fatal(err)
	}
	if l, tipos := borrables(t, s); len(tipos) != 0 || !strings.Contains(l.texto(), "abierta") {
		t.Fatalf("viva: %v %s", tipos, l.texto())
	}
}

// El cambio llega después del sí, justo antes de borrar.
func TestLimpiarVuelveAComprobarAntesDeCadaBorrado(t *testing.T) {
	for _, punto := range []string{"intento", "movida"} {
		s, e := integradaPrueba(t)
		l, _ := borrables(t, s)
		cortarLimpieza(t, func(p string) {
			if p != punto {
				return
			}
			dir := e.Carpeta
			if p == "movida" {
				dir = apartadaDe(dir)
			}
			if err := os.WriteFile(filepath.Join(dir, "tarde"), []byte("x"), 0600); err != nil {
				t.Fatal(err)
			}
		})
		r, err := s.LimpiarAplicar(l.Huella, si)
		if err != nil {
			t.Fatal(err)
		}
		for _, v := range r {
			if v.Borrado || v.Motivo == "" {
				t.Errorf("%s: %+v", punto, v)
			}
		}
		if !existe(filepath.Join(e.Carpeta, "tarde")) || !ramaExiste(s, e.Rama) {
			t.Fatalf("%s: se perdió trabajo", punto)
		}
	}
}

func cortarLimpieza(t *testing.T, f func(string)) {
	t.Helper()
	antes := puntoLimpieza
	puntoLimpieza = f
	t.Cleanup(func() { puntoLimpieza = antes })
}

// Un corte en cualquier punto, y repetir la misma orden, terminan igual que sin corte.
func TestLimpiarSePuedeCortarYRepetir(t *testing.T) {
	for _, punto := range []string{"intento", "movida", "comprobada", "soltada", "vaciada"} {
		for n := 1; n <= 2; n++ { // el segundo «intento» es el de la rama
			s, e := integradaPrueba(t)
			l, _ := borrables(t, s)
			veces, cortado := 0, false
			cortarLimpieza(t, func(p string) {
				if p == punto {
					if veces++; veces == n {
						panic("corte")
					}
				}
			})
			func() {
				defer func() { cortado = recover() != nil }()
				_, _ = s.LimpiarAplicar(l.Huella, si)
			}()
			if !cortado {
				if n == 1 {
					t.Fatalf("%s: nunca se pasó por ahí", punto)
				}
				continue
			}
			puntoLimpieza = func(string) {}
			if punto == "comprobada" { // borrado a medias
				_ = os.Remove(filepath.Join(apartadaDe(e.Carpeta), "dato"))
			}
			if a, _ := borrables(t, s); existe(apartadaDe(e.Carpeta)) && !strings.Contains(a.texto(), "limpiar aplicar "+l.Huella) {
				t.Fatalf("%s: no dice cómo terminar\n%s", punto, a.texto())
			}
			r, err := s.LimpiarAplicar(l.Huella, si)
			if err != nil {
				t.Fatalf("%s: %v", punto, err)
			}
			for _, v := range r {
				if !v.Borrado {
					t.Fatalf("%s: dice que conserva lo que borró: %+v", punto, v)
				}
			}
			if existe(e.Carpeta) || existe(apartadaDe(e.Carpeta)) || ramaExiste(s, e.Rama) || strings.Contains(gitPrueba(t, s.root, "worktree", "list"), e.ID) {
				t.Fatalf("%s: quedó a medias\n%s", punto, gitPrueba(t, s.root, "worktree", "list"))
			}
			if _, err := s.LimpiarAplicar(l.Huella, si); err == nil {
				t.Fatalf("%s: la misma huella valió otra vez", punto)
			}
		}
	}
}

func TestLimpiarCopiasYTrabajoApartado(t *testing.T) {
	s, e := integradaPrueba(t)
	copia := filepath.Join(e.dir, "comprobar-07")
	sucia := filepath.Join(e.dir, "revisar-08")
	for _, dir := range []string{copia, sucia} {
		gitPrueba(t, s.root, "clone", "-q", "--shared", "--single-branch", "-b", e.Rama, "--", s.root, dir)
	}
	gitPrueba(t, sucia, "-c", "user.name=P", "-c", "user.email=p@example.org", "commit", "-q", "--no-gpg-sign", "--allow-empty", "-m", "solo aquí")
	apartado := "refs/encargo/" + e.ID + "/apartado-01"
	gitPrueba(t, s.root, "update-ref", apartado, e.Commit)
	l, tipos := borrables(t, s)
	if strings.Join(tipos, " ") != "carpeta copia rama" {
		t.Fatalf("%v\n%s", tipos, l.texto())
	}
	if _, err := s.LimpiarAplicar(l.Huella, si); err != nil {
		t.Fatal(err)
	}
	if existe(copia) || !existe(sucia) || gitPrueba(t, s.root, "rev-parse", apartado) != e.Commit {
		t.Fatal("copia o trabajo apartado")
	}
}

func TestLimpiezaNoConfundeUnRegistroFalso(t *testing.T) {
	s, e := integradaPrueba(t)
	// Una línea de otra misión en el diario deja el registro ilegible: nada se toca.
	if err := diario.Anotar(diario.Ruta(e.dir), diario.Evento{Tipo: "encargo", Op: "otra", Paso: "fin"}); err != nil {
		t.Fatal(err)
	}
	if l, tipos := borrables(t, s); len(tipos) != 0 || !strings.Contains(l.texto(), "registro") {
		t.Fatalf("%v %s", tipos, l.texto())
	}
}

func (l Limpieza) texto() string {
	var b strings.Builder
	for _, v := range l.Elementos {
		fmt.Fprintf(&b, "%s %s: %s\n", v.Tipo, v.Nombre, v.Motivo)
	}
	return b.String()
}
