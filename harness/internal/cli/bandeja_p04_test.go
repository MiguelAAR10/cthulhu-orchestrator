package cli

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
	"time"

	"orq/internal/app"
	"orq/internal/diario"
)

func hijoBandeja(t *testing.T, f bandejaFixture, args ...string) (*exec.Cmd, *bytes.Buffer) {
	t.Helper()
	command := exec.Command(os.Args[0], append([]string{"-test.run=^TestBandejaSubprocess$", "--"}, args...)...)
	command.Env = append(os.Environ(), "BANDEJA_CHILD_ROOT="+f.root, "BANDEJA_SAMPLE="+filepath.Join(f.evidence, "samples"))
	output := new(bytes.Buffer)
	command.Stdout = output
	if err := command.Start(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		command.Process.Kill()
		if command.ProcessState == nil {
			command.Wait()
		}
	})
	return command, output
}

func salidaHijoBandeja(t *testing.T, child *exec.Cmd, want int) {
	t.Helper()
	child.Wait()
	if child.ProcessState == nil || child.ProcessState.ExitCode() != want {
		t.Fatalf("exit del hijo = %v, esperado %d", child.ProcessState, want)
	}
}

func esperaMuestra(t *testing.T, f bandejaFixture) {
	t.Helper()
	for deadline := time.Now().Add(4 * time.Second); time.Now().Before(deadline); {
		if info, err := os.Stat(filepath.Join(f.evidence, "samples")); err == nil && info.Size() > 0 {
			return
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatal("el proceso no consultó Herdr")
}

func preparaResultadoBandeja(t *testing.T, f bandejaFixture, r receiptBandejaTest, result string) string {
	t.Helper()
	path := filepath.Join(f.evidence, strings.TrimPrefix(r.ID, "ext/")+".resultado")
	temp := path + ".tmp"
	writeBandeja(t, temp, fmt.Sprintf(`{"v":1,"project":%q,"id":%q,"result":%q}`, r.Project, r.ID, result), 0600)
	if err := os.Rename(temp, path); err != nil {
		t.Fatal(err)
	}
	return path
}

func accionBandeja(item app.ItemBandeja, key, by, action string, extra ...string) []string {
	return append([]string{"bandeja", "atender", item.ID, "--key", key, "--rev", item.Rev, "--by", by, "--action", action, "--json"}, extra...)
}

func TestBandejaEsperaCaducaEInterrumpe(t *testing.T) {
	f := nuevaBandeja(t)
	f.agents(t, agenteBandeja("w1", "w1:p2", "codex", "idle", "worker", 5), agenteBandeja("w1", "w1:p1", "claude", "idle", "consumer", 5))
	delegarBandeja(t, f.delegate("espera", "w1:p2"), 0)
	view := leerVistaBandeja(t)
	f.agents(t, agenteBandeja("w1", "w1:p2", "codex", "idle", "worker", 5), agenteBandeja("w1", "w1:p1", "claude", "working", "consumer", 6))
	out, stderr, rc := run(t, "bandeja", "ver", "--esperar", "40ms", "--desde", view.Snapshot, "--json")
	if rc != 5 || !strings.Contains(out, view.Snapshot) {
		t.Fatal(rc, out, stderr)
	}
	wait := []string{"bandeja", "ver", "--esperar", "2h", "--desde", view.Snapshot, "--json"}
	child, output := hijoBandeja(t, f, wait...)
	esperaMuestra(t, f)
	if out, stderr, rc := run(t, wait...); rc != 3 {
		t.Fatal(rc, out, stderr)
	}
	if err := child.Process.Signal(syscall.SIGTERM); err != nil {
		t.Fatal(err)
	}
	salidaHijoBandeja(t, child, 130)
	if !strings.Contains(output.String(), "interrumpido") {
		t.Fatal(output)
	}
}

func TestBandejaEsperaAvisaUnaVez(t *testing.T) {
	for _, status := range []string{"done", "working", "blocked", "closed", "reused", "lost"} {
		t.Run(status, func(t *testing.T) {
			f := nuevaBandeja(t)
			worker := agenteBandeja("w1", "w1:p2", "claude", "idle", "worker", 5)
			f.agents(t, worker, agenteBandeja("w1", "w1:p1", "codex", "working", "consumer", 5))
			r := delegarBandeja(t, f.delegate("resultado", "w1:p2"), 0)
			baseline := leerVistaBandeja(t)
			args := []string{"bandeja", "ver", "--esperar", "5s", "--desde", baseline.Snapshot, "--avisar", "--json"}
			child, output := hijoBandeja(t, f, args...)
			esperaMuestra(t, f)
			switch status {
			case "reused":
				f.agents(t, worker, agenteBandeja("w1", "w1:p1", "codex", "done", "other", 6))
			case "closed":
				f.agents(t, worker)
			case "lost":
				f.agents(t, worker, agenteBandeja("w1", "w1:p1", "codex", "done", "consumer", 6))
				writeBandeja(t, filepath.Join(f.evidence, "send-mode"), "lost", 0600)
			default:
				f.agents(t, worker, agenteBandeja("w1", "w1:p1", "codex", status, "consumer", 6))
			}
			preparaResultadoBandeja(t, f, r, "terminado")
			wantExit, wantNotice, wantSends := 0, "entregado", "w1:p2\nw1:p1\n"
			switch status {
			case "lost":
				wantExit, wantNotice = 4, "entrega_incierta"
			case "closed", "reused":
				wantExit, wantNotice, wantSends = 4, "sin_aviso", "w1:p2\n"
			case "working", "blocked":
				wantExit, wantNotice, wantSends = 5, "sin_aviso", "w1:p2\n"
			}
			salidaHijoBandeja(t, child, wantExit)
			if !strings.Contains(output.String(), wantNotice) || !strings.Contains(output.String(), "por_tomar") {
				t.Fatal(output)
			}
			if (status == "closed" || status == "reused") && !strings.Contains(output.String(), `"wait":"sin_cobertura"`) {
				t.Fatal(output)
			}
			view := leerVistaBandeja(t)
			if view.Items[0].Notice != wantNotice || view.Items[0].Attention.State != "por_tomar" {
				t.Fatal(view.Items)
			}
			if status == "done" {
				prompt, _ := os.ReadFile(filepath.Join(f.evidence, "prompt"))
				if string(prompt) != "Encargo "+r.ID+". Ejecuta orq2 bandeja ver." {
					t.Fatal(string(prompt))
				}
				args[3] = "60ms"
				if _, stderr, rc := run(t, args...); rc != 5 {
					t.Fatal(rc, stderr)
				}
			}
			sends, _ := os.ReadFile(filepath.Join(f.evidence, "sends"))
			if string(sends) != wantSends {
				t.Fatal(string(sends))
			}
		})
	}
}

func TestBandejaAcuseConcurrenteYRevisionVinculada(t *testing.T) {
	f := nuevaBandeja(t)
	f.agents(t, agenteBandeja("w1", "w1:p2", "claude", "idle", "worker", 5))
	r := delegarBandeja(t, f.delegate("revisado", "w1:p2"), 0)
	writeBandeja(t, filepath.Join(f.evidence, "revisado.md"), "salida", 0600)
	report := preparaResultadoBandeja(t, f, r, "terminado")
	item := leerVistaBandeja(t).Items[0]
	keys := []string{"acuse-a", "acuse-b"}
	actors := []string{"sesion-a", "sesion-b"}
	first, firstOut := hijoBandeja(t, f, accionBandeja(item, keys[0], "orquestador", "tomar", "--actor", actors[0], "--next", "revisar")...)
	second, secondOut := hijoBandeja(t, f, accionBandeja(item, keys[1], "orquestador", "tomar", "--actor", actors[1], "--next", "revisar")...)
	first.Wait()
	second.Wait()
	codes := []int{first.ProcessState.ExitCode(), second.ProcessState.ExitCode()}
	if codes[0]+codes[1] != 3 || codes[0] != 0 && codes[1] != 0 {
		t.Fatal(codes, firstOut, secondOut)
	}
	win, original := 0, firstOut
	if codes[1] == 0 {
		win, original = 1, secondOut
	}
	var receipt receiptBandejaTest
	if json.Unmarshal(original.Bytes(), &receipt) != nil || receipt.Event == "" {
		t.Fatal(original)
	}
	replay := delegarBandeja(t, accionBandeja(item, keys[win], "orquestador", "tomar", "--actor", actors[win], "--next", "revisar"), 0)
	if replay.Event != receipt.Event || !replay.Replay {
		t.Fatal(replay)
	}
	item = leerVistaBandeja(t).Items[0]
	if item.Attention.State != "tomado" || item.Attention.Actor == nil || *item.Attention.Actor != actors[win] {
		t.Fatal(item)
	}
	delegarBandeja(t, accionBandeja(item, "sin-referencia", "orquestador", "tomar", "--actor", "relevo", "--next", "revisar"), 3)
	delegarBandeja(t, accionBandeja(item, "recuperar", "orquestador", "tomar", "--actor", "relevo", "--next", "revisar", "--ref", "handoff/inspeccion"), 0)
	if err := os.Remove(report); err != nil {
		t.Fatal(err)
	}
	item = leerVistaBandeja(t).Items[0]
	if item.Execution.State != "terminado" || item.Attention.State != "por_tomar" || item.Acceptance != "pendiente" {
		t.Fatal(item)
	}
	preparaResultadoBandeja(t, f, r, "terminado")
	if err := os.MkdirAll(filepath.Dir(f.journal), 0700); err != nil {
		t.Fatal(err)
	}
	if err := diario.Anotar(f.journal, diario.Evento{Tipo: "lanzamiento", Paso: "inicio", Op: "revision", Datos: map[string]any{"role": "review"}}); err != nil {
		t.Fatal(err)
	}
	f.runEvento(t, "revision", "fin", "ok", time.Now())
	for _, current := range leerVistaBandeja(t).Items {
		if current.ID == r.ID {
			item = current
		}
	}
	delegarBandeja(t, accionBandeja(item, "resuelto", "orquestador", "resolver", "--actor", "relevo", "--outcome", "revision", "--review", "run/revision", "--ref", "review/receipt"), 0)
	for _, current := range leerVistaBandeja(t).Items {
		if current.ID == r.ID && (current.Attention.State != "atendido" || current.Acceptance != "pendiente" || current.Verification != "sin_dictamen") {
			t.Fatal(current)
		}
	}
	preparaResultadoBandeja(t, f, r, "fallo")
	for _, current := range leerVistaBandeja(t).Items {
		if current.ID == r.ID && (current.Attention.State != "por_tomar" || current.Execution.State != "terminado" || current.ReportStatus != "cambio") {
			t.Fatal("la discrepancia no conservó y reabrió el informe tomado", current)
		}
	}
}

func TestBandejaInformaYDerivaPregunta(t *testing.T) {
	f := nuevaBandeja(t)
	f.agents(t, agenteBandeja("w1", "w1:p2", "claude", "idle", "worker", 5))
	delegarBandeja(t, f.delegate("pregunta", "w1:p2"), 0)
	item := leerVistaBandeja(t).Items[0]
	delegarBandeja(t, accionBandeja(item, "vacia", "orquestador", "informar", "--result", "pregunta", "--ref", "  "), 2)
	original := delegarBandeja(t, accionBandeja(item, "fuente", "orquestador", "informar", "--result", "pregunta", "--ref", "respuesta/worker"), 0)
	replay := delegarBandeja(t, accionBandeja(item, "fuente", "orquestador", "informar", "--result", "pregunta", "--ref", "  respuesta/worker "), 0)
	if !replay.Replay || original.Event != replay.Event {
		t.Fatal(replay)
	}
	item = leerVistaBandeja(t).Items[0]
	if item.Execution.State != "pregunta" || item.Attention.State != "por_tomar" {
		t.Fatal(item)
	}
	delegarBandeja(t, accionBandeja(item, "tomo", "orquestador", "tomar", "--actor", "o1", "--next", "pedir_decision"), 0)
	item = leerVistaBandeja(t).Items[0]
	delegarBandeja(t, accionBandeja(item, "cierre", "orquestador", "resolver", "--actor", "o1", "--outcome", "devuelto", "--ref", "revision"), 3)
	delegarBandeja(t, accionBandeja(item, "derivo", "orquestador", "derivar", "--actor", "otro", "--to", "atena", "--decision", "alcance", "--ref", "respuesta/worker"), 3)
	delegarBandeja(t, accionBandeja(item, "derivo", "orquestador", "derivar", "--actor", "o1", "--to", "atena", "--decision", "alcance", "--ref", "respuesta/worker"), 0)
	view := leerVistaBandeja(t)
	item = view.Items[0]
	if item.Attention.State != "por_tomar" || item.Attention.Owner != "atena" || view.Counts.Miguel != 1 {
		t.Fatal(view.Counts, item)
	}
	delegarBandeja(t, accionBandeja(item, "retomo", "orquestador", "tomar", "--actor", "o1", "--next", "seguir"), 3)
	delegarBandeja(t, accionBandeja(item, "atena", "atena", "tomar", "--actor", "a1", "--next", "pedir_a_miguel"), 0)
}

func TestBandejaAtiendeSupervisadoAntesDeDelegar(t *testing.T) {
	f := nuevaBandeja(t)
	f.agents(t, agenteBandeja("w1", "w1:p2", "codex", "idle", "worker", 10))
	f.runEvento(t, "abierto", "inicio", "", time.Now().Add(-time.Hour))
	before := leerVistaBandeja(t)
	action := accionBandeja(before.Items[0], "acuse-primero", "orquestador", "tomar", "--actor", "sesion", "--next", "inspeccionar")
	receipt := delegarBandeja(t, action, 0)
	if receipt.Project == before.Project || receipt.Project == "" {
		t.Fatal("la primera escritura no fijó la identidad local", receipt)
	}
	delegated := delegarBandeja(t, f.delegate("interactivo", "w1:p2"), 0)
	if replay := delegarBandeja(t, action, 0); !replay.Replay || replay.Event != receipt.Event || replay.Project != delegated.Project {
		t.Fatal(replay)
	}
	view := leerVistaBandeja(t)
	if len(view.Items) != 2 || view.Items[0].ID != "run/abierto" || view.Items[0].Attention.State != "tomado" {
		t.Fatal(view.Items)
	}
}

func TestBandejaAcusePierdeRespuesta(t *testing.T) {
	f := nuevaBandeja(t)
	f.agents(t, agenteBandeja("w1", "w1:p2", "claude", "idle", "worker", 5))
	r := delegarBandeja(t, f.delegate("acuse-sin-respuesta", "w1:p2"), 0)
	preparaResultadoBandeja(t, f, r, "fallo")
	item := leerVistaBandeja(t).Items[0]
	args := accionBandeja(item, "sin-respuesta", "orquestador", "tomar", "--actor", "sesion", "--next", "inspeccionar")

	reader, writer, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	defer reader.Close()
	defer writer.Close()
	fd := int(writer.Fd())
	if err := syscall.SetNonblock(fd, true); err != nil {
		t.Fatal(err)
	}
	buf := make([]byte, 4096)
	for {
		if _, err := syscall.Write(fd, buf); err == syscall.EAGAIN {
			break
		} else if err != nil {
			t.Fatal(err)
		}
	}
	if err := syscall.SetNonblock(fd, false); err != nil {
		t.Fatal(err)
	}
	command := exec.Command(os.Args[0], append([]string{"-test.run=^TestBandejaSubprocess$", "--"}, args...)...)
	command.Env = append(os.Environ(), "BANDEJA_CHILD_ROOT="+f.root)
	command.Stdout = writer
	if err := command.Start(); err != nil {
		t.Fatal(err)
	}
	defer command.Wait()
	defer command.Process.Kill()
	for deadline := time.Now().Add(4 * time.Second); ; {
		current := leerVistaBandeja(t).Items[0]
		if current.Attention.State == "tomado" {
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("no se observó el acuse del proceso")
		}
		time.Sleep(20 * time.Millisecond)
	}
	if err := command.Process.Kill(); err != nil {
		t.Fatal(err)
	}
	replay := delegarBandeja(t, args, 0)
	if !replay.Replay || replay.Event == "" {
		t.Fatal(replay)
	}
	raw, err := os.ReadFile(f.journal)
	if err != nil || strings.Count(string(raw), `"paso":"tomar"`) != 1 {
		t.Fatal("acuse duplicado", err)
	}
}

func TestBandejaNoAvisaPorHistoricosNiOcultaFallaDeFuente(t *testing.T) {
	f := nuevaBandeja(t)
	f.agents(t, agenteBandeja("w1", "w1:p1", "codex", "done", "consumer", 5))
	if err := diario.Anotar(f.journal, diario.Evento{Tipo: "fase", Paso: "inicio"}); err != nil {
		t.Fatal(err)
	}
	snapshot := leerVistaBandeja(t).Snapshot
	f.runEvento(t, "historico", "inicio", "", time.Now().Add(-time.Hour))
	f.runEvento(t, "historico", "fin", "fallo", time.Now().Add(-time.Hour))
	out, stderr, code := run(t, "bandeja", "ver", "--esperar", "30ms", "--desde", snapshot, "--avisar", "--json")
	if code != 5 || !strings.Contains(out, snapshot) {
		t.Fatal(code, out, stderr)
	}
	if _, err := os.Stat(filepath.Join(f.evidence, "sends")); !os.IsNotExist(err) {
		t.Fatal("trabajo anterior produjo un aviso", err)
	}
	writeBandeja(t, filepath.Join(f.evidence, "list-error"), "", 0600)
	out, stderr, code = run(t, "bandeja", "ver", "--esperar", "2h", "--desde", snapshot, "--json")
	if code != 4 || !strings.Contains(out, `"complete":false`) || !strings.Contains(out, "run/historico") {
		t.Fatal(code, out, stderr)
	}
}

func TestBandejaVinculaRevisionInteractivaIndependiente(t *testing.T) {
	f := nuevaBandeja(t)
	f.agents(t, agenteBandeja("w1", "w1:p2", "codex", "idle", "session-work", 10),
		agenteBandeja("w1", "w1:p3", "codex", "idle", "session-work", 11),
		agenteBandeja("w1", "w1:p4", "claude", "idle", "session-review", 12))
	work := delegarBandeja(t, f.delegate("trabajo", "w1:p2"), 0)
	same := delegarBandeja(t, f.delegate("mismo-ejecutor", "w1:p3"), 0)
	review := delegarBandeja(t, f.delegate("independiente", "w1:p4"), 0)
	for _, r := range []receiptBandejaTest{work, same, review} {
		writeBandeja(t, filepath.Join(f.evidence, r.Key+".md"), "evidence", 0600)
		preparaResultadoBandeja(t, f, r, "terminado")
	}
	find := func() app.ItemBandeja {
		for _, item := range leerVistaBandeja(t).Items {
			if item.ID == work.ID {
				return item
			}
		}
		t.Fatal("falta el encargo")
		return app.ItemBandeja{}
	}
	delegarBandeja(t, accionBandeja(find(), "tomado", "orquestador", "tomar", "--actor", "sesion", "--next", "revisar"), 0)
	resolve := func(key, link string) []string {
		return accionBandeja(find(), key, "orquestador", "resolver", "--actor", "sesion",
			"--outcome", "revision", "--review", link, "--ref", "review/evidence")
	}
	delegarBandeja(t, resolve("repetido", same.ID), 3)
	delegarBandeja(t, resolve("revisado", review.ID), 0)
	if item := find(); item.Attention.State != "atendido" || item.Attention.Review != review.ID || item.Acceptance != "pendiente" {
		t.Fatal(item)
	}
}
