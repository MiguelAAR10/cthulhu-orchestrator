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
	if _, err := LeerPerfil(root); !errors.Is(err, ErrSinPerfil) || !strings.Contains(err.Error(), EjemploPerfil) {
		t.Fatalf("sin perfil: %v", err)
	}
	escribir := func(s string) {
		t.Helper()
		if err := os.MkdirAll(filepath.Join(root, ".orq"), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(RutaPerfil(root), []byte(s), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	for _, malo := range []string{`{"prioridad":["calidad","calidad"]}`, `{"prioridad":["barato"]}`, `{"prioridad":[]}`, `{"prioridad":["coste"],"etapa":"luna"}`, `{"prioridad":["coste"],"otra":1}`} {
		escribir(malo)
		if _, err := LeerPerfil(root); err == nil {
			t.Fatalf("aceptó %s", malo)
		}
	}
	escribir(EjemploPerfil)
	p, err := LeerPerfil(root)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = Aprobar(root, time.Now()); err == nil {
		t.Fatal("aprobó sin propuesta")
	}
	if err = GuardarPropuesta(root, Proponer(las3(), tabla(), p)); err != nil {
		t.Fatal(err)
	}
	if _, ok, _ := Leer(root); ok {
		t.Fatal("una propuesta sin aprobar ya es el equipo")
	}
	escribir(`{"prioridad":["coste"]}`)
	if _, err = Aprobar(root, time.Now()); err == nil || !strings.Contains(err.Error(), "perfil cambió") {
		t.Fatalf("aprobó con otro perfil: %v", err)
	}
	escribir(EjemploPerfil)
	if _, err = Aprobar(root, time.Now()); err != nil {
		t.Fatal(err)
	}
	eq, ok, err := Leer(root)
	if err != nil || !ok || eq.Papeles["revisor"].Proveedor != "codex" || eq.Aprobado == nil {
		t.Fatalf("%v %v %+v", err, ok, eq)
	}
	if _, err = os.Stat(RutaPropuesta(root)); !os.IsNotExist(err) {
		t.Fatal("la propuesta sigue pendiente")
	}
}
