package app

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"orq/internal/config"
	"orq/internal/terminal/herdr"
)

// procFalso arma un /proc mínimo: net/tcp con las líneas dadas y procesos con nombre, carpeta y sockets.
type procFalso struct{ dir string }

func nuevoProc(t *testing.T, tcp ...string) procFalso {
	t.Helper()
	d := t.TempDir()
	if err := os.MkdirAll(filepath.Join(d, "net"), 0o755); err != nil {
		t.Fatal(err)
	}
	cab := "  sl  local_address rem_address   st tx_queue rx_queue tr tm->when retrnsmt   uid  timeout inode\n"
	if err := os.WriteFile(filepath.Join(d, "net", "tcp"), []byte(cab+strings.Join(tcp, "\n")+"\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	return procFalso{d}
}

func (p procFalso) proceso(t *testing.T, pid, comm, cwd string, sockets ...string) {
	t.Helper()
	base := filepath.Join(p.dir, pid)
	if err := os.MkdirAll(filepath.Join(base, "fd"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(base, "comm"), []byte(comm+"\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(cwd, filepath.Join(base, "cwd")); err != nil {
		t.Fatal(err)
	}
	for i, s := range sockets {
		if err := os.Symlink("socket:["+s+"]", filepath.Join(base, "fd", string(rune('3'+i)))); err != nil {
			t.Fatal(err)
		}
	}
}

// línea de proc/net/tcp: direcciones en hexadecimal little-endian.
func lineaTCP(local, remoto, estado, inodo string) string {
	return "   0: " + local + " " + remoto + " " + estado + " 00000000:00000000 00:00000000 00000000  1000        0 " + inodo + " 1 0000000000000000 20 4 30 10 -1"
}

const (
	sshEntrante  = "0500000A:0016" // 10.0.0.5:22
	clienteSSH   = "C0A80021:D2F0" // 192.168.0.33
	studioEscu   = "0100007F:335E" // 127.0.0.1:13150
	studioRemoto = "0100007F:335E"
	sshdLocal    = "0100007F:A001"
	nadie        = "00000000:0000"
)

func driverFalso(resp func(ctx context.Context, args []string) ([]byte, error)) *herdr.Driver {
	return &herdr.Driver{
		Ejecutar: func(ctx context.Context, args ...string) ([]byte, error) { return resp(ctx, args) },
		Entorno:  func(string) string { return "" },
	}
}

// Herdr colgado: la consulta no espera más que su plazo y su estado es desconocido, no «sin sesiones».
func TestConexionesHerdrColgadoTerminaATiempo(t *testing.T) {
	colgado := driverFalso(func(ctx context.Context, _ []string) ([]byte, error) {
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		case <-time.After(10 * time.Second):
			return nil, errors.New("no debía esperar tanto")
		}
	})
	p := nuevoProc(t)
	raiz := t.TempDir()
	inicio := time.Now()
	v := leerConexiones(context.Background(), fuentesConexion{colgado, p.dir}, []ProyectoConexion{{ID: "x", Nombre: "x", Ruta: raiz}}, 13150)
	if d := time.Since(inicio); d > 300*time.Millisecond {
		t.Fatalf("tardó %v con herdr colgado", d)
	}
	if v.Herdr.Estado != Desconocido || v.Herdr.Agentes != nil || v.Herdr.Fuera != nil || v.Herdr.Sesiones != nil {
		t.Fatalf("herdr colgado debe ser desconocido y sin listas: %+v", v.Herdr)
	}
	if v.Atena.Estado != Desconectado { // proc legible y sin claude en el proyecto: eso sí se sabe
		t.Fatalf("atena: %+v", v.Atena)
	}
	raw, _ := json.Marshal(v.Herdr)
	if !strings.Contains(string(raw), `"agentes":null`) || !strings.Contains(string(raw), `"sesiones":null`) {
		t.Fatalf("lo que no se sabe debe salir nulo, no vacío: %s", raw)
	}
}

// Nada privado: ni IP, ni usuario, ni rutas completas, ni agentes de otras carpetas.
func TestConexionesNoEnsenanNadaPrivado(t *testing.T) {
	raiz := t.TempDir()
	sub := filepath.Join(raiz, ".orq", "encargos", "E1", "copia")
	if err := os.MkdirAll(sub, 0o755); err != nil {
		t.Fatal(err)
	}
	ajena := t.TempDir()
	d := driverFalso(func(_ context.Context, a []string) ([]byte, error) {
		switch a[0] {
		case "agent":
			return json.Marshal(map[string]any{"result": map[string]any{"agents": []map[string]any{
				{"name": "atena-x", "agent": "claude", "agent_status": "working", "cwd": raiz, "workspace_id": "w1", "terminal_title": "SECRETO del título"},
				{"name": "constructor", "agent": "claude", "agent_status": "idle", "cwd": sub, "workspace_id": "w1"},
				{"name": "otro-proyecto", "agent": "codex", "agent_status": "working", "cwd": ajena, "workspace_id": "w2"},
			}}})
		case "workspace":
			return []byte(`{"result":{"workspaces":[{"workspace_id":"w1","label":"Mío","agent_status":"working","pane_count":2},{"workspace_id":"w2","label":"Ajeno","pane_count":1}]}}`), nil
		case "session":
			return []byte(`{"sessions":[{"name":"default","running":true,"default":true,"session_dir":"/home/usuario-secreto/.config/herdr","socket_path":"/home/usuario-secreto/x.sock"}]}`), nil
		}
		return nil, errors.New("inesperado")
	})
	p := nuevoProc(t,
		lineaTCP(sshEntrante, clienteSSH, "01", "100"),
		lineaTCP(studioEscu, nadie, "0A", "200"),
		lineaTCP(sshdLocal, studioRemoto, "01", "300"))
	p.proceso(t, "41", "sshd", "/", "300")
	v := leerConexiones(context.Background(), fuentesConexion{d, p.dir}, []ProyectoConexion{{ID: "x", Nombre: "x", Ruta: raiz}}, 13150)
	raw, err := json.Marshal(v)
	if err != nil {
		t.Fatal(err)
	}
	s := string(raw)
	for _, prohibido := range []string{raiz, ajena, "/home", "usuario-secreto", "10.0.0.5", "192.168", "SECRETO", "otro-proyecto", "Ajeno", ".sock"} {
		if strings.Contains(s, prohibido) {
			t.Errorf("la salida enseña %q: %s", prohibido, s)
		}
	}
	if v.Herdr.Estado != Conectado || len(v.Herdr.Agentes) != 2 || *v.Herdr.Fuera != 1 || v.Herdr.SesionEnUso != "default" {
		t.Fatalf("herdr: %+v", v.Herdr)
	}
	if c := v.Herdr.Agentes[1].Carpeta; c != filepath.Join(".orq", "encargos", "E1", "copia") {
		t.Fatalf("la carpeta debe ir relativa al proyecto: %q", c)
	}
	if v.Atena.Estado != Conectado || v.Atena.Trabajo != "trabajando" || v.Atena.Carpeta != "." {
		t.Fatalf("atena: %+v", v.Atena)
	}
	if v.Tunel.Estado != Conectado || *v.Tunel.SSH != 1 || !*v.Tunel.Reenvia {
		t.Fatalf("el socket de sshd hacia el Studio es el túnel: %+v", v.Tunel)
	}
}

// Sin certeza no hay «conectado» ni ceros: SSH sin tráfico al Studio es desconocido, y un /proc
// ilegible deja los números nulos.
func TestTunelSinCertezaEsDesconocido(t *testing.T) {
	ahora := time.Now()
	p := nuevoProc(t, lineaTCP(sshEntrante, clienteSSH, "01", "100"), lineaTCP(studioEscu, nadie, "0A", "200"),
		lineaTCP(sshdLocal, studioRemoto, "01", "300"))
	p.proceso(t, "50", "curl", "/", "300") // alguien local, no sshd
	if v := leerTunel(p.dir, 13150, ahora); v.Estado != Desconocido || v.Reenvia != nil || *v.SSH != 1 {
		t.Fatalf("sin sshd detrás no es el túnel: %+v", v)
	}
	if v := leerTunel(nuevoProc(t).dir, 13150, ahora); v.Estado != Desconectado || *v.SSH != 0 {
		t.Fatalf("sin SSH establecido está desconectado: %+v", v)
	}
	if v := leerTunel(filepath.Join(t.TempDir(), "no-hay"), 13150, ahora); v.Estado != Desconocido || v.SSH != nil || v.StudioEscucha != nil {
		t.Fatalf("proc ilegible: %+v", v)
	}
}

// El dock nunca queda vacío como si estuviera bien: sin configuración ni herdr, todo es desconocido.
func TestDockDesconocidoEnLugarDeVacio(t *testing.T) {
	ds := AgentesDock(PedidoDock{ErrConfig: errors.New("config: /home/u/.config/x.json: roto"), ErrSesiones: errors.New("herdr"), MisionesMal: true})
	if len(ds) != 5 {
		t.Fatalf("el dock tiene siempre cinco papeles: %d", len(ds))
	}
	for _, a := range ds {
		if a.Modelo != Desconocido || a.Proveedor != Desconocido || a.Mascota != Desconocido || a.Estado != Desconocido || a.Ahora == "" {
			t.Errorf("%s: %+v", a.Clave, a)
		}
		if strings.Contains(a.Config+a.Ahora, "/home") {
			t.Errorf("%s enseña una ruta: %+v", a.Clave, a)
		}
	}
	c := config.Defecto()
	c.Encargo.Revisor.Modelo = "kimi-k3"
	ms := []MisionStudio{{ID: "E1", Titulo: "Arreglo", DetalleStudio: DetalleStudio{Proyecto: "x", Agentes: []AgenteStudio{{Rol: "Constructor", Modelo: "opus", Estado: AgenteTrabaja, Haciendo: "Escribe"}}}}}
	ds = AgentesDock(PedidoDock{Config: c, Misiones: ms})
	por := map[string]AgenteDock{}
	for _, a := range ds {
		por[a.Clave] = a
	}
	if a := por["constructor"]; a.Estado != "trabajando" || a.Mision == nil || a.Mision.ID != "E1" || a.Mascota != "claude" || a.Fuente != "diario" {
		t.Fatalf("constructor: %+v", a)
	}
	if a := por["revisor"]; a.Mascota != "kimi" || a.Estado != "descansando" {
		t.Fatalf("revisor: %+v", a)
	}
	if m := MascotaDe("", "llama-9"); m != Desconocido {
		t.Fatalf("modelo sin mascota: %q", m)
	}
}
