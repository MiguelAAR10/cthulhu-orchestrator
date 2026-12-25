package app

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"

	"orq/internal/diario"
	"orq/internal/proyectos"
)

// Pruebas de lo que se unió: cada una cruza dos piezas que nacieron en ramas distintas.

// La prioridad ordena lo aprobado: no adelanta a una dependencia, y no se pierde al renovar.
func TestUnionPrioridadNoSaltaLaDependencia(t *testing.T) {
	s, otra := encargoPrueba(t, "feliz")
	p, err := planPrueba(t, s, tarjetaPrueba("uno", "Ver qué pasó", ""), tarjetaPrueba("dos", "Avisar a quien toca", `,"depende_de":["uno"]`))
	if err != nil {
		t.Fatal(err)
	}
	uno, dos := p.Tarjetas[0].ID, p.Tarjetas[1].ID
	if err = s.CambiarPrioridad(dos, "alta"); err != nil {
		t.Fatal(err)
	}
	if err = aprobarID(s, dos); err == nil || !strings.Contains(err.Error(), "espera a que se integre "+uno) {
		t.Fatalf("la prioridad saltó la dependencia: %v", err)
	}
	if cola, err := s.Cola(); err != nil || len(cola.Esperan)+len(cola.EnMarcha) != 0 {
		t.Fatalf("entró en la cola sin el sí: %v %+v", err, cola)
	}
	if err = aprobarID(s, uno); err != nil {
		t.Fatal(err)
	}
	if err = s.Ejecutar(uno); err != nil {
		t.Fatal(err)
	}
	// Se integra de verdad: un merge que descarta el cambio ya no cuenta como integrado. Lo citado
	// cambió, así que la renovación trae la tarjeta revisada.
	gitPrueba(t, s.root, "merge", "-q", "--ff-only", "encargo/"+uno)
	archivo := filepath.Join(t.TempDir(), "dos.json")
	if err = os.WriteFile(archivo, []byte(strings.Replace(tarjetaPrueba("dos", "Avisar a quien toca", ""), `"clave":"dos","motivo":"Va aquí por dos",`, "", 1)), 0600); err != nil {
		t.Fatal(err)
	}
	nueva, err := s.Renovar(dos, archivo)
	if err != nil {
		t.Fatal(err)
	}
	aprobarPrueba(t, s, otra)
	aprobarPrueba(t, s, nueva)
	if v := verCola(t, s, nueva.ID); v.Prioridad != "alta" || v.Puesto != 1 {
		t.Fatalf("renovar perdió la prioridad que puso el responsable: %q, puesto %d", v.Prioridad, v.Puesto)
	}
	if v := verCola(t, s, otra.ID); v.Puesto != 2 {
		t.Fatalf("puesto %d", v.Puesto)
	}
}

// Renuevan mientras el responsable lee la tarjeta vieja: su sí ya no vale.
func TestUnionRenovarDuranteLaPregunta(t *testing.T) {
	s, e := encargoPrueba(t, "")
	var nueva EstadoEncargo
	err := s.Aprobar(e.ID, func(EstadoEncargo) (err error) {
		nueva, err = s.Renovar(e.ID, "")
		return err
	})
	if err == nil {
		t.Fatal("aprobó la tarjeta sustituida")
	}
	if v, err := s.leer(e.ID); err != nil || v.Resultado != "cancelado" || v.Aprobacion != nil {
		t.Fatalf("%v %+v", err, v)
	}
	if v, err := s.leer(nueva.ID); err != nil || v.Resultado != "propuesto" || v.Aprobacion != nil {
		t.Fatalf("la nueva heredó un sí: %v %+v", err, v)
	}
	trazaEncargo(t, "")
}

// La renovación se corta con la nueva ya guardada y la vieja sin cancelar: sigue sin valer el sí.
func TestUnionRenovarCortadaDuranteLaPregunta(t *testing.T) {
	s, e := encargoPrueba(t, "")
	ruta := diario.Ruta(s.dir(e.ID))
	antes, err := os.ReadFile(ruta)
	if err != nil {
		t.Fatal(err)
	}
	err = s.Aprobar(e.ID, func(EstadoEncargo) error {
		_, err := s.Renovar(e.ID, "")
		return errors.Join(err, os.WriteFile(ruta, antes, 0600))
	})
	if err == nil || !strings.Contains(err.Error(), "la sustituye") {
		t.Fatalf("aprobó la vieja con la nueva ya propuesta: %v", err)
	}
	trazaEncargo(t, "")
}

// A la vez de verdad: gana el sí o gana la renovada, nunca las dos ni ninguna.
func TestUnionRenovarYAprobarALaVez(t *testing.T) {
	s, e := encargoPrueba(t, "")
	for i := range 12 {
		var grupo sync.WaitGroup
		var nueva EstadoEncargo
		var errSi, errRenovar error
		salida := make(chan struct{})
		grupo.Go(func() { <-salida; errSi = aprobarID(s, e.ID) })
		grupo.Go(func() { <-salida; nueva, errRenovar = s.Renovar(e.ID, "") })
		close(salida)
		grupo.Wait()
		if (errSi == nil) == (errRenovar == nil) {
			t.Fatalf("vuelta %d: sí %v, renovar %v", i, errSi, errRenovar)
		}
		v, err := s.leer(e.ID)
		if err != nil || (v.Aprobacion != nil) != (errSi == nil) {
			t.Fatalf("vuelta %d: el diario no coincide con el sí: %v %+v", i, err, v)
		}
		if errSi == nil { // para la siguiente vuelta hace falta una sin aprobar
			if err = s.Cancelar(e.ID, "x"); err != nil {
				t.Fatal(err)
			}
			if nueva, err = s.Renovar(e.ID, ""); err != nil {
				t.Fatal(err)
			}
		}
		e = nueva
	}
}

func TestUnionDescartar(t *testing.T) {
	s, e := entregadaPrueba(t)
	abierta, err := s.Proponer("entrada.json")
	if err != nil {
		t.Fatal(err)
	}
	if s.Descartar(abierta.ID, "no la quiero", true) == nil {
		t.Fatal("descartó algo sin entregar")
	}
	if s.Descartar(e.ID, "", true) == nil {
		t.Fatal("descartó sin motivo")
	}
	if err = s.Descartar(e.ID, "ya no hace falta", true); err != nil {
		t.Fatal(err)
	}
	v, err := s.Ver(e.ID)
	if err != nil || v.Resultado != descartado || v.Motivo != "ya no hace falta" || v.Commit != e.Commit {
		t.Fatalf("%v %+v", err, v)
	}
	if !existe(e.Carpeta) || !ramaExiste(s, e.Rama) {
		t.Fatal("descartar borró trabajo")
	}
	if studioDe(t, s, e.ID).Responsable != "Nadie" {
		t.Fatal("Studio la sigue poniendo en manos de alguien")
	}
	if l, tipos := borrables(t, s); len(tipos) != 0 || !strings.Contains(l.texto(), "no está integrado") {
		t.Fatalf("limpiar ofrece borrar trabajo descartado sin integrar: %v %s", tipos, l.texto())
	}
	if s.Descartar(e.ID, "otra vez", true) == nil || s.Continuar(e.ID) == nil {
		t.Fatal("lo descartado se volvió a mover")
	}
}

func TestUnionNoDescartaLoIntegrado(t *testing.T) {
	s, e := integradaPrueba(t)
	if err := s.Descartar(e.ID, "ya no", true); err == nil || !strings.Contains(err.Error(), "integrada") {
		t.Fatalf("%v", err)
	}
	if v, err := s.leer(e.ID); err != nil || v.Resultado != "entregado" {
		t.Fatalf("%v %+v", err, v)
	}
}

// Un encargo aprobado solo corre en la carpeta de su proyecto, y mientras siga dado de alta.
func TestUnionMisionDeOtroProyecto(t *testing.T) {
	s, _ := encargoPrueba(t, "feliz")
	propio, err := proyectos.Alta(s.root, "Uno", "Probar")
	if err != nil {
		t.Fatal(err)
	}
	e, err := s.Proponer("entrada.json")
	if err != nil {
		t.Fatal(err)
	}
	aprobarPrueba(t, s, e)

	ajeno := filepath.Join(t.TempDir(), "ajeno")
	gitPrueba(t, s.root, "clone", "-q", s.root, ajeno)
	if ajeno, err = proyectos.Raiz(ajeno); err != nil {
		t.Fatal(err)
	}
	if _, err = proyectos.Alta(ajeno, "Dos", "Probar"); err != nil {
		t.Fatal(err)
	}
	otro := s
	otro.root = ajeno
	if err = os.CopyFS(otro.dir(e.ID), os.DirFS(s.dir(e.ID))); err != nil {
		t.Fatal(err)
	}
	if err = otro.Ejecutar(e.ID); err == nil || !strings.Contains(err.Error(), "no pertenece a este proyecto") {
		t.Fatalf("no rechazó la misión de otro proyecto: %v", err)
	}
	if v, err := s.leer(e.ID); err != nil || v.definitivo {
		t.Fatalf("la copia ajena tocó la original: %v %+v", err, v)
	}
	if _, err = proyectos.Baja(propio.ID); err != nil {
		t.Fatal(err)
	}
	if err = s.Ejecutar(e.ID); err == nil || !strings.Contains(err.Error(), "dado de alta") {
		t.Fatalf("siguió tras la baja: %v", err)
	}
	trazaEncargo(t, "lanzar")
}

// Limpiar lo integrado no toca lo que espera en la cola, ni le hace perder su puesto.
func TestUnionLimpiarConAlgoEnCola(t *testing.T) {
	s, hecha := integradaPrueba(t)
	espera := otroEncargo(t, s, "dato", "alta")
	antes := verCola(t, s, espera.ID)
	if antes.Puesto != 1 {
		t.Fatalf("no está en la cola: %+v", antes)
	}
	l, tipos := borrables(t, s)
	if strings.Join(tipos, " ") != "carpeta rama" {
		t.Fatalf("candidatos %v", tipos)
	}
	for _, v := range l.Borrables() {
		if v.Mision != hecha.ID {
			t.Fatalf("ofrece borrar lo que espera: %+v", v)
		}
	}
	if _, err := s.LimpiarAplicar(l.Huella, si); err != nil {
		t.Fatal(err)
	}
	luego := verCola(t, s, espera.ID)
	if luego.Puesto != 1 || luego.Prioridad != "alta" || luego.definitivo || existe(hecha.Carpeta) {
		t.Fatalf("%+v", luego)
	}
	e, _ := s.leer(espera.ID)
	if dentro, err := s.entrar(&e); err != nil || !dentro {
		t.Fatalf("ya no puede empezar: %v %v", dentro, err)
	}
}
