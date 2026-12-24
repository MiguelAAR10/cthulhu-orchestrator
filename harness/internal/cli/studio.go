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
	Product               studioMap
	Runs                  []studioRun
	Launches              int
	Head, Merge, Route    string
	Specialists, Criteria []string
	Action                string
	Blocked               []string
	Reports               map[string]studioReport
	Brain                 bool
	Refs                  int
	Selection             string
	Incomplete            bool
}
type studioReport struct {
	Status, Results, Origin string
	Counts                  map[string]int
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
				Selection                                                              string
				Incomplete                                                             bool
				SHA, Route, Revision, Contract, Results, Specialists, Criteria, Origin string
				Counts                                                                 map[string]int
				Brain                                                                  bool
				Refs, Passed, Failed, Pending                                          int
				Obligations                                                            map[string]string
			}
		}
		if json.Unmarshal(sc.Bytes(), &e) != nil {
			continue
		}
		if e.Tipo == "lanzamiento" || e.Tipo == "heavy" {
			var run studioRunEvent
			if json.Unmarshal(sc.Bytes(), &run) == nil {
				v.observe(run)
			}
			continue
		}
		if e.Tipo != "workflow" || e.Datos.SHA != v.Head {
			continue
		}
		d := e.Datos
		switch e.Paso {
		case "ruta":
			v.Route = map[string]string{"meeting": "Reunión", "learning": "Aprendizaje", "research": "Investigación", "slice": "Entrega por etapas", "project": "Proyecto nuevo", "fix": "Corrección"}[d.Route]
			v.Brain, v.Refs = d.Brain, d.Refs
			v.Incomplete, v.Selection = d.Incomplete, ""
			if studioHash.MatchString(d.Selection) {
				v.Selection = d.Selection
			}
			v.Specialists, v.Criteria = nil, nil
			for _, k := range strings.Split(d.Specialists, ",") {
				if label := specialistNames[k]; label != "" {
					v.Specialists = append(v.Specialists, label)
				}
			}
			for _, k := range strings.Split(d.Criteria, ",") {
				if obligationID.MatchString(k) {
					v.Criteria = append(v.Criteria, k)
				}
			}
		case "negocio":
			key := "Registro antiguo sin identificación"
			if d.Contract != "" || d.Revision != "" {
				if !studioHash.MatchString(d.Contract) || !studioHash.MatchString(d.Revision) {
					return fmt.Errorf("referencia inválida")
				}
				key = "Revisión " + strings.ToLower(d.Revision) + " · Casos " + strings.ToLower(d.Contract)
			}
			r := studioReport{Passed: d.Passed, Failed: d.Failed, Pending: d.Pending, Obligations: d.Obligations}
			r.Origin = map[string]string{"externa": "Evaluación externa", "simulacion": "Simulación", "supervisada": "Ejecución supervisada"}[d.Origin]
			if r.Origin == "" {
				r.Origin = "Registro histórico sin procedencia"
			}
			if d.Origin != "supervisada" {
				for id, state := range d.Obligations {
					if state == "aprobado" {
						d.Obligations[id] = "pendiente"
					}
				}
			}
			if studioHash.MatchString(d.Results) {
				r.Results = d.Results
			}
			if len(d.Counts) > 256 {
				return fmt.Errorf("demasiadas obligaciones")
			}
			r.Counts = d.Counts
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
func runStudio(args []string, out, errs io.Writer) int {
	fail := func(err error) int { fmt.Fprintln(errs, err); return 2 }
	product, err := studioProduct(args, errs)
	if err != nil {
		return fail(err)
	}
	root, err := orqdir.Root()
	if err != nil {
		return fail(err)
	}
	// The activity root may be overridden or inherited from a worker clone.
	// An atlas must never combine its local model with another project's runs.
	common, err := app.WorkflowGitDir()
	if err != nil {
		return fail(err)
	}
	journalRoot, e1 := os.Stat(root)
	projectRoot, e2 := os.Stat(filepath.Dir(common))
	if e1 != nil || e2 != nil || !os.SameFile(journalRoot, projectRoot) {
		return fail(fmt.Errorf("el diario pertenece a otro proyecto. Abre Studio desde el checkout principal"))
	}
	product.Name = filepath.Base(filepath.Dir(common))
	head := product.Revision
	merge, err := app.WorkflowMerge(head)
	if err != nil {
		return fail(err)
	}
	v := studioView{Product: product, Head: head, Merge: merge, Reports: map[string]studioReport{}}
	if err := v.read(root); err != nil {
		return fail(err)
	}
	v.queue(app.WorkflowNext())
	if current, err := app.WorkflowHead(); err != nil || current != head {
		return fail(fmt.Errorf("cambió HEAD durante la captura"))
	}
	if err := studioTemplate.Execute(out, v); err != nil {
		return fail(err)
	}
	return 0
}

var specialistNames = map[string]string{
	"product": "Producto", "frontend": "Interfaz", "backend": "Servicios", "ai": "Agentes", "quality": "Calidad", "production": "Operaciones", "recovery": "Recuperación", "learning": "Aprendizaje", "meeting": "Reunión", "research": "Investigación",
}

// Queue eligibility belongs to the shared project, unlike candidate evidence.
func (v *studioView) queue(q app.NextReport, err error) {
	v.Action = "Sin trabajo listo para construir"
	if err != nil {
		v.Action = "No se pudo comprobar la cola del proyecto"
		return
	}
	if w := q.Next; w != nil {
		verb := "Preparar"
		if w.Reason == "answered" {
			verb = "Retomar"
		}
		v.Action = verb + " el ticket " + w.Ticket
		if w.Task != "" {
			v.Action += " · " + w.Task
		}
	}
	labels := map[string]string{
		"policy": "Comprobar pausas y autorización de trabajo", "closed": "Cierre registrado", "delivery": "Confirmar integración antes de repetir el trabajo",
		"question": "Responder la pregunta pendiente", "answer": "Recuperar la respuesta registrada, su archivo cambió o falta", "approval": "Revisar contrato y aprobación vigente",
		"review": "Revisar el resultado del constructor", "failed": "Diagnosticar el intento fallido", "active": "Trabajo en curso", "unknown": "Reconciliar la ejecución anterior", "plan": "Verificar el plan", "dependencies": "Resolver dependencias", "done": "Plan completado", "capacity": "Esperar capacidad disponible",
	}
	for _, w := range q.Blocked {
		label := labels[w.Reason]
		if label == "" {
			label = "Comprobar estado"
		}
		v.Blocked = append(v.Blocked, w.Ticket+" · "+label)
	}
}
