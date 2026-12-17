package cli

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"orq/internal/business"
)

const originCases = `{"obligaciones":["FR1"],"casos":[{"id":"C1","obligacion":"FR1","expected":[]}]}`
const originResults = `[{"id":"C1","estado":"completo","acciones":[]}]`

func TestBusinessUntrustedRecord(t *testing.T) {
	f := deliveryWithCases(t, deliveryChange, nil, originCases)
	f.ready()
	gitT(t, f.root, "switch", "-q", deliveryBranch)
	cases := "docs/deliveries/01/business.json"
	results := filepath.Join(f.dir, "results")
	f.write(results, originResults)
	path := f.evidenceFile("business", ".json")
	check := func(want int, args ...string) string {
		out, errs, code := run(t, args...)
		if code != want {
			t.Fatalf("%v: exit %d %s %s", args, code, out, errs)
		}
		return out
	}
	if out := check(0, "check", "--business", cases, results); !strings.Contains(out, `"estado":"pendiente"`) || !strings.Contains(out, `"acreditada":false`) {
		t.Fatal(out)
	}
	for _, src := range []string{"externa", "simulacion"} {
		args := []string{"check", "--business", cases, results, "--record", f.sha, f.revision}
		if src == "simulacion" {
			args = append(args, "--simulation")
		}
		record := check(0, args...)
		f.write(path, record)
		out := check(1, "workflow", "business", cases, path, f.revision)
		if !strings.Contains(out, `"origen":"`+src+`"`) || !strings.Contains(out, `"estado":"pendiente"`) {
			t.Fatal(out)
		}
		var fake map[string]string
		if err := json.Unmarshal([]byte(record), &fake); err != nil {
			t.Fatal(err)
		}
		delete(fake, "origin")
		legacy, _ := json.Marshal(fake)
		f.write(path, string(legacy))
		if out := check(1, "workflow", "business", cases, path, f.revision); !strings.Contains(out, `"origen":"historica"`) {
			t.Fatal(out)
		}
		f.write(path, record)
		check(1, "workflow", "business", cases, path, f.revision)
		fake["origin"] = "supervisada"
		fake["operation"] = "123456789abc"
		raw, _ := json.Marshal(fake)
		f.write(path, string(raw))
		check(2, "workflow", "business", cases, path, f.revision)
	}
	page := check(0, "workflow", "studio")
	if !strings.Contains(page, "Simulación") || !strings.Contains(page, "FR1 · pendiente") {
		t.Fatal(page)
	}
	gitT(t, f.root, "switch", "-q", "main")
	if err := os.Remove(path); err != nil {
		t.Fatal(err)
	}
	f.write(path, check(0, "check", "--business", cases, results, "--record", f.sha, f.revision))
	f.call(1, "refused business-unverified:", "--merge")
	if f.calls("pr merge ") != 0 {
		t.Fatal("merged untrusted results")
	}
	f.assertBaseIntact()
}

func TestBusinessSupervised(t *testing.T) {
	for _, value := range []string{"available", "missing"} {
		t.Run(value, func(t *testing.T) { testObservedStock(t, value) })
	}
}

func testObservedStock(t *testing.T, value string) {
	const cases = `{"obligaciones":["FR1"],"casos":[{"id":"C1","obligacion":"FR1","expected":[{"tipo":"consulta","stock":"available"}]}]}`
	const verifier = `set -eu
IFS= read -r stock < ` + deliveryChange + `
case "$stock" in available|missing) ;; *) exit 2 ;; esac
printf '[{"id":"C1","estado":"completo","acciones":[{"tipo":"consulta","stock":"%s"}]}]\n' "$stock"
`
	f := deliveryWithObservation(t, deliveryChange, declareFR1, cases, value+"\n", verifier)
	f.ready()
	wt, job, drive := prepareBusinessCapture(t, f)
	path := f.evidenceFile("business", ".json")
	job["build"] = []string{"true"}
	drive(2, "invalid job")
	delete(job, "build")
	job["check"] = []string{"true"}
	drive(1, "expected independent")
	job["check"] = []string{"/bin/bash", "-p", "docs/deliveries/01/business.sh"}
	drive(0, "supervised business capture")
	drive(0, "historical")
	if value == "missing" {
		f.assertBusinessBlock("business-failed: FR1: Revisar caso C1. (see business-report-" + f.sha[:8] + ".json)")
	} else {
		f.expectDelivery(0, "ready "+f.sha)
		assertCreditedBusinessReport(t, f)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var record map[string]string
	if json.Unmarshal(data, &record) != nil || record["sha"] != f.sha || !strings.Contains(record["results_json"], `"stock":"`+value+`"`) {
		t.Fatal(string(data))
	}
	t.Chdir(wt)
	replay := func(want int) {
		t.Helper()
		out, errs, code := run(t, "workflow", "business", "docs/deliveries/01/business.json", path, f.revision)
		state := "aprobado"
		if want == 1 {
			state = "fallido"
		}
		if code != want || (want != 2 && (!strings.Contains(out, `"id":"FR1","estado":"`+state+`"`) || !strings.Contains(out, `"origen":"supervisada"`) || !strings.Contains(out, `"acreditada":true`) || !strings.Contains(out, `"historico":true`))) {
			t.Fatalf("%d %s %s", code, out, errs)
		}
	}
	if value == "missing" {
		replay(1)
		return
	}
	replay(0)
	f.write(path, string(data)+" ")
	replay(2)
	f.write(path, string(data))
	journal := filepath.Join(f.root, ".orq", "diario.jsonl")
	events, err := os.ReadFile(journal)
	if err != nil {
		t.Fatal(err)
	}
	f.write(journal, strings.ReplaceAll(string(events), `"paso":"fin"`, `"paso":"cancel"`))
	replay(2)
	for _, change := range []string{"fallo", "desconocido"} {
		f.write(journal, strings.ReplaceAll(string(events), `"resultado":"ok"`, `"resultado":"`+change+`"`))
		replay(2)
	}
	f.write(journal, string(events))
	t.Chdir(f.root)
	job["attempt"] = 2
	job["business"] = path + ".new"
	drive(0, "supervised business capture")
	t.Chdir(wt)
	replay(2)
	f.write(journal, "")
	replay(2)
	t.Chdir(f.root)
	f.assertBusinessBlock("business-invalid: FR1: invalid business cases or record")
}

func TestBusinessSupervisedReportsFailedObligation(t *testing.T) {
	const cases = `{"obligaciones":["FR1","FR2"],"casos":[{"id":"C1","obligacion":"FR1","expected":[]},{"id":"C2","obligacion":"FR2","expected":[{"tipo":"confirmar"}]}]}`
	const observations = `[{"id":"C1","estado":"completo","acciones":[]},{"id":"C2","estado":"completo","acciones":[]}]`
	const verifier = "test -f " + deliveryChange + " || exit 1\nprintf '%s\\n' '" + observations + "'\n"
	f := deliveryWithObservation(t, deliveryChange, declareFR1, cases, "candidate\n", verifier)
	f.ready()
	_, _, drive := prepareBusinessCapture(t, f)
	drive(0, "supervised business capture")
	f.assertBusinessBlock("business-failed: FR2: Revisar caso C2. (see business-report-" + f.sha[:8] + ".json)")

	raw, err := os.ReadFile(f.evidenceFile("business-report", ".json"))
	if err != nil {
		t.Fatal(err)
	}
	var report business.Report
	if err := json.Unmarshal(raw, &report); err != nil {
		t.Fatal(err)
	}
	if !report.Credited || report.Origin != "supervisada" || len(report.Obligaciones) != 2 ||
		report.Obligaciones[0].ID != "FR1" || report.Obligaciones[0].Estado != "aprobado" ||
		report.Obligaciones[1].ID != "FR2" || report.Obligaciones[1].Estado != "fallido" {
		t.Fatalf("expected accredited FR1 pass and FR2 failure: %s", raw)
	}
}

func prepareBusinessCapture(t *testing.T, f *deliveryFixture) (string, map[string]any, func(int, string)) {
	t.Helper()
	t.Setenv("ORQ_ROOT", f.root)
	t.Setenv("CTHULHU_ESTADO", filepath.Join(f.dir, "life"))
	t.Setenv("ORQ_STATE", filepath.Join(f.dir, "state"))
	t.Setenv("ORQ_CONFIG", filepath.Join(f.dir, "config"))
	t.Setenv("ORQ_LIMITS", filepath.Join(f.dir, "limits"))
	f.write(os.Getenv("ORQ_LIMITS"), `{"min_free_gb":{"/":1},"state_max_age_hours":24,"scratch":{"paths":["/tmp"],"quota_gb":1,"critical_free_gb":1}}`)
	f.write(os.Getenv("ORQ_CONFIG"), `{"recursos":{"ram_por_agente_gb":0.01,"reserva_ram_gb":0,"cpu_por_agente":0.01,"reserva_cpus":0,"carga_max":100000}}`)
	wt := filepath.Join(f.dir, "wt")
	gitT(t, f.root, "worktree", "add", "-q", wt, deliveryBranch)
	job := map[string]any{"ticket": "01", "base": f.sha, "revision": f.revision, "task": "business", "attempt": 1, "provider": "codex", "worktree": wt, "log": filepath.Join(f.dir, "log"), "branch": deliveryBranch, "business": f.evidenceFile("business", ".json"), "heavy": "test", "check": []string{"/bin/bash", "-p", "docs/deliveries/01/business.sh"}}
	drive := func(want int, msg string) {
		t.Helper()
		input, _ := json.Marshal([]any{job})
		var out, errs strings.Builder
		code := driveWorkflow(strings.NewReader(string(input)), &out, &errs)
		if code != want || !strings.Contains(out.String()+errs.String(), msg) {
			t.Fatalf("code %d: %s %s", code, out.String(), errs.String())
		}
	}
	return wt, job, drive
}

func assertCreditedBusinessReport(t *testing.T, f *deliveryFixture) {
	t.Helper()
	data, err := os.ReadFile(f.evidenceFile("business-report", ".json"))
	if err != nil {
		t.Fatal(err)
	}
	var report struct {
		SHA      string `json:"sha"`
		Revision string `json:"revision"`
		business.Report
	}
	if err := json.Unmarshal(data, &report); err != nil {
		t.Fatal(err)
	}
	if report.SHA != f.sha || report.Revision != f.revision || report.Origin != "supervisada" ||
		!report.Credited || report.Operation == "" || len(report.Obligaciones) != 1 || len(report.Casos) != 1 ||
		report.Obligaciones[0].ID != "FR1" || report.Obligaciones[0].Estado != "aprobado" ||
		report.Casos[0].ID != "C1" || report.Casos[0].Obligacion != "FR1" || report.Casos[0].Estado != "aprobado" {
		t.Fatalf("unexpected accredited report: %s", data)
	}
	t.Logf("accredited supervised report for %s at revision %s, operation %s, FR1 and C1 approved", report.SHA, report.Revision, report.Operation)
}
