package app

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"syscall"
	"testing"
	"time"

	"orq/internal/diario"
	"orq/internal/gitx"
	"orq/internal/sysinfo"
)

func misionPrueba(t *testing.T, modo, ruta string) (Encargos, string) {
	t.Helper()
	s, viejo := encargoPrueba(t, modo)
	raw, err := os.ReadFile("entrada.json")
	if err != nil {
		t.Fatal(err)
	}
	if err = os.WriteFile("mision.json", []byte(strings.Replace(string(raw), "{", `{"ruta":"`+ruta+`","reglas":["dato nunca queda vacío"],`, 1)), 0600); err != nil {
		t.Fatal(err)
	}
	e, err := s.Proponer("mision.json")
	if err != nil {
		t.Fatal(err)
	}
	if err = s.Cancelar(viejo.ID, "no hace falta"); err != nil {
		t.Fatal(err)
	}
	return s, e.ID
}

// misionLista la aprueba y prepara su carpeta, como hace el motor antes de abrir al orquestador.
func misionLista(t *testing.T, modo string) (Encargos, string) {
	t.Helper()
	s, id := misionPrueba(t, modo, "mision")
	if err := s.LanzarPaso(id, "construir", "x", "", 1); err == nil || !strings.Contains(err.Error(), "falta el sí") {
		t.Fatalf("construyó sin aprobación: %v", err)
	}
	e, _ := s.leer(id)
	aprobarPrueba(t, s, e)
	if err := s.Ejecutar(id); err != nil {
		t.Fatal(err)
	}
	return s, id
}

func pasoMision(t *testing.T, s Encargos, id, paso string) RelevoMision {
	t.Helper()
	r, err := s.Relevo(id)
	if err != nil {
		t.Fatal(err)
	}
	if err = s.LanzarPaso(id, paso, "toca "+paso, "", r.Revision); err != nil {
		t.Fatalf("%s: %v", paso, err)
	}
	fallo := s.Ejecutar(id)
	if r, err = s.Relevo(id); err != nil {
		t.Fatal(err)
	}
	if fallo != nil || r.Motivo != "" {
		t.Logf("%s: %v · %s", paso, fallo, r.Motivo)
	}
	return r
}

func TestMisionGoPoneLosLimites(t *testing.T) {
	s, id := misionLista(t, "")
	r, _ := s.Relevo(id)
	for _, paso := range []string{"entregar", "revisar", "comprobar", "preparar", ""} {
		if err := s.LanzarPaso(id, paso, "prisa", "", r.Revision); err == nil {
			t.Fatalf("aceptó %q sin construir", paso)
		}
	}
	vieja := r.Revision
	if err := s.LanzarPaso(id, "construir", "empezar", "", vieja); err != nil {
		t.Fatal(err)
	}
	if err := s.LanzarPaso(id, "construir", "empezar", "", vieja); err == nil {
		t.Fatal("la misma orden lanzó dos veces")
	}
	if err := s.Ejecutar(id); err != nil {
		t.Fatal(err)
	}
	if err := s.LanzarPaso(id, "comprobar", "seguir", "", vieja); err == nil || !strings.Contains(err.Error(), "revisión actual") {
		t.Fatalf("decidió sobre un estado viejo: %v", err)
	}
	r, _ = s.Relevo(id)
	for _, paso := range []string{"entregar", "revisar"} {
		if err := s.LanzarPaso(id, paso, "prisa", "", r.Revision); err == nil {
			t.Fatalf("aceptó %q sin comprobar", paso)
		}
	}
	pasoMision(t, s, id, "comprobar")
	pasoMision(t, s, id, "revisar")
	if r = pasoMision(t, s, id, "entregar"); r.Estado != "entregado" || r.Informe == "" || len(r.Decisiones) != 4 {
		t.Fatalf("%+v", r)
	}
	trazaEncargo(t, "lanzar lanzar construir lanzar comprobar lanzar revisar lanzar")
}

func TestMisionParaTrasDosFallos(t *testing.T) {
	s, id := misionLista(t, "dos")
	pasoMision(t, s, id, "construir")
	r := pasoMision(t, s, id, "comprobar")
	if r.Estado != porDecidir || !slices.Equal(r.Siguiente.Opciones, []string{"construir"}) || !strings.Contains(r.Corregir, "falló la prueba") {
		t.Fatalf("%+v", r)
	}
	pasoMision(t, s, id, "construir")
	if r = pasoMision(t, s, id, "comprobar"); r.Estado != "bloqueado" || !strings.Contains(r.Motivo, "dos fallos") {
		t.Fatalf("%+v", r)
	}
	if err := s.LanzarPaso(id, "construir", "otra vez", "", r.Revision); err == nil {
		t.Fatal("siguió tras dos fallos")
	}
}

func TestMisionFueraDeAlcanceNoSeConfirma(t *testing.T) {
	s, id := misionLista(t, "fuera")
	r := pasoMision(t, s, id, "construir")
	if r.Commit != "" || r.Estado != porDecidir || !strings.Contains(r.Motivo, "fuera de «toca»") || len(r.Apartado) != 1 {
		t.Fatalf("%+v", r)
	}
}

// El corte llega con el constructor a medias. Otra sesión retoma sin perder ni repetir nada.
func TestMisionRetomaTrasElCorte(t *testing.T) {
	for _, confirmado := range []bool{false, true} { // antes y después del commit del motor
		s, id := misionLista(t, "")
		r, _ := s.Relevo(id)
		if err := s.LanzarPaso(id, "construir", "es lo primero", "usa dos líneas", r.Revision); err != nil {
			t.Fatal(err)
		}
		e, _ := s.leer(id)
		if err := e.anotar(diario.Evento{Paso: "inicio"}); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(e.Carpeta, "dato"), []byte("a medias\n"), 0600); err != nil {
			t.Fatal(err)
		}
		hecho := ""
		if confirmado {
			var err error
			if hecho, err = e.commit(context.Background()); err != nil {
				t.Fatal(err)
			}
		}
		if r, _ = s.Relevo(id); r.Estado != "bloqueado" || !r.SeRetoma || !strings.Contains(r.Siguiente.Que, "encargo reanudar") {
			t.Fatalf("no avisa del corte: %+v", r)
		}
		r, err := s.Retomar(id)
		if err != nil {
			t.Fatal(err)
		}
		if r.Estado != porDecidir || r.Objetivo.Que != "Ejemplo" || len(r.Objetivo.Reglas) != 1 || len(r.Decisiones) != 1 || r.Decisiones[0].Motivo != "es lo primero" {
			t.Fatalf("relevo incompleto: %+v", r)
		}
		pasos := []string{"construir", "comprobar", "revisar", "entregar"}
		if confirmado { // el commit ya estaba: la etapa terminó y no se repite
			if r.Commit != hecho || len(r.Apartado) != 0 || !strings.Contains(strings.Join(r.Hecho, "\n"), hecho[:12]) {
				t.Fatalf("no recuperó el commit hecho: %+v", r)
			}
			pasos = pasos[1:]
		} else {
			if !strings.Contains(r.Motivo, "interrumpió construir") || len(r.Apartado) != 1 {
				t.Fatalf("relevo incompleto: %+v", r)
			}
			if dato, err := gitx.Principal(context.Background(), s.root, "show", r.Apartado[0]+":dato"); err != nil || dato != "a medias" {
				t.Fatalf("se perdió lo hecho: %q %v", dato, err)
			}
		}
		if otra, err := s.Retomar(id); err != nil || otra.Revision != r.Revision {
			t.Fatalf("retomar dos veces cambió algo: %v %+v", err, otra)
		}
		for _, paso := range pasos {
			r = pasoMision(t, s, id, paso)
		}
		if r.Estado != "entregado" {
			t.Fatalf("%+v", r)
		}
		n, _ := gitx.Principal(context.Background(), s.root, "rev-list", "--count", e.Propuesta.Base+".."+r.Commit)
		if n != "1" {
			t.Fatalf("commits duplicados: %s", n)
		}
	}
}

// Cancelar a mitad de un paso lo cierra: su motor ya no puede anotar ni seguir.
func TestMisionCancelar(t *testing.T) {
	s, id := misionLista(t, "")
	r, _ := s.Relevo(id)
	if err := s.LanzarPaso(id, "construir", "empezar", "", r.Revision); err != nil {
		t.Fatal(err)
	}
	motor, _ := s.leer(id)
	if err := motor.anotar(diario.Evento{Paso: "inicio"}); err != nil {
		t.Fatal(err)
	}
	if err := s.Cancelar(id, "ya no hace falta"); err != nil {
		t.Fatal(err)
	}
	if err := motor.anotar(diario.Evento{Paso: "fin", Resultado: "ok", Datos: map[string]any{"commit": strings.Repeat("a", 40)}}); err == nil {
		t.Fatal("un motor cancelado siguió escribiendo")
	}
	r, err := s.Relevo(id)
	if err != nil || r.Estado != "cancelado" || r.Motivo != "ya no hace falta" {
		t.Fatalf("%v %+v", err, r)
	}
	if s.LanzarPaso(id, "construir", "x", "", r.Revision) == nil || s.Continuar(id) == nil || s.Ejecutar(id) == nil {
		t.Fatal("siguió tras cancelar")
	}
}

func TestMisionUnSoloOrquestador(t *testing.T) {
	s, id := misionLista(t, "")
	r, _ := s.Relevo(id)
	e, _ := s.leer(id)
	f, err := os.Create(s.rutaDireccion(e))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	if err = syscall.Flock(int(f.Fd()), syscall.LOCK_EX); err != nil {
		t.Fatal(err)
	}
	if err = s.LanzarPaso(id, "construir", "me meto", "", r.Revision); err == nil || !strings.Contains(err.Error(), "ya hay un orquestador") {
		t.Fatalf("dos dirigiendo: %v", err)
	}
	if r, _ = s.Relevo(id); !r.Dirigida {
		t.Fatal("no dice que ya la dirigen")
	}
	if s.Dirigir(id) == nil || s.Continuar(id) == nil {
		t.Fatal("abrió otro orquestador")
	}
	t.Setenv("ORQ_ROL", rolSesion)
	if err = s.LanzarPaso(id, "construir", "soy yo", "", r.Revision); err != nil {
		t.Fatal(err)
	}
}

func TestArregloPequenoSinRevisor(t *testing.T) {
	s, id := misionPrueba(t, "", "arreglo")
	e, _ := s.leer(id)
	if !strings.Contains(e.Tarjeta(), "Sin revisor") || !strings.Contains(e.Tarjeta(), "dato nunca queda vacío") {
		t.Fatal(e.Tarjeta())
	}
	aprobarPrueba(t, s, e)
	if err := s.Ejecutar(id); err != nil {
		t.Fatal(err)
	}
	if fin, err := s.Ver(id); err != nil || fin.Resultado != "entregado" || fin.Veredicto != "" {
		t.Fatalf("%v %+v", err, fin)
	}
	trazaEncargo(t, "lanzar construir comprobar")
}

// Defecto 4: sin límite de la VM no hay agente, y la misión dice por qué.
func TestMisionSinScopeNoLanza(t *testing.T) {
	s, id := misionLista(t, "")
	s.sinSlice = false // el systemd-run de prueba rechaza --scope
	conSystemdUsuario(t)
	r := pasoMision(t, s, id, "construir")
	if r.Commit != "" || !strings.Contains(r.Motivo, "cthulhu.slice") {
		t.Fatalf("corrió sin límite: commit %q motivo %q", r.Commit, r.Motivo)
	}
	if raw, _ := os.ReadFile(os.Getenv("TRAZA")); strings.Contains(string(raw), "construir") {
		t.Fatal("el constructor llegó a arrancar")
	}
}

// Defecto 7: entre pasos, con el orquestador trabajando, la misión sigue en marcha para quien espera.
func TestMisionEnMarchaMientrasLaDirigen(t *testing.T) {
	s, id := misionLista(t, "")
	r, err := s.Relevo(id)
	if err != nil || r.Estado != porDecidir || r.EnMarcha() {
		t.Fatalf("sin nadie al mando no hay nada que esperar: %+v %v", r, err)
	}
	e, _ := s.leer(id)
	f, err := os.OpenFile(s.rutaDireccion(e), os.O_CREATE|os.O_RDWR, 0600)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	if err = syscall.Flock(int(f.Fd()), syscall.LOCK_EX); err != nil {
		t.Fatal(err)
	}
	if r, _ = s.Relevo(id); !r.EnMarcha() {
		t.Fatal("dejó de esperar entre dos pasos")
	}
	t.Setenv("ORQ_ROL", rolSesion) // al orquestador sí le toca decidir
	if r, _ = s.Relevo(id); r.EnMarcha() {
		t.Fatal("el orquestador se esperaría a sí mismo")
	}
}

// Defecto 9: una cancelación que cae mientras se admite un paso espera a que quede registrado, y lo detiene.
func TestMisionCancelarDuranteLaAdmision(t *testing.T) {
	s, id := misionLista(t, "")
	e, _ := s.leer(id)
	soltar, err := s.life.Bloquear() // como la admisión, ya validada
	if err != nil {
		t.Fatal(err)
	}
	fin := make(chan error, 1)
	go func() { fin <- s.Cancelar(id, "ya no") }()
	for v, _ := s.leer(id); !v.definitivo; v, _ = s.leer(id) {
		time.Sleep(5 * time.Millisecond)
	}
	select {
	case err = <-fin: // no esperó: leyó los lanzamientos antes de que se registrara este
		fin <- err
	case <-time.After(300 * time.Millisecond):
	}
	agente := exec.Command("sleep", "30")
	agente.SysProcAttr = &syscall.SysProcAttr{Setsid: true}
	if err = agente.Start(); err != nil {
		t.Fatal(err)
	}
	muerto := make(chan struct{})
	go func() { _ = agente.Wait(); close(muerto) }()
	defer agente.Process.Kill()
	quien, err := sysinfo.Identidad(agente.Process.Pid)
	if err != nil {
		t.Fatal(err)
	}
	if err = diario.Anotar(s.journal(), diario.Evento{Tipo: "lanzamiento", Paso: "inicio", Op: "tarde", Intento: 1,
		Datos: map[string]any{"encargo": e.Huella, "role": "build", "ticket": e.Rama, "worktree": e.Carpeta, "pid": quien.PID, "starttime": quien.Starttime}}); err != nil {
		t.Fatal(err)
	}
	soltar()
	<-fin
	select {
	case <-muerto:
	case <-time.After(3 * time.Second):
		t.Fatal("quedó un agente vivo de una misión cancelada")
	}
}
