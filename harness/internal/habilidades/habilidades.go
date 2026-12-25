// Package habilidades lista y comprueba las skills que ve un proyecto, y guarda las que nacen de lo
// aprendido en él. Una skill es una guía escrita: nunca concede permisos, herramientas ni alcance.
package habilidades

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io/fs"
	"maps"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"time"
	"unicode"

	"orq/internal/skilleval"
	"orq/internal/ticket"
)

const (
	Activa    = "activa"
	Propuesta = "propuesta"
	Retirada  = "retirada"
	Problemas = "con problemas"

	maxLineas  = 500
	maxArchivo = 1 << 20
)

type Habilidad struct {
	Nombre      string     `json:"nombre"`
	Descripcion string     `json:"descripcion"`
	Origen      string     `json:"origen"` // proyecto, personal o aprendida
	Ruta        string     `json:"ruta"`
	Version     string     `json:"version"`
	Estado      string     `json:"estado"`
	Motivo      string     `json:"motivo"`          // qué falla, o de dónde salió
	Usos        *int       `json:"usos"`            // encargos que la recibieron; nil si no se registra
	Comprobada  *time.Time `json:"comprobada"`      // cuándo se miró; nil si no se pudo
	Casos       []string   `json:"casos,omitempty"` // de dónde se aprendió: encargo:ID o nota:NOMBRE
}

// OrdenesRotas la pone la cli, que es quien conoce sus órdenes. Devuelve las que ya no existen.
var OrdenesRotas func(texto string) []string

// NotaExiste la pone la cli, que es quien sabe leer Brain. Sin ella no se comprueba el origen.
var NotaExiste func(nota string) error

var (
	nombreValido = regexp.MustCompile(`^[a-z0-9]+(-[a-z0-9]+)*$`)
	enlaceMD     = regexp.MustCompile(`\]\(([^)\s]+)\)`)
	bloqueCodigo = regexp.MustCompile("(?s)```.*?```|`[^`\n]*`")
)

// Listar solo lee: las del proyecto, las personales y las aprendidas en él, ya comprobadas.
func Listar(raiz string) ([]Habilidad, error) {
	raiz, err := filepath.Abs(raiz)
	if err != nil {
		return nil, err
	}
	var out []Habilidad
	vistas := map[string]bool{} // la misma carpeta puede estar enlazada en dos sitios
	mirar := func(base, origen string) error {
		ds, err := os.ReadDir(base)
		if os.IsNotExist(err) {
			return nil
		}
		if err != nil {
			return err
		}
		for _, d := range ds {
			dir := filepath.Join(base, d.Name())
			real, err := filepath.EvalSymlinks(dir)
			if err != nil {
				out = append(out, Habilidad{Nombre: d.Name(), Origen: origen, Ruta: dir, Estado: Problemas, Motivo: "el enlace no lleva a ninguna carpeta"})
				continue
			}
			if _, err := os.Stat(filepath.Join(real, "SKILL.md")); vistas[real] || os.IsNotExist(err) {
				continue
			}
			vistas[real] = true
			out = append(out, comprobar(real, d.Name(), origen))
		}
		return nil
	}
	for _, d := range []string{".claude/skills", ".agents/skills", "skills"} {
		if err := mirar(filepath.Join(raiz, d), "proyecto"); err != nil {
			return nil, err
		}
	}
	if home, err := os.UserHomeDir(); err == nil {
		for _, d := range []string{".claude/skills", ".agents/skills"} {
			if err := mirar(filepath.Join(home, d), "personal"); err != nil {
				return nil, err
			}
		}
	}
	aprendidas, err := listarAprendidas(raiz)
	if err != nil {
		return nil, err
	}
	out = append(out, aprendidas...)
	marcarDuplicadas(out)
	slices.SortStableFunc(out, func(a, b Habilidad) int { return strings.Compare(a.Nombre, b.Nombre) })
	return out, nil
}

func marcarDuplicadas(hs []Habilidad) {
	sitios := map[string][]int{}
	for i, h := range hs {
		if h.Estado != Retirada && h.Estado != Propuesta {
			sitios[h.Nombre] = append(sitios[h.Nombre], i)
		}
	}
	for _, is := range sitios {
		for _, i := range is {
			for _, j := range is {
				if i == j {
					continue
				}
				que := "otra distinta con el mismo nombre"
				if hs[i].Version == hs[j].Version {
					que = "una copia igual"
				}
				hs[i].problema("hay " + que + " en " + hs[j].Ruta)
			}
		}
	}
}

func (h *Habilidad) problema(texto string) {
	h.Estado = Problemas
	if h.Motivo != "" {
		texto = h.Motivo + " · " + texto
	}
	h.Motivo = texto
}

func comprobar(dir, nombre, origen string) Habilidad {
	h := Habilidad{Nombre: nombre, Origen: origen, Ruta: dir, Estado: Activa}
	raw, err := leer(filepath.Join(dir, "SKILL.md"))
	if err != nil {
		h.problema("SKILL.md ilegible: " + err.Error())
		return h
	}
	ahora := time.Now()
	h.Comprobada = &ahora
	if v, err := skilleval.Hash(dir); err == nil {
		h.Version = v[:12]
	}
	campos, cuerpo, ok := cabecera(string(raw))
	if !ok {
		h.problema("sin cabecera ---")
		cuerpo = string(raw)
	} else {
		h.Descripcion = campos["description"]
		if campos["name"] != nombre {
			h.problema(fmt.Sprintf("name dice %q y su carpeta %q", campos["name"], nombre))
		}
		if h.Descripcion == "" || len([]rune(h.Descripcion)) > 1024 {
			h.problema("description vacía o de más de 1024 caracteres")
		}
	}
	if n := strings.Count(cuerpo, "\n"); n > maxLineas {
		h.problema(fmt.Sprintf("SKILL.md tiene %d líneas, conviene que no pase de %d", n, maxLineas))
	}
	_ = filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
		if err != nil || !d.Type().IsRegular() || filepath.Ext(p) != ".md" {
			return nil
		}
		rel, _ := filepath.Rel(dir, p)
		texto, err := leer(p)
		if err != nil {
			h.problema(rel + ": " + err.Error())
			return nil
		}
		for _, m := range revisarTexto(string(texto), filepath.Dir(p)) {
			h.problema(rel + ": " + m)
		}
		return nil
	})
	revisarCapacidades(&h, dir)
	return h
}

func leer(path string) ([]byte, error) {
	i, err := os.Stat(path)
	if err != nil {
		return nil, err
	}
	if !i.Mode().IsRegular() || i.Size() > maxArchivo {
		return nil, fmt.Errorf("no es un archivo normal o pasa de 1 MiB")
	}
	return os.ReadFile(path)
}

// revisarTexto busca enlaces rotos y órdenes que ya no existen.
func revisarTexto(texto, dir string) []string {
	var malos []string
	for _, m := range enlaceMD.FindAllStringSubmatch(bloqueCodigo.ReplaceAllString(texto, ""), -1) {
		destino, _, _ := strings.Cut(m[1], "#")
		if u, err := url.PathUnescape(destino); err == nil {
			destino = u
		}
		if destino == "" || strings.Contains(destino, ":") || strings.ContainsAny(destino, "<>{}*$") || strings.HasPrefix(destino, "/") {
			continue
		}
		if _, err := os.Stat(filepath.Join(dir, destino)); err != nil {
			malos = append(malos, "enlace roto "+m[1])
		}
	}
	if OrdenesRotas != nil {
		for _, o := range OrdenesRotas(texto) {
			malos = append(malos, "nombra una orden que no existe: "+o)
		}
	}
	slices.Sort(malos)
	return slices.Compact(malos)
}

// revisarCapacidades contrasta las skills externas que otra declara en capabilities.json.
func revisarCapacidades(h *Habilidad, dir string) {
	raw, err := leer(filepath.Join(dir, "capabilities.json"))
	if os.IsNotExist(err) {
		return
	}
	var cs []ticket.Capacidad
	if err == nil {
		cs, err = ticket.LeerCapacidades(raw)
	}
	if err != nil {
		h.problema("capabilities.json: " + err.Error())
		return
	}
	home, _ := os.UserHomeDir()
	principal, _ := leer(filepath.Join(dir, "SKILL.md"))
	faltan := map[string][]string{} // por la guía que las usa
	for _, c := range cs {
		p := c.Path
		if r, ok := strings.CutPrefix(p, "~/"); ok {
			p = filepath.Join(home, r)
		}
		if filepath.Base(p) != "SKILL.md" {
			p = filepath.Join(p, "SKILL.md")
		}
		texto, err := leer(p)
		if err != nil {
			// Si solo la nombra una guía aparte, el resto de la skill funciona sin ella.
			if guias := guiasDe(dir, c.Name); len(guias) > 0 && !nombra(principal, c.Name) {
				faltan[strings.Join(guias, " y ")] = append(faltan[strings.Join(guias, " y ")], c.Name)
				continue
			}
			h.problema("usa " + c.Name + ", que no está instalada")
		} else if s := sha256.Sum256(texto); hex.EncodeToString(s[:]) != c.SHA256 {
			h.problema("usa " + c.Name + ", que cambió desde que se revisó")
		}
	}
	for _, g := range slices.Sorted(maps.Keys(faltan)) {
		aviso := "para seguir " + g + " falta instalar: " + strings.Join(faltan[g], ", ")
		if h.Motivo != "" {
			aviso = h.Motivo + " · " + aviso
		}
		h.Motivo = aviso
	}
}

func nombra(texto []byte, skill string) bool {
	return regexp.MustCompile("[`/]" + regexp.QuoteMeta(skill) + "[`/]").Match(texto)
}

// guiasDe da los otros .md de la carpeta que nombran una skill externa.
func guiasDe(dir, skill string) []string {
	var out []string
	mds, _ := filepath.Glob(filepath.Join(dir, "*.md"))
	for _, p := range mds {
		if texto, err := leer(p); err == nil && filepath.Base(p) != "SKILL.md" && nombra(texto, skill) {
			out = append(out, filepath.Base(p))
		}
	}
	return out
}

// cabecera lee pares de una línea, y los textos plegados con > o |. No interpreta YAML entero.
func cabecera(texto string) (map[string]string, string, bool) {
	resto, ok := strings.CutPrefix(texto, "---\n")
	if !ok {
		return nil, "", false
	}
	cab, cuerpo, ok := strings.Cut(resto, "\n---")
	if !ok {
		return nil, "", false
	}
	campos, clave := map[string]string{}, ""
	for _, l := range strings.Split(cab, "\n") {
		if strings.HasPrefix(l, " ") || strings.HasPrefix(l, "\t") {
			if clave != "" {
				campos[clave] = strings.TrimSpace(campos[clave] + " " + strings.TrimSpace(l))
			}
			continue
		}
		k, v, ok := strings.Cut(l, ":")
		if !ok {
			continue
		}
		clave, v = strings.TrimSpace(k), strings.TrimSpace(v)
		if slices.Contains([]string{">", "|", ">-", "|-"}, v) {
			v = ""
		}
		campos[clave] = strings.Trim(v, `"'`)
	}
	return campos, cuerpo, true
}

func limpio(s string, varias bool) bool {
	return strings.TrimSpace(s) != "" && strings.IndexFunc(s, func(r rune) bool {
		return !(varias && (r == '\n' || r == '\t')) && (unicode.IsControl(r) || unicode.Is(unicode.Cf, r))
	}) < 0
}
