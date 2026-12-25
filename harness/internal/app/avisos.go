package app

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

	"orq/internal/orqdir"
	"orq/internal/proyectos"
	"orq/internal/state"
	"orq/internal/sysinfo"
	"orq/internal/vida"
)

// Los avisos salen de los diarios cada vez que se leen, así que sobreviven a un reinicio y no
// pueden contradecirlos. Lo único que se guarda es cuáles vio ya el responsable. No se envía nada.

// Aviso es un hecho que espera al responsable. Su ID es siempre el mismo para el mismo hecho: si la
// misión se detiene otra vez, es otro aviso.
type Aviso struct {
	ID       string     `json:"id"`
	Tipo     string     `json:"tipo"` // aprobar, renovar, detenido, tope o entregado
	Proyecto string     `json:"proyecto"`
	Ruta     string     `json:"ruta"`
	Encargo  string     `json:"encargo"`
	Titulo   string     `json:"titulo"`
	Que      string     `json:"que"`
	Motivo   string     `json:"motivo,omitempty"`
	Sigue    string     `json:"sigue"`
	Desde    *time.Time `json:"desde,omitempty"` // ausente si no se sabe
	Visto    *time.Time `json:"visto,omitempty"`
}

// ListaAvisos trae los avisos vigentes, primero los no vistos. Lo que no se pudo leer va en Errores:
// una lista vacía con errores no quiere decir que no haya nada pendiente.
type ListaAvisos struct {
	Avisos  []Aviso  `json:"avisos"`
	Nuevos  int      `json:"nuevos"`
	Errores []string `json:"errores,omitempty"`
}

var (
	idAviso   = regexp.MustCompile(`^[0-9a-f]{12}$`)
	esTope    = regexp.MustCompile(`(?i)\btope\b|agotó su plazo`)
	queAvisos = map[string]string{
		"aprobar": "Espera tu sí", "renovar": "Hay que ponerla al día", "detenido": "Se detuvo",
		"tope": "Llegó a un tope", "entregado": "Entregado, falta tu revisión",
	}
)

func rutaAvisos() string { return filepath.Join(state.Dir(), "avisos-vistos.json") }

func leerVistos() (map[string]time.Time, error) {
	out := map[string]time.Time{}
	raw, err := os.ReadFile(rutaAvisos())
	if os.IsNotExist(err) {
		return out, nil
	}
	if err == nil {
		err = json.Unmarshal(raw, &out)
	}
	if err != nil {
		return map[string]time.Time{}, fmt.Errorf("no se sabe qué avisos viste ya: %w", err)
	}
	return out, nil
}

// Avisos junta los de todos los proyectos dados de alta y, si se está en otro, también los de ese.
// No escribe nada: Studio puede llamarla en cada visita.
func Avisos() ListaAvisos {
	out := ListaAvisos{Avisos: []Aviso{}}
	falla := func(donde string, err error) { out.Errores = append(out.Errores, donde+": "+err.Error()) }
	vistos, err := leerVistos()
	if err != nil {
		falla("vistos", err)
	}
	ps, err := proyectos.Listar()
	if err != nil {
		falla("proyectos", err)
	}
	if s, err := AbrirEncargos(); err == nil && !slices.ContainsFunc(ps, func(p proyectos.Proyecto) bool { return p.Ruta == s.root }) {
		ps = append(ps, proyectos.Proyecto{Nombre: filepath.Base(s.root), Ruta: s.root})
	}
	base := Encargos{runStore{life: vida.Entorno{Raiz: RaizVida(), Ahora: time.Now}, machine: sysinfo.LeerMaquina}, 15 * time.Second}
	for _, p := range ps {
		s, err := base.encargosDe(p)
		if err != nil {
			falla(p.Nombre, err)
			continue
		}
		as, err := s.avisos(p.Nombre)
		if err != nil {
			falla(p.Nombre, err)
		}
		for _, a := range as {
			if t, ok := vistos[a.ID]; ok {
				a.Visto = &t
			} else {
				out.Nuevos++
			}
			out.Avisos = append(out.Avisos, a)
		}
	}
	slices.SortStableFunc(out.Avisos, func(a, b Aviso) int {
		if (a.Visto == nil) != (b.Visto == nil) {
			if a.Visto == nil {
				return -1
			}
			return 1
		}
		if a.Desde == nil || b.Desde == nil {
			return 0
		}
		return b.Desde.Compare(*a.Desde)
	})
	return out
}

// avisos usa la misma regla que «Te toca» en Studio: lo integrado, sustituido o cerrado no avisa.
func (s Encargos) avisos(nombre string) ([]Aviso, error) {
	lista, err := s.Listar()
	if err != nil {
		return nil, err
	}
	guardadas, _ := s.propuestas()
	principal := s.principal()
	var out []Aviso
	for _, e := range lista {
		v := s.vista(e)
		v.integrada(principal, s.root)
		v.sustituida(e, guardadas)
		if !v.TuTurno {
			continue
		}
		a := Aviso{Proyecto: nombre, Ruta: s.root, Encargo: e.ID, Titulo: v.Titulo, Motivo: v.Bloqueo, Sigue: v.Proxima}
		switch {
		case e.Resultado == "propuesto" && v.Bloqueo != "":
			a.Tipo = "renovar"
		case e.Resultado == "propuesto":
			a.Tipo = "aprobar"
		case e.Resultado == "entregado":
			a.Tipo = "entregado"
		case esTope.MatchString(e.Motivo):
			a.Tipo = "tope"
		default:
			a.Tipo = "detenido"
		}
		a.Que = queAvisos[a.Tipo]
		if v.SinComprobar > 0 {
			a.Que = entregadoSin(v.SinComprobar) + ", falta tu revisión"
		}
		if !e.ultimo.IsZero() {
			a.Desde = &e.ultimo
		}
		clase := a.Tipo
		if clase == "tope" {
			clase = "detenido" // es la misma parada, se nombre como se nombre
		}
		raw, _ := json.Marshal([]string{s.root, e.ID, clase, e.ultimo.UTC().Format(time.RFC3339Nano)})
		a.ID = fmt.Sprintf("%x", sha256.Sum256(raw))[:12]
		out = append(out, a)
	}
	return out, nil
}

// VerAvisos marca como vistos esos avisos, o todos los vigentes sin nombrar ninguno. Lo hace solo el
// responsable: un agente no puede esconderle lo que le espera.
func VerAvisos(ids []string, terminal bool) (int, error) {
	if !terminal || os.Getenv("ORQ_ROL") != "" {
		return 0, errors.New("solo el responsable marca avisos como vistos, en su terminal")
	}
	l := Avisos()
	vigente := map[string]bool{}
	for _, a := range l.Avisos {
		vigente[a.ID] = true
	}
	for _, id := range ids {
		if !idAviso.MatchString(id) || !vigente[id] {
			return 0, fmt.Errorf("no hay un aviso vigente %q", id)
		}
	}
	if len(ids) == 0 {
		for id := range vigente {
			ids = append(ids, id)
		}
	}
	if err := os.MkdirAll(state.Dir(), 0o700); err != nil {
		return 0, err
	}
	soltar, err := orqdir.Candado(rutaAvisos())
	if err != nil {
		return 0, err
	}
	defer soltar()
	vistos, err := leerVistos()
	if err != nil {
		return 0, err
	}
	n, ahora := 0, time.Now().UTC().Truncate(time.Second)
	for _, id := range ids {
		if _, ya := vistos[id]; !ya {
			vistos[id] = ahora
			n++
		}
	}
	if n == 0 {
		return 0, nil
	}
	raw, err := json.MarshalIndent(vistos, "", "  ")
	if err != nil {
		return 0, err
	}
	return n, orqdir.WriteAtomic(rutaAvisos(), append(raw, '\n'))
}

// Linea resume el aviso para la terminal.
func (a Aviso) Linea() string {
	desde := Desconocido
	if a.Desde != nil {
		desde = a.Desde.Local().Format("02/01 15:04")
	}
	s := fmt.Sprintf("%s  %s · %s · %s (%s) · %s", a.ID, a.Que, a.Proyecto, a.Titulo, a.Encargo, desde)
	if a.Visto != nil {
		s += " · visto"
	}
	if m := a.Motivo; m != "" && m != a.Sigue {
		s += "\n    Por qué: " + strings.ReplaceAll(m, "\n", " ")
	}
	return s + "\n    Sigue: " + strings.ReplaceAll(a.Sigue, "\n", " ")
}
