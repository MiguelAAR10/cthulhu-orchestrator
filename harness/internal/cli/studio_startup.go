package cli

import (
	"cmp"
	"encoding/json"
	"errors"
	"io"
	"net/url"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"
)

// archivoStartup es el estudio de competidores y señales de un proyecto. Vive en su carpeta .orq,
// fuera de Git: son notas de mercado, no código. Studio solo lo lee; nunca sale a internet.
const archivoStartup = "startup.json"

type grupoStartup struct {
	ID     string `json:"id"`
	Nombre string `json:"nombre"`
	Que    string `json:"que"`
}

type competidorStartup struct {
	ID        string `json:"id"`
	Grupo     string `json:"grupo"`
	Nombre    string `json:"nombre"`
	Que       string `json:"que"`
	Tomamos   string `json:"tomamos"`
	Evitamos  string `json:"evitamos"`
	Enlace    string `json:"enlace"`
	Licencia  string `json:"licencia"`
	Novedades string `json:"novedades"` // dónde mira sus novedades quien revisa
	Revisado  string `json:"revisado"`  // AAAA-MM-DD; vacío: la del estudio
}

type senalStartup struct {
	Fecha      string `json:"fecha"`
	Competidor string `json:"competidor"`
	Texto      string `json:"texto"`
	Enlace     string `json:"enlace"`
}

type datosStartup struct {
	Hay          bool                `json:"hay"`
	Fuente       string              `json:"fuente"`
	Revisado     string              `json:"revisado"`       // la del estudio entero
	RevisadoPor  string              `json:"revisado_segun"` // «el estudio» o «la fecha del archivo»
	Grupos       []grupoStartup      `json:"grupos"`
	Competidores []competidorStartup `json:"competidores"`
	Senales      []senalStartup      `json:"senales"`
	Desconocido  []string            `json:"desconocido"`
}

func init() {
	apuntarDato(datoStudio{Nombre: "startup", Que: "competidores y señales guardados en el proyecto, con enlace y fecha de revisión", UnProyecto: true, Leer: func(c consultaStudio) (any, error) {
		return leerStartup(filepath.Join(c.Encargos.Raiz(), ".orq", archivoStartup))
	}})
}

// leerStartup nunca inventa: sin archivo, la lista va vacía y lo dice. Un enlace que no sea https
// se quita, para que un archivo editado a mano no pueda meter javascript: en la página.
func leerStartup(ruta string) (datosStartup, error) {
	d := datosStartup{Grupos: []grupoStartup{}, Competidores: []competidorStartup{}, Senales: []senalStartup{}, Desconocido: []string{}}
	info, err := os.Lstat(ruta)
	if errors.Is(err, os.ErrNotExist) {
		d.Desconocido = append(d.Desconocido, "no hay estudio de competidores guardado en este proyecto")
		return d, nil
	}
	if err != nil {
		return d, err
	}
	if !info.Mode().IsRegular() {
		return d, errors.New("el estudio de competidores no es un archivo normal")
	}
	f, err := os.Open(ruta)
	if err != nil {
		return d, err
	}
	defer f.Close()
	raw, err := io.ReadAll(io.LimitReader(f, 1<<20+1))
	if err != nil {
		return d, err
	}
	if len(raw) > 1<<20 {
		return d, errors.New("el estudio de competidores pasa de 1 MB")
	}
	var leido struct {
		Fuente       string              `json:"fuente"`
		Revisado     string              `json:"revisado"`
		Grupos       []grupoStartup      `json:"grupos"`
		Competidores []competidorStartup `json:"competidores"`
		Senales      []senalStartup      `json:"senales"`
	}
	if err := json.Unmarshal(raw, &leido); err != nil {
		return d, errors.New("el estudio de competidores no se puede leer: " + err.Error())
	}
	d.Hay, d.Fuente = true, cmp.Or(leido.Fuente, "desconocido")
	d.Revisado, d.RevisadoPor = fechaValida(leido.Revisado), "el estudio"
	if d.Revisado == "" {
		d.Revisado, d.RevisadoPor = info.ModTime().Format(time.DateOnly), "la fecha del archivo"
	}
	d.Grupos = append(d.Grupos, leido.Grupos...)
	for _, c := range leido.Competidores {
		if strings.TrimSpace(c.Nombre) == "" {
			continue
		}
		c.Enlace, c.Novedades, c.Revisado = enlaceSeguro(c.Enlace), enlaceSeguro(c.Novedades), cmp.Or(fechaValida(c.Revisado), d.Revisado)
		d.Competidores = append(d.Competidores, c)
	}
	for _, s := range leido.Senales {
		if strings.TrimSpace(s.Texto) == "" {
			continue
		}
		s.Enlace, s.Fecha = enlaceSeguro(s.Enlace), fechaValida(s.Fecha)
		d.Senales = append(d.Senales, s)
	}
	slices.SortStableFunc(d.Senales, func(a, b senalStartup) int { return strings.Compare(b.Fecha, a.Fecha) })
	if len(d.Senales) == 0 {
		d.Desconocido = append(d.Desconocido, "no hay señales guardadas")
	}
	return d, nil
}

func enlaceSeguro(s string) string {
	u, err := url.Parse(strings.TrimSpace(s))
	if err != nil || u.Scheme != "https" || u.Host == "" {
		return ""
	}
	return u.String()
}

func fechaValida(s string) string {
	if _, err := time.Parse(time.DateOnly, s); err != nil {
		return ""
	}
	return s
}
