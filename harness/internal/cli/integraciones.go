package cli

import (
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"strings"
	"sync"
	"time"

	"orq/internal/app"
	"orq/internal/identidad"
)

type integracionesProyecto struct {
	Comprobado    time.Time         `json:"comprobado"`
	Integraciones []app.Integracion `json:"integraciones"`
}

// leerIntegraciones comprueba cada una sin escribir nada. Las que salen a la red van a la vez.
// Hay que estar ya en la carpeta del proyecto.
func leerIntegraciones(ctx context.Context, s app.Encargos) integracionesProyecto {
	pruebas := []func() app.Integracion{
		func() app.Integracion { return s.IntegracionGit(ctx) },
		integracionClaude,
		func() app.Integracion { return s.IntegracionGitHub(ctx) },
		func() app.Integracion { return app.IntegracionLinear(ctx) },
		integracionBrain,
		func() app.Integracion { return app.IntegracionHerdr(ctx) },
	}
	v := integracionesProyecto{Comprobado: time.Now(), Integraciones: make([]app.Integracion, len(pruebas))}
	var todas sync.WaitGroup
	for i, f := range pruebas {
		todas.Go(func() { v.Integraciones[i] = f() })
	}
	todas.Wait()
	return v
}

const reposoIntegraciones = 5 * time.Minute

// integracionesStudio guarda la última lectura por proyecto: la página se relee cada pocos segundos
// y no debe consultar GitHub ni Linear cada vez. Solo se usa con el turno de Studio.
type integracionesStudio map[string]integracionesProyecto

func (c integracionesStudio) leer(ctx context.Context, s app.Encargos) integracionesProyecto {
	if v, ok := c[s.Raiz()]; ok && time.Since(v.Comprobado) < reposoIntegraciones {
		return v
	}
	v := leerIntegraciones(context.WithoutCancel(ctx), s) // cerrar la pestaña no deja un fallo guardado
	c[s.Raiz()] = v
	return v
}

func integracionClaude() app.Integracion {
	r := revisarClaude()
	i := app.Integracion{ID: "claude", Nombre: "Claude Code", Lee: []string{"La tarjeta aprobada y los archivos de su copia de trabajo"},
		Escribe: []string{"Los archivos que la tarjeta permite, en esa copia"}, Permiso: "Tu sí a cada tarjeta", Acceso: app.Desconocido,
		Estado: app.Desconocido, Detalle: r.Estado + ". Instalado, pero aquí no se comprueba si su sesión está iniciada"}
	if r.Falta {
		i.Estado, i.Detalle, i.Orden = app.FaltaAlgo, r.Estado, r.Orden
	}
	return i
}

func integracionBrain() app.Integracion {
	i := app.Integracion{ID: "brain", Nombre: "Brain", Lee: []string{"Las decisiones guardadas de este proyecto"}, Escribe: []string{"Notas propuestas"},
		Permiso: "Una nota propuesta no cuenta hasta que la adoptas en tu terminal", Acceso: "Esta máquina"}
	if vinculo, err := brainArgs("brain"); err == nil && len(vinculo) == 0 {
		i.Estado, i.Detalle, i.Orden = app.FaltaAlgo, "Este proyecto no tiene Brain", identidad.Comando()+" brain crear mi-proyecto"
		return i
	}
	b, err := abrirBrain()
	if err != nil {
		i.Estado, i.Detalle = app.FaltaAlgo, "No se puede abrir: "+err.Error()
		return i
	}
	defer b.root.Close()
	notas, malas, err := b.notas()
	if err != nil {
		i.Estado, i.Detalle = app.Desconocido, "No se pudieron leer sus notas: "+err.Error()
		return i
	}
	i.Estado, i.Detalle = app.Conectada, plural(len(notas), "nota", "notas")
	if len(malas) > 0 {
		i.Detalle += " y " + plural(len(malas), "ilegible", "ilegibles")
	}
	return i
}

func runIntegraciones(args []string, out, errs io.Writer) int {
	if len(args) > 1 || len(args) == 1 && args[0] != "--json" {
		fmt.Fprintf(errs, "uso: %s integraciones [--json]\n", identidad.Comando())
		return 2
	}
	s, err := app.AbrirEncargos()
	if err != nil {
		fmt.Fprintln(errs, identidad.Comando()+" integraciones:", err)
		return 1
	}
	v := leerIntegraciones(context.Background(), s)
	if len(args) == 1 {
		err = escribirJSON(out, v)
	} else {
		for _, i := range v.Integraciones {
			fmt.Fprintf(out, "%-12s %s · %s\n    Lee: %s\n    Escribe: %s\n    Permiso: %s · Acceso de la cuenta: %s\n", i.Nombre, i.Estado, i.Detalle,
				strings.Join(i.Lee, ". "), cmp.Or(strings.Join(i.Escribe, ". "), "nada"), i.Permiso, i.Acceso)
			if i.Orden != "" {
				fmt.Fprintf(out, "    Mira o arregla con: %s\n", i.Orden)
			}
		}
	}
	if err != nil {
		fmt.Fprintln(errs, identidad.Comando()+" integraciones:", err)
		return 1
	}
	return 0
}

func escribirJSON(out io.Writer, v any) error {
	enc := json.NewEncoder(out)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", "  ")
	return enc.Encode(v)
}

// skillDinamica es una aprendida trabajando, con los casos de los que salió.
type skillDinamica struct {
	Nombre  string      `json:"nombre"`
	Version string      `json:"version"`
	Huella  string      `json:"huella"`
	Estado  string      `json:"estado"`
	Que     string      `json:"que"`
	Origen  []casoSkill `json:"origen"`
	Usos    *int        `json:"usos"` // null: desconocido
}

type usoSkills struct {
	Agentes   []app.AgenteHerramientas `json:"agentes"`
	Dinamicas []skillDinamica          `json:"dinamicas"`
	Misiones  []app.MisionSkills       `json:"misiones"`
	Usadas    string                   `json:"herramientas_usadas"` // hoy nadie lo registra
}

// leerUsoSkills une lo que cada papel puede usar, lo que cada misión llevaba y de dónde se aprendió.
func leerUsoSkills(x proyectoStudio, s app.Encargos) (usoSkills, error) {
	v := usoSkills{Dinamicas: []skillDinamica{}, Usadas: app.Desconocido}
	var fallos error
	var err error
	if v.Agentes, err = s.AgentesConfigurados(); err != nil {
		fallos = errors.Join(fallos, err)
	}
	if v.Misiones, err = s.UsoSkills(); err != nil {
		fallos = errors.Join(fallos, err)
	}
	fichas, err := aprendidasDe(x, s)
	for _, f := range fichas {
		v.Dinamicas = append(v.Dinamicas, skillDinamica{f.Nombre, f.Numero, f.Huella, f.Estado, f.Descripcion, f.Casos, f.Usos})
	}
	return v, errors.Join(fallos, err)
}

func usoDeSkills(args []string, out io.Writer) error {
	if len(args) > 1 || len(args) == 1 && args[0] != "--json" {
		return errors.New("uso: " + identidad.Comando() + " skills uso [--json]")
	}
	s, err := app.AbrirEncargos()
	if err != nil {
		return err
	}
	v, err := leerUsoSkills(proyectoStudio{ID: aqui, Ruta: s.Raiz()}, s)
	if len(args) == 1 {
		return errors.Join(escribirJSON(out, v), err)
	}
	fmt.Fprintln(out, "Lo que puede usar cada agente. Lo que usó de verdad no se registra.")
	for _, a := range v.Agentes {
		skills := "no recibe skills"
		if a.RecibeSkills {
			skills = "recibe las de la tarjeta"
		}
		fmt.Fprintf(out, "  %s (%s %s): %s · %s · %s\n", a.Rol, a.Proveedor, a.Modelo, cmp.Or(strings.Join(a.Herramientas, ", "), app.Desconocido), a.Limite, skills)
	}
	fmt.Fprintln(out, "\nSkills aprendidas")
	for _, d := range v.Dinamicas {
		var casos []string
		for _, c := range d.Origen {
			casos = append(casos, strings.ToLower(c.Clase)+" «"+c.Texto+"»")
		}
		usos := app.Desconocido
		if d.Usos != nil {
			usos = fmt.Sprint(*d.Usos)
		}
		fmt.Fprintf(out, "  %s %s · %s · usos: %s · sale de %s\n", d.Nombre, d.Version, d.Estado, usos, cmp.Or(strings.Join(casos, ", "), app.Desconocido))
	}
	if len(v.Dinamicas) == 0 {
		fmt.Fprintln(out, "  Ninguna todavía.")
	}
	fmt.Fprintln(out, "\nPor misión")
	for _, m := range v.Misiones {
		var ss []string
		for _, k := range m.Skills {
			ss = append(ss, fmt.Sprintf("%s v%d (%s)", k.Nombre, k.Version, k.Entrega))
		}
		fmt.Fprintf(out, "  %s %s · %s\n", m.ID, m.Titulo, cmp.Or(strings.Join(ss, ", "), "sin skills en la tarjeta"))
	}
	if len(v.Misiones) == 0 {
		fmt.Fprintln(out, "  Ninguna todavía.")
	}
	return err
}
