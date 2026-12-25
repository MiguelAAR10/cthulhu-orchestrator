package habilidades

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"time"

	"orq/internal/gitx"
	"orq/internal/orqdir"
	"orq/internal/state"
)

// Las aprendidas viven en el estado local, una carpeta por proyecto, fuera del repositorio. Cada
// versión es un archivo que no se reescribe: adoptar y retirar solo cambian el registro.

const maxContenido = 8 << 10 // viaja entera en el encargo de cada agente

type Version struct {
	Nombre      string     `json:"nombre"`
	Version     int        `json:"version"`
	Huella      string     `json:"huella"`
	Descripcion string     `json:"descripcion"`
	Origen      []string   `json:"origen"`
	Estado      string     `json:"estado"`
	Creada      time.Time  `json:"creada"`
	Cambio      *time.Time `json:"cambio,omitempty"` // última vez que el responsable la adoptó o retiró
}

type entrada struct {
	Nombre      string   `json:"nombre"`
	Descripcion string   `json:"descripcion"`
	Contenido   string   `json:"contenido"`
	Origen      []string `json:"origen"`
}

type uso struct {
	Huella  string    `json:"huella"`
	Encargo string    `json:"encargo"`
	Cuando  time.Time `json:"cuando"`
}

var (
	origenValido = regexp.MustCompile(`^(?:encargo:[0-9a-f]{12}|nota:[a-z0-9-]{1,80})$`)
	prefijo      = regexp.MustCompile(`^[0-9a-f]{12,64}$`)
)

func carpeta(raiz string) (string, error) {
	common, err := gitx.Salida(context.Background(), raiz, "rev-parse", "--path-format=absolute", "--git-common-dir")
	if err != nil {
		return "", errors.New("las habilidades aprendidas necesitan un proyecto con Git")
	}
	return filepath.Join(state.Dir(), "habilidades", fmt.Sprintf("%x", sha256.Sum256([]byte(common)))[:32]), nil
}

func registro(dir string) ([]Version, error) {
	raw, err := leer(filepath.Join(dir, "registro.json"))
	if os.IsNotExist(err) {
		return nil, nil
	}
	var vs []Version
	if err == nil {
		err = json.Unmarshal(raw, &vs)
	}
	if err != nil {
		return nil, fmt.Errorf("registro de habilidades ilegible en %s: %w", dir, err)
	}
	return vs, nil
}

func (v Version) archivo(dir string) string {
	return filepath.Join(dir, fmt.Sprintf("%s-v%d.md", v.Nombre, v.Version))
}

// texto devuelve la versión solo si sigue siendo la que se registró.
func (v Version) texto(dir string) (string, error) {
	raw, err := leer(v.archivo(dir))
	if err != nil {
		return "", err
	}
	if fmt.Sprintf("%x", sha256.Sum256(raw)) != v.Huella {
		return "", fmt.Errorf("el texto de %s v%d cambió después de registrarse", v.Nombre, v.Version)
	}
	return string(raw), nil
}

func modificar(raiz string, f func(dir string, vs []Version) ([]Version, error)) error {
	dir, err := carpeta(raiz)
	if err != nil {
		return err
	}
	if err = os.MkdirAll(dir, 0o700); err != nil {
		return err
	}
	soltar, err := orqdir.Candado(filepath.Join(dir, "registro"))
	if err != nil {
		return err
	}
	defer soltar()
	vs, err := registro(dir)
	if err != nil {
		return err
	}
	if vs, err = f(dir, vs); err != nil {
		return err
	}
	raw, err := json.MarshalIndent(vs, "", "  ")
	if err != nil {
		return err
	}
	return orqdir.WriteAtomic(filepath.Join(dir, "registro.json"), raw)
}

// Proponer guarda una versión nueva sin activarla. La cabecera la escribe Go: quien propone no puede
// colar en ella herramientas ni permisos.
func Proponer(raiz, archivo string) (Version, error) {
	var nada Version
	raw, err := leer(archivo)
	if err != nil {
		return nada, err
	}
	var e entrada
	d := json.NewDecoder(bytes.NewReader(raw))
	d.DisallowUnknownFields()
	if d.Decode(&e) != nil || d.Decode(new(any)) != io.EOF {
		return nada, errors.New(`JSON inválido. Campos: nombre, descripcion, contenido y origen (["encargo:ID","nota:NOMBRE"])`)
	}
	if !nombreValido.MatchString(e.Nombre) || len(e.Nombre) > 64 {
		return nada, errors.New("nombre: usa minúsculas, números y guiones, hasta 64")
	}
	if !limpio(e.Descripcion, false) || len([]rune(e.Descripcion)) > 1024 {
		return nada, errors.New("descripcion: una línea que diga cuándo usarla, hasta 1024 caracteres")
	}
	if !limpio(e.Contenido, true) || len(e.Contenido) > maxContenido {
		return nada, fmt.Errorf("contenido: texto sin caracteres de control y de hasta %d bytes", maxContenido)
	}
	slices.Sort(e.Origen)
	e.Origen = slices.Compact(e.Origen)
	if len(e.Origen) < 2 {
		return nada, errors.New("origen: hacen falta al menos dos casos distintos. Lo que pasó una vez va a Brain, no a una habilidad")
	}
	for _, o := range e.Origen {
		if !origenValido.MatchString(o) {
			return nada, fmt.Errorf("origen inválido %q, usa encargo:ID o nota:NOMBRE", o)
		}
		if id, ok := strings.CutPrefix(o, "encargo:"); ok {
			if _, err := os.Stat(filepath.Join(raiz, ".orq", "encargos", id, "propuesta.json")); err != nil {
				return nada, fmt.Errorf("el encargo %s no existe en este proyecto", id)
			}
		} else if n, ok := strings.CutPrefix(o, "nota:"); ok && NotaExiste != nil {
			if err := NotaExiste(n); err != nil {
				return nada, err
			}
		}
	}
	if malos := revisarTexto(e.Contenido, raiz); len(malos) > 0 {
		return nada, errors.New(strings.Join(malos, " · "))
	}
	hs, err := Listar(raiz)
	if err != nil {
		return nada, err
	}
	for _, h := range hs {
		if h.Nombre == e.Nombre && h.Origen != "aprendida" {
			return nada, fmt.Errorf("ya hay una skill %s en %s, usa otro nombre", e.Nombre, h.Ruta)
		}
	}
	var v Version
	err = modificar(raiz, func(dir string, vs []Version) ([]Version, error) {
		v = Version{Nombre: e.Nombre, Version: 1, Descripcion: e.Descripcion, Origen: e.Origen, Estado: Propuesta, Creada: time.Now().UTC()}
		for _, o := range vs {
			if o.Nombre == e.Nombre {
				v.Version = max(v.Version, o.Version+1)
			}
		}
		desc, _ := json.Marshal(e.Descripcion)
		texto := fmt.Sprintf("---\nname: %s\ndescription: %s\nversion: %d\norigen: %s\n---\n\n%s\n", v.Nombre, desc, v.Version, strings.Join(v.Origen, ", "), strings.TrimSpace(e.Contenido))
		v.Huella = fmt.Sprintf("%x", sha256.Sum256([]byte(texto)))
		return append(vs, v), orqdir.WriteAtomic(v.archivo(dir), []byte(texto))
	})
	return v, err
}

func buscar(vs []Version, huella string) (int, error) {
	if !prefijo.MatchString(huella) {
		return -1, errors.New("huella inválida: usa al menos sus 12 primeros caracteres")
	}
	donde := -1
	for i, v := range vs {
		if strings.HasPrefix(v.Huella, huella) {
			if donde >= 0 {
				return -1, errors.New("esa huella corresponde a varias versiones, escríbela entera")
			}
			donde = i
		}
	}
	if donde < 0 {
		return -1, errors.New("no hay ninguna versión con esa huella en este proyecto")
	}
	return donde, nil
}

// Ver devuelve una versión y su texto exacto.
func Ver(raiz, huella string) (Version, string, error) {
	dir, err := carpeta(raiz)
	if err != nil {
		return Version{}, "", err
	}
	vs, err := registro(dir)
	if err != nil {
		return Version{}, "", err
	}
	i, err := buscar(vs, huella)
	if err != nil {
		return Version{}, "", err
	}
	texto, err := vs[i].texto(dir)
	return vs[i], texto, err
}

// Adoptar activa esa versión exacta y retira la que estuviera activa con el mismo nombre, sin
// borrarla. Quien llama ya comprobó que lo decide el responsable.
func Adoptar(raiz, huella string) (Version, error) {
	var out Version
	err := modificar(raiz, func(dir string, vs []Version) ([]Version, error) {
		i, err := buscar(vs, huella)
		if err != nil {
			return nil, err
		}
		if _, err = vs[i].texto(dir); err != nil {
			return nil, err
		}
		ahora := time.Now().UTC()
		for j := range vs {
			if vs[j].Nombre == vs[i].Nombre && vs[j].Estado == Activa && j != i {
				vs[j].Estado, vs[j].Cambio = Retirada, &ahora
			}
		}
		vs[i].Estado, vs[i].Cambio = Activa, &ahora
		out = vs[i]
		return vs, nil
	})
	return out, err
}

// Retirar desactiva la activa. Su texto se conserva y se puede volver a adoptar por su huella.
func Retirar(raiz, nombre string) (Version, error) {
	var out Version
	err := modificar(raiz, func(_ string, vs []Version) ([]Version, error) {
		for i := range vs {
			if vs[i].Nombre == nombre && vs[i].Estado == Activa {
				ahora := time.Now().UTC()
				vs[i].Estado, vs[i].Cambio = Retirada, &ahora
				out = vs[i]
				return vs, nil
			}
		}
		return nil, fmt.Errorf("no hay ninguna habilidad activa llamada %s", nombre)
	})
	return out, err
}

// ActivaDe da la versión activa de ese nombre, con su texto comprobado.
func ActivaDe(raiz, nombre string) (Version, string, error) {
	dir, err := carpeta(raiz)
	if err != nil {
		return Version{}, "", err
	}
	vs, err := registro(dir)
	if err != nil {
		return Version{}, "", err
	}
	for _, v := range vs {
		if v.Nombre == nombre && v.Estado == Activa {
			texto, err := v.texto(dir)
			return v, texto, err
		}
	}
	return Version{}, "", fmt.Errorf("no hay ninguna habilidad aprendida y activa llamada %s", nombre)
}

// AnotarUso registra que un encargo la recibió.
func AnotarUso(raiz, huella, encargo string) error {
	dir, err := carpeta(raiz)
	if err != nil {
		return err
	}
	raw, err := json.Marshal(uso{huella, encargo, time.Now().UTC()})
	if err != nil {
		return err
	}
	f, err := os.OpenFile(filepath.Join(dir, "usos.jsonl"), os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o600)
	if err != nil {
		return err
	}
	_, err = f.Write(append(raw, '\n'))
	return errors.Join(err, f.Close())
}

// usos cuenta encargos distintos por huella. Sin poder leerlo no se sabe, y no se da un número.
func usos(dir string) (map[string]int, bool) {
	raw, err := os.ReadFile(filepath.Join(dir, "usos.jsonl"))
	if os.IsNotExist(err) {
		return map[string]int{}, true
	}
	if err != nil {
		return nil, false
	}
	vistos, out := map[[2]string]bool{}, map[string]int{}
	for _, l := range bytes.Split(bytes.TrimSpace(raw), []byte("\n")) {
		var u uso
		if json.Unmarshal(l, &u) != nil {
			return nil, false
		}
		if k := [2]string{u.Huella, u.Encargo}; !vistos[k] {
			vistos[k] = true
			out[u.Huella]++
		}
	}
	return out, true
}

func listarAprendidas(raiz string) ([]Habilidad, error) {
	dir, err := carpeta(raiz)
	if err != nil {
		return nil, nil // sin Git no hay aprendidas
	}
	vs, err := registro(dir)
	if err != nil {
		return nil, err
	}
	cuenta, sabido := usos(dir)
	var out []Habilidad
	for _, v := range vs {
		h := Habilidad{Nombre: v.Nombre, Descripcion: v.Descripcion, Origen: "aprendida", Ruta: v.archivo(dir), Version: fmt.Sprintf("v%d %s", v.Version, v.Huella[:min(12, len(v.Huella))]),
			Estado: v.Estado, Motivo: "sale de " + strings.Join(v.Origen, ", "), Casos: v.Origen}
		if sabido {
			n := cuenta[v.Huella]
			h.Usos = &n
		}
		texto, err := v.texto(dir)
		if err != nil {
			h.problema(err.Error())
		} else {
			ahora := time.Now()
			h.Comprobada = &ahora
			if v.Estado == Activa {
				for _, m := range revisarTexto(texto, raiz) {
					h.problema(m)
				}
			}
		}
		out = append(out, h)
	}
	return out, nil
}
