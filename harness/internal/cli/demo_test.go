package cli

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"orq/internal/app"
	"orq/internal/arquitectura"
)

// Si la huella se queda atrás, «revisar-instalacion» daría por vieja una skill correcta.
func TestHuellaDeLaSkillAlDia(t *testing.T) {
	distintos, err := compararSkill(filepath.Dir(fuente(t, "../../../skills/cthulhu/SKILL.md")))
	if err != nil || len(distintos) > 0 {
		t.Fatalf("corre scripts/huella-skill.sh: %v %v", distintos, err)
	}
}

func TestDemoNoPisaNiSeAprueba(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "mio.txt")
	if err := os.WriteFile(path, []byte("mío"), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := app.CrearEjemplo(dir); err == nil {
		t.Fatal("escribió en una carpeta con archivos")
	}
	if ents, _ := os.ReadDir(dir); len(ents) != 1 {
		t.Fatalf("dejó archivos: %v", ents)
	}
	raiz, err := app.CrearEjemplo(filepath.Join(t.TempDir(), "demo"))
	if err != nil {
		t.Fatal(err)
	}
	t.Chdir(raiz)
	s, err := app.AbrirEncargos()
	if err != nil {
		t.Fatal(err)
	}
	for _, m := range app.MisionesEjemplo() {
		if err := s.Aprobar(m.ID, func(app.EstadoEncargo) error { return nil }); err == nil {
			t.Errorf("aprobó %s", m.ID)
		}
		if len(m.Ordenes) > 0 {
			t.Errorf("%s ofrece una orden que no puede cumplir", m.ID)
		}
	}
	// El mapa de muestra cita líneas que existen, y solo cuenta como hecho lo integrado.
	v, err := s.MapaProducto(t.Context(), arquitectura.Mapa{}, nil, ordenAdoptar)
	if err != nil || !v.Ejemplo {
		t.Fatal(err, v.Ejemplo)
	}
	for _, f := range v.Funciones {
		for _, c := range append(f.Codigo, f.Pruebas...) {
			raw, err := os.ReadFile(filepath.Join(raiz, c.Ruta))
			ls := strings.Split(string(raw), "\n")
			if err != nil || c.Linea < 1 || c.Linea > len(ls) || !strings.Contains(ls[c.Linea-1], "def ") {
				t.Errorf("%s cita %s y ahí no hay una función", f.ID, c)
			}
		}
		if f.ID == "devolver" && f.Avance.Porcentaje != nil || f.ID == "aplicar-cupon" && (f.Avance.Porcentaje == nil || *f.Avance.Porcentaje != 100) {
			t.Errorf("%s: %+v", f.ID, f.Avance)
		}
	}
	if m, err := s.Medicion(); err != nil || len(m.Misiones) > 0 {
		t.Errorf("la demo cuenta en las medidas: %v %v", m.Misiones, err)
	}
}
