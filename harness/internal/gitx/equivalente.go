package gitx

import (
	"context"
	"strings"
)

// MismoCambio dice si lo que sha añade ya está en destino con otros commits: un rebase, que repite
// cada commit, o un squash, que los junta en uno. Compara el cambio exacto, espacios incluidos. Si
// el cambio se retocó al integrarlo no lo reconoce: ante la duda, no está. No escribe en el repo.
func MismoCambio(ctx context.Context, root, sha, destino string) (bool, error) {
	if err := RechazarSuperficial(ctx, root); err != nil {
		return false, err
	}
	base, code, err := Codigo(ctx, root, "merge-base", sha, destino)
	if err != nil {
		return false, err
	}
	if code != 0 || base == sha || strings.Contains(base, "\n") {
		return false, nil // sin historia común, o nada que añadir
	}
	rutas, err := Bytes(ctx, root, "diff", "--name-only", "--no-renames", "-z", base, sha, "--")
	if err != nil || len(rutas) == 0 {
		return false, err
	}
	diff := []string{"--no-ext-diff", "--no-textconv", "--no-color", "--full-index", "--no-renames", "-U3", "--src-prefix=a/", "--dst-prefix=b/", "--diff-algorithm=myers"}
	log := append([]string{"log", "-p", "--full-diff", "--no-show-signature", "--no-notes", "--format=commit %H"}, diff...)
	enDestino, err := huellasCambio(ctx, root, append(append(log, base+".."+destino, "--"), literales(rutas)...))
	if err != nil {
		return false, err
	}
	// patch-id no mira los permisos: un cambio que los toque no se da por equivalente.
	if modos, err := Principal(ctx, root, "diff", "--summary", "--no-renames", base, sha, "--"); err != nil || strings.Contains(modos, "mode change ") {
		return false, err
	}
	junto, err := huellasCambio(ctx, root, append(append([]string{"diff"}, diff...), base, sha, "--"))
	if err != nil {
		return false, err
	}
	if len(junto) == 1 && contieneTodas(enDestino, junto) {
		return true, nil
	}
	sueltos, err := huellasCambio(ctx, root, append(append([]string{"log", "-p", "--no-show-signature", "--no-notes", "--format=commit %H"}, diff...), base+".."+sha, "--"))
	if err != nil {
		return false, err
	}
	n, err := Principal(ctx, root, "rev-list", base+".."+sha)
	if err != nil {
		return false, err
	}
	// Un commit sin huella (una unión, un cambio de permisos) no se puede comparar.
	return len(sueltos) == len(strings.Fields(n)) && contieneTodas(enDestino, sueltos), nil
}

func literales(rutas []byte) []string {
	var out []string
	for _, r := range strings.Split(strings.TrimSuffix(string(rutas), "\x00"), "\x00") {
		out = append(out, ":(top,literal)"+r)
	}
	return out
}

func contieneTodas(donde, cuales []string) bool {
	hay := map[string]bool{}
	for _, h := range donde {
		hay[h] = true
	}
	for _, h := range cuales {
		if !hay[h] {
			return false
		}
	}
	return len(cuales) > 0
}

// huellasCambio da una huella por commit, o una sola si la entrada es un diff.
func huellasCambio(ctx context.Context, root string, args []string) ([]string, error) {
	raw, err := Bytes(ctx, root, args...)
	if err != nil || len(raw) == 0 {
		return nil, err
	}
	out, err := ConEntrada(ctx, root, raw, "patch-id", "--verbatim")
	if err != nil {
		return nil, err
	}
	var hs []string
	for _, l := range strings.Split(out, "\n") {
		if f := strings.Fields(l); len(f) > 0 {
			hs = append(hs, f[0])
		}
	}
	return hs, nil
}
