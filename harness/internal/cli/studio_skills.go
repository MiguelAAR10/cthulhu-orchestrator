package cli

import (
	"strings"

	"orq/internal/app"
	"orq/internal/habilidades"
	"orq/internal/identidad"
)

type casoSkill struct {
	Clase  string `json:"clase"`
	Texto  string `json:"texto"`
	ID     string `json:"id"`
	Enlace string `json:"-"`
}

type ordenSkill struct {
	Donde string `json:"donde"` // Terminal o Chat
	Texto string `json:"texto"`
	Para  string `json:"para"`
}

type fichaSkill struct {
	habilidades.Habilidad
	Clave    string      `json:"clave"`
	Proyecto string      `json:"proyecto,omitempty"`
	Origenes string      `json:"origen_claro"`
	Numero   string      `json:"numero"` // versión corta
	Huella   string      `json:"huella,omitempty"`
	Ensena   string      `json:"ensena,omitempty"` // el texto que reciben los agentes
	Casos    []casoSkill `json:"casos"`
	Orden    *ordenSkill `json:"orden"` // null: nada que hacer
	// La hora de la lectura cambia siempre: fuera de aquí, sin cambios se responde 304.
	Comprobada *struct{} `json:"comprobada,omitempty"`
}

// grupoSkills es una de las tres preguntas: qué se usa, qué espera al responsable y qué falla.
type grupoSkills struct {
	Clave   string       `json:"clave"`
	Nombre  string       `json:"nombre"`
	Explica string       `json:"explica"`
	Vacio   string       `json:"vacio"`
	Fichas  []fichaSkill `json:"fichas"`
}

type vistaSkills struct {
	Grupos        []grupoSkills `json:"grupos"`
	Retiradas     []fichaSkill  `json:"retiradas"`
	Personales    []fichaSkill  `json:"personales"`
	PersonalesMal int           `json:"personales_con_problemas"`
	Errores       []string      `json:"errores"`
	Uso           *usoSkills    `json:"uso"` // null: no se pudo leer
}

func (p *paginaStudio) verSkills() vistaSkills {
	p.leerSkills()
	v := vistaSkills{Grupos: []grupoSkills{
		{Clave: "esperan", Nombre: "Esperan tu decisión", Explica: "Ningún agente las recibe hasta que las adoptes.", Vacio: "Ninguna propuesta espera tu decisión."},
		{Clave: "uso", Nombre: "En uso", Explica: "Los agentes de este proyecto las siguen.", Vacio: "El proyecto no tiene ninguna en uso todavía."},
		{Clave: "problemas", Nombre: "Con problemas", Explica: "Conviene arreglarlas o retirarlas.", Vacio: "Ninguna del proyecto falla."},
	}, PersonalesMal: p.PersonalesMal, Retiradas: []fichaSkill{}, Personales: []fichaSkill{}, Errores: []string{}}
	for i := range v.Grupos {
		v.Grupos[i].Fichas = []fichaSkill{}
	}
	for _, g := range p.Skills {
		if g.Fallo != "" {
			v.Errores = append(v.Errores, g.Proyecto+": "+g.Fallo)
			continue
		}
		var x proyectoStudio
		for _, o := range p.Proyectos {
			if o.ID == g.ID {
				x = o
			}
		}
		titulos := map[string]string{}
		if s, err := x.abrir(); err == nil {
			titulos = s.Titulos()
		}
		ficha := func(hs []habilidades.Habilidad) (out []fichaSkill) {
			for _, h := range hs {
				out = append(out, nuevaFicha(h, x, titulos))
			}
			return out
		}
		v.Grupos[0].Fichas = append(v.Grupos[0].Fichas, ficha(g.Propuestas)...)
		v.Grupos[1].Fichas = append(v.Grupos[1].Fichas, ficha(g.Activas)...)
		v.Grupos[2].Fichas = append(v.Grupos[2].Fichas, ficha(g.Problemas)...)
		v.Retiradas = append(v.Retiradas, ficha(g.Fuera)...)
	}
	for _, h := range p.Personales {
		v.Personales = append(v.Personales, nuevaFicha(h, proyectoStudio{}, nil))
	}
	for _, x := range p.Proyectos {
		if x.Leido && x.Fallo != "" {
			v.Errores = append(v.Errores, x.Nombre+": "+x.Fallo)
		}
	}
	return v
}

func nuevaFicha(h habilidades.Habilidad, x proyectoStudio, titulos map[string]string) fichaSkill {
	f := fichaSkill{Habilidad: h, Casos: []casoSkill{}, Proyecto: x.Nombre, Numero: h.Version, Clave: strings.Join([]string{x.ID, h.Origen, h.Nombre, h.Version}, "-")}
	f.Clave = strings.NewReplacer(" ", "-", "/", "-").Replace(f.Clave)
	f.Origenes = map[string]string{"proyecto": "Escrita en el proyecto", "personal": "Tuya, para todos tus proyectos", "aprendida": "Aprendida trabajando"}[h.Origen]
	if f.Origenes == "" {
		f.Origenes = "Origen " + app.Desconocido
	}
	cmd := identidad.Comando()
	if h.Origen == "aprendida" {
		if n, huella, ok := strings.Cut(h.Version, " "); ok {
			f.Numero, f.Huella = n, huella
			if _, texto, err := habilidades.Ver(x.Ruta, huella); err == nil {
				f.Ensena = strings.TrimSpace(texto)
			}
		}
		for _, c := range h.Casos {
			tipo, id, _ := strings.Cut(c, ":")
			k := casoSkill{Clase: "Decisión", Texto: id, ID: id}
			if tipo == "encargo" {
				k = casoSkill{Clase: "Misión", Texto: id, ID: id}
				if t := titulos[id]; t != "" {
					k.Texto, k.Enlace = t, enlace("/mision/"+id, "p", x.ID)
				}
			}
			f.Casos = append(f.Casos, k)
		}
	}
	switch {
	case h.Estado == habilidades.Propuesta:
		f.Orden = &ordenSkill{Donde: "Terminal", Texto: cmd + " skills adoptar " + f.Huella, Para: "Si te convence, adóptala en la carpeta del proyecto"}
	case h.Estado == habilidades.Retirada:
		f.Orden = &ordenSkill{Donde: "Terminal", Texto: cmd + " skills adoptar " + f.Huella, Para: "Para volver a usarla"}
	case h.Estado == habilidades.Activa && h.Origen == "aprendida":
		f.Orden = &ordenSkill{Donde: "Terminal", Texto: cmd + " skills retirar " + h.Nombre, Para: "Si ya no te sirve, retírala"}
	case h.Estado != habilidades.Activa:
		f.Orden = &ordenSkill{Donde: "Chat", Texto: "/cthulhu Revisa la skill " + h.Nombre + " y propónme cómo arreglarla", Para: "Pide que la revisen"}
	}
	return f
}

// aprendidasDe da solo las que salieron del trabajo de este proyecto.
func aprendidasDe(x proyectoStudio, s app.Encargos) ([]fichaSkill, error) {
	lista, err := habilidades.Listar(x.Ruta)
	titulos := s.Titulos()
	var out []fichaSkill
	for _, h := range lista {
		if h.Origen == "aprendida" {
			out = append(out, nuevaFicha(h, x, titulos))
		}
	}
	return out, err
}
