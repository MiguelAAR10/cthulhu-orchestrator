package gitx

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// Solo cuenta como integrado el mismo cambio exacto. Ante la duda, no lo está.
func TestMismoCambio(t *testing.T) {
	for nombre, c := range map[string]struct {
		main string // qué pasa en la rama principal tras el trabajo, en sh
		want bool
	}{
		"squash":                    {"git merge -q --squash trabajo && git commit -qm junto", true},
		"rebase":                    {"echo p > previo && git add . && git commit -qm previo && git cherry-pick trabajo~1 trabajo", true},
		"squash y más encima":       {"git merge -q --squash trabajo && git commit -qm junto && echo z >> a && git commit -qam luego", true},
		"squash con vecinos":        {"echo v > vecino && git add . && git commit -qm vecino && git merge -q --squash trabajo && git commit -qm junto", true},
		"sin integrar":              {"true", false},
		"a medias":                  {"echo p > previo && git add . && git commit -qm previo && git cherry-pick trabajo~1", false},
		"retocado":                  {"git merge -q --squash trabajo && echo extra >> b && git add . && git commit -qm junto", false},
		"un espacio de más":         {"git merge -q --squash trabajo && sed -i 's/dos/dos /' a && git add . && git commit -qm junto", false},
		"squash con algo más":       {"git merge -q --squash trabajo && echo v > vecino && git add . && git commit -qm junto", false},
		"mismo texto, otro archivo": {"git show trabajo:b > c && git add . && git commit -qm otro", false},
	} {
		t.Run(nombre, func(t *testing.T) {
			r := repoCambio(t, "sed -i 's/^2$/dos/' a && git commit -qam uno && echo nuevo > b && git add . && git commit -qm dos")
			shCambio(t, r, c.main)
			antes := shCambio(t, r, "git status --porcelain; git for-each-ref; git count-objects")
			got, err := MismoCambio(context.Background(), r, "trabajo", "main")
			if err != nil || got != c.want {
				t.Fatalf("%v, %v; esperaba %v", got, err, c.want)
			}
			if luego := shCambio(t, r, "git status --porcelain; git for-each-ref; git count-objects"); luego != antes {
				t.Fatal("escribió en el repositorio")
			}
		})
	}
}

// Lo que patch-id no distingue no se da por integrado.
func TestMismoCambioQueNoSePuedeComparar(t *testing.T) {
	for nombre, c := range map[string][2]string{
		"permisos":           {"chmod +x a && echo z >> a && git commit -qam x", "echo z >> a && git commit -qam x"},
		"binario distinto":   {`printf 'a\000b' > bin && git add . && git commit -qm x`, `printf 'a\000c' > bin && git add . && git commit -qm x`},
		"vacío":              {"git commit -q --allow-empty -m x", "git commit -q --allow-empty -m x"},
		"nombre con comodín": {"echo q > '*' && git add . && git commit -qm x", "echo q > otro && git add . && git commit -qm x"},
	} {
		t.Run(nombre, func(t *testing.T) {
			r := repoCambio(t, c[0])
			shCambio(t, r, c[1])
			if got, err := MismoCambio(context.Background(), r, "trabajo", "main"); err != nil || got {
				t.Fatalf("%v, %v", got, err)
			}
		})
	}
	r := repoCambio(t, "echo z >> a && git commit -qam x")
	corto := filepath.Join(t.TempDir(), "corto")
	shCambio(t, r, "git clone -q --depth 1 file://"+r+" "+corto)
	if got, err := MismoCambio(context.Background(), corto, "HEAD", "HEAD"); err == nil || got {
		t.Fatalf("dio respuesta con la historia recortada: %v", got)
	}
}

func repoCambio(t *testing.T, trabajo string) string {
	t.Helper()
	r := t.TempDir()
	shCambio(t, r, `git init -qb main && seq 1 20 > a && git add . && git commit -qm base && git switch -qc trabajo && `+trabajo+` && git switch -q main`)
	return r
}

func shCambio(t *testing.T, dir, orden string) string {
	t.Helper()
	c := exec.Command("sh", "-ec", orden)
	c.Dir = dir
	for _, p := range []string{"NAME=Prueba", "EMAIL=prueba@example.org"} {
		c.Env = append(c.Env, "GIT_AUTHOR_"+p, "GIT_COMMITTER_"+p)
	}
	c.Env = append(append(os.Environ(), "GIT_CONFIG_GLOBAL=/dev/null"), c.Env...)
	out, err := c.CombinedOutput()
	if err != nil {
		t.Fatalf("%s: %v\n%s", orden, err, out)
	}
	return strings.TrimSpace(string(out))
}
