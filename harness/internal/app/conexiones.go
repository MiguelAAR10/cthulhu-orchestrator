package app

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"time"

	"orq/internal/sysinfo"
	"orq/internal/terminal"
	"orq/internal/terminal/herdr"
)

// Estados de una conexión. Lo que no se pudo comprobar con certeza es desconocido, nunca conectado.
const (
	Conectado    = "conectado"
	Desconectado = "desconectado"
	// PlazoConsulta es lo más que espera cada consulta externa: Studio contesta en menos de 300 ms.
	PlazoConsulta = 250 * time.Millisecond
	puertoSSH     = 22
)

// Conexion es lo común a las tres: cómo está, por qué y cuándo se miró.
type Conexion struct {
	Estado     string    `json:"estado"` // conectado | desconectado | desconocido
	Motivo     string    `json:"motivo"`
	Comprobado time.Time `json:"comprobado"`
}

// AgenteHerdr es lo que se enseña de una sesión: nunca su terminal, su título ni una ruta completa.
type AgenteHerdr struct {
	Nombre      string `json:"nombre"`
	Tipo        string `json:"tipo"`         // claude, codex…; desconocido si herdr no lo dice
	Estado      string `json:"estado"`       // trabajando | esperando | descansando | desconocido
	EstadoHerdr string `json:"estado_herdr"` // tal cual lo da herdr
	Proyecto    string `json:"proyecto"`
	Carpeta     string `json:"carpeta"` // relativa al proyecto: «.» es su raíz
	Espacio     string `json:"espacio"` // nombre visible del espacio de herdr
}

// EspacioHerdr es un espacio de herdr con agentes del proyecto.
type EspacioHerdr struct {
	Nombre  string `json:"nombre"`
	Estado  string `json:"estado"`
	Paneles int    `json:"paneles"`
	Agentes int    `json:"agentes_del_proyecto"`
}

type ConexionHerdr struct {
	Conexion
	SesionEnUso string         `json:"sesion_en_uso"`
	Sesiones    *int           `json:"sesiones"` // sesiones persistentes de herdr; nulo si no se supo
	Espacios    []EspacioHerdr `json:"espacios"`
	Agentes     []AgenteHerdr  `json:"agentes"`
	Fuera       *int           `json:"agentes_fuera_del_proyecto"` // solo se cuentan
}

type ConexionAtena struct {
	Conexion
	Sesion  string `json:"sesion,omitempty"` // nombre en herdr
	Trabajo string `json:"trabajo"`          // trabajando | esperando | descansando | desconocido
	Carpeta string `json:"carpeta,omitempty"`
}

type ConexionTunel struct {
	Conexion
	Puerto        int   `json:"puerto_studio"`
	SSH           *int  `json:"conexiones_ssh"` // entrantes y establecidas; nulo si no se pudo leer
	StudioEscucha *bool `json:"studio_escucha"`
	Reenvia       *bool `json:"reenvia_studio"` // nulo: no se puede saber
}

// Conexiones es el dato /api/conexiones.
type Conexiones struct {
	Comprobado time.Time     `json:"comprobado"`
	Herdr      ConexionHerdr `json:"herdr"`
	Atena      ConexionAtena `json:"atena"`
	Tunel      ConexionTunel `json:"tunel"`
}

// ProyectoConexion es un proyecto donde buscar sesiones. Ruta no sale nunca en la respuesta.
type ProyectoConexion struct{ ID, Nombre, Ruta string }

// fuentesConexion son el herdr y el /proc que se consultan; se cambian en pruebas.
type fuentesConexion struct {
	herdr *herdr.Driver
	proc  string
}

// LeerConexiones comprueba herdr, la terminal de Atena y el túnel SSH. Solo lee, y a la vez.
func LeerConexiones(ctx context.Context, ps []ProyectoConexion, puerto int) Conexiones {
	return leerConexiones(ctx, fuentesConexion{herdr.Nuevo(), "/proc"}, ps, puerto)
}

func leerConexiones(ctx context.Context, f fuentesConexion, ps []ProyectoConexion, puerto int) Conexiones {
	ahora := time.Now()
	ps = raicesReales(ps)
	var (
		agentes  []herdr.Agente
		errAg    error
		espacios []herdr.Espacio
		sesiones []herdr.SesionHerdr
		errSes   error
		claude   bool
		errProc  error
		tunel    ConexionTunel
		todas    sync.WaitGroup
	)
	ctx, cancel := context.WithTimeout(ctx, PlazoConsulta)
	defer cancel()
	todas.Go(func() { agentes, errAg = f.herdr.Agentes(ctx) })
	todas.Go(func() { espacios, _ = f.herdr.Espacios(ctx) })
	todas.Go(func() { sesiones, errSes = f.herdr.Sesiones(ctx) })
	todas.Go(func() {
		var rs []string
		for _, p := range ps {
			rs = append(rs, p.Ruta)
		}
		claude, errProc = sysinfo.ProcesosCon(f.proc, "claude", rs)
	})
	todas.Go(func() { tunel = leerTunel(f.proc, puerto, ahora) })
	todas.Wait()

	v := Conexiones{Comprobado: ahora, Tunel: tunel}
	v.Herdr = conexionHerdr(agentes, errAg, espacios, sesiones, errSes, f.herdr.SesionEnUso(), ps, ahora)
	v.Atena = conexionAtena(agentes, errAg, claude, errProc, ps, ahora)
	return v
}

// raicesReales resuelve enlaces para comparar con la carpeta que da herdr.
func raicesReales(ps []ProyectoConexion) []ProyectoConexion {
	out := make([]ProyectoConexion, 0, len(ps))
	for _, p := range ps {
		if p.Ruta == "" {
			continue
		}
		if r, err := filepath.EvalSymlinks(p.Ruta); err == nil {
			p.Ruta = r
		}
		out = append(out, p)
	}
	return out
}

// deProyecto da el proyecto más interno que contiene la carpeta y la carpeta relativa a él.
func deProyecto(ps []ProyectoConexion, carpeta string) (ProyectoConexion, string, bool) {
	if carpeta == "" {
		return ProyectoConexion{}, "", false
	}
	if r, err := filepath.EvalSymlinks(carpeta); err == nil {
		carpeta = r
	}
	var mejor ProyectoConexion
	rel := ""
	for _, p := range ps {
		if r, err := filepath.Rel(p.Ruta, carpeta); err == nil && relativeTo(carpeta, p.Ruta) && len(p.Ruta) > len(mejor.Ruta) {
			mejor, rel = p, r
		}
	}
	return mejor, rel, mejor.Ruta != ""
}

// TrabajoHerdr traduce el estado de herdr a lo que enseña Studio.
func TrabajoHerdr(estado string) string {
	switch estado {
	case "working":
		return "trabajando"
	case "blocked":
		return "esperando"
	case "idle", "done":
		return "descansando"
	}
	return Desconocido
}

func motivoHerdr(err error) (string, string) {
	switch {
	case errors.Is(err, exec.ErrNotFound):
		return Desconectado, "Herdr no está instalado en esta máquina"
	case errors.Is(err, terminal.ErrDesconocido):
		return Desconocido, fmt.Sprintf("Herdr no respondió en %d ms", PlazoConsulta.Milliseconds())
	}
	return Desconectado, "Herdr respondió con un error: su servidor puede estar cerrado"
}

func conexionHerdr(as []herdr.Agente, err error, es []herdr.Espacio, ss []herdr.SesionHerdr, errSes error, enUso string, ps []ProyectoConexion, ahora time.Time) ConexionHerdr {
	v := ConexionHerdr{Conexion: Conexion{Comprobado: ahora}, Espacios: []EspacioHerdr{}, Agentes: []AgenteHerdr{}}
	if errSes == nil {
		n := len(ss)
		v.Sesiones = &n
		if enUso == "" {
			for _, s := range ss {
				if s.PorDefecto {
					enUso = s.Nombre
				}
			}
		}
	}
	v.SesionEnUso = cmp.Or(enUso, Desconocido)
	if err != nil {
		v.Estado, v.Motivo = motivoHerdr(err)
		v.Espacios, v.Agentes = nil, nil // no se sabe: no es una lista vacía
		return v
	}
	nombreEspacio := map[string]herdr.Espacio{}
	for _, e := range es {
		nombreEspacio[e.ID] = e
	}
	fuera := 0
	porEspacio := map[string]int{}
	for _, a := range as {
		p, rel, ok := deProyecto(ps, a.Carpeta)
		if !ok {
			fuera++
			continue
		}
		porEspacio[a.Espacio]++
		v.Agentes = append(v.Agentes, AgenteHerdr{Nombre: cmp.Or(a.Nombre, "sin nombre"), Tipo: cmp.Or(a.Tipo, Desconocido), Estado: TrabajoHerdr(a.Estado),
			EstadoHerdr: cmp.Or(a.Estado, Desconocido), Proyecto: p.Nombre, Carpeta: rel, Espacio: cmp.Or(nombreEspacio[a.Espacio].Etiqueta, Desconocido)})
	}
	v.Fuera = &fuera
	for _, id := range slices.Sorted(func(yield func(string) bool) {
		for id := range porEspacio {
			if !yield(id) {
				return
			}
		}
	}) {
		e, hay := nombreEspacio[id]
		if !hay {
			continue
		}
		v.Espacios = append(v.Espacios, EspacioHerdr{Nombre: e.Etiqueta, Estado: TrabajoHerdr(e.Estado), Paneles: e.Paneles, Agentes: porEspacio[id]})
	}
	v.Estado = Conectado
	if len(ps) == 0 {
		v.Motivo = fmt.Sprintf("Herdr responde con %s; no hay proyecto donde filtrarlas", plural(fuera, "sesión", "sesiones"))
		return v
	}
	v.Motivo = fmt.Sprintf("Herdr responde: %s en el proyecto y %d fuera", plural(len(v.Agentes), "sesión", "sesiones"), fuera)
	return v
}

func plural(n int, uno, varios string) string {
	if n == 1 {
		return "1 " + uno
	}
	return fmt.Sprintf("%d %s", n, varios)
}

// conexionAtena busca la sesión de Atena sin leer su conversación: el nombre y la carpeta en herdr,
// y si no, un proceso claude abierto dentro del proyecto.
func conexionAtena(as []herdr.Agente, errAg error, claude bool, errProc error, ps []ProyectoConexion, ahora time.Time) ConexionAtena {
	v := ConexionAtena{Conexion: Conexion{Comprobado: ahora}, Trabajo: Desconocido}
	if len(ps) == 0 {
		v.Estado, v.Motivo = Desconocido, "No hay ningún proyecto donde buscarla"
		return v
	}
	if errAg == nil {
		for _, a := range as {
			p, rel, ok := deProyecto(ps, a.Carpeta)
			if !ok || !strings.HasPrefix(strings.ToLower(a.Nombre), "atena") {
				continue
			}
			v.Estado, v.Sesion, v.Trabajo, v.Carpeta = Conectado, a.Nombre, TrabajoHerdr(a.Estado), rel
			v.Motivo = "Su sesión está abierta en Herdr, en " + p.Nombre
			if v.Trabajo == "trabajando" {
				break
			}
		}
		if v.Estado == Conectado {
			return v
		}
	}
	switch {
	case errProc != nil && errAg != nil:
		v.Estado, v.Motivo = Desconocido, "Ni Herdr ni la lista de procesos responden"
	case claude && errAg != nil:
		v.Estado, v.Motivo = Desconocido, "Hay Claude abierto en el proyecto, pero Herdr no responde y no se sabe si es Atena"
	case claude:
		v.Estado, v.Motivo = Desconocido, "Hay Claude abierto en el proyecto, pero ninguna sesión de Herdr se llama atena"
	case errProc != nil:
		v.Estado, v.Motivo = Desconocido, "Herdr no tiene su sesión y la lista de procesos no se pudo leer"
	default:
		v.Estado, v.Motivo = Desconectado, "No hay ninguna sesión de Claude abierta en el proyecto"
	}
	return v
}

// leerTunel mira las conexiones TCP de la máquina. Un túnel -L solo deja rastro mientras el
// navegador tiene abierta una conexión al Studio: sin ella, con SSH abierto, es desconocido.
func leerTunel(proc string, puerto int, ahora time.Time) ConexionTunel {
	v := ConexionTunel{Conexion: Conexion{Comprobado: ahora, Estado: Desconocido}, Puerto: puerto}
	cs, err := sysinfo.ConexionesTCPDe(proc)
	if err != nil {
		v.Motivo = "No se pudieron leer las conexiones de la máquina"
		return v
	}
	ssh, escucha := 0, false
	var alStudio []sysinfo.ConexionTCP // de esta máquina hacia el puerto del Studio
	for _, c := range cs {
		switch {
		case c.Establecida && c.PuertoLocal == puertoSSH:
			ssh++
		case c.Escucha && c.PuertoLocal == puerto:
			escucha = true
		case c.Establecida && c.PuertoRemoto == puerto && c.RemotoLoopback && c.LocalLoopback:
			alStudio = append(alStudio, c)
		}
	}
	v.SSH, v.StudioEscucha = &ssh, &escucha
	if ssh == 0 {
		no := false
		v.Estado, v.Motivo, v.Reenvia = Desconectado, "No hay ninguna conexión SSH establecida con esta máquina", &no
		return v
	}
	if len(alStudio) > 0 {
		duenos := sysinfo.DuenosSockets(proc, func(c string) bool { return strings.HasPrefix(c, "sshd") })
		for _, c := range alStudio {
			if _, ok := duenos[c.Inodo]; ok {
				si := true
				v.Estado, v.Reenvia = Conectado, &si
				v.Motivo = fmt.Sprintf("Una conexión SSH reenvía el puerto %d del Studio", puerto)
				return v
			}
		}
	}
	v.Motivo = fmt.Sprintf("Hay %s, pero un túnel solo se ve mientras el navegador usa el Studio", plural(ssh, "conexión SSH", "conexiones SSH"))
	if !escucha {
		v.Motivo = fmt.Sprintf("Hay %s, pero el Studio no escucha en el puerto %d", plural(ssh, "conexión SSH", "conexiones SSH"), puerto)
	}
	return v
}
