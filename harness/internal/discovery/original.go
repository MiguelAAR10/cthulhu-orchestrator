// Package discovery es la entrada del Brain: guarda cada original tal como llegó (una reunión, una
// daily, una idea…), las afirmaciones que el Escriba saca de él con su cita y las relaciones que
// propone con el mapa del producto. Los originales son la verdad; todo lo demás es un índice que Go
// reconstruye y comprueba contra la huella de cada original. Nada de aquí cambia una decisión.
package discovery

import (
	"crypto/sha256"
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
	"unicode/utf8"

	"orq/internal/orqdir"
)

var (
	Tipos         = []string{"reunion", "daily", "idea", "research", "entrevista", "senal"}
	Clases        = []string{"observado", "dicho", "inferido", "hipotesis", "desconocido"}
	Horizontes    = []string{"ahora", "proximo", "futuro", "senal"}
	TiposRelacion = []string{"implementa", "depende_de", "contradice", "sustituye", "verifica", "deriva_de"}
	// Dimensiones independientes de una afirmación: qué es, cuánto existe y dónde vive. Ninguna
	// cambia al adoptarla; la adopción solo cambia su gobierno.
	TiposAfirmacion = []string{"hecho", "hipotesis", "decision", "requisito", "propuesta", "pregunta"}
	Madureces       = []string{"conceptual", "disenada", "implementada", "probada", "medida"}
	Capas           = []string{"bandeja", "evidencias", "negocio", "procesos", "ingenieria", "resultados"}
)

// Estados de una afirmación y de sus relaciones.
const (
	Propuesto      = "propuesto"
	Observado      = "observado" // lo dice el mapa adoptado, no una interpretación
	Adoptado       = "adoptado"
	EnDisputa      = "en disputa"
	Desactualizado = "desactualizado" // su original ya no coincide con la huella
)

const (
	MaxOriginal = 256 << 10
	carpeta     = "discovery"
)

var (
	huellaValida = regexp.MustCompile(`^[0-9a-f]{64}$`)
	slug         = regexp.MustCompile(`^[a-z0-9][a-z0-9-]{0,47}$`)
)

// Original es la ficha de lo que se subió. El contenido va al lado, en HUELLA.txt, de solo lectura.
type Original struct {
	Huella    string    `json:"huella"`
	Tipo      string    `json:"tipo"`
	Nombre    string    `json:"nombre"`
	Origen    string    `json:"origen"`
	Etiquetas []string  `json:"etiquetas"`
	Fecha     time.Time `json:"fecha"`
	Lineas    int       `json:"lineas"`
}

// Cita apunta a líneas del original y trae un fragmento literal de ellas.
type Cita struct {
	Desde int    `json:"desde"`
	Hasta int    `json:"hasta"`
	Texto string `json:"texto"`
}

type Relacion struct {
	Tipo        string `json:"tipo"`
	A           string `json:"a"` // ID estable del mapa, o nota/SLUG para una decisión del Brain
	Procedencia string `json:"procedencia"`
}

type Afirmacion struct {
	ID         string     `json:"id"`
	Original   string     `json:"original"`
	Texto      string     `json:"texto"`
	Cita       Cita       `json:"cita"`
	Clase      string     `json:"clase"`
	Horizonte  string     `json:"horizonte"`
	Naturaleza string     `json:"tipo,omitempty"`    // hecho, hipotesis, decision, requisito, propuesta o pregunta
	Madurez    string     `json:"madurez,omitempty"` // según el original; vacía si no lo dice
	Capa       string     `json:"capa,omitempty"`    // una de las seis del Studio
	Relaciones []Relacion `json:"relaciones"`
	// Version es la huella de esta interpretación (texto, cita, etiquetas y vínculos). La adopción
	// vale para una versión: si cambia cualquiera de ellos, vuelve a ser propuesta.
	Version string `json:"version,omitempty"`
	// Atribucion dice si la cita respalda lo que afirma el texto: vacía si no se pudo juzgar.
	Atribucion string `json:"atribucion,omitempty"`
}

// Resultados de atribución, al estilo AIS: ¿la fuente sostiene la interpretación?
const (
	Respaldado   = "respaldado"
	Contradicho  = "contradicho"
	Insuficiente = "insuficiente"
	Ambiguo      = "ambiguo"
	Pendiente    = "pendiente" // nadie la juzgó (el juez no respondió o no la nombró)
)

// Respaldada: solo una cita que el juez dio por buena sostiene la afirmación. Insuficiente,
// pendiente o vacía no bastan para adoptarla ni para llevarla a un borrador sin revisión humana.
func Respaldada(a Afirmacion) bool { return a.Atribucion == Respaldado }

type Descartada struct {
	Propuesta string `json:"propuesta"`
	Motivo    string `json:"motivo"`
}

// Extraccion es lo que quedó de una lectura del Escriba, ya comprobado.
type Extraccion struct {
	Original     string       `json:"original"`
	Modelo       string       `json:"modelo"`
	Fecha        time.Time    `json:"fecha"`
	Afirmaciones []Afirmacion `json:"afirmaciones"`
	Descartadas  []Descartada `json:"descartadas"`
}

func ruta(dir string, partes ...string) string {
	return filepath.Join(append([]string{dir, carpeta}, partes...)...)
}

// EsTexto exige texto UTF-8 sin binarios ni caracteres que muevan la terminal.
func EsTexto(raw []byte) bool {
	return utf8.Valid(raw) && !strings.ContainsFunc(string(raw), func(r rune) bool {
		return r != '\n' && r != '\t' && r != '\r' && (unicode.IsControl(r) || unicode.Is(unicode.Bidi_Control, r))
	})
}

// Subir guarda el original una sola vez y de solo lectura. dir es la carpeta del Brain.
func Subir(dir string, contenido []byte, o Original) (Original, error) {
	if len(contenido) == 0 || len(contenido) > MaxOriginal || !EsTexto(contenido) {
		return o, fmt.Errorf("el original debe ser texto UTF-8 de hasta %d KiB", MaxOriginal>>10)
	}
	if !slices.Contains(Tipos, o.Tipo) {
		return o, fmt.Errorf("tipo inválido %q: usa %s", o.Tipo, strings.Join(Tipos, ", "))
	}
	for _, e := range o.Etiquetas {
		if !slug.MatchString(e) {
			return o, fmt.Errorf("etiqueta inválida %q", e)
		}
	}
	if o.Etiquetas == nil {
		o.Etiquetas = []string{}
	}
	if o.Origen = strings.TrimSpace(o.Origen); o.Origen == "" || len(o.Origen) > 200 || !EsTexto([]byte(o.Origen)) || strings.Contains(o.Origen, "\n") {
		return o, errors.New("origen: di de dónde sale, en una línea")
	}
	o.Huella = fmt.Sprintf("%x", sha256.Sum256(contenido))
	o.Lineas = len(Lineas(contenido))
	if o.Fecha.IsZero() {
		o.Fecha = time.Now().UTC()
	}
	if err := os.MkdirAll(ruta(dir, "originales"), 0o700); err != nil {
		return o, err
	}
	meta, err := json.MarshalIndent(o, "", " ")
	if err != nil {
		return o, err
	}
	// O_EXCL: lo que ya se subió no se pisa nunca.
	for _, f := range []struct {
		nombre string
		raw    []byte
	}{{o.Huella + ".txt", contenido}, {o.Huella + ".json", meta}} {
		h, err := os.OpenFile(ruta(dir, "originales", f.nombre), os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o400)
		if err != nil {
			if os.IsExist(err) {
				return o, fmt.Errorf("ese original ya está subido: %s", o.Huella[:12])
			}
			return o, err
		}
		_, err = h.Write(f.raw)
		if err = errors.Join(err, h.Sync(), h.Close()); err != nil {
			return o, err
		}
	}
	return o, nil
}

// Lineas parte el texto como se citará: la primera es la 1.
func Lineas(raw []byte) []string {
	return strings.Split(strings.TrimSuffix(strings.ReplaceAll(string(raw), "\r\n", "\n"), "\n"), "\n")
}

func leerAcotado(p string, max int64) ([]byte, error) {
	info, err := os.Lstat(p)
	if err != nil {
		return nil, err
	}
	if !info.Mode().IsRegular() || info.Size() > max {
		return nil, fmt.Errorf("%s no es un archivo normal de hasta %d KiB", filepath.Base(p), max>>10)
	}
	return os.ReadFile(p)
}

// Leer devuelve la ficha, las líneas y si el contenido sigue siendo el de la huella.
func Leer(dir, huella string) (Original, []string, bool, error) {
	var o Original
	if !huellaValida.MatchString(huella) {
		return o, nil, false, errors.New("huella inválida")
	}
	meta, err := leerAcotado(ruta(dir, "originales", huella+".json"), 64<<10)
	if err == nil {
		err = json.Unmarshal(meta, &o)
	}
	if err != nil || o.Huella != huella {
		return o, nil, false, fmt.Errorf("no hay un original %s legible", huella[:12])
	}
	raw, err := leerAcotado(ruta(dir, "originales", huella+".txt"), MaxOriginal)
	if err != nil {
		return o, nil, false, nil // falta: queda pendiente, no se adivina
	}
	return o, Lineas(raw), fmt.Sprintf("%x", sha256.Sum256(raw)) == huella, nil
}

// Buscar acepta los 12 primeros caracteres de una huella.
func Buscar(dir, prefijo string) (string, error) {
	lista, err := Originales(dir)
	if err != nil {
		return "", err
	}
	hallada := ""
	for _, o := range lista {
		if len(prefijo) >= 12 && strings.HasPrefix(o.Huella, prefijo) {
			if hallada != "" {
				return "", errors.New("esa huella corresponde a varios originales, escríbela entera")
			}
			hallada = o.Huella
		}
	}
	if hallada == "" {
		return "", fmt.Errorf("no hay ningún original %q (usa al menos 12 caracteres de su huella)", prefijo)
	}
	return hallada, nil
}

// Originales lista las fichas, la más antigua primero.
func Originales(dir string) ([]Original, error) {
	entradas, err := os.ReadDir(ruta(dir, "originales"))
	if os.IsNotExist(err) {
		return []Original{}, nil
	}
	if err != nil {
		return nil, err
	}
	out := []Original{}
	for _, e := range entradas {
		h, ok := strings.CutSuffix(e.Name(), ".json")
		if !ok || !huellaValida.MatchString(h) {
			continue
		}
		if o, _, _, err := Leer(dir, h); err == nil {
			out = append(out, o)
		}
	}
	slices.SortFunc(out, func(a, b Original) int { return a.Fecha.Compare(b.Fecha) })
	return out, nil
}

// GuardarExtraccion reemplaza la lectura anterior del mismo original: se puede volver a extraer.
func GuardarExtraccion(dir string, x Extraccion) error {
	if !huellaValida.MatchString(x.Original) {
		return errors.New("huella inválida")
	}
	if err := os.MkdirAll(ruta(dir, "afirmaciones"), 0o700); err != nil {
		return err
	}
	raw, err := json.MarshalIndent(x, "", " ")
	if err != nil {
		return err
	}
	return orqdir.WriteAtomic(ruta(dir, "afirmaciones", x.Original+".json"), raw)
}

// Extracciones lee todas las guardadas.
func Extracciones(dir string) ([]Extraccion, error) {
	entradas, err := os.ReadDir(ruta(dir, "afirmaciones"))
	if os.IsNotExist(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var out []Extraccion
	for _, e := range entradas {
		h, ok := strings.CutSuffix(e.Name(), ".json")
		if !ok || !huellaValida.MatchString(h) {
			continue
		}
		var x Extraccion
		raw, err := leerAcotado(ruta(dir, "afirmaciones", e.Name()), 4<<20)
		if err == nil {
			err = json.Unmarshal(raw, &x)
		}
		if err != nil || x.Original != h {
			return nil, fmt.Errorf("afirmaciones ilegibles de %s", h[:12])
		}
		out = append(out, x)
	}
	return out, nil
}

// Adopciones son las afirmaciones cuyos vínculos aceptó el responsable, con la huella del original
// que leyó: si el original cambia, la adopción deja de valer.
func Adopciones(dir string) (map[string]string, error) {
	out := map[string]string{}
	raw, err := leerAcotado(ruta(dir, "adoptadas.json"), 1<<20)
	if os.IsNotExist(err) {
		return out, nil
	}
	if err == nil {
		err = json.Unmarshal(raw, &out)
	}
	if err != nil {
		return nil, errors.New("adoptadas.json ilegible")
	}
	return out, nil
}

func Adoptar(dir, afirmacion, huella string) error {
	soltar, err := orqdir.Candado(ruta(dir, "adoptadas"))
	if err != nil {
		return err
	}
	defer soltar()
	as, err := Adopciones(dir)
	if err != nil {
		return err
	}
	as[afirmacion] = huella
	raw, err := json.MarshalIndent(as, "", " ")
	if err != nil {
		return err
	}
	return orqdir.WriteAtomic(ruta(dir, "adoptadas.json"), raw)
}

// Borrador guarda una tarjeta sin proponerla: la propone el responsable si quiere.
type Borrador struct {
	Estado       string   `json:"estado"` // siempre "borrador"
	Titulo       string   `json:"titulo"`
	ParaQue      string   `json:"para_que"`
	Funcion      string   `json:"funcion,omitempty"`
	Original     string   `json:"original"`
	Afirmaciones []string `json:"afirmaciones"`
}

func GuardarBorrador(dir string, b Borrador) (string, error) {
	if err := os.MkdirAll(ruta(dir, "borradores"), 0o700); err != nil {
		return "", err
	}
	b.Estado = "borrador"
	raw, err := json.MarshalIndent(b, "", " ")
	if err != nil {
		return "", err
	}
	p := ruta(dir, "borradores", b.Original+".json")
	return p, orqdir.WriteAtomic(p, raw)
}
