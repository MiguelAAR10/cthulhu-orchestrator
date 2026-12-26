package discovery

import (
	"bufio"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"slices"
	"strings"
	"time"
)

// TamTramo es cuántas líneas lee el Escriba de una vez: un original largo se lee por tramos para que
// el tope de afirmaciones por respuesta no deje secciones enteras sin leer.
const TamTramo = 200

// Tramos parte el original numerado, con la numeración de todo el original. Corta en el último
// título Markdown de la segunda mitad del tramo, si lo hay, para no partir una sección.
func Tramos(lineas []string, tam int) []string {
	var out []string
	for ini := 0; ini < len(lineas); {
		fin := min(ini+tam, len(lineas))
		if fin < len(lineas) {
			for k := fin - 1; k > ini+tam/2; k-- {
				if strings.HasPrefix(lineas[k], "#") {
					fin = k
					break
				}
			}
		}
		var b strings.Builder
		for i := ini; i < fin; i++ {
			fmt.Fprintf(&b, "L%d: %s\n", i+1, lineas[i])
		}
		out = append(out, b.String())
		ini = fin
	}
	return out
}

// propuesta es una línea JSONL del Escriba, antes de comprobarla.
type propuesta struct {
	Texto      string `json:"texto"`
	Desde      int    `json:"desde"`
	Hasta      int    `json:"hasta"`
	Cita       string `json:"cita"`
	Clase      string `json:"clase"`
	Horizonte  string `json:"horizonte"`
	Tipo       string `json:"tipo"`
	Madurez    string `json:"madurez"`
	Capa       string `json:"capa"`
	Relaciones []struct {
		Tipo string `json:"tipo"`
		A    string `json:"a"`
	} `json:"relaciones"`
}

// IDAfirmacion es estable: sale del original, de la cita y de lo que se afirma, no del orden de
// extracción. Si el texto cambia de sentido, cambia la identidad y la adopción anterior no vale.
func IDAfirmacion(huella, cita, texto string) string {
	h := sha256.Sum256([]byte(huella + "\n" + normal(cita) + "\n" + normal(texto)))
	return huella[:12] + "-" + hex.EncodeToString(h[:8])
}

// MaxAfirmaciones por original: de sobra para leerlo entero por tramos, con techo.
const MaxAfirmaciones = 200

// VersionDe resume lo que se adopta de una afirmación. Los vínculos se ordenan: el orden en que el
// Escriba los devuelve no es parte de la interpretación.
func VersionDe(a Afirmacion) string {
	var rels []string
	for _, r := range a.Relaciones {
		rels = append(rels, r.Tipo+">"+r.A)
	}
	slices.Sort(rels)
	partes := []string{normal(a.Texto), normal(a.Cita.Texto), fmt.Sprint(a.Cita.Desde, "-", a.Cita.Hasta), a.Clase, a.Naturaleza, a.Madurez, a.Capa, a.Horizonte, strings.Join(rels, ",")}
	h := sha256.Sum256([]byte(strings.Join(partes, "\x00")))
	return hex.EncodeToString(h[:])
}

// ClaveAdopcion es lo que guarda una adopción: el original entero y la versión leída.
func ClaveAdopcion(a Afirmacion) string { return a.Original + ":" + a.Version }

func normal(s string) string { return strings.Join(strings.Fields(strings.ToLower(s)), " ") }

func corto(s string) string {
	if r := []rune(strings.TrimSpace(s)); len(r) > 120 {
		return string(r[:120]) + "…"
	}
	return strings.TrimSpace(s)
}

// Validar se queda con lo que cuadra y descarta lo demás diciendo por qué. Exige que el original
// siga siendo el de su huella: sobre un texto cambiado no se cita nada. nodos son los IDs a los
// que se puede vincular (los del mapa adoptado y nota/SLUG de las decisiones).
func Validar(o Original, lineas []string, intacto bool, salida, modelo string, nodos map[string]string) (Extraccion, error) {
	x := Extraccion{Original: o.Huella, Modelo: modelo, Fecha: time.Now().UTC(), Afirmaciones: []Afirmacion{}, Descartadas: []Descartada{}}
	if !intacto {
		return x, fmt.Errorf("el original %s ya no coincide con su huella: no se extrae nada", o.Huella[:12])
	}
	descarta := func(linea, motivo string) { x.Descartadas = append(x.Descartadas, Descartada{corto(linea), motivo}) }
	vistas := map[string]bool{}
	sc := bufio.NewScanner(strings.NewReader(salida))
	sc.Buffer(make([]byte, 0, 64<<10), 1<<20)
	for sc.Scan() {
		linea := strings.TrimSpace(sc.Text())
		if !strings.HasPrefix(linea, "{") {
			continue
		}
		var p propuesta
		if err := json.Unmarshal([]byte(linea), &p); err != nil {
			descarta(linea, "no es JSON legible")
			continue
		}
		p.Texto = strings.TrimSpace(p.Texto)
		switch {
		case p.Texto == "" || len(p.Texto) > 400 || !EsTexto([]byte(p.Texto)) || strings.Contains(p.Texto, "\n"):
			descarta(linea, "el texto debe ser una línea de hasta 400 bytes")
			continue
		case !slices.Contains(Clases, p.Clase):
			descarta(linea, fmt.Sprintf("clase %q desconocida", p.Clase))
			continue
		case !slices.Contains(TiposAfirmacion, p.Tipo):
			descarta(linea, fmt.Sprintf("tipo %q desconocido: usa %s", p.Tipo, strings.Join(TiposAfirmacion, ", ")))
			continue
		case p.Madurez != "" && !slices.Contains(Madureces, p.Madurez):
			descarta(linea, fmt.Sprintf("madurez %q desconocida", p.Madurez))
			continue
		case p.Capa != "" && !slices.Contains(Capas, p.Capa):
			descarta(linea, fmt.Sprintf("capa %q desconocida", p.Capa))
			continue
		case !slices.Contains(Horizontes, p.Horizonte):
			descarta(linea, fmt.Sprintf("horizonte %q desconocido", p.Horizonte))
			continue
		case p.Desde < 1 || p.Hasta < p.Desde || p.Hasta > len(lineas) || p.Hasta-p.Desde > 20:
			descarta(linea, fmt.Sprintf("cita L%d-%d fuera del original (tiene %d líneas)", p.Desde, p.Hasta, len(lineas)))
			continue
		case len([]rune(normal(p.Cita))) < 8 || len(p.Cita) > 400 || !strings.Contains(normal(strings.Join(lineas[p.Desde-1:p.Hasta], " ")), normal(p.Cita)):
			descarta(linea, fmt.Sprintf("la cita no aparece literal en L%d-%d", p.Desde, p.Hasta))
			continue
		case vistas[normal(p.Texto)]:
			descarta(linea, "repetida")
			continue
		}
		atribucion := Atribuir(p.Cita, p.Texto, p.Clase, p.Tipo)
		if atribucion == Contradicho {
			descarta(linea, fmt.Sprintf("contradicho: la cita «%s» no sostiene «%s»", corto(p.Cita), corto(p.Texto)))
			continue
		}
		vistas[normal(p.Texto)] = true
		a := Afirmacion{ID: IDAfirmacion(o.Huella, p.Cita, p.Texto), Original: o.Huella, Texto: p.Texto,
			Cita: Cita{p.Desde, p.Hasta, strings.TrimSpace(p.Cita)}, Clase: p.Clase, Horizonte: p.Horizonte, Relaciones: []Relacion{}, Atribucion: atribucion,
			Naturaleza: p.Tipo, Madurez: p.Madurez, Capa: p.Capa}
		procedencia := fmt.Sprintf("escriba %s · %s:L%d-%d", modelo, o.Huella[:12], p.Desde, p.Hasta)
		for _, r := range p.Relaciones {
			switch {
			case !slices.Contains(TiposRelacion, r.Tipo):
				descarta(linea, fmt.Sprintf("relación %q desconocida hacia %s", r.Tipo, r.A))
			case nodos[r.A] == "":
				descarta(linea, fmt.Sprintf("relación con %q, que no está en el mapa ni entre las decisiones", r.A))
			case slices.ContainsFunc(a.Relaciones, func(x Relacion) bool { return x.Tipo == r.Tipo && x.A == r.A }):
			default:
				a.Relaciones = append(a.Relaciones, Relacion{r.Tipo, r.A, procedencia})
			}
		}
		a.Version = VersionDe(a)
		if len(x.Afirmaciones) == MaxAfirmaciones {
			descarta(linea, fmt.Sprintf("más de %d afirmaciones por original", MaxAfirmaciones))
			continue
		}
		x.Afirmaciones = append(x.Afirmaciones, a)
	}
	if len(x.Afirmaciones) == 0 {
		return x, fmt.Errorf("el Escriba no dejó ninguna afirmación válida (%d descartadas)", len(x.Descartadas))
	}
	return x, nil
}
