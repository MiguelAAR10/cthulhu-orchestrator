package cli

import (
	"bufio"
	_ "embed"
	"encoding/json"
	"fmt"
	"html/template"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"orq/internal/app"
	"orq/internal/diario"
	"orq/internal/orqdir"
)

//go:embed studio.html.tmpl
var studioPage string
var studioTemplate = template.Must(template.New("studio").Parse(studioPage))
var studioHash = regexp.MustCompile(`^[0-9a-fA-F]{64}$`)
var obligationID = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9_.-]{0,63}$`)

type studioView struct {
	Head, Merge, Route string
	Reports            map[string]studioReport
	Brain              bool
	Refs               int
}
type studioReport struct {
	Status                  string
	Passed, Failed, Pending int
	Obligations             map[string]string
}

// Read only this candidate's entries, in journal order and bounded memory.
func (v *studioView) read(root string) error {
	dir := filepath.Join(root, ".orq")
	info, err := os.Lstat(dir)
	if os.IsNotExist(err) {
		return nil
	}
	if err != nil || !info.IsDir() {
		return fmt.Errorf("directorio de actividad inválido")
	}
	path := diario.Ruta(dir)
	info, err = os.Lstat(path)
	if os.IsNotExist(err) {
		return nil
	}
	if err != nil || !info.Mode().IsRegular() {
		return fmt.Errorf("diario inválido")
	}
	f, err := os.Open(path)
	if err != nil {
		return err
	}
	defer f.Close()
	sc := bufio.NewScanner(f)
	sc.Buffer(make([]byte, 65536), 4<<20)
	for sc.Scan() {
		var e struct {
			Tipo, Paso string
			Datos      struct {
				SHA, Route, Revision, Contract string
				Brain                          bool
				Refs, Passed, Failed, Pending  int
				Obligations                    map[string]string
			}
		}
		if json.Unmarshal(sc.Bytes(), &e) != nil || e.Tipo != "workflow" || e.Datos.SHA != v.Head {
			continue
		}
		d := e.Datos
		switch e.Paso {
		case "ruta":
			v.Route = map[string]string{"meeting": "Reunión", "learning": "Aprendizaje", "research": "Investigación", "slice": "Entrega por etapas", "project": "Proyecto nuevo", "fix": "Corrección"}[d.Route]
			v.Brain, v.Refs = d.Brain, d.Refs
		case "negocio":
			key := "Registro antiguo sin identificación"
			if d.Contract != "" || d.Revision != "" {
				if !studioHash.MatchString(d.Contract) || !studioHash.MatchString(d.Revision) {
					return fmt.Errorf("referencia inválida")
				}
				key = "Revisión " + strings.ToLower(d.Revision) + " · Casos " + strings.ToLower(d.Contract)
			}
			r := studioReport{Passed: d.Passed, Failed: d.Failed, Pending: d.Pending, Obligations: d.Obligations}
			if d.Passed < 0 || d.Failed < 0 || d.Pending < 0 || len(d.Obligations) > 256 {
				return fmt.Errorf("registro inválido")
			}
			failed, pending := d.Failed > 0, d.Pending > 0 || d.Passed == 0
			for id, state := range d.Obligations {
				if !obligationID.MatchString(id) {
					return fmt.Errorf("identificador inválido")
				}
				failed = failed || state == "fallido"
				pending = pending || state != "aprobado"
			}
			switch {
			case failed:
				r.Status = "Hay fallos"
			case pending:
				r.Status = "Falta evidencia"
			case len(d.Obligations) == 0:
				r.Status = "Cobertura sin declarar"
			default:
				r.Status = "Casos superados"
			}
			v.Reports[key] = r
			if len(v.Reports) > 100 {
				return fmt.Errorf("demasiados contratos para una sola captura")
			}
		}
	}
	return sc.Err()
}
func runStudio(out, errs io.Writer) int {
	fail := func(err error) int { fmt.Fprintln(errs, err); return 2 }
	head, err := app.WorkflowHead()
	if err != nil {
		return fail(err)
	}
	root, err := orqdir.Root()
	if err != nil {
		return fail(err)
	}
	merge, err := app.WorkflowMerge(head)
	if err != nil {
		return fail(err)
	}
	v := studioView{Head: head, Merge: merge, Reports: map[string]studioReport{}}
	if err := v.read(root); err != nil {
		return fail(err)
	}
	if err := studioTemplate.Execute(out, v); err != nil {
		return fail(err)
	}
	return 0
}
