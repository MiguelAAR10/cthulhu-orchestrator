package panel

import (
	"bytes"
	"strings"
	"testing"

	"orq/internal/slice"
)

func TestHTMLGolden(t *testing.T) {
	raw, err := HTML(fixture(t))
	if err != nil {
		t.Fatal(err)
	}
	golden(t, "panel.golden.html", raw)
}

func TestHTMLEscapa(t *testing.T) {
	v := Construir(Fuentes{Slices: []slice.Estado{{NN: "01", Fase: slice.Verificado, Titulo: `<script>alert(1)</script>`, Motivo: `"><img src=x onerror=alert(2)>`}}}, ahora)
	raw, err := HTML(v)
	if err != nil {
		t.Fatal(err)
	}
	s := string(raw)
	if strings.Contains(s, "<script>alert(1)") || strings.Contains(s, "<img src=x") {
		t.Fatal("a title or motivo became markup")
	}
	if !strings.Contains(s, "&lt;script&gt;alert(1)&lt;/script&gt;") {
		t.Fatal("the escaped title is missing")
	}
}

func TestHTMLAutonomo(t *testing.T) {
	raw, _ := HTML(fixture(t))
	s := string(raw)
	for _, prohibido := range []string{"innerHTML", "http://", "https://", "<link", "src=\""} {
		if strings.Contains(s, prohibido) {
			t.Errorf("page contains %q", prohibido)
		}
	}
	// Every command is visible as text (works with JS off) and on its copy button.
	for _, cmd := range []string{"orq2 slice aprobar 01", "orq2 slice decidir 03", "orq2 slice cerrar --slice 03 --aceptado"} {
		if !strings.Contains(s, "<code>"+cmd+"</code>") || !strings.Contains(s, `data-cmd="`+cmd+`"`) {
			t.Errorf("command %q is not visible and copyable", cmd)
		}
	}
	if n := strings.Count(s, "<aside "); n != 9 {
		t.Errorf("%d drawers, want one per card (9)", n)
	}
	i, j := strings.Index(s, "<script>"), strings.Index(s, "</script>")
	if lineas := strings.Count(s[i:j], "\n"); lineas > 60 {
		t.Errorf("inline script has %d lines", lineas)
	}
}

func TestTexto(t *testing.T) {
	var b bytes.Buffer
	Texto(&b, fixture(t))
	s := b.String()
	for _, want := range []string{"orq2 panel · real-estate-fixture", "== Tu aprobación (1) ==", "→ orq2 slice aprobar 01", "dificultad sin dato", "== Sin dato (1) ==", "motivo: 2 reparaciones sin progreso"} {
		if !strings.Contains(s, want) {
			t.Errorf("text board lacks %q\n%s", want, s)
		}
	}
}
