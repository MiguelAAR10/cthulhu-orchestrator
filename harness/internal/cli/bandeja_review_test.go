package cli

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"orq/internal/app"
	"orq/internal/diario"
)

func itemReviewBandeja(t *testing.T, id string) app.ItemBandeja {
	t.Helper()
	for _, item := range leerVistaBandeja(t).Items {
		if item.ID == id {
			return item
		}
	}
	t.Fatal("encargo ausente", id)
	return app.ItemBandeja{}
}

func TestBandejaReviewEsperaIgnoraActividadYFalloTransitorio(t *testing.T) {
	for _, notice := range []bool{false, true} {
		t.Run(fmt.Sprint(notice), func(t *testing.T) {
			f := nuevaBandeja(t)
			worker := agenteBandeja("w1", "w1:p2", "claude", "idle", "worker", 5)
			peer := agenteBandeja("w1", "w1:p3", "claude", "idle", "other", 5)
			consumer := agenteBandeja("w1", "w1:p1", "codex", "done", "consumer", 5)
			f.agents(t, worker, peer, consumer)
			r := delegarBandeja(t, f.delegate("a", "w1:p2"), 0)
			snapshot := leerVistaBandeja(t).Snapshot
			args := []string{"bandeja", "ver", "--esperar", "15s", "--desde", snapshot, "--json"}
			if notice {
				args = append(args, "--avisar")
			}
			child, out := hijoBandeja(t, f, args...)
			esperaMuestra(t, f)
			f.agents(t, strings.Replace(worker, "idle", "working", 1), strings.Replace(peer, "idle", "working", 1), consumer)
			writeBandeja(t, filepath.Join(f.evidence, "list-error-once"), "", 0600)
			esperaMuestrasReview(t, f, 4)
			writeBandeja(t, filepath.Join(f.evidence, "a.md"), "salida", 0600)
			preparaResultadoBandeja(t, f, r, "terminado")
			salidaHijoBandeja(t, child, 0)
			if !strings.Contains(out.String(), `"state":"terminado"`) ||
				notice != strings.Contains(out.String(), `"notice":"entregado"`) {
				t.Fatal(out)
			}
		})
	}
}

func TestBandejaReviewEsperaNoDespiertaAlRetirarAtencion(t *testing.T) {
	f := nuevaBandeja(t)
	f.agents(t, agenteBandeja("w1", "w1:p2", "claude", "idle", "a", 5),
		agenteBandeja("w1", "w1:p3", "claude", "idle", "b", 5))
	for key, pane := range map[string]string{"a": "w1:p2", "b": "w1:p3"} {
		r := delegarBandeja(t, f.delegate(key, pane), 0)
		preparaResultadoBandeja(t, f, r, "terminado")
	}
	view := leerVistaBandeja(t)
	delegarBandeja(t, accionBandeja(view.Items[0], "tomar", "orquestador", "tomar", "--actor", "o1", "--next", "revisar"), 0)
	if out, stderr, rc := run(t, "bandeja", "ver", "--esperar", "60ms", "--desde", view.Snapshot, "--json"); rc != 5 {
		t.Fatal(rc, out, stderr)
	}
}

func esperaMuestrasReview(t *testing.T, f bandejaFixture, n int) {
	t.Helper()
	for deadline := time.Now().Add(8 * time.Second); time.Now().Before(deadline); {
		body, _ := os.ReadFile(filepath.Join(f.evidence, "samples"))
		if strings.Count(string(body), "\n") >= n {
			return
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatalf("la espera terminó antes de consultar Herdr %d veces", n)
}

func TestBandejaReviewAvisaInformeInvalidoCuandoConsumidorListo(t *testing.T) {
	f := nuevaBandeja(t)
	worker := agenteBandeja("w1", "w1:p2", "claude", "idle", "worker", 5)
	consumer := agenteBandeja("w1", "w1:p1", "codex", "working", "consumer", 5)
	f.agents(t, worker, consumer)
	r := delegarBandeja(t, f.delegate("a", "w1:p2"), 0)
	snapshot := leerVistaBandeja(t).Snapshot
	path := filepath.Join(f.evidence, strings.TrimPrefix(r.ID, "ext/")+".resultado")
	writeBandeja(t, path, `{"extra":"UNTRUSTED"}`, 0600)
	child, out := hijoBandeja(t, f, "bandeja", "ver", "--esperar", "15s", "--desde", snapshot, "--avisar", "--json")
	esperaMuestrasReview(t, f, 2)
	events, err := diario.Leer(f.journal)
	if err != nil {
		t.Fatal(err)
	}
	for _, event := range events {
		if event.Paso == "aviso_registro" {
			t.Fatal("se reservó mientras el consumidor estaba ocupado", event)
		}
	}
	f.agents(t, worker, strings.Replace(consumer, "working", "done", 1))
	salidaHijoBandeja(t, child, 4)
	if !strings.Contains(out.String(), `"report_status":"invalido"`) || !strings.Contains(out.String(), `"notice":"entregado"`) {
		t.Fatal(out)
	}
	prompt, _ := os.ReadFile(filepath.Join(f.evidence, "prompt"))
	if string(prompt) != "Encargo "+r.ID+". Ejecuta orq2 bandeja ver." {
		t.Fatal(string(prompt))
	}
}

func TestBandejaReviewNoGastaAvisoSiConsumidorSeOcupaAntesDelEnvio(t *testing.T) {
	f := nuevaBandeja(t)
	f.agents(t, agenteBandeja("w1", "w1:p2", "claude", "idle", "worker", 5),
		agenteBandeja("w1", "w1:p1", "codex", "done", "consumer", 5))
	r := delegarBandeja(t, f.delegate("a", "w1:p2"), 0)
	snapshot := leerVistaBandeja(t).Snapshot
	preparaResultadoBandeja(t, f, r, "terminado")
	t.Setenv("BANDEJA_BUSY_SAMPLE", "3")
	child, out := hijoBandeja(t, f, "bandeja", "ver", "--esperar", "8s", "--desde", snapshot, "--avisar", "--json")
	salidaHijoBandeja(t, child, 0)
	sends, _ := os.ReadFile(filepath.Join(f.evidence, "sends"))
	if string(sends) != "w1:p2\nw1:p1\n" || !strings.Contains(out.String(), `"notice":"entregado"`) {
		t.Fatal(string(sends), out)
	}
}

func TestBandejaReviewPanelesIniciadosAMano(t *testing.T) {
	f := nuevaBandeja(t)
	hand := func(pane, agent, session string) string {
		return strings.Replace(agenteBandeja("w1", pane, agent, "idle", session, 5), `"interactive_ready":true,`, "", 1)
	}
	f.agents(t, hand("w1:p1", "codex", "consumer"), hand("w1:p2", "codex", "worker"), hand("w1:p3", "claude", "worker2"))
	r := delegarBandeja(t, f.delegate("codex", "w1:p2"), 0)
	delegarBandeja(t, f.delegate("claude", "w1:p3"), 0)
	snapshot := leerVistaBandeja(t).Snapshot
	preparaResultadoBandeja(t, f, r, "terminado")
	out, stderr, code := run(t, "bandeja", "ver", "--esperar", "2s", "--desde", snapshot, "--avisar", "--json")
	if code != 0 || !strings.Contains(out, `"notice":"entregado"`) {
		t.Fatal(code, out, stderr)
	}
}

func TestBandejaReviewPreguntaConResultadoPosterior(t *testing.T) {
	for _, mode := range []string{"worker", "relevo", "detener"} {
		t.Run(mode, func(t *testing.T) {
			f := nuevaBandeja(t)
			f.agents(t, agenteBandeja("w1", "w1:p2", "claude", "idle", "worker", 5))
			r := delegarBandeja(t, f.delegate("q", "w1:p2"), 0)
			question := preparaResultadoBandeja(t, f, r, "pregunta")
			current := func() app.ItemBandeja { return itemReviewBandeja(t, r.ID) }
			delegarBandeja(t, accionBandeja(current(), "tomar", "orquestador", "tomar", "--actor", "o1", "--next", "responder"), 0)
			switch mode {
			case "worker":
				writeBandeja(t, question+".final", fmt.Sprintf(`{"v":1,"project":%q,"id":%q,"result":"terminado"}`, r.Project, r.ID), 0600)
			case "relevo":
				delegarBandeja(t, accionBandeja(current(), "respuesta", "orquestador", "informar", "--result", "terminado", "--ref", "worker/reply"), 0)
			case "detener":
				delegarBandeja(t, accionBandeja(current(), "derivar", "orquestador", "derivar", "--actor", "o1", "--to", "atena", "--decision", "alcance", "--ref", "pregunta"), 0)
				delegarBandeja(t, accionBandeja(current(), "atena", "atena", "tomar", "--actor", "a1", "--next", "detener"), 0)
				delegarBandeja(t, accionBandeja(current(), "resuelve", "atena", "resolver", "--actor", "a1", "--outcome", "detener", "--preservado", "--sin-titulares", "--ref", "stop"), 0)
			}
			if mode != "detener" {
				writeBandeja(t, filepath.Join(f.evidence, "q.md"), "salida", 0600)
				if item := current(); item.Execution.State != "terminado" || item.Attention.State != "por_tomar" {
					t.Fatal(item)
				}
				delegarBandeja(t, accionBandeja(current(), "tomar-final", "orquestador", "tomar", "--actor", "o1", "--next", "revisar", "--ref", "pregunta-revisada"), 0)
				delegarBandeja(t, accionBandeja(current(), "resuelve", "orquestador", "resolver", "--actor", "o1", "--outcome", "devuelto", "--ref", "salida"), 0)
			}
			if item := current(); item.Attention.State != "atendido" || item.Acceptance != "pendiente" {
				t.Fatal(item)
			}
			raw, _ := os.ReadFile(question)
			if !strings.Contains(string(raw), `"result":"pregunta"`) {
				t.Fatal(string(raw))
			}
			delegarBandeja(t, f.delegate("siguiente", "w1:p2"), 0)
		})
	}
}

func TestBandejaReviewLimpiezaDeResueltoEsLocal(t *testing.T) {
	for _, target := range []string{"folder", "output"} {
		t.Run(target, func(t *testing.T) {
			f := nuevaBandeja(t)
			f.agents(t, agenteBandeja("w1", "w1:p2", "claude", "idle", "worker", 5))
			dir := filepath.Join(f.evidence, "trabajo")
			if err := os.Mkdir(dir, 0700); err != nil {
				t.Fatal(err)
			}
			files := f
			files.evidence = dir
			args := f.delegate("a", "w1:p2")
			output := filepath.Join(dir, "a.md")
			args[9] = output
			r := delegarBandeja(t, args, 0)
			preparaResultadoBandeja(t, files, r, "terminado")
			writeBandeja(t, output, "salida", 0600)
			current := func() app.ItemBandeja { return itemReviewBandeja(t, r.ID) }
			delegarBandeja(t, accionBandeja(current(), "tomar", "orquestador", "tomar", "--actor", "o1", "--next", "ver"), 0)
			delegarBandeja(t, accionBandeja(current(), "resolver", "orquestador", "resolver", "--actor", "o1", "--outcome", "devuelto", "--ref", "revisado"), 0)
			snapshot := leerVistaBandeja(t).Snapshot
			remove := output
			if target == "folder" {
				remove = dir
			}
			if err := os.RemoveAll(remove); err != nil {
				t.Fatal(err)
			}
			item := current()
			if item.Attention.State != "atendido" || len(item.Work) != 1 ||
				item.Work[0].Status != "missing" && item.Work[0].Status != "unreadable" {
				t.Fatal(item)
			}
			if out, stderr, rc := run(t, "bandeja", "ver", "--esperar", "50ms", "--desde", snapshot, "--json"); rc != 5 {
				t.Fatal(rc, out, stderr)
			}
		})
	}
}

func TestBandejaReviewAcuseEstableAlMirarYReanudar(t *testing.T) {
	f := nuevaBandeja(t)
	row := func(status string, seq int) string {
		return strings.Replace(agenteBandeja("w1", "w1:p2", "claude", status, "worker", seq), `"state_change_seq"`, `"completion_seq":9,"state_change_seq"`, 1)
	}
	f.agents(t, agenteBandeja("w1", "w1:p2", "claude", "idle", "worker", 5))
	r := delegarBandeja(t, f.delegate("a", "w1:p2"), 0)
	f.agents(t, row("done", 9))
	current := func() app.ItemBandeja { return itemReviewBandeja(t, r.ID) }
	delegarBandeja(t, accionBandeja(current(), "tomar", "orquestador", "tomar", "--actor", "o1", "--next", "ver"), 0)
	rev := current().Rev
	f.agents(t, row("idle", 10))
	if item := current(); item.Attention.State != "tomado" || item.Rev != rev {
		t.Fatal(item)
	}
	f.agents(t, row("working", 11))
	if item := current(); item.Attention.State != "tomado" || item.Rev != rev {
		t.Fatal(item)
	}
	f.agents(t, row("done", 12))
	delegarBandeja(t, accionBandeja(current(), "continuar", "orquestador", "resolver", "--actor", "o1", "--outcome", "continuar", "--ref", "en-progreso"), 0)
	rev = current().Rev
	f.agents(t, row("working", 13))
	if item := current(); item.Attention.State != "seguimiento" || item.Rev != rev || item.Execution.State != "activo" {
		t.Fatal(item)
	}
	f.agents(t, row("blocked", 14))
	if item := current(); item.Attention.State != "por_tomar" || item.Rev == rev {
		t.Fatal(item)
	}
}

func TestBandejaReviewRunTomadoNuncaEsAnterior(t *testing.T) {
	f := nuevaBandeja(t)
	f.agents(t)
	f.runEvento(t, "abierto", "inicio", "", time.Now())
	item := itemReviewBandeja(t, "run/abierto")
	delegarBandeja(t, accionBandeja(item, "tomar", "orquestador", "tomar", "--actor", "o1", "--next", "ver"), 0)
	f.runEvento(t, "abierto", "fin", "fallo", time.Now())
	view := leerVistaBandeja(t)
	if view.Counts.Earlier != 0 || view.Counts.ToTake != 1 || view.Items[0].Execution.State != "fallo" {
		t.Fatal(view)
	}
}

func TestBandejaRound2EsperaPideInformeUnaVezPorTurno(t *testing.T) {
	for _, notice := range []bool{false, true} {
		t.Run(fmt.Sprint(notice), func(t *testing.T) {
			f := nuevaBandeja(t)
			consumer := agenteBandeja("w1", "w1:p1", "codex", "idle", "consumer", 5)
			worker := func(status string, state, completion int) string {
				row := agenteBandeja("w1", "w1:p2", "claude", status, "worker", state)
				return strings.Replace(row, `"state_change_seq"`, fmt.Sprintf(`"completion_seq":%d,"state_change_seq"`, completion), 1)
			}
			f.agents(t, worker("done", 5, 4), consumer)
			r := delegarBandeja(t, f.delegate("a", "w1:p2"), 0)
			if item := itemReviewBandeja(t, r.ID); item.Attention.Next == "pedir_informe" {
				t.Fatal("el turno anterior sigue visible al delegar", item)
			}
			f.agents(t, worker("working", 6, 4), consumer)
			before := leerVistaBandeja(t).Snapshot

			f.agents(t, worker("done", 7, 7), consumer)
			got := esperaRound2(t, before, notice, 0)
			item := got.Items[0]
			if got.Wait != "cambio" || item.ID != r.ID || item.Attention.Next != "pedir_informe" ||
				notice != (item.Notice == "entregado") {
				t.Fatal(got)
			}

			f.agents(t, worker("idle", 8, 7), consumer)
			seen := esperaRound2(t, got.Snapshot, notice, 5).Items[0]
			if seen.Rev != item.Rev || seen.Attention.Next != "pedir_informe" {
				t.Fatal(item, seen)
			}
			if notice {
				esperaRound2(t, before, true, 5)
			}
			f.agents(t, worker("done", 10, 10), consumer)
			next := esperaRound2(t, got.Snapshot, notice, 0).Items[0]
			if next.Rev == item.Rev || notice != (next.Notice == "entregado") {
				t.Fatal(next)
			}
			sends, _ := os.ReadFile(filepath.Join(f.evidence, "sends"))
			want := "w1:p2\n"
			if notice {
				want += "w1:p1\nw1:p1\n"
			}
			if string(sends) != want {
				t.Fatal(string(sends))
			}
		})
	}
}

func TestBandejaRound2EsperaEvidenciaNuevaDeAtena(t *testing.T) {
	for _, report := range []string{"informe", "final"} {
		for _, notice := range []bool{false, true} {
			t.Run(fmt.Sprintf("%s/%t", report, notice), func(t *testing.T) {
				f := nuevaBandeja(t)
				worker := agenteBandeja("w1", "w1:p2", "claude", "idle", "worker", 5)
				consumer := agenteBandeja("w1", "w1:p1", "codex", "idle", "consumer", 5)
				f.agents(t, worker, consumer)
				r := delegarBandeja(t, f.delegate("a", "w1:p2"), 0)
				var question string
				if report == "final" {
					question = preparaResultadoBandeja(t, f, r, "pregunta")
				} else {
					f.agents(t, strings.Replace(worker, "idle", "done", 1), consumer)
				}
				current := func() app.ItemBandeja { return itemReviewBandeja(t, r.ID) }
				delegarBandeja(t, accionBandeja(current(), "tomar", "orquestador", "tomar", "--actor", "o", "--next", "consultar"), 0)
				beforeReferral := leerVistaBandeja(t).Snapshot
				delegarBandeja(t, accionBandeja(current(), "derivar", "orquestador", "derivar", "--actor", "o", "--to", "atena", "--decision", "alcance", "--ref", "evidencia"), 0)
				referred := esperaRound2(t, beforeReferral, notice, 5)
				writeBandeja(t, filepath.Join(f.evidence, "a.md"), "salida", 0600)
				beforeReport := esperaRound2(t, referred.Snapshot, notice, 5).Snapshot

				if report == "informe" {
					preparaResultadoBandeja(t, f, r, "terminado")
				} else {
					writeBandeja(t, question+".final", fmt.Sprintf(`{"v":1,"project":%q,"id":%q,"result":"terminado"}`, r.Project, r.ID), 0600)
				}
				got := esperaRound2(t, beforeReport, notice, 0)
				item := got.Items[0]
				if got.Wait != "cambio" || item.Attention.Owner != "atena" || item.Execution.State != "terminado" ||
					notice != (item.Notice == "entregado") {
					t.Fatal(got)
				}
				delegarBandeja(t, accionBandeja(current(), "acuse-atena", "atena", "tomar", "--actor", "a", "--next", "ver"), 0)
				esperaRound2(t, got.Snapshot, notice, 5)
				if notice {
					esperaRound2(t, beforeReport, true, 5)
				}
				sends, _ := os.ReadFile(filepath.Join(f.evidence, "sends"))
				want := "w1:p2\n"
				if notice {
					want += "w1:p1\n"
				}
				if string(sends) != want {
					t.Fatal(string(sends))
				}
			})
		}
	}
}

func esperaRound2(t *testing.T, snapshot string, notice bool, want int) app.VistaBandeja {
	t.Helper()
	args := []string{"bandeja", "ver", "--esperar", "450ms", "--desde", snapshot, "--json"}
	if notice {
		args = append(args, "--avisar")
	}
	out, stderr, code := run(t, args...)
	if code != want {
		t.Fatalf("exit %d, esperado %d, stdout %s, stderr %s", code, want, out, stderr)
	}
	var view app.VistaBandeja
	if err := json.Unmarshal([]byte(out), &view); err != nil {
		t.Fatal(err, out)
	}
	return view
}
