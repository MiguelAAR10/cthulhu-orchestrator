package cli

import (
	"bufio"
	"context"
	_ "embed"
	"encoding/json"
	"fmt"
	"html/template"
	"io"
	"os"
	"path/filepath"
	"regexp"

	"orq/internal/app"
	"orq/internal/diario"
	"orq/internal/gitx"
	"orq/internal/orqdir"
)

//go:embed studio.html.tmpl
var studioPage string
var studioTemplate = template.Must(template.New("studio").Parse(studioPage))
var obligationID = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9_.-]{0,63}$`)

type studioView struct {
	Head, Merge, Route, Status    string
	Brain                         bool
	Refs, Passed, Failed, Pending int
	Obligations                   map[string]string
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
				SHA, Route                    string
				Brain                         bool
				Refs, Passed, Failed, Pending int
				Obligations                   map[string]string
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
			v.Passed, v.Failed, v.Pending = d.Passed, d.Failed, d.Pending
			v.Obligations = d.Obligations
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
				v.Status = "Hay fallos"
			case pending:
				v.Status = "Falta evidencia"
			default:
				v.Status = "Casos superados"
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
	merge, err := gitx.Salida(context.Background(), ".", "rev-list", "--first-parent", "--merges", "-1", head)
	if err != nil {
		return fail(err)
	}
	v := studioView{Head: head, Merge: merge}
	if err := v.read(root); err != nil {
		return fail(err)
	}
	if err := studioTemplate.Execute(out, v); err != nil {
		return fail(err)
	}
	return 0
}
