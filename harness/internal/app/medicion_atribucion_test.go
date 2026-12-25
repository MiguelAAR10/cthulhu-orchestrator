package app

import (
	"testing"
	"time"
)

// Un mensaje que se refiere a dos misiones no es de ninguna: queda sin asignar, mencione primero
// una u otra. Lo que se refiere a una sola sí es suyo.
func TestMedirMensajeAmbiguoQuedaSinAsignar(t *testing.T) {
	for _, alReves := range []bool{false, true} {
		s, a := encargoPrueba(t, "")
		b := otroEncargo(t, s, "otro2", "")
		t0 := time.Date(2026, 1, 2, 10, 0, 0, 0, time.UTC)
		c := nuevoChat(t)
		c.asistente(citada(a))
		c.humano("p1", "sí", t0)
		ambas := "Van " + a.ID + " y " + b.ID
		if alReves {
			ambas = "Van " + b.ID + " y " + a.ID
		}
		c.asistente(ambas)
		c.humano("p2", "¿y cuál va antes?", t0.Add(30*time.Minute))
		AnotarHoras(PromptChat{Sesion: "11111111-3333", Transcripcion: c.path, Evento: "UserPromptSubmit", PromptID: "p3", Carpeta: s.root})
		ma, mb := medirPrueba(t, s, a.ID), medirPrueba(t, s, b.ID)
		if ma.Mensajes == nil || *ma.Mensajes != 1 || mb.Mensajes != nil {
			t.Fatalf("al revés %v: de A %v, de B %v; el ambiguo no es de ninguna", alReves, ma.Mensajes, mb.Mensajes)
		}
		p, err := s.Medicion()
		if err != nil || p.Resumen.SinAsignar != 1 || p.Resumen.SinAsignarMin == nil || *p.Resumen.SinAsignarMin != 2 {
			t.Fatalf("al revés %v: %v sin asignar %d %v", alReves, err, p.Resumen.SinAsignar, p.Resumen.SinAsignarMin)
		}
	}
}

// La media de siempre solo mira lo aceptado. La total reparte también el tiempo de lo cancelado.
func TestMedirMinutosTotalesPorAceptadoIncluyenLoCancelado(t *testing.T) {
	s, e := entregadaPrueba(t)
	if err := s.CorregirMinutos(e.ID, 8, true); err != nil {
		t.Fatal(err)
	}
	if err := s.Aceptar(e.ID); err != nil {
		t.Fatal(err)
	}
	cancelada := otroEncargo(t, s, "otro3", "")
	if err := s.Cancelar(cancelada.ID, "no sirve"); err != nil {
		t.Fatal(err)
	}
	if err := s.CorregirMinutos(cancelada.ID, 12, true); err != nil {
		t.Fatal(err)
	}
	p, err := s.Medicion()
	r := p.Resumen
	if err != nil || r.Aceptadas != 1 || r.MinutosPropiosPorAceptada == nil || *r.MinutosPropiosPorAceptada != 8 ||
		r.MinutosTotalesPorAceptada == nil || *r.MinutosTotalesPorAceptada != 20 {
		t.Fatalf("%v %+v", err, r)
	}
}
