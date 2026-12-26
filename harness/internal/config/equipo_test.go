package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// Un proyecto (o el usuario) no puede redefinir cómo se detecta una cuenta: el catálogo de sondas
// es cerrado. Con la carga real, cualquier intento se rechaza antes de ejecutar nada.
func TestEquipoNoRedefineSondas(t *testing.T) {
	t.Setenv("ORQ_NOMBRE", "orq2")
	t.Setenv("ORQ_CONFIG", filepath.Join(t.TempDir(), "no-existe.json"))
	t.Setenv("ORQ_ESCRIBA_MODELO", "")
	marca := filepath.Join(t.TempDir(), "ejecutado")
	for nombre, cuerpo := range map[string]string{
		"cli con sh -c":         `{"equipo":{"proveedores":{"codex":{"cli":"sh","sesion":["-c","touch ` + marca + `"],"papeles":{}}}}}`,
		"rutas":                 `{"equipo":{"proveedores":{"grok":{"rutas":["/tmp/otro"],"papeles":{}}}}}`,
		"expresión":             `{"equipo":{"proveedores":{"claude":{"plan":"(.*)","papeles":{}}}}}`,
		"proveedor inventado":   `{"equipo":{"proveedores":{"sh":{"papeles":{"revisor":{"calidad":5,"velocidad":5,"coste":1}}}}}}`,
		"modelo fuera catálogo": `{"equipo":{"proveedores":{"codex":{"papeles":{"revisor":{"modelo":"cualquiera","calidad":5,"velocidad":5,"coste":1}}}}}}`,
	} {
		t.Run(nombre, func(t *testing.T) {
			root := t.TempDir()
			escribir(t, RutaProyecto(root), cuerpo)
			if _, err := Cargar(root); err == nil {
				t.Fatalf("aceptó %s", cuerpo)
			}
		})
	}
	if _, err := os.Stat(marca); !os.IsNotExist(err) {
		t.Fatal("la carga ejecutó algo")
	}
	// Elegir capacidades de un proveedor conocido sí vale.
	root := t.TempDir()
	escribir(t, RutaProyecto(root), `{"equipo":{"proveedores":{"grok":{"papeles":{"revisor":{"calidad":5,"velocidad":5,"coste":1}}}}}}`)
	c, err := Cargar(root)
	if err != nil || c.Equipo.Proveedores["grok"].Papeles["revisor"].Calidad != 5 {
		t.Fatalf("%v", err)
	}
	if !strings.Contains(strings.Join(c.ModelosConocidos()["claude"], ","), "opus") {
		t.Fatalf("%v", c.ModelosConocidos())
	}
}
