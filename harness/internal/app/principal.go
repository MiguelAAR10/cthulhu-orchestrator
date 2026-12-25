package app

import (
	"context"
	"errors"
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
