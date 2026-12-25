package app

import (
	"os"
	"strings"
	"testing"
)

// La entrega entera por el motor, con controles declarados.
func TestCalidadEntregaConControles(t *testing.T) {
	const rojo = "reparar" // se rechazó, se pidió arreglarlo y el simulado no sabe: no se entrega
	si, no := []string{"true"}, []string{"false"}
	for _, c := range []struct {
		nombre    string
		controles []Control
		cambia    bool // el proyecto cambia sus controles después del sí
		entrega   bool
		motivo    string
	}{
		{"todo pasa", []Control{{"tipos", si, true}, {"lint", si, true}}, false, true, ""},
		{"obligatorio en rojo", []Control{{"tipos", no, true}}, false, false, rojo},
		{"falta el programa", []Control{{"tipos", []string{"no-existe-este-programa"}, true}}, false, false, rojo},
		{"opcional en rojo", []Control{{"lint", no, false}, {"tipos", si, true}}, false, true, ""},
		{"cambian tras el sí", []Control{{"tipos", si, true}}, true, false, "control"},
	} {
		t.Run(c.nombre, func(t *testing.T) {
			s, _ := encargoPrueba(t, "feliz")
			if err := GuardarControles(s.root, c.controles); err != nil {
				t.Fatal(err)
			}
			e, err := s.Proponer("entrada.json")
			if err != nil || !strings.Contains(e.Tarjeta(), c.controles[0].Nombre) {
				t.Fatalf("la tarjeta no enseña los controles: %v\n%s", err, e.Tarjeta())
			}
			aprobarPrueba(t, s, e)
			if c.cambia {
				if err := GuardarControles(s.root, []Control{{"tipos", si, false}}); err != nil {
					t.Fatal(err)
				}
			}
			err = s.Ejecutar(e.ID)
			fin, readErr := s.Ver(e.ID)
			if readErr != nil {
				t.Fatal(readErr)
			}
			if (fin.Resultado == "entregado") != c.entrega || (err == nil) != c.entrega || !strings.Contains(fin.Motivo, c.motivo) {
				t.Fatalf("error %v, resultado %q, motivo %q", err, fin.Resultado, fin.Motivo)
			}
			if c.motivo == rojo && fin.Comprobacion != "falló" {
				t.Fatalf("un control obligatorio en rojo dejó la comprobación en %q", fin.Comprobacion)
			}
			if c.entrega {
				raw, err := os.ReadFile(fin.Informe)
				if err != nil || !strings.Contains(string(raw), "tipos") {
					t.Fatalf("el informe no dice qué controles pasaron: %v\n%s", err, raw)
				}
			}
		})
	}
}
