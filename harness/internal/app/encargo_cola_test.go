package app

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
	"time"

	"orq/internal/diario"
	"orq/internal/gitx"
	"orq/internal/sysinfo"
)

func TestColaReparte(t *testing.T) {
	ahora := time.Now()
	en := func(id, prioridad string, espera time.Duration, toca ...string) EstadoEncargo {
		e := EstadoEncargo{ID: id, Prioridad: prioridad, espera: ahora.Add(-espera)}
		e.Propuesta.Toca, e.Propuesta.Config.EsperaS = toca, 3600
		return e
	}
	dentro := func(id string, toca ...string) EstadoEncargo {
		e := en(id, "normal", 0, toca...)
		e.turno, e.espera = true, time.Time{}
		return e
	}
	roto := EstadoEncargo{ID: "roto", ilegible: true, turno: true}
	for nombre, c := range map[string]struct {
		todos []EstadoEncargo
		pasan string // los que entrarían, por puesto
		orden string
		dice  map[string]string
	}{
		"prioridad y luego antigüedad": {[]EstadoEncargo{en("a", "baja", 30*time.Minute, "a"), en("b", "normal", 2*time.Minute, "b"), en("c", "normal", 5*time.Minute, "c"), en("d", "alta", 0, "d")},
			"d c", "d c b a", map[string]string{"b": "caben 2 a la vez"}},
		"lo que espera mucho entra antes que una alta": {[]EstadoEncargo{en("a", "baja", 2*time.Hour, "a"), en("d", "alta", 0, "d"), en("f", "alta", 0, "f")}, "a d", "a d f", nil},
		"mismo sitio no a la vez": {[]EstadoEncargo{dentro("x", "src/pagos"), en("a", "alta", 0, "src"), en("b", "baja", 0, "src2")}, "b", "a b",
			map[string]string{"a": "cambia src, igual que"}},
		"no se cuela quien choca con el que va delante": {[]EstadoEncargo{dentro("x", "uno"), en("a", "normal", time.Minute, "uno", "dos"), en("b", "normal", 0, "dos/x")}, "", "a b",
			map[string]string{"b": "va delante en la cola"}},
		"uno ilegible que trabaja frena, y se dice": {[]EstadoEncargo{roto, en("a", "alta", 0, "a")}, "", "a", map[string]string{"a": "no se puede leer"}},
	} {
		t.Run(nombre, func(t *testing.T) {
			got := repartir(c.todos, 2, ahora)
			puestos, pasan := make([]string, len(got)), []string{}
			for id, v := range got {
				puestos[v.puesto-1] = id
			}
			for _, id := range puestos {
				if got[id].motivo == "" {
					pasan = append(pasan, id)
				}
			}
			if strings.Join(puestos, " ") != c.orden || strings.Join(pasan, " ") != c.pasan {
				t.Fatalf("%+v", got)
			}
			for id, dice := range c.dice {
				if !strings.Contains(got[id].motivo, dice) {
					t.Fatalf("%s: %q", id, got[id].motivo)
				}
			}
		})
	}
}

// otroEncargo propone y aprueba uno más en el mismo proyecto.
func otroEncargo(t *testing.T, s Encargos, toca, prioridad string) EstadoEncargo {
	t.Helper()
	raw, err := os.ReadFile("entrada.json")
	if err != nil {
		t.Fatal(err)
	}
	texto := strings.Replace(string(raw), `["dato"]`, `["`+toca+`"]`, 1)
	if err = os.WriteFile("otra.json", []byte(strings.Replace(texto, "{", `{"prioridad":"`+prioridad+`",`, 1)), 0600); err != nil {
		t.Fatal(err)
	}
	e, err := s.Proponer("otra.json")
	if err != nil {
		t.Fatal(err)
	}
	aprobarPrueba(t, s, e)
	return e
}

func verCola(t *testing.T, s Encargos, id string) EstadoEncargo {
	t.Helper()
	e, err := s.Ver(id)
	if err != nil {
		t.Fatal(err)
	}
	return e
}

// Muchos motores piden el mismo hueco a la vez: entra uno.
func TestColaUnSoloHueco(t *testing.T) {
	s, primero := encargoPrueba(t, "")
	aprobarPrueba(t, s, primero)
	ids := []string{primero.ID, otroEncargo(t, s, "b", "").ID, otroEncargo(t, s, "c", "").ID, otroEncargo(t, s, "d", "").ID}
	if err := os.WriteFile(filepath.Join(s.root, ".orq", "config.json"), []byte(`{"recursos":{"ram_por_agente_gb":1,"reserva_ram_gb":0,"cpu_por_agente":1,"reserva_cpus":0,"carga_max":1},"encargo":{"a_la_vez":1,"revisor_mismo_proveedor":true}}`), 0600); err != nil {
		t.Fatal(err)
	}
	type fin struct {
		dentro bool
		err    error
	}
	c := make(chan fin)
	for range 3 {
		for _, id := range ids {
			go func() {
				e, err := s.leer(id)
				dentro := false
				if err == nil {
					dentro, err = s.entrar(&e)
				}
				c <- fin{dentro, err}
			}()
		}
	}
	for range 3 * len(ids) {
		if f := <-c; f.err != nil {
			t.Error(f.err)
		}
	}
	cola, err := s.Cola()
	if err != nil || len(cola.EnMarcha) != 1 || cola.EnMarcha[0].ID != primero.ID || len(cola.Esperan) != 3 {
		t.Fatalf("%v %+v", err, cola)
	}
}

func TestColaPrioridadYCancelar(t *testing.T) {
	s, a := encargoPrueba(t, "")
	aprobarPrueba(t, s, a)
	b, c := otroEncargo(t, s, "dato", "baja"), otroEncargo(t, s, "dato/x", "")
	e, _ := s.leer(a.ID)
	if dentro, err := s.entrar(&e); !dentro || err != nil {
		t.Fatal(dentro, err)
	}
	if err := e.anotar(diario.Evento{Paso: "inicio"}); err != nil {
		t.Fatal(err)
	}
	// Cambiar la prioridad de lo que ya corre no estorba a su motor.
	if err := s.CambiarPrioridad(a.ID, "baja"); err != nil {
		t.Fatal(err)
	}
	if err := e.anotar(diario.Evento{Paso: "fin", Resultado: "ok"}); err != nil {
		t.Fatalf("la prioridad tiró al motor: %v", err)
	}
	if v := verCola(t, s, b.ID); v.Puesto != 2 || v.Resultado != enCola || !strings.Contains(v.Motivo, a.ID) {
		t.Fatalf("%d %s %s", v.Puesto, v.Resultado, v.Motivo)
	}
	if s.CambiarPrioridad(b.ID, "urgente") == nil {
		t.Fatal("aceptó una prioridad inventada")
	}
	if err := s.CambiarPrioridad(b.ID, "alta"); err != nil {
		t.Fatal(err)
	}
	if v := verCola(t, s, b.ID); v.Puesto != 1 || v.Prioridad != "alta" {
		t.Fatalf("%d %s", v.Puesto, v.Prioridad)
	}
	// Cancelado mientras espera: su motor se va sin construir y deja el puesto.
	if err := s.Cancelar(b.ID, "ya no"); err != nil {
		t.Fatal(err)
	}
	if err := s.Ejecutar(b.ID); err == nil {
		t.Fatal("ejecutó lo cancelado")
	}
	if v := verCola(t, s, c.ID); v.Puesto != 1 {
		t.Fatal(v.Puesto)
	}
	if v := verCola(t, s, b.ID); v.Resultado != "cancelado" || v.Motivo != "ya no" || v.Puesto != 0 {
		t.Fatalf("%+v", v)
	}
	trazaEncargo(t, "lanzar lanzar lanzar")
}

// Reinicio a media cola: uno a medias y otro esperando, ninguno con motor.
func TestColaTrasReiniciar(t *testing.T) {
	s, a := encargoPrueba(t, "")
	aprobarPrueba(t, s, a)
	b := otroEncargo(t, s, "dato", "alta")
	e, _ := s.leer(a.ID)
	if err := e.anotar(diario.Evento{Paso: "entrar"}); err != nil {
		t.Fatal(err)
	}
	if err := s.paso(&e); err != nil {
		t.Fatal(err)
	}
	if err := e.anotar(diario.Evento{Paso: "inicio"}); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(e.Carpeta, "dato"), []byte("a medias\n"), 0600); err != nil {
		t.Fatal(err)
	}
	// Con un motor vivo, por lento que vaya, no se relanza nada.
	motor, err := e.candado(1)
	if err != nil {
		t.Fatal(err)
	}
	if ids, err := s.Reanudar(a.ID); err != nil || len(ids) != 0 {
		t.Fatalf("dio por muerto a uno vivo: %v %v", ids, err)
	}
	if v := verCola(t, s, a.ID); v.Resultado != "en_curso" {
		t.Fatal(v.Resultado)
	}
	motor.Close()
	time.Sleep(5 * time.Millisecond)
	if v := verCola(t, s, a.ID); !v.SeRetoma {
		t.Fatalf("%+v", v)
	}
	if ids, err := s.Reanudar(); err != nil || len(ids) != 2 {
		t.Fatalf("%v %v", ids, err)
	}
	b, _ = s.leer(b.ID)
	if dentro, err := s.entrar(&b); dentro || err != nil {
		t.Fatalf("la alta se coló sobre uno a medias que toca lo mismo: %v", err)
	}
	if err := s.Ejecutar(a.ID); err != nil {
		t.Fatal(err)
	}
	fin := verCola(t, s, a.ID)
	n, _ := gitx.Principal(context.Background(), s.root, "rev-list", "--count", fin.Propuesta.Base+".."+fin.Commit)
	if fin.Resultado != "entregado" || n != "1" || len(fin.Apartado) != 1 || !strings.Contains(strings.Join(fin.Duraciones, " "), "construir (interrumpido)") {
		t.Fatalf("%s commits %s %+v %v", fin.Resultado, n, fin.Apartado, fin.Duraciones)
	}
	if err := s.Ejecutar(b.ID); err != nil {
		t.Fatal(err)
	}
	trazaEncargo(t, "lanzar lanzar lanzar lanzar construir comprobar revisar construir comprobar revisar")
	if ids, err := s.Reanudar(); err != nil || len(ids) != 0 {
		t.Fatalf("relanzó lo terminado: %v %v", ids, err)
	}
}

// Matan al agente: se repite la etapa desde el último commit. Si pasa siempre, se para y lo dice.
func TestAgenteMuerto(t *testing.T) {
	s, e := encargoPrueba(t, "muere1")
	aprobarPrueba(t, s, e)
	if err := s.Ejecutar(e.ID); err != nil {
		t.Fatal(err)
	}
	fin := verCola(t, s, e.ID)
	n, _ := gitx.Principal(context.Background(), s.root, "rev-list", "--count", fin.Propuesta.Base+".."+fin.Commit)
	if fin.Resultado != "entregado" || n != "1" || len(fin.Apartado) != 1 {
		t.Fatalf("%s commits %s %v", fin.Resultado, n, fin.Apartado)
	}
	trazaEncargo(t, "lanzar construir construir comprobar revisar")

	t.Setenv("MODO", "muere")
	otro := otroEncargo(t, s, "dato", "")
	if err := s.Ejecutar(otro.ID); err == nil {
		t.Fatal("siguió para siempre")
	}
	fin = verCola(t, s, otro.ID)
	if fin.Resultado != "bloqueado" || fin.turno || fin.definitivo || !strings.Contains(fin.Motivo, "3 veces seguidas") {
		t.Fatalf("%+v", fin)
	}
	t.Setenv("MODO", "")
	if err := s.Continuar(otro.ID); err != nil {
		t.Fatal(err)
	}
	if err := s.Ejecutar(otro.ID); err != nil {
		t.Fatal(err)
	}
}

// Al apagar la VM la comprobación puede caer antes que su motor. Eso no es un fallo del código.
func TestComprobacionMuertaNoPideReparar(t *testing.T) {
	s, e := encargoPrueba(t, "apagan")
	aprobarPrueba(t, s, e)
	if err := s.Ejecutar(e.ID); err != nil {
		t.Fatal(err)
	}
	trazaEncargo(t, "lanzar construir comprobar comprobar revisar")
}

// El motor muere una y otra vez en la misma etapa: el tercero no repite, para.
func TestMotorMuertoConLimite(t *testing.T) {
	s, e := encargoPrueba(t, "")
	aprobarPrueba(t, s, e)
	e, _ = s.leer(e.ID)
	if err := e.anotar(diario.Evento{Paso: "entrar"}); err != nil {
		t.Fatal(err)
	}
	for i := 1; ; i++ {
		if err := e.anotar(diario.Evento{Paso: "inicio"}); err != nil {
			t.Fatal(err)
		}
		if err := s.recuperar(&e); err != nil {
			if i != maxCaidas || e.Resultado != "bloqueado" || e.turno {
				t.Fatalf("intento %d: %v %+v", i, err, e)
			}
			return
		}
		if i == maxCaidas {
			t.Fatal("sin límite")
		}
	}
}

// Si el trabajo a medias no se puede explicar, no se repite nada: se para y se dice.
func TestMotorMuertoConDudaPara(t *testing.T) {
	s, e := encargoPrueba(t, "")
	aprobarPrueba(t, s, e)
	e, _ = s.leer(e.ID)
	if err := e.anotar(diario.Evento{Paso: "entrar"}); err != nil {
		t.Fatal(err)
	}
	if err := s.paso(&e); err != nil {
		t.Fatal(err)
	}
	if err := e.anotar(diario.Evento{Paso: "inicio"}); err != nil {
		t.Fatal(err)
	}
	if _, err := gitx.Principal(context.Background(), e.Carpeta, "switch", "-qc", "otra"); err != nil {
		t.Fatal(err)
	}
	if err := s.Ejecutar(e.ID); err == nil {
		t.Fatal("siguió sin saber qué había pasado")
	}
	if v := verCola(t, s, e.ID); v.Resultado != "bloqueado" || !strings.Contains(v.Motivo, "cambió la rama") {
		t.Fatalf("%s %s", v.Resultado, v.Motivo)
	}
	trazaEncargo(t, "lanzar")
}

// Apagar la máquina no es un fallo del encargo: la etapa queda abierta y sigue después.
func TestApagadoOrdenado(t *testing.T) {
	s, e := encargoPrueba(t, "apagon")
	aprobarPrueba(t, s, e)
	if err := s.Ejecutar(e.ID); err == nil {
		t.Fatal("no se enteró del apagado")
	}
	if v := verCola(t, s, e.ID); !v.SeRetoma || !v.turno {
		t.Fatalf("%s %s", v.Resultado, v.Motivo)
	}
	if err := s.Ejecutar(e.ID); err != nil {
		t.Fatal(err)
	}
	if v := verCola(t, s, e.ID); v.Resultado != "entregado" {
		t.Fatalf("%+v", v)
	}
	trazaEncargo(t, "lanzar construir construir comprobar revisar")
}

// Un orquestador que no avanza se releva pocas veces, y al final suelta el sitio.
func TestMisionOrquestadorCaeSiempre(t *testing.T) {
	s, id := misionPrueba(t, "", "mision")
	e, _ := s.leer(id)
	aprobarPrueba(t, s, e)
	if err := s.Dirigir(id); err == nil {
		t.Fatal("dio por buena una misión sin cerrar")
	}
	v := verCola(t, s, id)
	if v.Resultado != "bloqueado" || v.turno || v.relevos != maxCaidas || !strings.Contains(v.Motivo, "3 orquestadores seguidos") {
		t.Fatalf("%+v", v)
	}
	if err := s.Continuar(id); err != nil {
		t.Fatal(err)
	}
	if v, _ = s.leer(id); v.espera.IsZero() || v.relevos != 0 {
		t.Fatalf("no volvió a la cola: %+v", v)
	}
}

// El orquestador sobrevive a su motor: el nuevo motor lo deja acabar en vez de abrir otro.
func TestMisionAdoptaAlHuerfano(t *testing.T) {
	s, id := misionLista(t, "")
	e, _ := s.leer(id)
	vivo := exec.Command("sleep", "30")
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
	if err = diario.Anotar(s.journal(), diario.Evento{Tipo: "lanzamiento", Paso: "inicio", Op: "viejo", Intento: 1,
		Datos: map[string]any{"encargo": e.Huella, "role": rolOrquestador, "worktree": e.Carpeta, "pid": quien.PID, "starttime": quien.Starttime}}); err != nil {
		t.Fatal(err)
	}
	fin := make(chan error, 1)
	go func() { fin <- s.Dirigir(id) }()
	select {
	case err = <-fin:
		t.Fatalf("no esperó al que seguía vivo: %v", err)
	case <-time.After(400 * time.Millisecond):
	}
	if !sysinfo.Vivo(quien) {
		t.Fatal("mató al orquestador que seguía trabajando")
	}
	if err = s.Cancelar(id, "fin de la prueba"); err != nil {
		t.Fatal(err)
	}
	if err = <-fin; err == nil || !strings.Contains(err.Error(), "cancelado") {
		t.Fatal(err)
	}
}
