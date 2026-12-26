package mapa

import (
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

const (
	Propuesto = "propuesto"
	Vigente   = "vigente"
	Retirado  = "retirado"
)

// Version es un mapa guardado. Citas conserva el texto de cada línea citada al comprobarla.
type Version struct {
	Numero   int               `json:"version"`
	Huella   string            `json:"huella"`
	Estado   string            `json:"estado"`
	Revision string            `json:"revision"`
	Creada   time.Time         `json:"creada"`
	Cambio   *time.Time        `json:"cambio,omitempty"`
	Resumen  []string          `json:"resumen"` // qué cambia respecto al vigente cuando se propuso
	Citas    map[string]string `json:"citas"`
}

// Cita es una cita releída en el commit actual.
type Cita struct {
	Ruta   string `json:"ruta"`
	Linea  int    `json:"linea"`
	Estado string `json:"estado"` // vigente, movida o cambió
	Prueba bool   `json:"prueba,omitempty"`
	// Texto es la línea citada en el commit actual, si sigue ahí. No sale en JSON: el Studio no
	// enseña código. Sirve para saber si una cita de prueba es de verdad una prueba.
	Texto string `json:"-"`
}

func (c Cita) String() string { return fmt.Sprintf("%s:%d", c.Ruta, c.Linea) }

const (
	CitaVigente = "vigente"
	CitaMovida  = "movida" // el mismo texto está ahora en otra línea del mismo archivo
	CitaCambio  = "cambió"
)

func sitio(raiz string) (string, error) {
	comun, err := gitx.Salida(context.Background(), raiz, "rev-parse", "--path-format=absolute", "--git-common-dir")
	if err != nil {
		return "", errors.New("el mapa necesita un proyecto con Git")
	}
	return filepath.Join(state.Dir(), "mapas", fmt.Sprintf("%x", sha256.Sum256([]byte(comun)))[:32]), nil
}

// leerArchivo no sigue tuberías ni dispositivos y pone un tope.
func leerArchivo(ruta string, max int64) ([]byte, error) {
	info, err := os.Stat(ruta)
	if err != nil {
		return nil, err
	}
	if !info.Mode().IsRegular() || info.Size() > max {
		return nil, fmt.Errorf("%s no es un archivo normal de hasta %d KiB", ruta, max>>10)
	}
	f, err := os.Open(ruta)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	return io.ReadAll(io.LimitReader(f, max+1))
}

func registro(dir string) ([]Version, error) {
	raw, err := leerArchivo(filepath.Join(dir, "registro.json"), 16<<20)
	if os.IsNotExist(err) {
		return nil, nil
	}
	var vs []Version
	if err == nil {
		err = json.Unmarshal(raw, &vs)
	}
	if err != nil {
		return nil, fmt.Errorf("registro de mapas ilegible: %w", err)
	}
	return vs, nil
}

func (v Version) mapa(dir string) (Mapa, error) {
	raw, err := leerArchivo(filepath.Join(dir, v.Huella+".json"), maxMapa)
	if err != nil {
		return Mapa{}, err
	}
	if fmt.Sprintf("%x", sha256.Sum256(raw)) != v.Huella {
		return Mapa{}, fmt.Errorf("el mapa v%d cambió después de guardarse", v.Numero)
	}
	return leerMapa(raw)
}

func modificar(raiz string, f func(dir string, vs []Version) ([]Version, error)) error {
	dir, err := sitio(raiz)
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
	raw, err := json.MarshalIndent(vs, "", " ")
	if err != nil {
		return err
	}
	return orqdir.WriteAtomic(filepath.Join(dir, "registro.json"), raw)
}

func cabeza(ctx context.Context, raiz string) (string, error) {
	sha, err := gitx.Principal(ctx, raiz, "rev-parse", "--verify", "HEAD^{commit}")
	if err != nil {
		return "", errors.New("el mapa necesita al menos un commit")
	}
	return sha, nil
}

// Proponer comprueba un mapa contra el commit actual y lo guarda sin que cuente todavía.
func Proponer(ctx context.Context, raiz, archivo string) (Version, error) {
	raw, err := leerArchivo(archivo, maxMapa)
	if err != nil {
		return Version{}, err
	}
	m, err := leerMapa(raw)
	if err == nil {
		err = m.revisar()
	}
	if err != nil {
		return Version{}, err
	}
	sha, err := cabeza(ctx, raiz)
	if err != nil {
		return Version{}, err
	}
	l, err := nuevoLector(ctx, raiz, sha)
	if err != nil {
		return Version{}, err
	}
	textos, err := m.comprobar(l)
	if err != nil {
		return Version{}, err
	}
	raw, err = json.MarshalIndent(m, "", " ")
	if err != nil {
		return Version{}, err
	}
	out := Version{Numero: 1, Huella: fmt.Sprintf("%x", sha256.Sum256(raw)), Estado: Propuesto, Revision: sha, Creada: time.Now().UTC(), Citas: textos}
	err = modificar(raiz, func(dir string, vs []Version) ([]Version, error) {
		var antes Mapa
		for _, v := range vs {
			if v.Huella == out.Huella && v.Estado != Retirado {
				return nil, fmt.Errorf("ese mapa ya está %s, es la versión %d", v.Estado, v.Numero)
			}
			if v.Estado == Vigente {
				if antes, err = v.mapa(dir); err != nil {
					return nil, err
				}
			}
			out.Numero = max(out.Numero, v.Numero+1)
		}
		out.Resumen = comparar(antes, m)
		// Una versión retirada que se vuelve a proponer comparte su archivo: el contenido es el mismo.
		vs = slices.DeleteFunc(vs, func(v Version) bool { return v.Huella == out.Huella })
		return append(vs, out), orqdir.WriteAtomic(filepath.Join(dir, out.Huella+".json"), raw)
	})
	return out, err
}

// comparar dice qué partes entran, salen o cambian.
func comparar(a, b Mapa) []string {
	partes := func(m Mapa) (map[string]string, map[string]string, []string) {
		texto, nombre, orden := map[string]string{}, map[string]string{}, []string{}
		pon := func(id, como string, v any) {
			raw, _ := json.Marshal(v)
			texto[id], nombre[id], orden = string(raw), como, append(orden, id)
		}
		pon("producto", "la descripción del producto", m.Producto)
		for _, x := range m.Componentes {
			pon(x.ID, "componente «"+x.Nombre+"»", x)
		}
		for _, x := range m.Reglas {
			pon(x.ID, "regla «"+x.Texto+"»", x)
		}
		for _, x := range m.Funciones {
			pon(x.ID, "función «"+x.Nombre+"»", x)
		}
		for _, x := range slices.Concat(m.Personas, m.Sistemas) {
			pon(x.ID, "«"+x.Nombre+"»", x)
		}
		for _, x := range m.Contenedores {
			pon(x.ID, "contenedor «"+x.Nombre+"»", x)
		}
		return texto, nombre, orden
	}
	ta, na, oa := partes(a)
	tb, nb, ob := partes(b)
	if len(a.Componentes) == 0 {
		return []string{fmt.Sprintf("Primer mapa: %d componentes, %d reglas y %d funciones", len(b.Componentes), len(b.Reglas), len(b.Funciones))}
	}
	var out []string
	for _, id := range ob {
		if _, ok := ta[id]; !ok {
			out = append(out, "Entra "+nb[id])
		} else if ta[id] != tb[id] {
			out = append(out, "Cambia "+nb[id])
		}
	}
	for _, id := range oa {
		if _, ok := tb[id]; !ok {
			out = append(out, "Sale "+na[id])
		}
	}
	return out
}

var huellaValida = regexp.MustCompile(`^[0-9a-f]{12,64}$`)

func buscar(vs []Version, huella string) (int, error) {
	if !huellaValida.MatchString(huella) {
		return -1, errors.New("huella inválida: usa al menos sus 12 primeros caracteres")
	}
	donde := -1
	for i, v := range vs {
		if strings.HasPrefix(v.Huella, huella) {
			if donde >= 0 {
				return -1, errors.New("esa huella corresponde a varios mapas, escríbela entera")
			}
			donde = i
		}
	}
	if donde < 0 {
		return -1, errors.New("no hay ningún mapa con esa huella en este proyecto")
	}
	return donde, nil
}

// Ver devuelve una versión y su mapa exacto.
func Ver(raiz, huella string) (Version, Mapa, error) {
	dir, err := sitio(raiz)
	if err != nil {
		return Version{}, Mapa{}, err
	}
	vs, err := registro(dir)
	if err != nil {
		return Version{}, Mapa{}, err
	}
	i, err := buscar(vs, huella)
	if err != nil {
		return Version{}, Mapa{}, err
	}
	m, err := vs[i].mapa(dir)
	return vs[i], m, err
}

// Adoptar hace vigente esa versión exacta y retira la anterior sin borrarla. Quien llama ya comprobó
// que lo decide el responsable.
func Adoptar(raiz, huella string) (Version, error) {
	var out Version
	err := modificar(raiz, func(dir string, vs []Version) ([]Version, error) {
		i, err := buscar(vs, huella)
		if err != nil {
			return nil, err
		}
		if _, err = vs[i].mapa(dir); err != nil {
			return nil, err
		}
		if vs[i].Estado == Vigente {
			return nil, errors.New("ese mapa ya es el vigente")
		}
		ahora := time.Now().UTC()
		for j := range vs {
			if vs[j].Estado == Vigente {
				vs[j].Estado, vs[j].Cambio = Retirado, &ahora
			}
		}
		vs[i].Estado, vs[i].Cambio = Vigente, &ahora
		out = vs[i]
		return vs, nil
	})
	return out, err
}

// Versiones lista todas, la más nueva primero.
func Versiones(raiz string) ([]Version, error) {
	dir, err := sitio(raiz)
	if err != nil {
		return nil, err
	}
	vs, err := registro(dir)
	slices.Reverse(vs)
	return vs, err
}

// Actual da el mapa vigente y cada una de sus citas, releída en el commit actual. Sin mapa adoptado,
// la versión va vacía.
func Actual(ctx context.Context, raiz string) (Version, Mapa, map[string]Cita, error) {
	return releido(ctx, raiz, func(vs []Version) int {
		return slices.IndexFunc(vs, func(v Version) bool { return v.Estado == Vigente })
	})
}

// UltimaPropuesta da la propuesta más nueva que nadie ha adoptado, releída igual. Vacía si la última
// versión ya se decidió.
func UltimaPropuesta(ctx context.Context, raiz string) (Version, Mapa, map[string]Cita, error) {
	return releido(ctx, raiz, func(vs []Version) int {
		if n := len(vs) - 1; n >= 0 && vs[n].Estado == Propuesto {
			return n
		}
		return -1
	})
}

func releido(ctx context.Context, raiz string, cual func([]Version) int) (Version, Mapa, map[string]Cita, error) {
	dir, err := sitio(raiz)
	if err != nil {
		return Version{}, Mapa{}, nil, err
	}
	vs, err := registro(dir)
	if err != nil {
		return Version{}, Mapa{}, nil, err
	}
	i := cual(vs)
	if i < 0 {
		return Version{}, Mapa{}, map[string]Cita{}, nil
	}
	m, err := vs[i].mapa(dir)
	if err != nil {
		return vs[i], m, nil, err
	}
	sha, err := cabeza(ctx, raiz)
	if err != nil {
		return vs[i], m, nil, err
	}
	l, err := nuevoLector(ctx, raiz, sha)
	if err != nil {
		return vs[i], m, nil, err
	}
	citas := map[string]Cita{}
	for _, c := range m.citas() {
		citas[c.cita] = l.releer(c.cita, vs[i].Citas[c.cita])
	}
	return vs[i], m, citas, nil
}

func (l *lector) releer(cita, texto string) Cita {
	ruta, n, err := partir(cita)
	c := Cita{Ruta: ruta, Linea: n, Estado: CitaCambio, Prueba: EsPrueba(ruta)}
	if err != nil || texto == "" {
		return c
	}
	ls, err := l.leer(ruta)
	if err != nil {
		return c
	}
	if n <= len(ls) && ls[n-1] == texto {
		c.Estado, c.Texto = CitaVigente, texto
		return c
	}
	nueva := 0
	for i, x := range ls {
		if x == texto {
			if nueva > 0 {
				return c // está repetida: no se sabe cuál es
			}
			nueva = i + 1
		}
	}
	if nueva > 0 {
		c.Linea, c.Estado, c.Texto = nueva, CitaMovida, texto
	}
	return c
}
