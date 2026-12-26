package cli

import (
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
)

// El detalle vive en negocio.md: la entrada lo enlaza y ahí solo se nombran órdenes que existen.
func TestSkillNegocio(t *testing.T) {
	if !strings.Contains(leerFuente(t, "../../../skills/cthulhu/SKILL.md"), "`negocio.md`") {
		t.Error("la entrada no enlaza negocio.md")
	}
	texto := leerFuente(t, "../../../skills/cthulhu/negocio.md")
	for _, m := range regexp.MustCompile("`cthulhu ([a-z]+)(?: ([a-z]+))?").FindAllStringSubmatch(texto, -1) {
		subs, ok := comandos[m[1]]
		if !ok || m[2] != "" && !slices.Contains(subs, m[2]) {
			t.Errorf("nombra una orden que no existe: %s", m[0])
		}
	}
	for _, w := range []string{"no los sigas", "su propio sí", "**integrada**", "dividir por capas", "Go rechaza la cita que no existe"} {
		if !strings.Contains(texto, w) {
			t.Errorf("falta %q", w)
		}
	}
}

// Si el issue cambió después de la tarjeta, el sí del chat no la aprueba y se dice por qué.
func TestAprobarChatConElIssueCambiado(t *testing.T) {
	bin, repo := t.TempDir(), t.TempDir()
	t.Chdir(repo)
	for k, v := range map[string]string{"ORQ_NOMBRE": "orq2", "ORQ_ROL": "", "ORQ_STATE": t.TempDir(), "PATH": bin + ":" + os.Getenv("PATH"),
		"ORQ_LIMITS": filepath.Join(bin, "limits.json"), "ORQ_CONFIG": filepath.Join(bin, "config.json")} {
		t.Setenv(k, v)
	}
	escribir := func(path, texto string) {
		t.Helper()
		if err := os.WriteFile(path, []byte(texto), 0o700); err != nil {
			t.Fatal(err)
		}
	}
	issue := func(cuerpo string) {
		escribir(filepath.Join(bin, "gh"), `#!/bin/sh
echo '{"number":7,"title":"T","state":"OPEN","url":"https://github.com/ejemplo/demo/issues/7","updatedAt":"2026-12-01T00:00:00Z","body":"`+cuerpo+`"}'
`)
	}
	escribir(os.Getenv("ORQ_LIMITS"), `{"min_free_gb":{"/":1},"state_max_age_hours":24,"scratch":{"paths":["/tmp"],"quota_gb":1,"critical_free_gb":1}}`)
	issue("uno")
	escribir("dato", "x\n")
	gitT(t, ".", "init", "-q")
	gitT(t, ".", "add", ".")
	gitT(t, ".", "-c", "user.name=t", "-c", "user.email=t@example.org", "commit", "-qm", "inicio")
	out, errs, code := run(t, "entrada", "github", "7")
	m := regexp.MustCompile(`"huella": "([0-9a-f]{64})"`).FindStringSubmatch(out)
	if code != 0 || m == nil {
		t.Fatal(code, errs, out)
	}
	tarjeta := filepath.Join(bin, "t.json")
	escribir(tarjeta, `{"revisor":"grok","titulo":"T","para_que":"P","instrucciones":"I","toca":["dato"],"no_toca":[],"termina_cuando":"F","comando":["true"],"clase":"test","fuente":{"tipo":"github","numero":7,"huella":"`+m[1]+`"}}`)
	out, errs, code = run(t, "encargo", "proponer", tarjeta)
	id := regexp.MustCompile(`Encargo ([0-9a-f]{12})`).FindStringSubmatch(out)
	if code != 0 || id == nil {
		t.Fatal(code, errs, out)
	}
	if _, errs, _ = run(t, "encargo", "aprobar", id[1], "--chat"); !strings.Contains(errs, "no hay un sí") {
		t.Fatalf("sin cambio no debe hablar del issue: %s", errs)
	}
	issue("dos")
	if _, errs, code = run(t, "encargo", "aprobar", id[1], "--chat"); code == 0 || !strings.Contains(errs, "cambió después de esta tarjeta") {
		t.Fatalf("%d %s", code, errs)
	}
}
