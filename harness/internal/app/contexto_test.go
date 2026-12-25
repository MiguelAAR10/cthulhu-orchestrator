package app

import (
	"context"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
	"time"

	"orq/internal/config"
	"orq/internal/diario"
	"orq/internal/gitx"
	"orq/internal/sysinfo"
	"orq/internal/terminal/herdr"
)

func lineaUso(modelo string, entrada, leida, guardada int) string {
	raw, _ := json.Marshal(map[string]any{"type": "assistant", "isSidechain": false, "message": map[string]any{"model": modelo,
		"usage": map[string]any{"input_tokens": entrada, "cache_read_input_tokens": leida, "cache_creation_input_tokens": guardada}}})
	return string(raw) + "\n"
}

// Una cifra equivocada cierra sesiones sanas o deja seguir las llenas. Lo que no consta es desconocido.
func TestContextoSaleDelUltimoMensajePrincipal(t *testing.T) {
	principal := lineaUso("claude-opus-5-6", 2, 90000, 10000)
	for nombre, c := range map[string]struct {
		texto  string
		quiero int64 // 0: desconocido
	}{
		"suma las tres":        {lineaUso("claude-opus-5-6", 1, 1, 1) + principal, 100002},
		"subagente":            {principal + strings.Replace(lineaUso("claude-opus-5-6", 7, 7, 7), `"isSidechain":false`, `"isSidechain":true`, 1), 100002},
		"subagente en directo": {principal + strings.Replace(lineaUso("claude-opus-5-6", 7, 7, 7), `{`, `{"parent_tool_use_id":"x",`, 1), 100002},
		"aviso de Claude Code": {principal + lineaUso("<synthetic>", 0, 0, 0), 100002},
		"línea a medias":       {principal + `{"type":"assistant","message":{"usa`, 100002},
		"lejos del final":      {principal + strings.Repeat(`{"type":"user","message":{"content":"`+strings.Repeat("x", 1000)+"\"}}\n", 3000), 100002},
		"recién resumida":      {principal + `{"type":"system","subtype":"compact_boundary"}` + "\n", 0},
		"sin las cifras":       {principal + `{"type":"assistant","message":{"model":"m","usage":{"input_tokens":5}}}`, 0},
		"vacía":                {"", 0},
		"resultado final":      {`{"type":"result","usage":{"input_tokens":900,"cache_read_input_tokens":900000,"cache_creation_input_tokens":1,"iterations":[{"input_tokens":2,"cache_read_input_tokens":50,"cache_creation_input_tokens":8}]},"modelUsage":{"m":{"contextWindow":100}}}`, 60},
	} {
		path := filepath.Join(t.TempDir(), "s.jsonl")
		if err := os.WriteFile(path, []byte(c.texto), 0600); err != nil {
			t.Fatal(err)
		}
		got := ultimoContexto(path)
		if c.quiero == 0 && got.Tokens != nil || c.quiero != 0 && (got.Tokens == nil || *got.Tokens != c.quiero) {
			t.Errorf("%s: %+v", nombre, got)
		}
	}
	if c := medirContexto(config.Defecto().Contexto, "no-existe"); c.Tokens != nil || c.Pasado {
		t.Errorf("sin archivo: %+v", c)
	}
}

func TestContextoLimite(t *testing.T) {
	regla := config.Defecto().Contexto
	for _, c := range []struct {
		modelo string
		tokens int
		pasado bool
	}{
		{"claude-opus-5-6", 199_990, false}, {"claude-opus-5-6", 200_000, true}, // manda el tope: el 50 % son 500.000
		{"claude-haiku-4-5-20251001", 99_990, false}, {"claude-haiku-4-5-20251001", 100_000, true}, // manda el 50 %
		{"modelo-nuevo", 199_990, false}, {"modelo-nuevo", 200_000, true}, // sin ventana, solo el tope
	} {
		path := filepath.Join(t.TempDir(), "s.jsonl")
		_ = os.WriteFile(path, []byte(lineaUso(c.modelo, 0, c.tokens, 0)), 0600)
		got := medirContexto(regla, path)
		if got.Pasado != c.pasado || (got.Ventana == nil) != (c.modelo == "modelo-nuevo") {
			t.Errorf("%+v: %+v", c, got)
		}
	}
}

// orquestadorLleno es un `claude` que nace por encima del límite y solo termina con Ctrl+C.
func orquestadorLleno(t *testing.T) {
	t.Helper()
	path := filepath.Join(filepath.Dir(os.Getenv("TRAZA")), "claude")
	viejo, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	nuevo := strings.Replace(string(viejo), "case \"$*\" in\n", `case "$*" in
"-p --restricted "*" --tools Bash,"*"--output-format stream-json --verbose"*)
    cat > /dev/null
    trap 'echo "{\"type\":\"result\",\"usage\":{\"iterations\":[{\"input_tokens\":1,\"cache_read_input_tokens\":250000,\"cache_creation_input_tokens\":0}]},\"modelUsage\":{\"claude-opus-5-6\":{\"inputTokens\":1,\"outputTokens\":1,\"cacheReadInputTokens\":1,\"cacheCreationInputTokens\":1,\"costUSD\":0.5,\"contextWindow\":1000000}}}"; exit 0' INT
    echo '`+strings.TrimSpace(lineaUso("claude-opus-5-6", 1, 250000, 0))+`'
    echo orquestar >> "$TRAZA"
    while :; do sleep 0.05; done ;;
`, 1)
	if err = os.WriteFile(path, []byte(nuevo), 0700); err != nil {
		t.Fatal(err)
	}
}

func orquestadores(t *testing.T) int {
	t.Helper()
	raw, _ := os.ReadFile(os.Getenv("TRAZA"))
	return strings.Count(string(raw), "orquestar")
}

func esperarOrquestadores(t *testing.T, n int) {
	t.Helper()
	for limite := time.Now().Add(15 * time.Second); orquestadores(t) < n; time.Sleep(20 * time.Millisecond) {
		if time.Now().After(limite) {
			t.Fatalf("van %d orquestadores, esperaba %d", orquestadores(t), n)
		}
	}
	time.Sleep(400 * time.Millisecond) // si fuera a abrir otro de más, ya lo habría hecho
	if got := orquestadores(t); got != n {
		t.Fatalf("van %d orquestadores, esperaba %d", got, n)
	}
}

// construirAMano hace el paso sin otro motor: en este mismo proceso, el motor se llevaría por delante a
// los orquestadores de la prueba al limpiar a sus hijos.
func construirAMano(t *testing.T, s Encargos, id string, durante func()) string {
	t.Helper()
	falla := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	r, _ := s.Relevo(id)
	falla(s.LanzarPaso(id, "construir", "es lo primero", "", r.Revision))
	e, _ := s.leer(id)
	motor, err := e.candado(20)
	falla(err)
	defer motor.Close()
	falla(e.anotar(diario.Evento{Paso: "inicio"}))
	durante()
	falla(os.WriteFile(filepath.Join(e.Carpeta, "dato"), []byte("uno\n"), 0600))
	sha, err := e.commit(context.Background())
	falla(err)
	falla(e.anotar(diario.Evento{Paso: "fin", Resultado: "ok", Datos: map[string]any{"commit": sha}}))
	return sha
}

// El orquestador lleno se cambia entre dos pasos: nunca a mitad de uno, sin contar como caída, sin
// repetir nada y sin abrir otro igual cuando el nuevo también nace lleno.
func TestOrquestadorLlenoSeRenuevaEntrePasos(t *testing.T) {
	s, id := misionPrueba(t, "", "mision")
	orquestadorLleno(t)
	e, _ := s.leer(id)
	aprobarPrueba(t, s, e)
	fin := make(chan error, 1)
	go func() { fin <- s.Dirigir(id) }()
	esperarOrquestadores(t, 1) // nace lleno y aún no ha hecho nada: cambiarlo no serviría

	t.Setenv("ORQ_ROL", rolSesion)                                         // desde aquí la prueba decide por él
	sha := construirAMano(t, s, id, func() { esperarOrquestadores(t, 1) }) // hay un paso en marcha: no se corta
	esperarOrquestadores(t, 2)                                             // cerró el paso: ahora sí, y el segundo no se cambia por un tercero

	v, _ := s.leer(id)
	if v.relevos != 0 || v.Commit != sha || len(v.Decisiones) != 1 || v.Resultado != porDecidir || v.opciones()[0] != "comprobar" {
		t.Fatalf("la renovación tocó la misión: %+v", v)
	}
	x, err := s.EjecucionMisionDe(id, nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, rol := range x.Equipo {
		if rol.Rol == "Orquestador" && (rol.Renovaciones != 1 || rol.Contexto == nil || rol.Contexto.Tokens == nil || *rol.Contexto.Tokens != 250001 || !rol.Contexto.Pasado) {
			t.Fatalf("Studio no lo enseña: %+v", rol)
		}
	}
	if x.Linea[0].Estado != AgenteTermino || !x.Linea[0].Renovada || x.Linea[1].Estado != AgenteTrabaja {
		t.Fatalf("cuenta como fallo: %+v", x.Linea)
	}
	if cs, _ := consumo(s.dir(id), 0); len(cs) != 1 || cs[0].USD == nil || *cs[0].USD != 0.5 {
		t.Fatalf("se perdió lo que gastó la sesión renovada: %+v", cs)
	}

	t.Setenv("ORQ_ROL", "")
	if err = s.Cancelar(id, "fin de la prueba"); err != nil {
		t.Fatal(err)
	}
	if err = <-fin; err == nil || !strings.Contains(err.Error(), "cancelado") {
		t.Fatal(err)
	}
}

// El relevo de una conversación lo lee la siguiente de la misma carpeta, y ninguna otra.
func TestRelevoDeSesion(t *testing.T) {
	s, _ := encargoPrueba(t, "")
	otra := filepath.Join(t.TempDir(), "otra")
	if _, err := gitx.Principal(context.Background(), s.root, "worktree", "add", "-q", "-b", "otra", otra); err != nil {
		t.Fatal(err)
	}
	if _, err := GuardarRelevo("ses-1", []byte(`{"objetivo":"o","decisiones":[],"hecho":[],"comprobado":"c","siguiente":"s"}`)); err == nil || !strings.Contains(err.Error(), "restricciones") {
		t.Fatalf("aceptó un relevo a medias: %v", err)
	}
	if _, err := GuardarRelevo("../fuera", []byte(`{}`)); err == nil {
		t.Fatal("aceptó una ruta como sesión")
	}
	bueno := []byte(`{"objetivo":"o","restricciones":["r"],"decisiones":["d"],"hecho":["h"],"comprobado":"c","siguiente":"s"}`)
	if _, err := GuardarRelevo("ses-1", bueno); err != nil {
		t.Fatal(err)
	}
	// Medir después no puede borrar el relevo.
	c := nuevoChat(t)
	c.fila(map[string]any{"type": "user"})
	p := c.aviso("p", "sigo")
	p.Sesion, p.Carpeta = "ses-1", s.root
	AvisoContexto(p, "w1:p1", true)
	vs, err := RelevosDeSesion()
	if err != nil || len(vs) != 1 || vs[0].Relevo.Siguiente != "s" || vs[0].Relevo.Restriccion[0] != "r" || vs[0].Relevo.Head == "" || vs[0].Contexto.Tokens != nil {
		t.Fatalf("%v %+v", err, vs)
	}
	if ss := s.sesionesMedidas([]herdr.Agente{{Nombre: "atena", Panel: "w1:p1"}, {Nombre: "x", Panel: "w1:p2"}}); len(ss) != 1 || !ss[0].Relevo {
		t.Fatalf("%+v", ss)
	}
	t.Chdir(otra)
	if vs, err = RelevosDeSesion(); err != nil || len(vs) != 0 {
		t.Fatalf("lo leyó otra carpeta: %v %+v", err, vs)
	}
	if st, _ := gitx.Principal(context.Background(), s.root, "status", "--porcelain", "--", ".orq"); st != "" {
		t.Fatalf("ensució el proyecto: %s", st)
	}
}

// Un orquestador lleno que perdió a su motor también se cambia, y el nuevo motor no espera su plazo entero.
func TestOrquestadorHuerfanoLlenoSeRenueva(t *testing.T) {
	s, id := misionLista(t, "")
	orquestadorLleno(t)
	log := filepath.Join(t.TempDir(), "viejo.log")
	if err := os.WriteFile(log, []byte(lineaUso("claude-opus-5-6", 1, 250000, 0)), 0600); err != nil {
		t.Fatal(err)
	}
	vivo := exec.Command("sh", "-c", `trap 'exit 0' INT; while :; do sleep 0.05; done`)
	vivo.SysProcAttr = &syscall.SysProcAttr{Setsid: true}
	if err := vivo.Start(); err != nil {
		t.Fatal(err)
	}
	defer vivo.Process.Kill()
	go vivo.Wait()
	quien, err := sysinfo.Identidad(vivo.Process.Pid)
	if err != nil {
		t.Fatal(err)
	}
	e, _ := s.leer(id)
	if err = diario.Anotar(s.journal(), diario.Evento{Tipo: "lanzamiento", Paso: "inicio", Op: "viejo", Intento: 1, Actor: "claude", TS: time.Now().UTC(),
		Datos: map[string]any{"encargo": e.Huella, "role": rolOrquestador, "worktree": e.Carpeta, "log": log, "pid": quien.PID, "starttime": quien.Starttime}}); err != nil {
		t.Fatal(err)
	}
	time.Sleep(5 * time.Millisecond)
	fin := make(chan error, 1)
	go func() { fin <- s.Dirigir(id) }()
	time.Sleep(300 * time.Millisecond)
	if !sysinfo.Vivo(quien) || orquestadores(t) != 0 {
		t.Fatal("lo cambió sin que hubiera avanzado")
	}
	t.Setenv("ORQ_ROL", rolSesion)
	construirAMano(t, s, id, func() {
		time.Sleep(200 * time.Millisecond)
		if !sysinfo.Vivo(quien) {
			t.Fatal("lo cortó a mitad de un paso")
		}
	})
	t.Setenv("ORQ_ROL", "")
	esperarOrquestadores(t, 1)
	runs, _ := s.readRuns()
	if sysinfo.Vivo(quien) || !runs[0].renovada() || runs[0].end.Resultado != "ok" {
		t.Fatalf("%+v", runs[0])
	}
	if err = s.Cancelar(id, "fin de la prueba"); err != nil {
		t.Fatal(err)
	}
	<-fin
}
