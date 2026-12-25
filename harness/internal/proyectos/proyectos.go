// Package proyectos es la lista de proyectos que el responsable da de alta en esta máquina. No
// explora el disco: solo existe lo que se registró a mano. Darlo de baja no toca sus archivos.
package proyectos

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"time"
	"unicode"

	"orq/internal/gitx"
	"orq/internal/orqdir"
	"orq/internal/state"
)

type Proyecto struct {
	ID        string    `json:"id"`
	Nombre    string    `json:"nombre"`
	Ruta      string    `json:"ruta"`
	Proposito string    `json:"proposito"`
	Alta      time.Time `json:"alta"`
}

var idValido = regexp.MustCompile(`^[a-z0-9]+(-[a-z0-9]+)*$`)

func dir() string { return filepath.Join(state.Dir(), "proyectos") }

func archivo(id string) string { return filepath.Join(dir(), id+".json") }

// Raiz da el checkout principal que contiene la ruta. Un worktree de un agente no es un proyecto.
func Raiz(ruta string) (string, error) {
	abs, err := filepath.Abs(ruta)
	if err == nil {
		abs, err = filepath.EvalSymlinks(abs)
	}
	if err != nil {
		return "", err
	}
	out, err := gitx.Principal(context.Background(), abs, "rev-parse", "--path-format=absolute", "--show-toplevel", "--git-dir", "--git-common-dir")
	v := strings.Split(out, "\n")
	if err != nil || len(v) != 3 {
		return "", fmt.Errorf("%s no es un repositorio Git", abs)
	}
	if v[1] != v[2] {
		return "", fmt.Errorf("%s es un worktree. Da de alta la carpeta principal", abs)
	}
	return v[0], nil
}

func texto(campo, v string, max int) (string, error) {
	v = strings.TrimSpace(v)
	if v == "" || len([]rune(v)) > max || strings.IndexFunc(v, func(r rune) bool { return unicode.IsControl(r) || unicode.Is(unicode.Cf, r) }) >= 0 {
		return "", fmt.Errorf("%s: una línea de 1 a %d caracteres", campo, max)
	}
	return v, nil
}

func identificador(nombre string) string {
	sin := strings.NewReplacer("á", "a", "é", "e", "í", "i", "ó", "o", "ú", "u", "ü", "u", "ñ", "n").Replace(strings.ToLower(nombre))
	return strings.Join(strings.FieldsFunc(sin, func(r rune) bool { return (r < 'a' || r > 'z') && (r < '0' || r > '9') }), "-")
}

// Alta registra una carpeta. La llama solo la orden que ejecuta el responsable.
func Alta(ruta, nombre, proposito string) (Proyecto, error) {
	var p Proyecto
	var err error
	if p.Nombre, err = texto("nombre", nombre, 60); err != nil {
		return p, err
	}
	if p.Proposito, err = texto("proposito", proposito, 300); err != nil {
		return p, err
	}
	if p.ID = identificador(p.Nombre); !idValido.MatchString(p.ID) {
		return p, errors.New("el nombre necesita letras o números")
	}
	if p.Ruta, err = Raiz(ruta); err != nil {
		return p, err
	}
	if err = os.MkdirAll(dir(), 0700); err != nil {
		return p, err
	}
	soltar, err := orqdir.Candado(filepath.Join(dir(), "registro"))
	if err != nil {
		return p, err
	}
	defer soltar()
	todos, err := Listar()
	if err != nil {
		return p, err
	}
	for _, o := range todos {
		if o.ID == p.ID || o.Ruta == p.Ruta {
			return p, fmt.Errorf("ya existe %s (%s) en %s. Para cambiarlo, dale de baja antes", o.ID, o.Nombre, o.Ruta)
		}
	}
	p.Alta = time.Now().UTC().Truncate(time.Second)
	raw, err := json.MarshalIndent(p, "", "  ")
	if err != nil {
		return p, err
	}
	return p, orqdir.WriteAtomic(archivo(p.ID), append(raw, '\n'))
}

// Listar los da por nombre. Un registro ilegible es un error con su nombre, no un hueco en la lista.
func Listar() ([]Proyecto, error) {
	ds, err := os.ReadDir(dir())
	if err != nil && !os.IsNotExist(err) {
		return nil, err
	}
	out := []Proyecto{}
	var fallos error
	for _, d := range ds {
		id, ok := strings.CutSuffix(d.Name(), ".json")
		if !ok || !idValido.MatchString(id) {
			continue
		}
		var p Proyecto
		raw, err := os.ReadFile(archivo(id))
		if err == nil {
			err = json.Unmarshal(raw, &p)
		}
		if err == nil && (p.ID != id || p.Nombre == "" || !filepath.IsAbs(p.Ruta)) {
			err = errors.New("registro incompleto")
		}
		if err != nil {
			fallos = errors.Join(fallos, fmt.Errorf("proyecto %s: %w", id, err))
			continue
		}
		out = append(out, p)
	}
	slices.SortFunc(out, func(a, b Proyecto) int { return strings.Compare(a.ID, b.ID) })
	return out, fallos
}

// De da el proyecto registrado en esa carpeta principal exacta, o nil.
func De(raiz string) (*Proyecto, error) {
	todos, err := Listar()
	for _, p := range todos {
		if p.Ruta == raiz {
			return &p, nil
		}
	}
	return nil, err
}

func Buscar(id string) (Proyecto, error) {
	todos, err := Listar()
	for _, p := range todos {
		if p.ID == id {
			return p, nil
		}
	}
	return Proyecto{}, errors.Join(fmt.Errorf("no hay ningún proyecto %q", id), err)
}

// Baja olvida el registro y nada más.
func Baja(id string) (Proyecto, error) {
	p, err := Buscar(id)
	if err != nil {
		return p, err
	}
	return p, os.Remove(archivo(p.ID))
}
