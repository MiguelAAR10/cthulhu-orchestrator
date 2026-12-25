package app

import (
	"context"
	"errors"
	"strings"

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
