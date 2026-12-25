package app

import (
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
	"time"

	"orq/internal/diario"
	"orq/internal/orqdir"
	"orq/internal/sysinfo"
)

func pasoStudio(t *testing.T, v MisionStudio, clave string) PasoStudio {
	t.Helper()
	for _, p := range v.Pasos {
		if p.Clave == clave {
			return p
		}
	}
	t.Fatalf("sin paso %s: %+v", clave, v.Pasos)
	return PasoStudio{}
}

func agenteStudio(t *testing.T, v MisionStudio, rol string) AgenteStudio {
	t.Helper()
	for _, a := range v.Agentes {
		if a.Rol == rol {
			return a
		}
	}
	t.Fatalf("sin agente %s: %+v", rol, v.Agentes)
	return AgenteStudio{}
}

func studioDe(t *testing.T, s Encargos, id string) MisionStudio {
	t.Helper()
	v, err := s.StudioDe(id)
	if err != nil {
		t.Fatal(err)
	}
	return v
}

// Un fallo se explica, conserva su registro y no deja en verde lo que hay que repetir.
func TestStudioCuentaElRecorridoConSuFallo(t *testing.T) {
	s, id := misionPrueba(t, "una", rutaMision)
	v := studioDe(t, s, id)
	if p := pasoStudio(t, v, "aprobar"); p.Estado != EtapaEnEspera || len(v.Ordenes) == 0 || !strings.Contains(v.Ordenes[1].Texto, "encargo aprobar "+id) {
		t.Fatalf("%+v %+v", p, v.Ordenes)
	}
	e, err := s.leer(id)
	if err != nil {
		t.Fatal(err)
	}
	aprobarPrueba(t, s, e)
	if err := s.Ejecutar(id); err != nil {
		t.Fatal(err)
	}
	pasoMision(t, s, id, "construir")
	pasoMision(t, s, id, "comprobar")
	v = studioDe(t, s, id)
	ultima := v.Historia[len(v.Historia)-1]
	if ultima.Estado != EtapaFallida || ultima.Causa != "La comprobación acordada no pasó." || !strings.Contains(ultima.Tecnico, "falló la prueba") ||
		ultima.Por != "toca comprobar" || ultima.Fin.IsZero() || v.Fallos != 1 || v.Causa != ultima.Causa {
		t.Fatalf("%+v", ultima)
	}
	pasoMision(t, s, id, "construir")
	v = studioDe(t, s, id)
	if c := pasoStudio(t, v, "construir"); c.Estado != EtapaHecha || c.Veces != 2 || pasoStudio(t, v, "comprobar").Estado != EtapaPendiente {
		t.Fatalf("%+v", v.Pasos)
	}
	for _, paso := range []string{"comprobar", "revisar", "entregar"} {
		pasoMision(t, s, id, paso)
	}
	v = studioDe(t, s, id)
	for _, p := range v.Pasos {
		if p.Estado != EtapaHecha {
			t.Fatalf("%+v", v.Pasos)
		}
	}
	if v.Cierre.IsZero() || v.Trabajo <= 0 || v.Construcciones != 2 || !strings.Contains(v.Ordenes[1].Texto, "encargo/"+id) {
		t.Fatalf("%+v", v.DetalleStudio)
	}
	// Lo que nadie ha medido no se inventa.
	if v.Prioridad != Desconocido || v.Puesto != Desconocido || v.Minutos != Desconocido {
		t.Fatalf("%q %q %q", v.Prioridad, v.Puesto, v.Minutos)
	}
}

// Con el motor muerto a mitad de un paso, nadie figura trabajando ni se inventa una duración.
func TestStudioNoMuestraTrabajandoAQuienSeCorto(t *testing.T) {
	s, id := misionLista(t, "")
	r, err := s.Relevo(id)
	if err != nil {
		t.Fatal(err)
	}
	if err = s.LanzarPaso(id, "construir", "empezar", "", r.Revision); err != nil {
		t.Fatal(err)
	}
	e, err := s.leer(id)
	if err != nil {
		t.Fatal(err)
	}
	if err = e.anotar(diario.Evento{Paso: "inicio"}); err != nil {
		t.Fatal(err)
	}
	vivo, err := e.candado(1) // el motor vivo
	if err != nil {
		t.Fatal(err)
	}
	if v := studioDe(t, s, id); agenteStudio(t, v, "Constructor").Estado != AgenteTrabaja || pasoStudio(t, v, "construir").Estado != EtapaEnCurso {
		t.Fatalf("%+v", v.Agentes)
	}
	vivo.Close()
	v := studioDe(t, s, id)
	if a := agenteStudio(t, v, "Constructor"); a.Estado != AgenteDetenido || !v.TuTurno {
		t.Fatalf("%+v", a)
	}
	if h := v.Historia[len(v.Historia)-1]; h.Estado != EtapaInterrumpida || h.Duracion() != 0 || v.SinMedir != 1 {
		t.Fatalf("%+v sin medir %d", h, v.SinMedir)
	}
}

// Esperar turno no es trabajar, y se dice por qué.
func TestStudioDistingueEsperarDeTrabajar(t *testing.T) {
	s, id := misionPrueba(t, "", rutaArreglo)
	e, err := s.leer(id)
	if err != nil {
		t.Fatal(err)
	}
	aprobarPrueba(t, s, e)
	var visto MisionStudio
	medidas := 0
	s.machine = func() (sysinfo.Maquina, error) {
		m := sysinfo.Maquina{MemDisponibleGB: 32, CPUs: 16}
		if medidas++; medidas <= 3 {
			m.Carga1 = 99
		}
		if medidas == 3 {
			visto, _ = s.StudioDe(id)
		}
		return m, nil
	}
	if err := s.Ejecutar(id); err != nil {
		t.Fatal(err)
	}
	if a := agenteStudio(t, visto, "Constructor"); a.Estado != AgenteEspera || visto.Causa != "La máquina está ocupada." || !strings.Contains(visto.Tecnico, "99") {
		t.Fatalf("%+v causa %q", a, visto.Causa)
	}
	v := studioDe(t, s, id)
	if v.Espera <= 0 || len(v.Pasos) != 5 {
		t.Fatalf("espera %s, pasos %+v", v.Espera, v.Pasos)
	}
}

// Otra versión puede escribir pasos que esta no conoce, o faltar el encargo entero.
func TestStudioToleraLoQueNoConoce(t *testing.T) {
	ahora := time.Now()
	h := historia([]diario.Evento{{Paso: "proponer", TS: ahora}, {Paso: "algo-nuevo", TS: ahora}, {Paso: "aprobar", TS: ahora.Add(time.Minute)}, {Paso: "fin", TS: ahora}}, EstadoEncargo{})
	if len(h) != 1 || h[0].Estado != EtapaHecha || h[0].Duracion() != time.Minute {
		t.Fatalf("%+v", h)
	}
	h = historia([]diario.Evento{{Paso: "proponer", TS: ahora}, {Paso: "aprobar", TS: ahora}, {Paso: "entrar", TS: ahora.Add(time.Hour)}, {Paso: "inicio", De: "preparar", TS: ahora.Add(time.Hour)}}, EstadoEncargo{})
	if h[1].Espera != time.Hour {
		t.Fatalf("la espera en la cola se perdió: %+v", h[1])
	}
	// En la cola no trabaja nadie, aunque el diario diga que ya está aprobada.
	v := MisionStudio{Estado: "En construir", DetalleStudio: DetalleStudio{Puesto: "2 de 3"}}
	e := EstadoEncargo{Etapa: "construir", Resultado: "aprobado"}
	v.encolar(e)
	if a := (Encargos{}).agentes(e, &v, nil); !v.PorTurno || !strings.HasPrefix(v.Estado, "Espera turno") || a[0].Estado != AgenteEspera {
		t.Fatalf("%q %+v", v.Estado, a)
	}
	e.Etapa = "preparar"
	if a := (Encargos{}).agentes(e, &v, nil); a[0].Estado != AgenteEspera {
		t.Fatalf("en la cola y nadie espera: %+v", a)
	}
	s, _ := misionPrueba(t, "", rutaMision)
	for _, id := range []string{"../../etc", "ffffffffffff", ""} {
		if _, err := s.StudioDe(id); err == nil {
			t.Fatalf("aceptó %q", id)
		}
	}
	malo := s.dir("aaaaaaaaaaaa")
	if err := os.MkdirAll(malo, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := orqdir.WriteAtomic(filepath.Join(malo, "propuesta.json"), []byte("{")); err != nil {
		t.Fatal(err)
	}
	if v := studioDe(t, s, "aaaaaaaaaaaa"); !v.Ilegible || len(v.Agentes) != 0 || v.Tecnico == "" && v.Causa == "" {
		t.Fatalf("%+v", v)
	}
}

// Un orquestador sin hueco en la máquina todavía no elige nada, aunque su motor viva.
func TestStudioNoDiceQueEligeQuienEsperaHueco(t *testing.T) {
	s, id := misionLista(t, "")
	e, err := s.leer(id)
	if err != nil {
		t.Fatal(err)
	}
	f, err := os.OpenFile(s.rutaDireccion(e), os.O_CREATE|os.O_RDWR, 0o600)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	if err = syscall.Flock(int(f.Fd()), syscall.LOCK_EX); err != nil {
		t.Fatal(err)
	}
	v := studioDe(t, s, id)
	if a := agenteStudio(t, v, "Orquestador"); a.Estado != AgenteEspera || !v.PorTurno || !strings.Contains(v.Estado, "Espera") {
		t.Fatalf("%+v estado %q", a, v.Estado)
	}
}

// Lo que pide el revisor se lee tal cual, aunque use palabras que en un motivo del motor significan otra cosa.
func TestStudioNoTraduceLoQueDiceElRevisor(t *testing.T) {
	s, id := misionLista(t, "")
	pasoMision(t, s, id, "construir")
	pasoMision(t, s, id, "comprobar")
	r, err := s.Relevo(id)
	if err != nil {
		t.Fatal(err)
	}
	if err = s.LanzarPaso(id, "revisar", "toca", "", r.Revision); err != nil {
		t.Fatal(err)
	}
	e, err := s.leer(id)
	if err != nil {
		t.Fatal(err)
	}
	pide := "la carga del JSON no valida la huella"
	for _, ev := range []diario.Evento{{Paso: "inicio"}, {Paso: "fin", Resultado: "corregir", Detalle: pide}} {
		if err = e.anotar(ev); err != nil {
			t.Fatal(err)
		}
	}
	v := studioDe(t, s, id)
	if want := "El revisor pidió cambios: " + pide; v.Historia[len(v.Historia)-1].Causa != want || v.Causa != want {
		t.Fatalf("%q %q", v.Historia[len(v.Historia)-1].Causa, v.Causa)
	}
}
