package panel

import (
	"bytes"
	_ "embed"
	"fmt"
	"html/template"
	"io"
	"strings"
)

//go:embed panel.html.tmpl
var plantilla string

var tmpl = template.Must(template.New("panel").Funcs(template.FuncMap{
	"dato":  func(d Dato) string { return d.Texto() },
	"marca": func(e string) string { return map[string]string{"ok": "✅", "now": "👉", "no": "⬜"}[e] },
}).Parse(plantilla))

// HTML renders v as one self-contained page (no network, no external file).
func HTML(v Vista) ([]byte, error) {
	var b bytes.Buffer
	if err := tmpl.Execute(&b, v); err != nil {
		return nil, err
	}
	return b.Bytes(), nil
}

// Texto prints v as a plain board for a terminal.
func Texto(w io.Writer, v Vista) {
	for _, p := range v.Proyectos {
		fmt.Fprintf(w, "%s panel · %s · %s\n", v.Binario, p.Slug, v.Generado)
		if p.Pausado {
			fmt.Fprintf(w, "EN PAUSA: %s\n", p.PausaMotivo)
		}
		for _, a := range p.Avisos {
			fmt.Fprintf(w, "aviso: %s\n", a)
		}
		for _, c := range p.Columnas {
			fmt.Fprintf(w, "\n== %s (%d) ==\n", c.Titulo, len(c.Tarjetas)+c.Mas)
			for _, k := range c.Tarjetas {
				tags := []string{k.Orden, k.Tipo}
				if k.Resultado != "" {
					tags = append(tags, k.Resultado)
				}
				tags = append(tags, "dificultad "+k.Dificultad.Texto(), k.Tiempo.Texto(), k.Datos.Texto())
				fmt.Fprintf(w, "  %-5s %s\n        %s\n", k.ID, k.Titulo, strings.Join(tags, " · "))
				if k.Motivo != "" {
					fmt.Fprintf(w, "        motivo: %s\n", k.Motivo)
				}
				for _, cmd := range k.Comandos {
					fmt.Fprintf(w, "        → %s\n", cmd)
				}
			}
			if c.Mas > 0 {
				fmt.Fprintf(w, "  y %d más\n", c.Mas)
			}
		}
	}
}
