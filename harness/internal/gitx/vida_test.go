package gitx

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// procesoGit is one Git process as GIT_TRACE2_EVENT records it.
type procesoGit struct {
	sid    string
	argv   []string
	fin    time.Time
	acabo  bool
	inicio bool
}

// leerTraza reads one trace2 event file per process from dir, keyed by session id.
func leerTraza(t *testing.T, dir string) map[string]*procesoGit {
	t.Helper()
	entradas, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	procesos := map[string]*procesoGit{}
	for _, e := range entradas {
		f, err := os.Open(filepath.Join(dir, e.Name()))
		if err != nil {
			t.Fatal(err)
		}
		sc := bufio.NewScanner(f)
		sc.Buffer(make([]byte, 0, 64*1024), 4*1024*1024)
		for sc.Scan() {
			var ev struct {
				Event string   `json:"event"`
				Sid   string   `json:"sid"`
				Time  string   `json:"time"`
				Argv  []string `json:"argv"`
			}
			if json.Unmarshal(sc.Bytes(), &ev) != nil || ev.Sid == "" {
				continue // a line still being written
			}
			p := procesos[ev.Sid]
			if p == nil {
				p = &procesoGit{sid: ev.Sid}
				procesos[ev.Sid] = p
			}
			switch ev.Event {
			case "start":
				p.argv, p.inicio = ev.Argv, true
			case "atexit", "signal":
				at, err := time.Parse(time.RFC3339Nano, ev.Time)
				if err != nil {
					t.Fatalf("trace2 time %q: %v", ev.Time, err)
				}
				// A daemonized process writes atexit twice (the forked parent and the survivor): keep the last.
				if at.After(p.fin) {
					p.fin = at
				}
				p.acabo = true
			}
		}
		f.Close()
	}
	return procesos
}

// esperarQuietud waits until every traced Git process has exited and none appeared for 300 ms,
// so the test never races its own TempDir cleanup, even while red.
func esperarQuietud(t *testing.T, dir string) map[string]*procesoGit {
	t.Helper()
	const quieto = 300 * time.Millisecond
	limite := time.Now().Add(Limite)
	n, desde := -1, time.Now()
	for {
		procesos := leerTraza(t, dir)
		vivos := 0
		for _, p := range procesos {
			if !p.inicio || !p.acabo {
				vivos++
			}
		}
		if len(procesos) != n || vivos > 0 {
			n, desde = len(procesos), time.Now()
		} else if time.Since(desde) >= quieto {
			return procesos
		}
		if time.Now().After(limite) {
			t.Fatalf("%d traced Git processes still running after %s", vivos, Limite)
		}
		time.Sleep(20 * time.Millisecond)
	}
}

// orden prints a traced process without its program name.
func orden(p *procesoGit) string {
	if len(p.argv) < 2 {
		return "(no argv)"
	}
	return strings.Join(p.argv[1:], " ")
}

func TestNingunProcesoGitSobreviveALaLlamada(t *testing.T) {
	traza := t.TempDir()
	vacio := filepath.Join(t.TempDir(), "gitconfig")
	if err := os.WriteFile(vacio, nil, 0o644); err != nil {
		t.Fatal(err)
	}
	// Only Git's defaults apply: no user or system file turns the automatic maintenance off.
	t.Setenv("GIT_CONFIG_GLOBAL", vacio)
	t.Setenv("GIT_CONFIG_NOSYSTEM", "1")
	t.Setenv("GIT_TRACE2_EVENT", traza)
	t.Setenv("GIT_TRACE2_EVENT_NESTING", "10")

	origen, tienda, bundles := t.TempDir(), filepath.Join(t.TempDir(), "tienda"), t.TempDir()
	git := func(dir string, args ...string) {
		t.Helper()
		if _, err := Principal(context.Background(), dir, args...); err != nil {
			t.Fatal(err)
		}
	}
	git(origen, "init", "-q", "-b", "main")
	git(origen, "config", "user.name", "exam")
	git(origen, "config", "user.email", "exam@example.invalid")
	git(filepath.Dir(tienda), "init", "-q", "-b", "main", tienda)
	for i := 1; i <= 3; i++ {
		archivo := fmt.Sprintf("f%d.txt", i)
		if err := os.WriteFile(filepath.Join(origen, archivo), []byte(strings.Repeat(archivo, 200)), 0o644); err != nil {
			t.Fatal(err)
		}
		git(origen, "add", archivo)
		git(origen, "commit", "-qm", archivo)
		bundle := filepath.Join(bundles, fmt.Sprintf("w%d.bundle", i))
		rango := "main"
		if i > 1 {
			rango = "main~1..main"
		}
		git(origen, "bundle", "create", "-q", bundle, rango)
		git(tienda, "fetch", "-q", "--no-tags", bundle, fmt.Sprintf("+refs/heads/main:refs/orq/s%02d/slice", i))
	}

	procesos := esperarQuietud(t, traza)
	if len(procesos) == 0 {
		t.Fatal("GIT_TRACE2_EVENT recorded no Git process")
	}
	for _, p := range procesos {
		raiz, _, hijo := strings.Cut(p.sid, "/")
		if !hijo {
			continue
		}
		llamada := procesos[raiz]
		if llamada == nil || !llamada.acabo {
			t.Errorf("git %s: top-level command %s missing from the trace", orden(p), raiz)
			continue
		}
		if p.fin.After(llamada.fin) {
			t.Errorf("git %s exited at %s, after the call that started it returned (%s)",
				orden(p), p.fin.Format("15:04:05.000000Z"), llamada.fin.Format("15:04:05.000000Z"))
		}
	}
}
