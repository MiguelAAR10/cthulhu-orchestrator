package cli

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

type bandejaFixture struct {
	root, evidence, journal string
}

func nuevaBandeja(t *testing.T) bandejaFixture {
	t.Helper()
	root, evidence, bin := t.TempDir(), t.TempDir(), t.TempDir()
	t.Chdir(root)
	gitT(t, root, "init", "-q")
	t.Setenv("ORQ_ROOT", "")
	t.Setenv("ORQ_NOMBRE", "orq2")
	t.Setenv("ORQ_ROL", "")
	t.Setenv("ORQ_STATE", t.TempDir())
	t.Setenv("CTHULHU_ESTADO", t.TempDir())
	t.Setenv("HERDR_ENV", "1")
	t.Setenv("HERDR_WORKSPACE_ID", "w1")
	t.Setenv("HERDR_PANE_ID", "w1:p1")
	t.Setenv("BANDEJA_TEST", evidence)
	t.Setenv("PATH", bin+":"+os.Getenv("PATH"))
	writeBandeja(t, filepath.Join(evidence, "brief.md"), "tarea", 0600)
	writeBandeja(t, filepath.Join(bin, "herdr"), `#!/bin/sh
case "$1 $2" in
  "agent list")
    if [ -f "$BANDEJA_TEST/list-error-once" ]; then
      rm "$BANDEJA_TEST/list-error-once"
      if [ -n "$BANDEJA_SAMPLE" ]; then printf ".\n" >> "$BANDEJA_SAMPLE"; fi
      exit 1
    fi
    if [ -f "$BANDEJA_TEST/list-error" ]; then
      echo PRIVATE_PROVIDER_ERROR >&2
      exit 1
    fi
    exec 3< "$BANDEJA_TEST/agents"
    if [ -n "$BANDEJA_SAMPLE" ]; then printf ".\n" >> "$BANDEJA_SAMPLE"; fi
    if [ -n "$BANDEJA_SAMPLE" ] && [ -n "$BANDEJA_HOLD_SAMPLE" ] && [ "$(wc -l < "$BANDEJA_SAMPLE")" = "$BANDEJA_HOLD_SAMPLE" ]; then
      : > "$BANDEJA_TEST/sample-held"
      while [ -d "$BANDEJA_TEST" ] && [ ! -f "$BANDEJA_TEST/release" ]; do sleep 0.02; done
    fi
    if [ -n "$BANDEJA_BUSY_SAMPLE" ] && [ "$(wc -l < "$BANDEJA_SAMPLE")" = "$BANDEJA_BUSY_SAMPLE" ]; then
      sed 's/"agent_status":"done"/"agent_status":"working"/g' <&3
      exit 0
    fi
    cat <&3
    ;;
  "agent prompt")
    [ "$#" = 4 ] || exit 2
    [ -s .orq/diario.jsonl ] || exit 2
    printf '%s\n' "$3" >> "$BANDEJA_TEST/sends"
    printf '%s' "$4" > "$BANDEJA_TEST/prompt"
    if [ "$3" = "w1:p1" ]; then : > "$BANDEJA_TEST/sent-to-consumer"; fi
    case "$(cat "$BANDEJA_TEST/send-mode" 2>/dev/null)" in
      blocked) echo '{"id":"cli:agent:prompt","error":{"code":"agent_blocked","message":"PRIVATE_PROVIDER_ERROR"}}' >&2; exit 1 ;;
      lost) echo PRIVATE_PROVIDER_ERROR >&2; exit 1 ;;
      changed) printf '{"id":"cli:agent:prompt","result":{"type":"agent_prompted","agent":{"pane_id":"%s","workspace_id":"w1","terminal_id":"t-replaced"}}}\n' "$3"; exit 0 ;;
      hang) while [ -d "$BANDEJA_TEST" ] && [ ! -f "$BANDEJA_TEST/release" ]; do sleep 0.02; done ;;
    esac
    printf '{"id":"cli:agent:prompt","result":{"type":"agent_prompted","agent":{"pane_id":"%s","workspace_id":"w1","terminal_id":"t-%s"}}}\n' "$3" "$3"
    ;;
  *) exit 2 ;;
esac
`, 0700)
	return bandejaFixture{root, evidence, filepath.Join(root, ".orq", "diario.jsonl")}
}

func writeBandeja(t *testing.T, path, body string, mode os.FileMode) {
	t.Helper()
	if err := os.WriteFile(path, []byte(body), mode); err != nil {
		t.Fatal(err)
	}
}

func (f bandejaFixture) agents(t *testing.T, rows ...string) {
	t.Helper()
	temp := filepath.Join(f.evidence, "agents.next")
	writeBandeja(t, temp, `{"id":"cli:agent:list","result":{"type":"agent_list","agents":[`+strings.Join(rows, ",")+"]}}", 0600)
	if err := os.Rename(temp, filepath.Join(f.evidence, "agents")); err != nil {
		t.Fatal(err)
	}
}

func agenteBandeja(workspace, pane, agent, status, session string, seq int) string {
	return fmt.Sprintf(`{"workspace_id":%q,"pane_id":%q,"terminal_id":%q,"agent":%q,"agent_status":%q,"interactive_ready":true,"state_change_seq":%d,"agent_session":{"source":"hook","agent":%q,"kind":"session_id","value":%q},"title":"PRIVATE_TITLE"}`, workspace, pane, "t-"+pane, agent, status, seq, agent, session)
}

func (f bandejaFixture) delegate(key, pane string) []string {
	return []string{"bandeja", "delegar", "--key", key, "--pane", pane,
		"--brief", filepath.Join(f.evidence, "brief.md"), "--output", filepath.Join(f.evidence, key+".md"), "--json"}
}

type receiptBandejaTest struct {
	V                                 int
	Project, ID, Key, Event, Dispatch string
	Replay                            bool
}

func delegarBandeja(t *testing.T, args []string, want int) receiptBandejaTest {
	t.Helper()
	out, errs, code := run(t, args...)
	var got receiptBandejaTest
	if code != want || json.Unmarshal([]byte(out), &got) != nil || got.V != 1 ||
		strings.Contains(out+errs, "PRIVATE_") {
		t.Fatalf("delegar: exit %d, stdout %s, stderr %s", code, out, errs)
	}
	return got
}

type viewBandejaTest struct {
	V                 int
	Project, Snapshot string
	Complete          bool
	Errors            []struct{ Source, Code string }
	Items             []struct {
		ID, Rev, Dispatch string
		Execution         struct{ State, Source string }
		Observation       *struct{ Status, Match string }
		Attention         struct{ State, Owner string }
		Work              []struct{ Ref, Status string }
	}
	Unmatched []struct{ Workspace, Pane, Agent, Status string }
}

func verBandeja(t *testing.T, want int) viewBandejaTest {
	t.Helper()
	out, errs, code := run(t, "bandeja", "ver", "--json")
	var got viewBandejaTest
	if code != want || json.Unmarshal([]byte(out), &got) != nil || got.V != 1 ||
		got.Complete != (want == 0) || strings.Contains(out+errs, "PRIVATE_") {
		t.Fatalf("ver: exit %d, stdout %s, stderr %s", code, out, errs)
	}
	return got
}

func TestBandejaEntregaYObserva(t *testing.T) {
	f := nuevaBandeja(t)
	claude := agenteBandeja("w1", "w1:p2", "claude", "idle", "PRIVATE_CLAUDE", 10)
	codex := agenteBandeja("w1", "w1:p3", "codex", "idle", "PRIVATE_CODEX", 20)
	blocked := agenteBandeja("w1", "w1:p4", "claude", "blocked", "PRIVATE_BLOCKED", 3)
	foreign := agenteBandeja("w2", "w2:p99", "codex", "working", "PRIVATE_FOREIGN", 20)
	f.agents(t, claude, codex, blocked, foreign)
	a := delegarBandeja(t, f.delegate("arquitectura", "w1:p2"), 0)
	b := delegarBandeja(t, f.delegate("implementacion", "w1:p3"), 0)
	if a.Dispatch != "submitted" || b.Dispatch != "submitted" || a.Event == "" || a.ID == b.ID {
		t.Fatal(a, b)
	}
	red := verBandeja(t, 0)
	if len(red.Items) != 2 || len(red.Unmatched) != 1 || red.Unmatched[0].Pane != "w1:p4" || red.Unmatched[0].Status != "blocked" {
		t.Fatalf("%+v", red)
	}

	output := filepath.Join(f.evidence, "arquitectura.md")
	report := filepath.Join(f.evidence, strings.TrimPrefix(a.ID, "ext/")+".resultado")
	writeBandeja(t, output, "PRIVATE_WORKER_BODY", 0600)
	f.agents(t, strings.Replace(claude, `"idle"`, `"done"`, 1), strings.Replace(codex, `"idle"`, `"working"`, 1), blocked, foreign)
	without := verBandeja(t, 0)
	if without.Items[0].Execution.State == "terminado" || without.Items[0].Attention.State != "por_tomar" {
		t.Fatal(without.Items)
	}
	writeBandeja(t, report, fmt.Sprintf(`{"v":1,"project":%q,"id":"ext/wrong","result":"terminado"}`, a.Project), 0600)
	if bad := verBandeja(t, 4); len(bad.Errors) == 0 || bad.Items[0].Execution.State == "terminado" {
		t.Fatal(bad)
	}
	if err := os.Remove(report); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(output, report); err != nil {
		t.Fatal(err)
	}
	verBandeja(t, 4)
	if err := os.Remove(report); err != nil {
		t.Fatal(err)
	}
	writeBandeja(t, report, fmt.Sprintf(`{"v":1,"project":%q,"id":%q,"result":"terminado","output_sha256":null}`, a.Project, a.ID), 0600)
	got := verBandeja(t, 0)
	if got.Items[0].ID != a.ID || got.Items[0].Execution.Source != "informe" ||
		got.Items[0].Execution.State != "terminado" || got.Items[0].Work[0].Status != "present" ||
		got.Items[1].ID != b.ID || got.Items[1].Execution.State != "activo" || got.Items[1].Observation.Status != "working" {
		t.Fatal(got.Items)
	}
	if same := verBandeja(t, 0); same.Snapshot != got.Snapshot {
		t.Fatal("changed snapshot without new evidence")
	}
	out, errs, rc := run(t, "bandeja", "ver")
	if rc != 0 || !strings.Contains(out, "Requiere atención") || !strings.Contains(out, "En seguimiento") ||
		!strings.Contains(out, "Paneles sin encargo") || strings.Contains(out+errs, "PRIVATE_") {
		t.Fatal(rc, out, errs)
	}
	writeBandeja(t, filepath.Join(f.evidence, "list-error"), "", 0600)
	partial := verBandeja(t, 4)
	for _, item := range partial.Items {
		if item.ID == a.ID && item.Execution.State != "terminado" {
			t.Fatal("la falla de Herdr ocultó un informe válido")
		}
		if item.ID == b.ID && (item.Execution.State != "incierto" || item.Observation.Match != "unknown") {
			t.Fatal("la falla de Herdr se confundió con la ausencia del panel")
		}
	}
}

func TestBandejaRechazoIncertidumbreYDano(t *testing.T) {
	f := nuevaBandeja(t)
	f.agents(t, agenteBandeja("w1", "w1:p2", "claude", "idle", "PRIVATE_SESSION", 10))
	mode := filepath.Join(f.evidence, "send-mode")
	writeBandeja(t, mode, "blocked", 0600)
	blocked := delegarBandeja(t, f.delegate("bloqueado", "w1:p2"), 4)
	if blocked.Dispatch != "no_enviado" || blocked.Event == "" {
		t.Fatal(blocked)
	}
	writeBandeja(t, mode, "lost", 0600)
	lost := delegarBandeja(t, f.delegate("incierto", "w1:p2"), 4)
	for _, want := range []receiptBandejaTest{blocked, lost} {
		got := delegarBandeja(t, f.delegate(want.Key, "w1:p2"), 0)
		if !got.Replay || got.ID != want.ID || got.Event != want.Event || got.Dispatch != want.Dispatch {
			t.Fatal(got, want)
		}
	}
	if lost.Dispatch != "envio_incierto" {
		t.Fatal(lost)
	}
	delegarBandeja(t, f.delegate("incierto", "w1:p3"), 3)
	file, err := os.OpenFile(f.journal, os.O_APPEND|os.O_WRONLY, 0600)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := file.WriteString("{broken\n{\"tipo\":\"lanzamiento\",\"paso\":\"inicio\",\"op\":\"legacy\"}\n{\"tipo\":\"lanzamiento\",\"paso\":\"fin\",\"op\":\"legacy\",\"resultado\":\"fallo\"}\n"); err != nil {
		t.Fatal(err)
	}
	file.Close()
	writeBandeja(t, filepath.Join(f.evidence, "list-error"), "", 0600)
	before, _ := os.ReadFile(f.journal)
	got := verBandeja(t, 4)
	if len(got.Items) != 3 || len(got.Errors) != 2 || len(got.Unmatched) != 0 {
		t.Fatalf("%+v", got)
	}
	if legacy := got.Items[2]; legacy.ID != "run/legacy" || legacy.Execution.State != "fallo" || legacy.Execution.Source != "fin" {
		t.Fatalf("se perdió el fin supervisado tras la línea dañada: %+v", legacy)
	}
	delegarBandeja(t, f.delegate("danado", "w1:p3"), 4)
	after, _ := os.ReadFile(f.journal)
	sends, _ := os.ReadFile(filepath.Join(f.evidence, "sends"))
	if string(after) != string(before) || string(sends) != "w1:p2\nw1:p2\n" {
		t.Fatal("unexpected journal or prompt write")
	}
}

func TestBandejaRelevoProceso(t *testing.T) {
	f := nuevaBandeja(t)
	f.agents(t, agenteBandeja("w1", "w1:p2", "codex", "idle", "PRIVATE_SESSION", 10))
	writeBandeja(t, filepath.Join(f.evidence, "send-mode"), "hang", 0600)
	args := f.delegate("interrumpido", "w1:p2")
	cmd := exec.Command(os.Args[0], append([]string{"-test.run=^TestBandejaSubprocess$", "--"}, args...)...)
	cmd.Env = append(os.Environ(), "BANDEJA_CHILD_ROOT="+f.root)
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	defer cmd.Wait()
	defer cmd.Process.Kill()
	defer writeBandeja(t, filepath.Join(f.evidence, "release"), "", 0600)
	promptPath := filepath.Join(f.evidence, "prompt")
	deadline := time.Now().Add(3 * time.Second)
	for {
		if body, err := os.ReadFile(promptPath); err == nil && strings.Contains(string(body), ".resultado") {
			if !strings.Contains(string(body), filepath.Join(f.evidence, "brief.md")) || !strings.Contains(string(body), "output_sha256") {
				t.Fatal("prompt lacks references or schema")
			}
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("child never reached the prompt")
		}
		time.Sleep(10 * time.Millisecond)
	}
	got := delegarBandeja(t, args, 0)
	if !got.Replay || got.Dispatch != "envio_incierto" {
		t.Fatal(got)
	}
	delegarBandeja(t, f.delegate("otra", "w1:p2"), 3)
	conflict := append([]string(nil), args...)
	conflict[9] = filepath.Join(f.evidence, "different.md")
	delegarBandeja(t, conflict, 3)
	if err := cmd.Process.Kill(); err != nil {
		t.Fatal(err)
	}
	if view := verBandeja(t, 0); len(view.Items) != 1 || view.Items[0].Dispatch != "envio_incierto" {
		t.Fatal(view)
	}
	sends, _ := os.ReadFile(filepath.Join(f.evidence, "sends"))
	if string(sends) != "w1:p2\n" {
		t.Fatal(string(sends))
	}
}

func TestBandejaSubprocess(t *testing.T) {
	root := os.Getenv("BANDEJA_CHILD_ROOT")
	if root == "" {
		return
	}
	if err := os.Chdir(root); err != nil {
		t.Fatal(err)
	}
	for i, arg := range os.Args {
		if arg == "--" {
			os.Exit(Run(os.Args[i+1:], os.Stdin, os.Stdout, os.Stderr))
		}
	}
	t.Fatal("missing child arguments")
}

func TestBandejaPanelReutilizadoYProyecto(t *testing.T) {
	f := nuevaBandeja(t)
	f.agents(t, agenteBandeja("w1", "w1:p2", "codex", "idle", "PRIVATE_A", 10))
	first := delegarBandeja(t, f.delegate("clave", "w1:p2"), 0)
	f.agents(t, agenteBandeja("w1", "w1:p2", "codex", "working", "PRIVATE_B", 11))
	got := verBandeja(t, 0)
	if len(got.Items) != 1 || got.Items[0].Execution.State != "incierto" || len(got.Unmatched) != 1 {
		t.Fatal(got)
	}

	other := t.TempDir()
	gitT(t, other, "init", "-q")
	t.Chdir(other)
	if view := verBandeja(t, 4); len(view.Items) != 0 || view.Project == first.Project {
		t.Fatal(view)
	}
	if _, err := os.Stat(filepath.Join(other, ".orq")); !os.IsNotExist(err) {
		t.Fatal("read created state", err)
	}
	f.agents(t, agenteBandeja("w1", "w1:p2", "codex", "idle", "PRIVATE_B", 11))
	second := delegarBandeja(t, f.delegate("clave", "w1:p2"), 0)
	if second.Project == first.Project || second.ID == first.ID {
		t.Fatal(first, second)
	}
}

func TestBandejaReutilizaPanelTrasInforme(t *testing.T) {
	f := nuevaBandeja(t)
	f.agents(t, agenteBandeja("w1", "w1:p2", "codex", "idle", "PRIVATE_SESSION", 10))
	first := delegarBandeja(t, f.delegate("primero", "w1:p2"), 0)
	report := filepath.Join(f.evidence, strings.TrimPrefix(first.ID, "ext/")+".resultado")
	writeBandeja(t, report, fmt.Sprintf(`{"v":1,"project":%q,"id":%q,"result":"terminado"}`, first.Project, first.ID), 0600)
	second := delegarBandeja(t, f.delegate("segundo", "w1:p2"), 0)
	f.agents(t, agenteBandeja("w1", "w1:p2", "codex", "working", "PRIVATE_SESSION", 21))
	view := verBandeja(t, 0)
	if len(view.Items) != 2 || view.Items[0].ID != first.ID || view.Items[0].Observation != nil ||
		view.Items[1].ID != second.ID || view.Items[1].Execution.State != "activo" {
		t.Fatal(view)
	}
}

func TestBandejaCarpetaDeSalidaReemplazadaYDiarioPerdido(t *testing.T) {
	f := nuevaBandeja(t)
	f.agents(t, agenteBandeja("w1", "w1:p2", "codex", "idle", "PRIVATE_SESSION", 10))
	receipt := delegarBandeja(t, f.delegate("prueba", "w1:p2"), 0)
	other := t.TempDir()
	if err := os.Rename(f.evidence, filepath.Join(other, "original")); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(f.evidence, 0700); err != nil {
		t.Fatal(err)
	}
	f.agents(t, agenteBandeja("w1", "w1:p2", "codex", "idle", "PRIVATE_SESSION", 10))
	report := filepath.Join(f.evidence, strings.TrimPrefix(receipt.ID, "ext/")+".resultado")
	writeBandeja(t, report, fmt.Sprintf(`{"v":1,"project":%q,"id":%q,"result":"terminado"}`, receipt.Project, receipt.ID), 0600)
	view := verBandeja(t, 4)
	if len(view.Items) != 1 || view.Items[0].Execution.State == "terminado" || view.Errors[0].Code != "carpeta_insegura" {
		t.Fatal(view)
	}
	if err := os.Remove(f.journal); err != nil {
		t.Fatal(err)
	}
	missing := verBandeja(t, 4)
	if len(missing.Items) != 0 || missing.Errors[0].Code != "historia_incompleta" {
		t.Fatal(missing)
	}
	delegarBandeja(t, f.delegate("perdido", "w1:p2"), 4)
	if _, err := os.Stat(f.journal); !os.IsNotExist(err) {
		t.Fatal("recreated a known missing journal", err)
	}
}

func TestBandejaIdentidadDelCheckoutPrincipal(t *testing.T) {
	f := nuevaBandeja(t)
	f.agents(t, agenteBandeja("w1", "w1:p2", "codex", "idle", "PRIVATE_SESSION", 10))
	gitT(t, f.root, "-c", "user.email=test@example.org", "-c", "user.name=Test", "commit", "--allow-empty", "-qm", "base")
	receipt := delegarBandeja(t, f.delegate("principal", "w1:p2"), 0)
	link := filepath.Join(t.TempDir(), "linked")
	gitT(t, f.root, "worktree", "add", "--detach", "-q", link)
	t.Chdir(link)
	linked := verBandeja(t, 0)
	if linked.Project != receipt.Project || len(linked.Items) != 1 || linked.Items[0].ID != receipt.ID {
		t.Fatal(linked)
	}
	delegarBandeja(t, f.delegate("linked", "w1:p3"), 3)
}

func TestBandejaIdentidadCambioDuranteElEnvio(t *testing.T) {
	f := nuevaBandeja(t)
	f.agents(t, agenteBandeja("w1", "w1:p2", "codex", "idle", "PRIVATE_SESSION", 10))
	writeBandeja(t, filepath.Join(f.evidence, "send-mode"), "changed", 0600)
	receipt := delegarBandeja(t, f.delegate("cambio", "w1:p2"), 4)
	if receipt.Dispatch != "envio_incierto" {
		t.Fatal(receipt)
	}
}
