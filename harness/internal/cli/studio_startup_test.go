package cli

import (
	"os"
	"path/filepath"
	"testing"
)

// Un estudio editado a mano no puede colar un enlace peligroso, y sin estudio no se inventa nada.
func TestStudioStartupSoloEnlacesSegurosYNadaInventado(t *testing.T) {
	dir := t.TempDir()
	ruta := filepath.Join(dir, "startup.json")
	d, err := leerStartup(ruta)
	if err != nil || d.Hay || len(d.Competidores) != 0 || len(d.Desconocido) == 0 {
		t.Fatalf("sin archivo: %+v %v", d, err)
	}
	raw := `{"fuente":"prueba","competidores":[
		{"nombre":"Bueno","enlace":"https://ejemplo.org/a","revisado":"2026-12-20"},
		{"nombre":"Malo","enlace":"javascript:alert(1)","novedades":"http://sin-cifrar.org"},
		{"nombre":""}],
		"senales":[{"fecha":"2026-12-01","texto":"vieja"},{"fecha":"2026-12-24","texto":"nueva","enlace":"data:text/html,x"}]}`
	if err := os.WriteFile(ruta, []byte(raw), 0o600); err != nil {
		t.Fatal(err)
	}
	d, err = leerStartup(ruta)
	if err != nil || !d.Hay || len(d.Competidores) != 2 {
		t.Fatalf("%+v %v", d, err)
	}
	if d.Competidores[0].Enlace != "https://ejemplo.org/a" || d.Competidores[0].Revisado != "2026-12-20" {
		t.Fatalf("enlace o fecha buenos perdidos: %+v", d.Competidores[0])
	}
	if d.Competidores[1].Enlace != "" || d.Competidores[1].Novedades != "" || d.Competidores[1].Revisado != d.Revisado || d.RevisadoPor != "la fecha del archivo" {
		t.Fatalf("enlace inseguro o fecha inventada: %+v %q", d.Competidores[1], d.RevisadoPor)
	}
	if d.Senales[0].Texto != "nueva" || d.Senales[0].Enlace != "" {
		t.Fatalf("señales: %+v", d.Senales)
	}
}
