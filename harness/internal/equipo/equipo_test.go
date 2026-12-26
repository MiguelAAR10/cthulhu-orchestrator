package equipo

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"orq/internal/config"
	"orq/internal/cuentas"
)

func tabla() config.Equipo { return config.Defecto().Equipo }

func viva(n string) cuentas.Cuenta {
	return cuentas.Cuenta{Proveedor: n, Instalado: true, EnPath: true, Sesion: cuentas.SesionAbierta, Cuota: cuentas.Desconocido}
}

func las3() []cuentas.Cuenta { return []cuentas.Cuenta{viva("claude"), viva("codex"), viva("grok")} }

var miguel = Perfil{Prioridad: []string{"calidad", "velocidad", "coste"}, PresupuestoUSD: 5, Etapa: "mvp"}

func TestProponerPerfilCalidad(t *testing.T) {
	pr := Proponer(las3(), tabla(), miguel)
	c, r := pr.Papeles["constructor"], pr.Papeles["revisor"]
	if c.Proveedor != "claude" {
		t.Fatalf("constructor %+v", c)
	}
	if r.Proveedor != "codex" || r.Respaldo == nil || r.Respaldo.Proveedor != "grok" {
		t.Fatalf("revisor %+v", r)
	}
	tj := pr.Tarjeta()
	for _, dice := range []string{"independiente: otro proveedor que el constructor (claude)", "prioridad calidad > velocidad > coste", "respaldo: grok", "cuota desconocido", "etapa mvp"} {
		if !strings.Contains(tj, dice) {
			t.Fatalf("la tarjeta no dice %q:\n%s", dice, tj)
		}
	}
}

func TestProponerCriterios(t *testing.T) {
	cerrada := viva("grok")
	cerrada.Sesion = cuentas.SesionCerrada
	soloGrok := tabla()
	cx := soloGrok.Proveedores["codex"]
	cx.Papeles = map[string]config.Capacidad{"revisor": {Calidad: 5, Velocidad: 3, Coste: 3, Etapas: []string{"escala"}}}
	soloGrok.Proveedores["codex"] = cx
	claudeMejor := tabla()
	cl := claudeMejor.Proveedores["claude"]
	cl.Papeles = map[string]config.Capacidad{"constructor": cl.Papeles["constructor"], "revisor": {Calidad: 5, Velocidad: 5, Coste: 1}}
	claudeMejor.Proveedores["claude"] = cl
	for nombre, c := range map[string]struct {
		cuentas        []cuentas.Cuenta
		tabla          config.Equipo
		perfil         Perfil
		revisor, aviso string
		respaldo       string
	}{
		"disponible: grok sin sesión no respalda":           {[]cuentas.Cuenta{viva("claude"), viva("codex"), cerrada}, tabla(), miguel, "codex", "", ""},
		"permitido: codex vetado":                           {las3(), tabla(), Perfil{Prioridad: miguel.Prioridad, Vetados: []string{"codex"}}, "grok", "", ""},
		"independiente: solo claude":                        {[]cuentas.Cuenta{viva("claude")}, tabla(), miguel, "claude", "no es independiente", ""},
		"etapa: codex solo en escala":                       {las3(), soloGrok, miguel, "grok", "", ""},
		"independiente: claude puntúa mejor pero construye": {las3(), claudeMejor, miguel, "codex", "", "grok"},
		"coste primero":                                     {las3(), tabla(), Perfil{Prioridad: []string{"coste"}}, "grok", "", "codex"},
	} {
		t.Run(nombre, func(t *testing.T) {
			pr := Proponer(c.cuentas, c.tabla, c.perfil)
			r := pr.Papeles["revisor"]
			if r.Proveedor != c.revisor {
				t.Fatalf("revisor %+v\n%s", r, pr.Tarjeta())
			}
			got := ""
			if r.Respaldo != nil {
				got = r.Respaldo.Proveedor
			}
			if got != c.respaldo {
				t.Fatalf("respaldo %q, esperaba %q\n%s", got, c.respaldo, pr.Tarjeta())
			}
			if c.aviso != "" && !strings.Contains(pr.Tarjeta(), c.aviso) {
				t.Fatalf("sin aviso %q:\n%s", c.aviso, pr.Tarjeta())
			}
		})
	}
}

func TestVacante(t *testing.T) {
	pr := Proponer(nil, tabla(), miguel)
	if len(pr.Papeles) != 0 || !strings.Contains(pr.Vacantes["revisor"], "sin detectar") {
		t.Fatalf("%+v", pr)
	}
}

func TestPerfilYAprobar(t *testing.T) {
	root := t.TempDir()
	t.Setenv("ORQ_STATE", t.TempDir())
	cfg := config.Defecto()
	if _, err := LeerPerfil(root); !errors.Is(err, ErrSinPerfil) || !strings.Contains(err.Error(), EjemploPerfil) {
		t.Fatalf("sin perfil: %v", err)
	}
	escribir := func(ruta, s string) {
		t.Helper()
		if err := os.MkdirAll(filepath.Dir(ruta), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(ruta, []byte(s), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	for _, malo := range []string{`{"prioridad":["calidad","calidad"]}`, `{"prioridad":["barato"]}`, `{"prioridad":[]}`, `{"prioridad":["coste"],"etapa":"luna"}`, `{"prioridad":["coste"],"otra":1}`} {
		escribir(RutaPerfil(root), malo)
		if _, err := LeerPerfil(root); err == nil {
			t.Fatalf("aceptó %s", malo)
		}
	}
	escribir(RutaPerfil(root), EjemploPerfil)
	p, err := LeerPerfil(root)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = Aprobar(root, "x", cfg, time.Now()); err == nil {
		t.Fatal("aprobó sin propuesta")
	}
	h, err := GuardarPropuesta(root, Proponer(las3(), tabla(), p))
	if err != nil || len(h) != 64 {
		t.Fatal(err)
	}
	if _, ok, _ := Leer(root, cfg); ok {
		t.Fatal("una propuesta sin aprobar ya es el equipo")
	}
	// Cambiar la propuesta después de verla: su huella ya no es la aprobada.
	raw, _ := os.ReadFile(RutaPropuesta(root))
	escribir(RutaPropuesta(root), strings.Replace(string(raw), `"proveedor": "grok"`, `"proveedor": "codex"`, 1))
	if _, err = Aprobar(root, h, cfg, time.Now()); err == nil || !strings.Contains(err.Error(), "la propuesta cambió") {
		t.Fatalf("aprobó una propuesta cambiada: %v", err)
	}
	escribir(RutaPropuesta(root), string(raw))
	escribir(RutaPerfil(root), `{"prioridad":["coste"]}`)
	if _, err = Aprobar(root, h, cfg, time.Now()); err == nil || !strings.Contains(err.Error(), "perfil cambió") {
		t.Fatalf("aprobó con otro perfil: %v", err)
	}
	escribir(RutaPerfil(root), EjemploPerfil)
	if _, err = Aprobar(root, h, cfg, time.Now()); err != nil {
		t.Fatal(err)
	}
	eq, ok, err := Leer(root, cfg)
	if err != nil || !ok || eq.Papeles["revisor"].Proveedor != "codex" || eq.Aprobado == nil || eq.Huella != h {
		t.Fatalf("%v %v %+v", err, ok, eq)
	}
	if _, err = os.Stat(RutaPropuesta(root)); !os.IsNotExist(err) {
		t.Fatal("la propuesta sigue pendiente")
	}
	reg, err := os.Stat(rutaRegistro(root))
	if err != nil || reg.Mode().Perm() != 0o600 || !strings.HasPrefix(rutaRegistro(root), os.Getenv("ORQ_STATE")) {
		t.Fatalf("registro %v %v", err, reg)
	}
	// Editar el equipo aprobado, o inventarlo con su fecha, no sirve.
	aprobado, _ := os.ReadFile(RutaEquipo(root))
	escribir(RutaEquipo(root), strings.Replace(string(aprobado), `"proveedor": "grok"`, `"proveedor": "claude"`, 1))
	if _, _, err = Leer(root, cfg); err == nil || !strings.Contains(err.Error(), "cambió después de aprobarse") {
		t.Fatalf("aceptó un equipo editado: %v", err)
	}
	otro := t.TempDir()
	escribir(RutaEquipo(otro), strings.Replace(string(aprobado), `{`, `{"aprobado":"2026-12-26T00:00:00Z",`, 1))
	if _, _, err = Leer(otro, cfg); err == nil || !strings.Contains(err.Error(), "aprobación registrada") {
		t.Fatalf("aceptó un equipo inventado: %v", err)
	}
}

// Un solo validador para aprobar y leer.
func TestValidar(t *testing.T) {
	cfg := config.Defecto()
	bueno := func() Propuesta { return Proponer(las3(), tabla(), miguel) }
	if err := Validar(bueno(), cfg); err != nil {
		t.Fatal(err)
	}
	for nombre, cambiar := range map[string]func(*Propuesta){
		"sin revisor":           func(p *Propuesta) { delete(p.Papeles, "revisor") },
		"sin papeles":           func(p *Propuesta) { p.Papeles = map[string]Eleccion{} },
		"proveedor desconocido": func(p *Propuesta) { e := p.Papeles["constructor"]; e.Proveedor = "sh"; p.Papeles["constructor"] = e },
		"modelo fuera de tabla": func(p *Propuesta) { e := p.Papeles["revisor"]; e.Modelo = "otro"; p.Papeles["revisor"] = e },
		"respaldo desconocido": func(p *Propuesta) {
			e := p.Papeles["revisor"]
			e.Respaldo = &Miembro{Proveedor: "sh"}
			p.Papeles["revisor"] = e
		},
		"respaldo del constructor": func(p *Propuesta) {
			e := p.Papeles["revisor"]
			e.Respaldo = &Miembro{Proveedor: "claude", Modelo: tabla().Proveedores["claude"].Papeles["revisor"].Modelo}
			p.Papeles["revisor"] = e
		},
		"revisor del constructor": func(p *Propuesta) {
			p.Papeles["revisor"] = Eleccion{Miembro: Miembro{Proveedor: "claude", Modelo: tabla().Proveedores["claude"].Papeles["revisor"].Modelo}}
		},
		"papel inventado": func(p *Propuesta) { p.Papeles["jefe"] = p.Papeles["revisor"] },
	} {
		p := bueno()
		cambiar(&p)
		if err := Validar(p, cfg); err == nil {
			t.Errorf("%s: aceptado", nombre)
		}
	}
	// La excepción explícita deja revisar al mismo proveedor.
	cfg.Encargo.RevisorMismoProveedor = true
	p := Proponer([]cuentas.Cuenta{viva("claude")}, tabla(), miguel)
	if err := Validar(p, cfg); err != nil {
		t.Fatalf("con la excepción: %v", err)
	}
}
