package cli

import (
	"bytes"
	"io"
	"os"
	"os/exec"
	"strings"
	"testing"
)

// Borrar y aceptar son palabra del responsable, desde su terminal. Mirar lo puede cualquiera.
func TestMedirYLimpiarSoloElResponsableDecide(t *testing.T) {
	t.Setenv("ORQ_NOMBRE", "orq2")
	t.Setenv("ORQ_ROOT", "")
	t.Setenv("ORQ_ROL", "")
	t.Setenv("ORQ_STATE", t.TempDir())
	t.Chdir(t.TempDir())
	if err := os.Mkdir(".orq", 0700); err != nil {
		t.Fatal(err)
	}
	for _, args := range [][]string{{"init", "-q", "-b", "main"}, {"-c", "user.name=Test", "-c", "user.email=test@example.org", "commit", "--allow-empty", "-qm", "base"}} {
		if b, err := exec.Command("git", args...).CombinedOutput(); err != nil {
			t.Fatal(err, string(b))
		}
	}
	antes := esTerminal
	t.Cleanup(func() { esTerminal = antes })
	corre := func(terminal bool, args ...string) (string, int) {
		esTerminal = func(io.Reader) bool { return terminal }
		var out bytes.Buffer
		code := Run(args, strings.NewReader("sí\n"), &out, &out)
		return out.String(), code
	}
	for _, args := range [][]string{{"limpiar", "aplicar", "0123456789ab"}, {"medir", "0123456789ab", "--aceptar"}} {
		if out, code := corre(false, args...); code == 0 || !strings.Contains(out, "no es una terminal") {
			t.Errorf("%v sin terminal: %d %s", args, code, out)
		}
		t.Setenv("ORQ_ROL", "orquestador-mision")
		if out, code := corre(true, args...); code == 0 || !strings.Contains(out, "es del Owner") {
			t.Errorf("%v de un agente: %d %s", args, code, out)
		}
		t.Setenv("ORQ_ROL", "")
	}
	if out, code := corre(true, "limpiar", "aplicar", "0123456789ab"); code == 0 || !strings.Contains(out, "la lista cambió") {
		t.Errorf("huella inventada: %d %s", code, out)
	}
	if out, code := corre(false, "limpiar"); code != 0 || !strings.Contains(out, "Se pueden borrar: 0") {
		t.Errorf("listar: %d %s", code, out)
	}
	if out, code := corre(false, "medir"); code != 0 || !strings.Contains(out, "por cambio aceptado: desconocido (casos con minutos: 0 de 0") {
		t.Errorf("medir: %d %s", code, out)
	}
}
