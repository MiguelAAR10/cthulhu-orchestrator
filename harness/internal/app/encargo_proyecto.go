package app

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"orq/internal/gitx"
	"orq/internal/proyectos"
	"orq/internal/sysinfo"
	"orq/internal/vida"
)

// identidadProyecto se copia en la propuesta: el sí vale para este proyecto y esta carpeta.
type identidadProyecto struct {
	ID        string `json:"id,omitempty"` // vacío si no está dado de alta
	Nombre    string `json:"nombre"`
	Proposito string `json:"proposito,omitempty"`
	Ruta      string `json:"ruta"`
}

func (s Encargos) identidad() (*identidadProyecto, error) {
	p, err := proyectos.De(s.root)
	if err != nil {
		return nil, err
	}
	if p == nil {
		return &identidadProyecto{Nombre: filepath.Base(s.root), Ruta: s.root}, nil
	}
	return &identidadProyecto{p.ID, p.Nombre, p.Proposito, p.Ruta}, nil
}

// mismoProyecto impide que una misión corra en una carpeta que no es la de su proyecto: un
// encargo copiado a otro repositorio, una carpeta movida o un proyecto dado de baja.
func (s Encargos) mismoProyecto(e EstadoEncargo) error {
	raiz, err := os.ReadFile(rutaRegistro(e.ID))
	if err != nil {
		return fmt.Errorf("no se sabe a qué carpeta pertenece este encargo: %w", err)
	}
	if string(raiz) != s.root {
		return fmt.Errorf("este encargo es de %s y no de %s", raiz, s.root)
	}
	p := e.Propuesta.Proyecto
	if p == nil {
		return nil // propuesto antes de que existiera la identidad
	}
	if p.Ruta != s.root {
		return fmt.Errorf("este encargo es del proyecto «%s», en %s, y no de %s", p.Nombre, p.Ruta, s.root)
	}
	if p.ID == "" {
		return nil
	}
	actual, err := proyectos.De(s.root)
	if err != nil {
		return err
	}
	if actual == nil || actual.ID != p.ID {
		return fmt.Errorf("el proyecto «%s» ya no está dado de alta en %s", p.Nombre, s.root)
	}
	return nil
}

// presentar dice a cada agente quién es y para qué proyecto trabaja. Las reglas son las que el
// propio proyecto tiene en Git, no las de otro ni las de esta máquina.
func (e EstadoEncargo) presentar(papel string) string {
	p := e.Propuesta.Proyecto
	if p == nil {
		return ""
	}
	var b strings.Builder
	fmt.Fprintf(&b, "Eres el %s del proyecto «%s».\n", papel, p.Nombre)
	fmt.Fprintf(&b, "- Propósito del proyecto: %s\n", cmp.Or(p.Proposito, "desconocido, no está dado de alta"))
	fmt.Fprintf(&b, "- Carpeta del proyecto: %s. Trabajas en la carpeta actual, que es una copia suya.\n", p.Ruta)
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	reglas, err := gitx.Principal(ctx, p.Ruta, "ls-tree", "--name-only", e.Propuesta.Base, "--", "AGENTS.md", "CLAUDE.md", "CONTEXT.md", "docs/CONSTRAINTS.md")
	switch {
	case err != nil:
		b.WriteString("- Reglas del proyecto: no se pudieron buscar. Si dudas, para y dilo.\n")
	case reglas == "":
		b.WriteString("- Reglas del proyecto: no tiene un archivo de reglas. Valen las de la tarjeta.\n")
	default:
		fmt.Fprintf(&b, "- Reglas del proyecto: lee antes %s. No amplían lo aprobado en la tarjeta.\n", strings.ReplaceAll(reglas, "\n", ", "))
	}
	b.WriteString("- No uses ni menciones otros proyectos: ni sus archivos, ni sus decisiones, ni sus encargos.\n\n")
	return b.String()
}

// encargosDe abre otro proyecto registrado solo para leer su cola.
func (s Encargos) encargosDe(p proyectos.Proyecto) (Encargos, error) {
	if raiz, err := proyectos.Raiz(p.Ruta); err != nil {
		return Encargos{}, err
	} else if raiz != p.Ruta {
		return Encargos{}, errors.New("la carpeta ya no es la raíz de un repositorio")
	}
	s.root = p.Ruta
	return s, nil
}

// cede dice si otro proyecto registrado va antes: tiene algo listo que cabe y menos trabajo en
// marcha. Si empatan, entra quien lleva más tiempo esperando. Es un orden total, así que nunca se
// ceden el paso mutuamente.
//
// Es cortesía, no seguridad: si el registro no se puede leer, cada proyecto sigue con su cola.
func (s Encargos) cede(yo EstadoEncargo, mios int) string {
	mio, err := proyectos.De(s.root)
	if err != nil || mio == nil {
		return ""
	}
	otros, err := proyectos.Listar()
	if err != nil {
		return ""
	}
	for _, p := range otros {
		if p.Ruta == s.root {
			continue
		}
		o, err := s.encargosDe(p)
		if err != nil {
			continue // carpeta ausente: no compite
		}
		n, err := o.aLaVez()
		if err != nil {
			continue
		}
		todos, err := o.todos()
		if err != nil {
			continue
		}
		cupos := repartir(todos, n, time.Now())
		suyos := enMarcha(todos)
		for _, e := range todos {
			c, espera := cupos[e.ID]
			if !espera || c.motivo != "" || cmp.Or(suyos-mios, e.espera.Compare(yo.espera), strings.Compare(p.ID, mio.ID)) >= 0 {
				continue
			}
			if o.mismoProyecto(e) != nil || !o.pideSitio(e) {
				continue // nadie lo está moviendo
			}
			if ocupada, err := o.cabe(e); err == nil && ocupada == "" {
				return "otro proyecto con menos trabajo en marcha entra antes" // sin nombrarlo aquí
			}
		}
	}
	return ""
}

func enMarcha(todos []EstadoEncargo) int {
	n := 0
	for _, e := range todos {
		if e.turno {
			n++
		}
	}
	return n
}

// pideSitio dice si hay un motor vivo esperando por este encargo, no uno por arrancar. El
// orquestador solo pide sitio mientras decide o prepara. En los demás pasos lo pide el ejecutor.
func (s Encargos) pideSitio(e EstadoEncargo) bool {
	if e.mision() && !e.aMano && (e.Etapa == "decidir" || e.Etapa == "preparar") && s.dirigida(e) {
		return true
	}
	f, err := e.candado(1)
	if err == nil {
		f.Close()
	}
	return err != nil
}

// ColaProyecto es la cola de un proyecto, o por qué no se pudo leer.
type ColaProyecto struct {
	Proyecto proyectos.Proyecto `json:"proyecto"`
	Cola     *Cola              `json:"cola,omitempty"`
	Error    string             `json:"error,omitempty"`
}

// ColaTodos lee solo los proyectos dados de alta, cada uno por separado.
func ColaTodos() ([]ColaProyecto, error) {
	ps, err := proyectos.Listar()
	out := []ColaProyecto{}
	for _, p := range ps {
		v := ColaProyecto{Proyecto: p}
		if c, err := ColaDe(p); err != nil {
			v.Error = err.Error()
		} else {
			v.Cola = &c
		}
		out = append(out, v)
	}
	return out, err
}

// ColaDe lee la cola de un proyecto registrado, se esté en la carpeta que se esté.
func ColaDe(p proyectos.Proyecto) (Cola, error) {
	base := Encargos{runStore{life: vida.Entorno{Raiz: RaizVida(), Ahora: time.Now}, machine: sysinfo.LeerMaquina}, 15 * time.Second}
	s, err := base.encargosDe(p)
	if err != nil {
		return Cola{}, err
	}
	return s.Cola()
}
