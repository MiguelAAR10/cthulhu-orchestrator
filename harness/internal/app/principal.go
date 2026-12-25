package app

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"
	"sync"

	"orq/internal/gitx"
)

// ramaPrincipal es donde cuenta lo integrado, en local o ya traído de origin. Otra rama no vale,
// aunque esté subida o sea la actual.
type ramaPrincipal struct {
	Nombre string
	shas   []string
}

func buscarPrincipal(ctx context.Context, root string) (ramaPrincipal, error) {
	var p ramaPrincipal
	existe := func(ref string) (string, bool) {
		sha, code, err := gitx.Codigo(ctx, root, "rev-parse", "--verify", "--quiet", ref+"^{commit}")
		return sha, err == nil && code == 0
	}
	if ref, code, err := gitx.Codigo(ctx, root, "symbolic-ref", "--quiet", "refs/remotes/origin/HEAD"); err == nil && code == 0 {
		p.Nombre = strings.TrimPrefix(ref, "refs/remotes/origin/")
	} else {
		for _, n := range []string{"main", "master"} {
			if _, ok := existe("refs/heads/" + n); !ok {
				continue
			}
			if p.Nombre != "" {
				return ramaPrincipal{}, errors.New("no se sabe cuál es la rama principal: hay main y master")
			}
			p.Nombre = n
		}
	}
	if p.Nombre != "" {
		for _, ref := range []string{"refs/heads/" + p.Nombre, "refs/remotes/origin/" + p.Nombre} {
			if sha, ok := existe(ref); ok {
				p.shas = append(p.shas, sha)
			}
		}
	}
	if len(p.shas) == 0 {
		return ramaPrincipal{}, errors.New("no se sabe cuál es la rama principal: no hay main, master ni origin/HEAD")
	}
	return p, nil
}

func (p ramaPrincipal) contiene(ctx context.Context, root, sha string) (bool, error) {
	if len(p.shas) == 0 {
		return false, errors.New("no se sabe cuál es la rama principal")
	}
	for _, principal := range p.shas {
		if ok, err := gitx.EsAncestro(ctx, root, sha, principal); ok || err != nil {
			return ok, err
		}
	}
	return false, nil
}

// Dos commits nunca cambian: lo comparado una vez vale mientras viva el proceso.
var cambiosComparados sync.Map

// integradoEn dice si un trabajo ya está en destino: con sus commits o, tras un squash o un rebase,
// con el mismo cambio en otros. Para borrar no basta: limpiar exige los commits, con contiene.
func integradoEn(ctx context.Context, root, sha, destino string) (bool, error) {
	if ok, err := gitx.EsAncestro(ctx, root, sha, destino); ok || err != nil {
		return ok, err
	}
	fijo, err := gitx.Principal(ctx, root, "rev-parse", "--verify", destino+"^{commit}")
	if err != nil {
		return false, err
	}
	clave := [3]string{root, sha, fijo}
	if v, ok := cambiosComparados.Load(clave); ok {
		return v.(bool), nil
	}
	ok, err := gitx.MismoCambio(ctx, root, sha, fijo)
	if err == nil {
		cambiosComparados.Store(clave, ok)
	}
	return ok, err
}

func (p ramaPrincipal) integra(ctx context.Context, root, sha string) (bool, error) {
	if len(p.shas) == 0 {
		return false, errors.New("no se sabe cuál es la rama principal")
	}
	for _, principal := range p.shas {
		if ok, err := integradoEn(ctx, root, sha, principal); ok || err != nil {
			return ok, err
		}
	}
	return false, nil
}

// Lo comprobado sobre un destino fijo tampoco cambia.
var cambiosPresentes sync.Map

// sigueEn dice si el cambio base..sha sigue en destino. La historia no basta: un revert deja el
// commit en la ascendencia y quita su cambio. Se deshace el cambio sobre destino, sin tocar
// ningún archivo: si sigue, cada archivo que tocó cambiaría; si se revirtió, ninguno. Un archivo
// que después cambió otra vez y choca al deshacerlo cuenta como presente.
func sigueEn(ctx context.Context, root, base, sha, destino string) (bool, error) {
	fijo, err := gitx.Principal(ctx, root, "rev-parse", "--verify", destino+"^{commit}")
	if err != nil {
		return false, err
	}
	clave := [4]string{root, base, sha, fijo}
	if v, ok := cambiosPresentes.Load(clave); ok {
		return v.(bool), nil
	}
	rutas, err := gitx.Bytes(ctx, root, "diff", "--name-only", "--no-renames", "-z", base, sha, "--")
	if err != nil {
		return false, err
	}
	ok := true
	if len(rutas) > 0 {
		out, code, err := gitx.Codigo(ctx, root, "merge-tree", "--write-tree", "--no-messages", "--name-only", "--merge-base="+sha, fijo, base)
		if err != nil {
			return false, err
		}
		lineas := strings.Split(out, "\n")
		if (code != 0 && code != 1) || !deliverySHA.MatchString(lineas[0]) {
			return false, fmt.Errorf("git merge-tree: %s", out)
		}
		cambia, err := gitx.Bytes(ctx, root, "diff", "--name-only", "--no-renames", "-z", fijo, lineas[0], "--")
		if err != nil {
			return false, err
		}
		tocadas := append(strings.Split(strings.TrimSuffix(string(cambia), "\x00"), "\x00"), lineas[1:]...)
		for _, r := range strings.Split(strings.TrimSuffix(string(rutas), "\x00"), "\x00") {
			if !slices.Contains(tocadas, r) {
				ok = false
				break
			}
		}
	}
	cambiosPresentes.Store(clave, ok)
	return ok, nil
}
