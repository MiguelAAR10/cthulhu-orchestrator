package arquitectura

import (
	"context"
	"path"
	"strings"

	"orq/internal/gitx"
)

// Resumen da el primer párrafo del README del último commit y la línea donde empieza. Vacío si no
// hay README o no tiene texto.
func Resumen(ctx context.Context, raiz string) (texto string, linea int) {
	raw, err := gitx.Bytes(ctx, raiz, "show", "HEAD:README.md")
	if err != nil {
		return "", 0
	}
	md := strings.ReplaceAll(string(raw), "\r\n", "\n")
	if texto = primerParrafo(md); texto == "" {
		return "", 0
	}
	linea = 1
	for _, p := range strings.Split(md, "\n\n") {
		if t := strings.TrimSpace(p); t != "" && primerParrafo(t) == texto {
			return texto, linea + strings.Count(p[:strings.Index(p, t)], "\n")
		}
		linea += strings.Count(p, "\n") + 2
	}
	return texto, 1
}

// SinPruebas da los componentes para los que no aparece ninguna prueba: ni en su carpeta o debajo,
// ni con el nombre de uno de sus archivos o de su carpeta. Es una pista, no una medida de cobertura.
func SinPruebas(ctx context.Context, raiz string, m Mapa) ([]Componente, error) {
	raw, err := gitx.Bytes(ctx, raiz, "ls-tree", "-r", "-z", "--name-only", "--full-tree", m.Revision)
	if err != nil {
		return nil, err
	}
	var pruebas, codigo []string
	for _, r := range strings.Split(string(raw), "\x00") {
		if lenguaje(r) == "" {
			continue
		}
		if esPrueba(r) {
			pruebas = append(pruebas, r)
		} else {
			codigo = append(codigo, r)
		}
	}
	tronco := func(r string) string { b := path.Base(r); return strings.TrimSuffix(b, path.Ext(b)) }
	var out []Componente
	for _, c := range m.Componentes {
		dentro := func(r string) bool { return c.Ruta == "." || r == c.Ruta || strings.HasPrefix(r, c.Ruta+"/") }
		nombres := map[string]bool{path.Base(c.Ruta): true}
		for _, r := range codigo {
			if dentro(r) {
				nombres[tronco(r)] = true
			}
		}
		hay := false
		for _, r := range pruebas {
			t := strings.TrimSuffix(strings.TrimPrefix(strings.TrimSuffix(strings.TrimSuffix(tronco(r), ".test"), ".spec"), "test_"), "_test")
			if hay = dentro(r) || nombres[t]; hay {
				break
			}
		}
		if !hay {
			out = append(out, c)
		}
	}
	return out, nil
}
