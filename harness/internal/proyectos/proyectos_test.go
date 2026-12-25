package proyectos

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"testing"
)

func git(t *testing.T, dir string, args ...string) {
	t.Helper()
	c := exec.Command("git", append([]string{"-c", "user.name=Prueba", "-c", "user.email=prueba@example.org", "-c", "commit.gpgsign=false"}, args...)...)
	c.Dir = dir
	if out, err := c.CombinedOutput(); err != nil {
		t.Fatalf("git %v: %v\n%s", args, err, out)
	}
}

func repo(t *testing.T) string {
	t.Helper()
	dir, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	git(t, dir, "init", "-q")
	return dir
}

// Un enlace o una subcarpeta no dan un segundo proyecto sobre la misma carpeta, y la copia de un
// agente no es un proyecto.
func TestAltaMismaCarpetaPorOtroCamino(t *testing.T) {
	t.Setenv("ORQ_STATE", t.TempDir())
	r := repo(t)
	enlace, sub, copia := filepath.Join(t.TempDir(), "enlace"), filepath.Join(r, "sub"), filepath.Join(t.TempDir(), "copia")
	if err := os.Symlink(r, enlace); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(sub, 0700); err != nil {
		t.Fatal(err)
	}
	git(t, r, "commit", "-q", "--allow-empty", "-m", "base")
	git(t, r, "worktree", "add", "-q", copia)
	p, err := Alta(enlace, "Uno", "Probar")
	if err != nil || p.Ruta != r {
		t.Fatalf("no guardó la carpeta real: %v %+v", err, p)
	}
	for ruta, dice := range map[string]string{r: "ya existe", sub: "ya existe", enlace: "ya existe", copia: "worktree", t.TempDir(): "no es un repositorio", filepath.Join(r, "nada"): "no such file"} {
		if _, err := Alta(ruta, "Dos", "Probar"); err == nil || !strings.Contains(err.Error(), dice) {
			t.Errorf("%s: %v, esperaba %q", ruta, err, dice)
		}
	}
	if ps, err := Listar(); err != nil || len(ps) != 1 {
		t.Fatalf("%v %+v", err, ps)
	}
}

// El nombre no elige dónde se escribe, ni cuela otra línea en lo que se muestra.
func TestAltaNombreHostil(t *testing.T) {
	estado := t.TempDir()
	t.Setenv("ORQ_STATE", estado)
	if p, err := Alta(repo(t), "../../Fuera", "Probar"); err != nil || p.ID != "fuera" || archivo(p.ID) != filepath.Join(estado, "proyectos", "fuera.json") {
		t.Fatalf("%v %+v", err, p)
	}
	for _, nombre := range []string{"", "../..", "dos\nlíneas", "al\u202erevés", strings.Repeat("a", 61)} {
		if _, err := Alta(repo(t), nombre, "Probar"); err == nil {
			t.Errorf("aceptó el nombre %q", nombre)
		}
	}
	if _, err := Baja("../proyectos/fuera"); err == nil {
		t.Error("dio de baja por una ruta")
	}
}

// Dos altas a la vez con el mismo nombre: entra una. Con nombres distintos no se pierde ninguna.
func TestAltasALaVez(t *testing.T) {
	t.Setenv("ORQ_STATE", t.TempDir())
	const n = 6
	var repos [2 * n]string
	for i := range repos {
		repos[i] = repo(t)
	}
	var errs [2 * n]error
	var grupo sync.WaitGroup
	salida := make(chan struct{})
	for i := range repos {
		nombre := "Igual"
		if i >= n {
			nombre = fmt.Sprintf("Otro %d", i)
		}
		grupo.Go(func() { <-salida; _, errs[i] = Alta(repos[i], nombre, "Probar") })
	}
	close(salida)
	grupo.Wait()
	iguales := 0
	for i, err := range errs {
		if i < n && err == nil {
			iguales++
		} else if i >= n && err != nil {
			t.Error(err)
		}
	}
	if ps, err := Listar(); err != nil || iguales != 1 || len(ps) != n+1 {
		t.Fatalf("%v: %d con el mismo nombre, %d en total", err, iguales, len(ps))
	}
}

// Un registro dañado se nombra, no se pisa y no oculta a los sanos.
func TestRegistroDanado(t *testing.T) {
	t.Setenv("ORQ_STATE", t.TempDir())
	sano, err := Alta(repo(t), "Sano", "Probar")
	if err != nil {
		t.Fatal(err)
	}
	for nombre, contenido := range map[string]string{"cortado": `{"id":"roto","nom`, "de otro": `{"id":"sano","nombre":"X","ruta":"/x"}`, "ruta relativa": `{"id":"roto","nombre":"X","ruta":"../x"}`} {
		if err = os.WriteFile(archivo("roto"), []byte(contenido), 0600); err != nil {
			t.Fatal(err)
		}
		ps, err := Listar()
		if err == nil || !strings.Contains(err.Error(), "proyecto roto") || len(ps) != 1 {
			t.Errorf("%s: %v %+v", nombre, err, ps)
		}
		if p, err := De(sano.Ruta); err != nil || p == nil || p.ID != "sano" {
			t.Errorf("%s: el sano dejó de encontrarse: %v", nombre, err)
		}
		if _, err = Alta(repo(t), "Roto", "Probar"); err == nil {
			t.Errorf("%s: el alta pisó un registro que no se puede leer", nombre)
		}
		if raw, _ := os.ReadFile(archivo("roto")); string(raw) != contenido {
			t.Errorf("%s: cambió el registro dañado", nombre)
		}
	}
}
