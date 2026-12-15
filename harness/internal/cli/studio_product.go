package cli

import (
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"

	"orq/internal/app"
)

// The server can inherit a model for a different checkout. Never look for
// models in a repository. A stale environment must not hide the journal.
func studioProduct(args []string, errs io.Writer) (studioMap, error) {
	fs := flag.NewFlagSet("studio", flag.ContinueOnError)
	fs.SetOutput(errs)
	model := fs.String("modelo", "", "ruta absoluta al modelo privado del proyecto")
	resume := fs.Bool("retomar", false, "mostrar el mapa privado guardado de este proyecto")
	topic := fs.String("topic", "", "etiqueta autorizada del Brain vinculado")
	if err := fs.Parse(args); err != nil || fs.NArg() != 0 || (*resume && *model != "") {
		return studioMap{}, fmt.Errorf("opciones de Studio inválidas")
	}
	if *resume {
		report, err := resumeProduct(*topic)
		return studioMap{ProductReport: report}, err
	}
	file := *model
	if file == "" {
		file = os.Getenv("CTHULHU_STUDIO_MODEL")
	}
	var raw []byte
	var err error
	if file != "" {
		if !filepath.IsAbs(file) {
			err = fmt.Errorf("se requiere la ruta absoluta del modelo")
		} else {
			raw, err = readBoundedFile(file, maxProductBytes)
			if err != nil || len(raw) == 0 {
				err = fmt.Errorf("no se pudo leer el modelo de producto")
			}
		}
	}
	var m studioMap
	if err == nil {
		m.ProductReport, err = productReport(raw, *topic)
	}
	if err != nil && *model == "" && file != "" {
		m.Omitted = true
		m.ProductReport, err = productReport(nil, *topic)
	}
	if err != nil && *model == "" && *topic == "" && m.Revision != "" && m.Project != "" {
		// Keep only identity. Never publish a partial inventory or model.
		m.ProductReport = app.ProductReport{ProductModel: app.ProductModel{Project: m.Project, Revision: m.Revision}}
		m.Unavailable = true
		return m, nil
	}
	return m, err
}

type studioMap struct {
	app.ProductReport
	Name                 string
	Omitted, Unavailable bool
}

func (m studioMap) HasRecommendation() bool {
	for _, c := range m.Claims {
		if c.Kind == "recommendation" {
			return true
		}
	}
	return false
}

type studioSection struct {
	Key, Title string
	Claims     []app.ProductClaim
}

func (m studioMap) Sections() []studioSection {
	var sections []studioSection
	for _, kind := range []struct{ key, title string }{
		{"actor", "Actores"}, {"process", "Procesos"}, {"capability", "Capacidades"},
		{"component", "Componentes"}, {"rule", "Reglas"}, {"decision", "Decisiones"}, {"conflict", "Contradicciones"}, {"recommendation", "Intervenciones propuestas"},
	} {
		s := studioSection{Key: kind.key, Title: kind.title}
		for _, c := range m.Claims {
			if c.Kind == kind.key {
				s.Claims = append(s.Claims, c)
			}
		}
		if len(s.Claims) > 0 {
			sections = append(sections, s)
		}
	}
	return sections
}

func (m studioMap) StateLabel(state string) string {
	return map[string]string{"implemented": "Código y prueba citados", "documented": "Declaración documental", "hypothesis": "Hipótesis", "unknown": "Sin determinar", "conflicting": "En conflicto"}[state]
}
