package cli

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestWorkflowStart(t *testing.T) {
	t.Setenv("ORQ_NOMBRE", "orq2")
	t.Setenv("ORQ_ROOT", "")
	t.Setenv("ORQ_ROL", "")
	t.Setenv("ORQ_STATE", t.TempDir())
	initGit := func() {
		for _, args := range [][]string{{"init", "-q"}, {"-c", "user.name=Test", "-c", "user.email=test@example.org", "commit", "--allow-empty", "-qm", "start"}} {
			if b, e := exec.Command("git", args...).CombinedOutput(); e != nil {
				t.Fatalf("%s %v", b, e)
			}
		}
	}
	repo := func() string { d := t.TempDir(); t.Chdir(d); initGit(); return d }
	root := repo()
	check := func(want int, args ...string) string {
		out, errs, code := run(t, append([]string{"workflow"}, args...)...)
		if code != want {
			t.Fatalf("%v exit %d %s %s", args, code, out, errs)
		}
		return out
	}
	for need, expected := range map[string]string{
		"Corrige el botón que no guarda":                       "fix → slice",
		"Explícame Brain":                                      "learning →",
		"Reunión de producto":                                  "meeting →",
		"Investiga opciones":                                   "research →",
		"Corrige el color del botón":                           "fix → slice",
		"Quiero implementar una interfaz para consultar datos": "ADR",
	} {
		if out := check(0, "start", need); !strings.Contains(out, expected) || strings.Contains(out, "notes/") {
			t.Fatal(out)
		}
	}
	for _, need := range []string{"algo", "no implementes nada", "No quiero corregir el botón que no guarda", "Corrige el botón pero no cambies datos", "investiga y construye", "corrige o investiga", " "} {
		check(2, "start", need)
	}
	brain := t.TempDir()
	if err := os.Mkdir(filepath.Join(brain, "notes"), 0700); err != nil {
		t.Fatal(err)
	}
	for path, body := range map[string]string{"README.md": "id: demo\ntype: project", "notes/active.md": "id: demo-active\ntitle: private-title\nsource: Owner\nstatus: adopted\ncaptured: 2020-01-01\nstale_after: 2099-01-01\nevidence_level: owner-direction\ntags: [brain]"} {
		if err := os.WriteFile(filepath.Join(brain, path), []byte("---\n"+body+"\n---\nsecret"), 0600); err != nil {
			t.Fatal(err)
		}
	}
	check(2, "brain", brain, "other")
	check(0, "brain", brain, "demo")
	need := "Explícame Brain private-request"
	if out := check(0, "start", need); !strings.Contains(out, "private-title") || strings.Contains(out, "secret") {
		t.Fatal(out)
	}
	if out := check(0, "start", "Investiga frontend"); strings.Contains(out, "private-title") {
		t.Fatal(out)
	}
	journal, err := os.ReadFile(filepath.Join(root, ".orq", "diario.jsonl"))
	if err != nil || strings.Contains(string(journal), "private-") || strings.Contains(string(journal), brain) {
		t.Fatal(string(journal), err)
	}
	repo()
	if out := check(0, "start", need); strings.Contains(out, "private-title") {
		t.Fatal(out)
	}
	t.Chdir(root)
	if out := check(0, "start", need); !strings.Contains(out, "private-title") {
		t.Fatal(out)
	}
	check(0, "brain", "off")
	if out := check(0, "start", need); strings.Contains(out, "private-title") {
		t.Fatal(out)
	}

	check(0, "brain", brain, "demo")
	// A repository recreated at the same path must opt in again.
	if err := os.Rename(".git", ".old-git"); err != nil {
		t.Fatal(err)
	}
	initGit()
	if out := check(0, "start", need); strings.Contains(out, "private-title") {
		t.Fatal(out)
	}
}

func TestStartBeforeFirstCommit(t *testing.T) {
	t.Chdir(t.TempDir())
	t.Setenv("ORQ_NOMBRE", "orq2")
	t.Setenv("ORQ_ROL", "")
	if err := exec.Command("git", "init", "-q").Run(); err != nil {
		t.Fatal(err)
	}
	out, errs, code := run(t, "workflow", "start", "Crea una interfaz")
	if code != 0 || !strings.Contains(out, "feature →") || !strings.Contains(errs, "sin guardar") {
		t.Fatalf("%d %s %s", code, out, errs)
	}
	if _, err := os.Stat(".orq"); !os.IsNotExist(err) {
		t.Fatal("phantom journal")
	}
}

func TestStartEmptyTreeMatchesJournal(t *testing.T) {
	t.Chdir(t.TempDir())
	t.Setenv("ORQ_NOMBRE", "orq2")
	t.Setenv("ORQ_ROL", "")
	t.Setenv("ORQ_ROOT", "")
	git := func(args ...string) {
		if raw, err := exec.Command("git", args...).CombinedOutput(); err != nil {
			t.Fatalf("%s %v", raw, err)
		}
	}
	git("init", "-q")
	root, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	check := func(route string) {
		git("-c", "user.name=Test", "-c", "user.email=test@example.org", "commit", "--allow-empty", "-qm", "start")
		out, errs, code := run(t, "workflow", "start", "Implementa una interfaz para consultar datos")
		raw, err := os.ReadFile(filepath.Join(root, ".orq/diario.jsonl"))
		lines := strings.Split(strings.TrimSpace(string(raw)), "\n")
		if err != nil || code != 0 || !strings.Contains(out, "feature → "+route) || !strings.Contains(out, "ADR") || !strings.Contains(lines[len(lines)-1], `"route":"`+route+`"`) {
			t.Fatalf("%s %s %v %s", out, errs, err, raw)
		}
	}
	check("project")
	if err := os.WriteFile("app", []byte("product"), 0600); err != nil {
		t.Fatal(err)
	}
	git("add", "app")
	check("slice")
	if err := os.Mkdir("new", 0700); err != nil {
		t.Fatal(err)
	}
	t.Chdir("new")
	check("slice")
}

func TestStartSpecialists(t *testing.T) {
	t.Setenv("ORQ_NOMBRE", "orq2")
	t.Setenv("ORQ_ROOT", "")
	t.Setenv("ORQ_ROL", "")
	t.Setenv("ORQ_STATE", t.TempDir())
	t.Chdir(t.TempDir())
	for _, args := range [][]string{{"init", "-q"}, {"-c", "user.name=Test", "-c", "user.email=test@example.org", "commit", "--allow-empty", "-qm", "start"}} {
		if b, err := exec.Command("git", args...).CombinedOutput(); err != nil {
			t.Fatalf("%s %v", b, err)
		}
	}
	for _, tc := range []struct{ need, route, roles, files string }{
		{"Necesito un formulario con un asistente que consulte una API de pagos", "feature → project", "product,frontend,backend,ai,quality,production", "product,frontend-ux,backend,ai-agents,quality-testing,production"},
		{"El formulario no guarda", "fix → slice", "product,frontend,quality,production", "product,frontend-ux,quality-testing,production"},
		{"Corrige el diseño del modelo de datos", "fix → slice", "product,backend,quality,production", "product,backend,quality-testing,production"},
		{"Implementa un modelo de datos y un modelo de lenguaje", "feature → project", "product,backend,ai,quality,production", "product,backend,ai-agents,quality-testing,production"},
		{"Implementa la cola de workers con reintentos", "feature → project", "product,backend,quality,production", "product,backend,quality-testing,production"},
		{"Quiero un panel de Studio para ver las colas y los agentes", "feature → project", "product,frontend,backend,ai,quality,production", "product,frontend-ux,backend,ai-agents,quality-testing,production"},
		{"Corrige el servidor heredado", "fix → slice", "product,backend,recovery,quality,production", "product,backend,brownfield-recovery,quality-testing,production"},
		{"¿Por qué el formulario no guarda?", "learning → answer", "learning", ""},
		{"Compara alternativas de IA", "research →", "research", ""},
	} {
		out, errs, code := run(t, "workflow", "start", tc.need)
		if code != 0 || !strings.Contains(out, tc.route) || !strings.Contains(out, "Especialistas sugeridos · "+strings.ReplaceAll(tc.roles, ",", ", ")) {
			t.Fatalf("%s: %d %s %s", tc.need, code, out, errs)
		}
		if tc.files == "" {
			if strings.Contains(out, "criteria/") {
				t.Fatal(out)
			}
		} else if !strings.Contains(out, "cada obligación crítica") || !strings.Contains(out, "criteria/"+strings.ReplaceAll(tc.files, ",", ".md, criteria/")+".md") {
			t.Fatal(out)
		}
		raw, err := os.ReadFile(".orq/diario.jsonl")
		lines := strings.Split(strings.TrimSpace(string(raw)), "\n")
		last := lines[len(lines)-1]
		if err != nil || !strings.Contains(last, `"specialists":"`+tc.roles+`"`) || !strings.Contains(last, `"criteria":"`+tc.files+`"`) || strings.Contains(last, tc.need) {
			t.Fatalf("%s %v", last, err)
		}
	}
}
