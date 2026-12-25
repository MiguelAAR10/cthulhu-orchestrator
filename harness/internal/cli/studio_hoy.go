package cli

import (
	"context"
	_ "embed"
	"errors"
	"html/template"
	"io"
	"time"
)

//go:embed studio_hoy.html.tmpl
var hoyPage string

// barraPage es la cabecera común de las vistas.
//
//go:embed studio_barra.html.tmpl
var barraPage string

var hoyTemplate = template.Must(template.New("hoy").Funcs(template.FuncMap{
	"ruta": func(ruta, p string) string { return enlace(ruta, "p", p) },
}).Parse(hoyPage + barraPage))

type vistaHoy struct {
	paginaStudio
	Hoy    Hoy
	Grupos []grupoHoy
	Diag   *Diagnostico // solo con un proyecto elegido
}

type grupoHoy struct {
	Clave, Nombre, Vacio string
	Cosas                []CosaHoy
}

// pintarHoy escribe /hoy. Con un proyecto elegido añade su diagnóstico.
func (p *paginaStudio) pintarHoy(ctx context.Context, out io.Writer, planos *planosStudio) error {
	p.Titulo, p.Cada = "Hoy", 30
	v := vistaHoy{Hoy: p.leerHoy(time.Now())}
	v.Grupos = []grupoHoy{
		{"deciden", "Esperan tu decisión", "Nada espera tu decisión.", v.Hoy.Deciden},
		{"paradas", "Se pararon", "Nada está parado.", v.Hoy.Paradas},
		{"corren", "En marcha", "Nadie está trabajando.", v.Hoy.Corren},
		{"vencen", "Decisiones que vencen", "Ninguna vence en los próximos 30 días, entre las que se pudieron leer.", v.Hoy.Vencen},
	}
	if p.Sel.ID != "" {
		s, err := p.Sel.abrir()
		if err != nil {
			p.Error = err.Error()
		} else {
			plano := planos.leer(ctx, p.Sel.Ruta, "")
			var falla error
			if plano.Fallo != "" {
				falla = errors.New(plano.Fallo)
			}
			d := diagnosticar(ctx, p.Sel.Nombre, s, plano.Mapa, falla, time.Now())
			v.Diag = &d
		}
	}
	v.paginaStudio = *p
	v.Vista = "hoy" // solo para marcarla en la barra
	return hoyTemplate.Execute(out, v)
}
