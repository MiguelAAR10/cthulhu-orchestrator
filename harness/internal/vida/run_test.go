package vida

import (
	"context"
	"os"
	"testing"
	"time"

	"orq/internal/sysinfo"
	"orq/internal/terminal"
)

type sinPanelesParaRun struct{ t *testing.T }

func (h sinPanelesParaRun) Paneles(context.Context) ([]terminal.PanelEstado, error) {
	h.t.Fatal("Herdr queried for a PID-only record")
	return nil, nil
}

func registrarRunDePrueba(t *testing.T) Entorno {
	t.Helper()
	e := Entorno{Raiz: t.TempDir(), Ahora: time.Now, Herdr: sinPanelesParaRun{t}, ArranqueID: "boot"}
	p, err := sysinfo.Identidad(os.Getpid())
	if err != nil {
		t.Fatal(err)
	}
	if err := Registrar(e, Registro{Nombre: "run-abcd", PID: p.PID, Starttime: p.Starttime, Log: "/logs/run"}); err != nil {
		t.Fatal(err)
	}
	return e
}

func TestRegistrarPorPID(t *testing.T) {
	e := registrarRunDePrueba(t)
	vs, errH, err := Mirar(e)
	if err != nil || errH != nil || len(vs) != 1 || !vs[0].Vivo || vs[0].Registro.Panel != "" {
		t.Fatalf("view: %+v, %v, %v", vs, errH, err)
	}
	if err := Cerrar(e, "run-abcd"); err != nil {
		t.Fatal(err)
	}
	rs, err := Leer(e)
	if err != nil || len(rs) != 0 {
		t.Fatalf("closed: %+v, %v", rs, err)
	}
}

func TestVigilarNoJuzgaPorPanelUnRegistroConPID(t *testing.T) {
	e := registrarRunDePrueba(t)
	if hs, err := Vigilar(e); err != nil || len(hs) != 0 {
		t.Fatalf("watch: %+v, %v", hs, err)
	}
	if inf, err := RevisarArranque(e, true); err != nil || len(inf.NoVolvieron) != 0 {
		t.Fatalf("boot: %+v, %v", inf, err)
	}
}
