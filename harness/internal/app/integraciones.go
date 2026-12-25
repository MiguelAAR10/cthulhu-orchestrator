package app

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os/exec"
	"strings"
	"time"

	"orq/internal/ghx"
	"orq/internal/gitx"
	"orq/internal/linearx"
)

// Estados de una integración. Lo que no se pudo comprobar no se da por conectado ni por roto.
const (
	Conectada     = "conectada"
	FaltaAlgo     = "falta algo"
	plazoConexion = 10 * time.Second
	permisoTuyo   = "Tu sí a cada tarjeta"
)

// Integracion cuenta con qué habla Cthulhu y hasta dónde llega. Nunca lleva una clave.
type Integracion struct {
	ID      string   `json:"id"`
	Nombre  string   `json:"nombre"`
	Estado  string   `json:"estado"`
	Detalle string   `json:"detalle"`
	Lee     []string `json:"lee"`
	Escribe []string `json:"escribe"` // vacío: nada
	Permiso string   `json:"permiso"` // qué hace falta para que escriba
	Acceso  string   `json:"acceso"`  // hasta dónde deja llegar la cuenta, si se sabe
	Orden   string   `json:"orden,omitempty"`
}

func (s Encargos) IntegracionGit(ctx context.Context) Integracion {
	i := Integracion{ID: "git", Nombre: "Git", Lee: []string{"Los commits, las ramas y los archivos del proyecto"},
		Escribe: []string{"Una rama encargo/ID por misión, en una carpeta aparte", "Los commits de esa rama"}, Permiso: permisoTuyo, Acceso: "Esta máquina"}
	ctx, cancel := context.WithTimeout(ctx, plazoConexion)
	defer cancel()
	out, err := gitx.Principal(ctx, s.root, "rev-parse", "--short", "HEAD")
	if err != nil {
		i.Estado, i.Detalle = FaltaAlgo, "No hay ningún commit que leer, o Git no responde"
		return i
	}
	i.Estado, i.Detalle = Conectada, "Último commit "+out
	return i
}

func (s Encargos) IntegracionGitHub(ctx context.Context) Integracion {
	i := Integracion{ID: "github", Nombre: "GitHub", Lee: []string{"Los issues que pidas", "El repositorio, sus PR y sus comprobaciones"},
		Escribe: []string{"La rama de una misión entregada", "Un PR en borrador"}, Permiso: "Tu sí a la tarjeta de publicación, en tu terminal", Acceso: Desconocido}
	raw, err := ghx.Salida(ctx, s.root, plazoConexion, "repo", "view", "--json", "nameWithOwner,visibility,viewerPermission")
	switch {
	case errors.Is(err, exec.ErrNotFound):
		i.Estado, i.Detalle, i.Orden = FaltaAlgo, "Falta gh, la herramienta de GitHub", "sudo apt install gh"
	case errors.Is(err, ghx.ErrSinRespuesta):
		i.Estado, i.Detalle = Desconocido, "GitHub no respondió a tiempo"
	case err != nil && strings.HasSuffix(err.Error(), "exit 4"):
		i.Estado, i.Detalle, i.Orden = FaltaAlgo, "gh no tiene sesión en GitHub", "gh auth login"
	case err != nil:
		i.Estado, i.Detalle, i.Orden = Desconocido, "gh no pudo leer el repositorio: no está en GitHub, no hay permiso o falló la red", "gh repo view"
	default:
		var r struct{ NameWithOwner, Visibility, ViewerPermission string }
		if json.Unmarshal(raw, &r) != nil || r.NameWithOwner == "" {
			i.Estado, i.Detalle = Desconocido, "gh respondió algo ilegible"
			return i
		}
		i.Estado, i.Detalle = Conectada, r.NameWithOwner
		if v, ok := map[string]string{"PUBLIC": "público", "PRIVATE": "privado", "INTERNAL": "interno"}[r.Visibility]; ok {
			i.Detalle += " · " + v
		}
		if a, ok := map[string]string{"ADMIN": "Administrar", "MAINTAIN": "Mantener", "WRITE": "Escribir", "TRIAGE": "Ordenar issues", "READ": "Leer"}[r.ViewerPermission]; ok {
			i.Acceso = a
		}
	}
	return i
}

func IntegracionLinear(ctx context.Context) Integracion {
	i := Integracion{ID: "linear", Nombre: "Linear", Lee: []string{"Las tareas que pidas y sus comentarios"}, Escribe: []string{},
		Permiso: "Cthulhu no escribe en Linear", Acceso: Desconocido}
	var d struct{ Viewer struct{ ID string } }
	err := linearx.Consultar(ctx, plazoConexion, `query { viewer { id } }`, nil, &d)
	switch {
	case errors.Is(err, linearx.ErrSinClave):
		i.Estado, i.Detalle = FaltaAlgo, "Falta "+linearx.Clave+" en el entorno de quien ejecuta Cthulhu"
	case errors.Is(err, linearx.ErrClave):
		i.Estado, i.Detalle = FaltaAlgo, err.Error()
	case err != nil:
		i.Estado, i.Detalle = Desconocido, err.Error()
	case d.Viewer.ID == "":
		i.Estado, i.Detalle = Desconocido, "Linear no dijo de quién es la clave"
	default:
		i.Estado, i.Detalle = Conectada, "Linear acepta la clave"
	}
	return i
}

func IntegracionHerdr(ctx context.Context) Integracion {
	i := Integracion{ID: "herdr", Nombre: "Herdr", Lee: []string{"Nombre, estado y carpeta de las sesiones abiertas"}, Escribe: []string{},
		Permiso: "Studio nunca lee ni escribe en esas terminales", Acceso: "Esta máquina"}
	as, err := SesionesHerdr(ctx)
	switch {
	case errors.Is(err, exec.ErrNotFound):
		i.Estado, i.Detalle = FaltaAlgo, "Herdr no está instalado"
	case err != nil:
		i.Estado, i.Detalle = Desconocido, "Herdr no responde: puede estar cerrado"
	case len(as) == 1:
		i.Estado, i.Detalle = Conectada, "1 sesión abierta en la máquina"
	default:
		i.Estado, i.Detalle = Conectada, fmt.Sprintf("%d sesiones abiertas en la máquina", len(as))
	}
	return i
}
