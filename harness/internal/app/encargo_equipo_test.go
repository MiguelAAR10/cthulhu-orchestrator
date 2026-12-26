package app

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"orq/internal/config"
	"orq/internal/cuentas"
	"orq/internal/diario"
	"orq/internal/equipo"
)

// conEquipoAprobado aprueba en el proyecto el equipo del perfil de calidad: construye claude,
// revisa codex y lo respalda grok. Los ejecutables falsos de codex y grok responden a su consulta
// de sesión según codexVivo y grokVivo, y anotan en QUIEN quién revisó.
func conEquipoAprobado(t *testing.T, s Encargos, codexVivo, grokVivo bool) {
	t.Helper()
	bin := strings.SplitN(os.Getenv("PATH"), ":", 2)[0]
	t.Setenv("QUIEN", filepath.Join(bin, "quien"))
	for n, consulta := range map[string][2]string{
		"codex": {"login status", map[bool]string{true: `echo "Logged in using ChatGPT"`, false: `echo "Not logged in"; exit 1`}[codexVivo]},
		"grok":  {"models", map[bool]string{true: `echo "You are logged in with grok.com."`, false: `echo "You are not authenticated."`}[grokVivo]},
	} {
		orig := filepath.Join(bin, n+".orig")
		if err := os.Rename(filepath.Join(bin, n), orig); err != nil {
			t.Fatal(err)
		}
		cuerpo := "#!/bin/sh\nif [ \"$*\" = \"" + consulta[0] + "\" ]; then " + consulta[1] + "; exit 0; fi\necho " + n + " >> \"$QUIEN\"\nexec \"" + orig + "\" \"$@\"\n"
		if err := os.WriteFile(filepath.Join(bin, n), []byte(cuerpo), 0o700); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.WriteFile(equipo.RutaPerfil(s.root), []byte(`{"prioridad":["calidad","velocidad","coste"]}`), 0o600); err != nil {
		t.Fatal(err)
	}
	p, err := equipo.LeerPerfil(s.root)
	if err != nil {
		t.Fatal(err)
	}
	viva := func(n string) cuentas.Cuenta {
		return cuentas.Cuenta{Proveedor: n, Instalado: true, EnPath: true, Sesion: cuentas.SesionAbierta}
	}
	pr := equipo.Proponer([]cuentas.Cuenta{viva("claude"), viva("codex"), viva("grok")}, config.Defecto().Equipo, p)
	if err = equipo.GuardarPropuesta(s.root, pr); err != nil {
		t.Fatal(err)
	}
	if _, err = equipo.Aprobar(s.root, time.Now()); err != nil {
		t.Fatal(err)
	}
}

func proponerOtra(t *testing.T, s Encargos, titulo string) EstadoEncargo {
	t.Helper()
	raw, err := os.ReadFile("entrada.json")
	if err != nil {
		t.Fatal(err)
	}
	if err = os.WriteFile("otra.json", []byte(strings.Replace(string(raw), `"Ejemplo"`, `"`+titulo+`"`, 1)), 0o600); err != nil {
		t.Fatal(err)
	}
	e, err := s.Proponer("otra.json")
	if err != nil {
		t.Fatal(err)
	}
	return e
}

// Con equipo aprobado, revisa su revisor sin tocar la configuración global. Al empezar la revisión
// se revalida la cuenta: si cayó, revisa el respaldo y el diario lo anota; si caen las dos, se para.
func TestEncargoUsaEquipoYRespaldo(t *testing.T) {
	for _, c := range []struct {
		nombre              string
		codexVivo, grokVivo bool
		quien, resultado    string
	}{
		{"revisor vivo", true, false, "codex", "entregado"},
		{"cae el revisor", false, true, "grok", "entregado"},
		{"caen los dos", false, false, "", "bloqueado"},
	} {
		t.Run(c.nombre, func(t *testing.T) {
			s, _ := encargoPrueba(t, "feliz")
			conEquipoAprobado(t, s, c.codexVivo, c.grokVivo)
			e := proponerOtra(t, s, "Con equipo")
			tarjeta := e.Propuesta.Tarjeta()
			if !strings.Contains(tarjeta, "Revisa codex (equipo del proyecto) · Respaldo grok") || strings.Contains(tarjeta, "mismo proveedor") {
				t.Fatalf("tarjeta:\n%s", tarjeta)
			}
			aprobarPrueba(t, s, e)
			err := s.Ejecutar(e.ID)
			fin, readErr := s.Ver(e.ID)
			if readErr != nil || fin.Resultado != c.resultado {
				t.Fatalf("%v %v %+v", err, readErr, fin)
			}
			quien, _ := os.ReadFile(os.Getenv("QUIEN"))
			if strings.TrimSpace(string(quien)) != c.quien {
				t.Fatalf("revisó %q, esperaba %q", quien, c.quien)
			}
			eventos, _ := diario.Leer(diario.Ruta(fin.dir))
			anotado := false
			for _, v := range eventos {
				anotado = anotado || v.Paso == "respaldo" && v.A == "grok" && strings.Contains(v.Detalle, "codex no está disponible (sin sesión abierta)")
			}
			if anotado != (c.quien == "grok") || (fin.RespaldoEnUso == "grok") != anotado {
				t.Fatalf("respaldo anotado=%v en uso=%q", anotado, fin.RespaldoEnUso)
			}
			if c.resultado == "bloqueado" && !strings.Contains(fin.Motivo, "ni codex (sin sesión abierta) ni su respaldo grok (sin sesión abierta)") {
				t.Fatalf("motivo %q", fin.Motivo)
			}
		})
	}
}

// La tarjeta que pide su revisor manda sobre el equipo, y entonces no hay respaldo automático.
func TestEncargoTarjetaMandaSobreEquipo(t *testing.T) {
	s, _ := encargoPrueba(t, "feliz")
	conEquipoAprobado(t, s, true, true)
	raw, _ := os.ReadFile("entrada.json")
	if err := os.WriteFile("pide.json", []byte(strings.Replace(strings.Replace(string(raw), `"Ejemplo"`, `"Pide grok"`, 1), `{`, `{"revisor":"grok",`, 1)), 0o600); err != nil {
		t.Fatal(err)
	}
	e, err := s.Proponer("pide.json")
	if err != nil || !strings.Contains(e.Propuesta.Tarjeta(), "Revisa grok") || strings.Contains(e.Propuesta.Tarjeta(), "equipo del proyecto") || e.Propuesta.RespaldoRevisor != "" {
		t.Fatalf("%v\n%s", err, e.Propuesta.Tarjeta())
	}
}

// Sin tope en la configuración, el presupuesto por misión del perfil aprobado para la misión.
func TestPresupuestoDelPerfil(t *testing.T) {
	s, e := encargoPrueba(t, "")
	aprobarPrueba(t, s, e)
	e, err := s.leer(e.ID)
	if err != nil {
		t.Fatal(err)
	}
	if err = os.WriteFile(filepath.Join(e.dir, "1-construir.log"), []byte(gasto(`"costUSD":2,`)), 0o600); err != nil {
		t.Fatal(err)
	}
	e.Etapa = "construir"
	if err = s.dentroDelTope(e); err != nil {
		t.Fatalf("sin equipo no hay tope: %v", err)
	}
	conEquipoAprobado(t, s, true, true)
	raw, _ := os.ReadFile(equipo.RutaEquipo(s.root))
	if err = os.WriteFile(equipo.RutaEquipo(s.root), []byte(strings.Replace(string(raw), `"prioridad"`, `"presupuesto_usd": 2, "prioridad"`, 1)), 0o600); err != nil {
		t.Fatal(err)
	}
	if err = s.dentroDelTope(e); err == nil || !strings.Contains(err.Error(), "presupuesto por misión del perfil") {
		t.Fatalf("no paró con el presupuesto del perfil: %v", err)
	}
	ponerTope(t, s, `"tope_usd":3`)
	if err = s.dentroDelTope(e); err != nil {
		t.Fatalf("el tope de la configuración manda: %v", err)
	}
}

// Studio: el panel Equipo dice qué cuenta tiene cada papel cuando el proyecto aprobó su equipo.
func TestDockEnsenaCuentaDelEquipo(t *testing.T) {
	viva := func(n string) cuentas.Cuenta {
		return cuentas.Cuenta{Proveedor: n, Instalado: true, EnPath: true, Sesion: cuentas.SesionAbierta}
	}
	eq := equipo.Proponer([]cuentas.Cuenta{viva("claude"), viva("codex"), viva("grok")}, config.Defecto().Equipo, equipo.Perfil{Prioridad: []string{"calidad"}})
	por := map[string]AgenteDock{}
	for _, a := range AgentesDock(PedidoDock{Config: config.Defecto(), Equipo: &eq}) {
		por[a.Clave] = a
	}
	if a := por["revisor"]; a.Proveedor != "codex" || a.Mascota != "codex" || a.Equipo != "codex · respaldo grok" || a.Config != "equipo del proyecto" {
		t.Fatalf("revisor: %+v", a)
	}
	if a := por["constructor"]; a.Equipo != "claude" {
		t.Fatalf("constructor: %+v", a)
	}
	if a := por["atena"]; a.Equipo != "" {
		t.Fatalf("atena no se elige por proyecto: %+v", a)
	}
	for _, a := range AgentesDock(PedidoDock{Config: config.Defecto()}) {
		if a.Equipo != "" {
			t.Fatalf("sin equipo no inventa cuenta: %+v", a)
		}
	}
}
