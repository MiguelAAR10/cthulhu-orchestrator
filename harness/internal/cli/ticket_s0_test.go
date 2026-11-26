package cli

import (
	"crypto/sha256"
	"encoding/hex"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// S0 · close step 1: the approval is enforceable, contradictions fail, models never block, and the
// paths the acceptance criterion and the flow cite are grounded in a repo.

// revisionDe is the contract of `Approved revision:`, written apart from the code: line endings as LF,
// every `## Status` section (its heading up to the next `## ` heading) left out, trailing spaces and
// tabs cut from each line, trailing blank lines dropped, then the sha256 of the lines joined by LF, in hex.
func revisionDe(body string) string {
	var keep []string
	enStatus := false
	for _, l := range strings.Split(strings.ReplaceAll(body, "\r\n", "\n"), "\n") {
		if strings.HasPrefix(l, "## ") {
			enStatus = strings.TrimSpace(l) == "## Status"
		}
		if !enStatus {
			keep = append(keep, strings.TrimRight(l, " \t"))
		}
	}
	for len(keep) > 0 && keep[len(keep)-1] == "" {
		keep = keep[:len(keep)-1]
	}
	sum := sha256.Sum256([]byte(strings.Join(keep, "\n")))
	return hex.EncodeToString(sum[:])
}

var statusRe = regexp.MustCompile(`(?ms)^## Status\n.*?(^## |\z)`)

// aprobar writes the approval block the skill writes on the Owner's "aprobado", naming quien.
func aprobar(t *testing.T, body, quien string) string {
	t.Helper()
	if !statusRe.MatchString(body) {
		t.Fatal("ticket has no ## Status")
	}
	bloque := "## Status\napproved\nApproved by: " + quien + ", 2026-11-26\nApproved revision: " + revisionDe(body) + "\n\n"
	return statusRe.ReplaceAllString(body, strings.ReplaceAll(bloque, "$", "$$")+"$1")
}

func checkCon(t *testing.T, body string, flags ...string) (string, int) {
	t.Helper()
	out, errs, code := run(t, append(append([]string{"ticket", "check"}, flags...), escribirTicket(t, body))...)
	return out + errs, code
}

// Approved by: names the Owner configured (owner, default Miguel); anyone else fails.
func TestTicketAprobadorEsElOwner(t *testing.T) {
	ej := ejemploTicket(t)
	for _, bueno := range []string{"Miguel", "miguel"} {
		if out, code := checkTicket(t, aprobar(t, ej, bueno)); code != 0 {
			t.Errorf("approved by %s: exit %d\n%s", bueno, code, out)
		}
	}
	for _, malo := range []string{"anyone", "Owner", "Claude", "Atena", "Miguel or anyone"} {
		if out, code := checkTicket(t, aprobar(t, ej, malo)); code != 1 || !strings.Contains(out, "Status") || !strings.Contains(out, malo) {
			t.Errorf("approved by %q: exit %d\n%s", malo, code, out)
		}
	}
	cfg := filepath.Join(t.TempDir(), "config.json")
	os.WriteFile(cfg, []byte(`{"owner":"Ana"}`), 0o644)
	t.Setenv("ORQ_NOMBRE", "orq2")
	t.Setenv("ORQ_CONFIG", cfg)
	if out, code := checkTicket(t, aprobar(t, ej, "Ana")); code != 0 {
		t.Errorf("configured owner Ana: exit %d\n%s", code, out)
	}
	if out, code := checkTicket(t, aprobar(t, ej, "Miguel")); code != 1 || !strings.Contains(out, "Ana") {
		t.Errorf("Miguel when the owner is Ana: exit %d\n%s", code, out)
	}
}

// The approval binds to the exact content: any edit after it is "approval stale".
func TestTicketAprobacionVieja(t *testing.T) {
	ap := aprobar(t, ejemploTicket(t), "Miguel")
	for nombre, body := range map[string]string{
		"value edited":      cambiar(t, ap, "for a day", "for a week"),
		"criterion edited":  cambiar(t, ap, "\"1 approved\"", "\"2 approved\""),
		"section added":     cambiar(t, ap, "## Status", "## Flow\n1. extra\n\n## Status"),
		"wrong revision":    regexp.MustCompile(`Approved revision: [0-9a-f]{64}`).ReplaceAllString(ap, "Approved revision: "+strings.Repeat("0", 64)),
		"models line added": cambiar(t, ap, "- review: grok", "- review: grok\n- review: opus"),
	} {
		if out, code := checkTicket(t, body); code != 1 || !strings.Contains(out, "approval stale") {
			t.Errorf("%s: exit %d\n%s", nombre, code, out)
		}
	}
	sinRev := regexp.MustCompile(`(?m)^Approved revision: .*\n`).ReplaceAllString(ap, "")
	if out, code := checkTicket(t, sinRev); code != 1 || !strings.Contains(out, "Approved revision") {
		t.Errorf("approved without a revision: exit %d\n%s", code, out)
	}
	// CRLF and trailing spaces are not an edit.
	if out, code := checkTicket(t, strings.ReplaceAll(ap, "\n", " \r\n")); code != 0 {
		t.Errorf("CRLF and trailing spaces: exit %d\n%s", code, out)
	}
	// The output names the revision, so the skill can bind the approval to what the Owner read.
	if out, code := checkTicket(t, ejemploTicket(t)); code != 0 || !strings.Contains(out, "revision "+revisionDe(ejemploTicket(t))) {
		t.Errorf("draft output does not name its revision: exit %d\n%s", code, out)
	}
}

// --ready: exit 0 only when complete, approved by the Owner and current. A plain check accepts a complete draft.
func TestTicketCheckReady(t *testing.T) {
	ej := ejemploTicket(t)
	ap := aprobar(t, ej, "Miguel")
	casos := []struct {
		nombre string
		body   string
		plain  int
		ready  int
	}{
		{"complete draft", ej, 0, 1},
		{"approved and current", ap, 0, 0},
		{"approved, then edited", cambiar(t, ap, "for a day", "for a week"), 1, 1},
		{"approved by anyone", aprobar(t, ej, "anyone"), 1, 1},
		{"incomplete draft", sinSeccion(t, ej, "Flow"), 1, 1},
	}
	for _, c := range casos {
		if out, code := checkCon(t, c.body); code != c.plain {
			t.Errorf("%s, plain: exit %d, want %d\n%s", c.nombre, code, c.plain, out)
		}
		out, code := checkCon(t, c.body, "--ready")
		if code != c.ready {
			t.Errorf("%s, --ready: exit %d, want %d\n%s", c.nombre, code, c.ready, out)
		}
		if c.nombre == "complete draft" && !strings.Contains(out, "draft") {
			t.Errorf("--ready on a draft does not say why:\n%s", out)
		}
	}
	if _, _, code := run(t, "ticket", "check", "--ready"); code != 2 {
		t.Errorf("--ready without a file: exit %d", code)
	}
	if _, _, code := run(t, "ticket", "check", "--bogus", escribirTicket(t, ej)); code != 2 {
		t.Errorf("unknown flag: exit %d", code)
	}
}

// Claims the ticket itself disproves fail: a fix with a risk, a fix on greenfield, a section twice,
// a project whose C4 leaves Services or Stack as placeholders.
func TestTicketContradicciones(t *testing.T) {
	ej := ejemploTicket(t)
	fix := cambiar(t, ej, "slice: two layers", "fix: two layers")
	conRiesgo := func(body, r string) string {
		return cambiar(t, body, "## Greenfield or brownfield", "Risk: "+r+"\n\n## Greenfield or brownfield")
	}
	malos := map[string]struct{ body, dice string }{
		"fix with Risk: money":      {conRiesgo(fix, "money"), "slice"},
		"fix with Risk: data, auth": {conRiesgo(fix, "data, auth"), "slice"},
		"fix on greenfield":         {cambiar(t, fix, "brownfield: harness/go.mod", "greenfield: harness/go.mod"), "greenfield"},
		"two Status sections":       {ej + "\n## Status\napproved\n", "Status"},
		"two Flow sections":         {cambiar(t, ej, "## C4", "## Flow\n1. again\n\n## C4"), "Flow"},
		"project, Services <x>":     {cambiar(t, conCeremonia(t, "project"), "- Services: one CLI binary, no server.", "- Services: <services>"), "Services"},
		"project, Stack TBD":        {cambiar(t, conCeremonia(t, "project"), "- Stack: Go 1.25, standard library only.", "- Stack: TBD"), "Stack"},
		"project, words not fields": {cambiar(t, cambiar(t, conCeremonia(t, "project"), "- Services: one CLI binary, no server.\n", ""), "- Stack: Go 1.25, standard library only.", "- Services and stack: to be decided."), "Services"},
		"project, Services empty":   {cambiar(t, conCeremonia(t, "project"), "- Services: one CLI binary, no server.", "- Services:"), "Services"},
	}
	for nombre, c := range malos {
		out, code := checkTicket(t, c.body)
		if code != 1 || !strings.Contains(out, c.dice) {
			t.Errorf("%s: exit %d, want 1 naming %q\n%s", nombre, code, c.dice, out)
		}
	}
	if strings.Contains(func() string { out, _ := checkTicket(t, ej+"\n## Status\napproved\n"); return out }(), "duplicate") == false {
		t.Errorf("two Status sections are not called a duplicate")
	}
	buenos := map[string]string{
		"fix with Risk: none":   conRiesgo(fix, "none"),
		"fix on brownfield":     fix,
		"slice on greenfield":   cambiar(t, ej, "brownfield: harness/go.mod", "greenfield: harness/go.mod"),
		"project with C4 lines": conCeremonia(t, "project"),
	}
	for nombre, body := range buenos {
		if out, code := checkTicket(t, body); code != 0 {
			t.Errorf("%s: exit %d\n%s", nombre, code, out)
		}
	}
}

// Models never block: without a models section a bad model config is not read; with one, it is a warning.
func TestTicketModelosNoBloquean(t *testing.T) {
	t.Setenv("ORQ_NOMBRE", "orq2")
	cfg := filepath.Join(t.TempDir(), "config.json")
	os.WriteFile(cfg, []byte(`{"modelos":{"nope":1}}`), 0o644)
	t.Setenv("ORQ_CONFIG", cfg)
	out, code := checkTicket(t, fixMinimo)
	if code != 0 || strings.Contains(out, "warning") {
		t.Errorf("no models section, bad model config: exit %d\n%s", code, out)
	}
	if out, code := checkTicket(t, ejemploTicket(t)); code != 0 || !strings.Contains(out, "warning") {
		t.Errorf("models section, bad model config: exit %d\n%s", code, out)
	}
	if out, code := checkTicket(t, aprobar(t, fixMinimo, "Miguel")); code != 0 {
		t.Errorf("approved fix, bad model config: exit %d\n%s", code, out)
	}
}

// --repo: each backticked path in the Acceptance criterion or the Flow must exist there; a missing one is a warning.
func TestTicketCheckRepo(t *testing.T) {
	repo := t.TempDir()
	os.MkdirAll(filepath.Join(repo, "templates"), 0o755)
	os.MkdirAll(filepath.Join(repo, "internal", "cli"), 0o755)
	os.WriteFile(filepath.Join(repo, "templates", "ticket.md"), []byte("x"), 0o644)
	os.WriteFile(filepath.Join(repo, "internal", "cli", "si.go"), []byte("x"), 0o644)

	if out, code := checkCon(t, fixMinimo, "--repo", repo); code != 0 || strings.Contains(out, "warning") {
		t.Errorf("every cited path exists: exit %d\n%s", code, out)
	}
	falta := cambiar(t, fixMinimo, "`templates/ticket.md`", "`templates/missing.md`")
	if out, code := checkCon(t, falta, "--repo", repo); code != 0 || !strings.Contains(out, "warning") || !strings.Contains(out, "templates/missing.md") {
		t.Errorf("missing path in the criterion: exit %d\n%s", code, out)
	}
	flujo := fixMinimo + "\n## Flow\n1. Open `internal/cli/si.go:3`, then `internal/cli/nope.go:12`.\n"
	out, code := checkCon(t, flujo, "--repo", repo)
	if code != 0 || !strings.Contains(out, "internal/cli/nope.go") || strings.Contains(out, "si.go") {
		t.Errorf("paths with :line in the flow: exit %d\n%s", code, out)
	}
	fuera := fixMinimo + "\n## Out of scope\nNothing in `docs/nope.md`.\n"
	if out, code := checkCon(t, fuera, "--repo", repo); code != 0 || strings.Contains(out, "warning") {
		t.Errorf("a path outside the criterion and the flow: exit %d\n%s", code, out)
	}
	if out, code := checkCon(t, falta); code != 0 || strings.Contains(out, "warning") {
		t.Errorf("without --repo nothing is grounded: exit %d\n%s", code, out)
	}
	if out, code := checkCon(t, fixMinimo, "--repo", filepath.Join(repo, "nope")); code != 2 {
		t.Errorf("--repo that does not exist: exit %d\n%s", code, out)
	}
	if out, code := checkCon(t, falta, "--ready", "--repo", repo); code != 1 || !strings.Contains(out, "templates/missing.md") {
		t.Errorf("--ready with --repo on a draft: exit %d\n%s", code, out)
	}
}
