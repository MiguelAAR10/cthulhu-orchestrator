package app

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// publicarPrueba prepara un encargo entregado, un remoto local y un gh simulado que recuerda sus PR.
// antes cambia el proyecto cuando el remoto ya tiene la rama principal y aún no hay tarjeta.
func publicarPrueba(t *testing.T, antes func(s Encargos)) (Encargos, EstadoEncargo, string) {
	t.Helper()
	s, e := encargoPrueba(t, "")
	gitPrueba(t, s.root, "branch", "-M", "main")
	remoto := filepath.Join(t.TempDir(), "ejemplo", "demo.git")
	gitPrueba(t, s.root, "init", "-q", "--bare", remoto)
	gitPrueba(t, s.root, "remote", "add", "origin", "file://"+remoto)
	gitPrueba(t, s.root, "push", "-q", "origin", "main")
	if antes != nil {
		antes(s)
		if err := s.Cancelar(e.ID, "otra base"); err != nil {
			t.Fatal(err)
		}
		var err error
		if e, err = s.Proponer("entrada.json"); err != nil {
			t.Fatal(err)
		}
	}
	e = entregarPrueba(t, s, e)

	gh := t.TempDir()
	t.Setenv("PATH", gh+":"+os.Getenv("PATH"))
	t.Setenv("GH_DIR", gh)
	// «pierde»: crea el PR y no lo confirma. «mudo»: además deja de responder hasta que se borre.
	script := `#!/bin/sh
echo "$*" >> "$GH_DIR/llamadas"
case "$1 $2" in
"repo view") echo '{"nameWithOwner":"ejemplo/demo","visibility":"PRIVATE","defaultBranchRef":{"name":"main"}}' ;;
"pr list") [ ! -e "$GH_DIR/sin-lista" ] || exit 1; if [ -e "$GH_DIR/pr" ]; then cat "$GH_DIR/pr"; else echo '[]'; fi ;;
"pr create")
  case "$*" in *" --draft "*) ;; *) exit 8 ;; esac
  echo '[{"number":7,"url":"https://github.com/ejemplo/demo/pull/7","state":"OPEN","isDraft":true,"baseRefName":"main"}]' > "$GH_DIR/pr"
  [ ! -e "$GH_DIR/mudo" ] || : > "$GH_DIR/sin-lista"
  [ ! -e "$GH_DIR/pierde" ] || exit 1 ;;
*) exit 9 ;;
esac
`
	if err := os.WriteFile(filepath.Join(gh, "gh"), []byte(script), 0700); err != nil {
		t.Fatal(err)
	}
	return s, e, remoto
}

func siPublicar(Publicacion) error { return nil }

func prCreados(t *testing.T) int {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join(os.Getenv("GH_DIR"), "llamadas"))
	if err != nil && !os.IsNotExist(err) {
		t.Fatal(err)
	}
	return strings.Count(string(raw), "pr create ")
}

// enRemoto da el commit de esa rama en el remoto, o vacío.
func enRemoto(t *testing.T, s Encargos, remoto, rama string) string {
	t.Helper()
	sha, _, _ := strings.Cut(gitPrueba(t, s.root, "ls-remote", remoto, "refs/heads/"+rama), "\t")
	return strings.TrimSpace(sha)
}

func preparada(t *testing.T, s Encargos, id string) Publicacion {
	t.Helper()
	p, err := s.PrepararPublicacion(context.Background(), id)
	if err != nil {
		t.Fatal(err)
	}
	return p
}

func TestPublicarAbreUnSoloPR(t *testing.T) {
	s, e, remoto := publicarPrueba(t, nil)
	ctx := context.Background()
	p := preparada(t, s, e.ID)
	if guardada, err := LeerPublicacion(p.Huella()); err != nil || guardada.Commit != e.Commit {
		t.Fatalf("la tarjeta no se puede releer: %v", err)
	}
	if enRemoto(t, s, remoto, e.Rama) != "" {
		t.Fatal("preparar subió la rama")
	}
	if _, err := s.AprobarPublicacion(ctx, p, func(Publicacion) error { return errors.New("no") }); err == nil || enRemoto(t, s, remoto, e.Rama) != "" || prCreados(t) != 0 {
		t.Fatalf("publicó sin el sí: %v", err)
	}
	principal := enRemoto(t, s, remoto, "main")
	pr, err := s.AprobarPublicacion(ctx, p, siPublicar)
	if err != nil || pr.Numero != 7 || pr.Existia || enRemoto(t, s, remoto, e.Rama) != e.Commit || enRemoto(t, s, remoto, "main") != principal {
		t.Fatalf("%v %+v", err, pr)
	}
	// Repetir el sí, también si se pierde lo anotado aquí, da el mismo PR.
	for range 2 {
		if pr, err = s.AprobarPublicacion(ctx, p, siPublicar); err != nil || pr.Numero != 7 || !pr.Existia || prCreados(t) != 1 {
			t.Fatalf("al repetir: %v %+v, %d PR", err, pr, prCreados(t))
		}
		if err = os.RemoveAll(rutaPublicacion("pr-" + e.ID)); err != nil {
			t.Fatal(err)
		}
	}
}

func TestPublicarNoPisaUnaRamaRemotaCambiada(t *testing.T) {
	for _, durante := range []bool{false, true} { // antes del sí, o mientras se pregunta
		s, e, remoto := publicarPrueba(t, nil)
		p := preparada(t, s, e.ID)
		ajeno := strings.TrimSpace(gitPrueba(t, s.root, "commit-tree", "-p", e.Propuesta.Base, "-m", "ajeno", e.Propuesta.Base+"^{tree}"))
		empujar := func() { gitPrueba(t, s.root, "push", "-q", "origin", ajeno+":refs/heads/"+e.Rama) }
		confirmar := siPublicar
		if durante {
			confirmar = func(Publicacion) error { empujar(); return nil }
		} else {
			empujar()
		}
		_, err := s.AprobarPublicacion(context.Background(), p, confirmar)
		if err == nil || !strings.Contains(err.Error(), "no se reescribe") || enRemoto(t, s, remoto, e.Rama) != ajeno || prCreados(t) != 0 {
			t.Fatalf("durante=%v: %v", durante, err)
		}
	}
}

func TestPublicarEncuentraUnaClaveYaBorrada(t *testing.T) {
	clave := "AKIA" + strings.Repeat("Z", 16) // inventada
	s, e, remoto := publicarPrueba(t, func(s Encargos) {
		for _, texto := range []string{clave, "nada"} {
			if err := os.WriteFile(filepath.Join(s.root, "ajustes"), []byte(texto+"\n"), 0600); err != nil {
				t.Fatal(err)
			}
			gitPrueba(t, s.root, "add", "ajustes")
			gitPrueba(t, s.root, "commit", "--no-gpg-sign", "-qm", "ajustes")
		}
	})
	_, err := s.PrepararPublicacion(context.Background(), e.ID)
	if err == nil || !strings.Contains(err.Error(), "ajustes: clave de AWS") || strings.Contains(err.Error(), clave) || enRemoto(t, s, remoto, e.Rama) != "" {
		t.Fatalf("clave en la historia: %v", err)
	}
}

func TestPublicarConLaRespuestaPerdida(t *testing.T) {
	marca := func(n string) string { return filepath.Join(os.Getenv("GH_DIR"), n) }
	poner := func(n string) {
		if err := os.WriteFile(marca(n), nil, 0600); err != nil {
			t.Fatal(err)
		}
	}
	// El PR se creó y la respuesta no llegó: se busca y se encuentra.
	s, e, _ := publicarPrueba(t, nil)
	poner("pierde")
	if pr, err := s.AprobarPublicacion(context.Background(), preparada(t, s, e.ID), siPublicar); err != nil || pr.Numero != 7 || prCreados(t) != 1 {
		t.Fatalf("%v %+v", err, pr)
	}
	// Tampoco se puede buscar: lo dice, y repetir el mismo sí no crea otro.
	s, e, _ = publicarPrueba(t, nil)
	poner("pierde")
	poner("mudo")
	p := preparada(t, s, e.ID)
	if _, err := s.AprobarPublicacion(context.Background(), p, siPublicar); err == nil || !strings.Contains(err.Error(), "Repite el mismo sí") {
		t.Fatalf("dio por bueno lo que no sabe: %v", err)
	}
	if ver, err := s.VerPublicacion(context.Background(), e.ID); err != nil || !strings.Contains(ver, "no consta el PR") {
		t.Fatalf("%v %s", err, ver)
	}
	if err := os.Remove(marca("sin-lista")); err != nil {
		t.Fatal(err)
	}
	if pr, err := s.AprobarPublicacion(context.Background(), p, siPublicar); err != nil || pr.Numero != 7 || prCreados(t) != 1 {
		t.Fatalf("al repetir: %v %+v, %d PR", err, pr, prCreados(t))
	}
}

func TestPublicarNoAceptaUnaTarjetaSustituida(t *testing.T) {
	s, e, remoto := publicarPrueba(t, nil)
	ctx := context.Background()
	p := preparada(t, s, e.ID)
	var nueva EstadoEncargo
	_, err := s.AprobarPublicacion(ctx, p, func(Publicacion) error { // se vuelve a proponer mientras se pregunta
		var err error
		nueva, err = s.Proponer("entrada.json")
		return err
	})
	if err == nil || !strings.Contains(err.Error(), "la sustituye la tarjeta "+nueva.ID) || enRemoto(t, s, remoto, e.Rama) != "" || prCreados(t) != 0 {
		t.Fatalf("publicó la vieja: %v", err)
	}
	if _, err = s.PrepararPublicacion(ctx, e.ID); err == nil {
		t.Fatal("preparó la vieja")
	}
	// Si la nueva se cancela, la entregada vuelve a contar.
	if err = s.Cancelar(nueva.ID, "ya no"); err != nil {
		t.Fatal(err)
	}
	if pr, err := s.AprobarPublicacion(ctx, p, siPublicar); err != nil || pr.Numero != 7 {
		t.Fatalf("%v %+v", err, pr)
	}
}
