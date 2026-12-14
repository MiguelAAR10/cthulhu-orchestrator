package cli

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"syscall"
	"testing"

	"orq/internal/business"
)

func businessRun(t *testing.T, cases, results string, want int) []byte {
	t.Helper()
	t.Setenv("ORQ_NOMBRE", "orq2")
	dir := t.TempDir()
	args := []string{"check", "--business"}
	for i, data := range []string{cases, results} {
		path := filepath.Join(dir, fmt.Sprint(i))
		if err := os.WriteFile(path, []byte(data), 0600); err != nil {
			t.Fatal(err)
		}
		args = append(args, path)
	}
	var out, stderr bytes.Buffer
	code := Run(args, nil, &out, &stderr)
	if code != want || (code == 2 && (out.Len() != 0 || stderr.Len() == 0)) {
		t.Fatalf("exit %d want %d: %s %s", code, want, out.String(), stderr.String())
	}
	return out.Bytes()
}

func TestBusinessExamples(t *testing.T) {
	_, file, _, _ := runtime.Caller(0)
	read := func(name string) string {
		data, err := os.ReadFile(filepath.Join(filepath.Dir(file), "../../testdata/business", name+".json"))
		if err != nil {
			t.Fatal(err)
		}
		return string(data)
	}
	cases, results := read("casos"), read("resultados")
	data := businessRun(t, cases, results, 1)
	var report struct {
		SHA256  map[string]string
		Resumen map[string]int
		Casos   []struct{ ID, Estado, Motivo string }
	}
	if err := json.Unmarshal(data, &report); err != nil {
		t.Fatal(err)
	}
	for key, input := range map[string]string{"casos": cases, "resultados": results} {
		if report.SHA256[key] != fmt.Sprintf("%x", sha256.Sum256([]byte(input))) {
			t.Fatal(string(data))
		}
	}
	if len(report.Casos) != 3 || report.Resumen["total"] != 3 {
		t.Fatal(string(data))
	}
	for i, state := range []string{"pendiente", "fallido", "aprobado"} {
		row := report.Casos[i]
		if row.ID != fmt.Sprintf("CON-0%d", i+1) || row.Estado != state || row.Motivo == "" || report.Resumen[state+"s"] != 1 {
			t.Fatal(string(data))
		}
	}
}

func TestBusinessInventory(t *testing.T) {
	const action = `[{"tipo":"consultar_inventario","sku":"A"}]`
	const cases = `[{"id":"X","expected":` + action + `}]`
	for _, tc := range []struct {
		obs, claim, state string
		code              int
	}{
		{`{"sku":"A","stock":1}`, `{"sku":"A","disponible":true}`, "aprobado", 0},
		{`{"sku":"A","stock":1}`, `{"sku":"A","disponible":false}`, "fallido", 1},
		{`{"sku":"B","stock":0}`, `{"sku":"A","disponible":false}`, "fallido", 1},
		{`{"sku":"A","stock":0}`, `{"sku":"B","disponible":false}`, "fallido", 1},
		{`{"sku":"A"}`, `{"sku":"A","disponible":false}`, "pendiente", 1},
		{`{"sku":"A","stock":0}`, `{"sku":"A"}`, "pendiente", 1},
		{`{"sku":"A","stock":-1}`, "null", "", 2},
		{`{"sku":"A","stock":false}`, "null", "", 2},
		{"null", `{"sku":"A","disponible":0}`, "", 2},
	} {
		results := `[{"id":"X","estado":"completo","acciones":` + action + `,"inventario":` + tc.obs + `,"afirmacion":` + tc.claim + `}]`
		data := businessRun(t, cases, results, tc.code)
		if tc.code != 2 && !bytes.Contains(data, []byte(`"estado":"`+tc.state+`"`)) {
			t.Fatal(string(data))
		}
	}
}

func TestBusinessExactActions(t *testing.T) {
	const a = `{"tipo":"a","n":9007199254740993}`
	const b = `{"tipo":"b","x":1}`
	const cases = `[{"id":"X","expected":[` + a + "," + b + `]}]`
	for actions, code := range map[string]int{
		a + `,{"x":1,"tipo":"b"}`: 0,
		a + "," + b + "," + b:     1, b + "," + a: 1,
		a + `,{"tipo":"b","x":true}`:             1,
		`{"tipo":"a","n":9007199254740992},` + b: 1,
		`{"tipo":""}`:                            2,
	} {
		businessRun(t, cases, `[{"id":"X","estado":"completo","acciones":[`+actions+`]}]`, code)
	}
	const pending = `{"id":"X","estado":"sin_evidencia","acciones":null}`
	businessRun(t, cases, "["+pending+"]", 1)
	for _, results := range []string{"[]", "[" + pending + "," + pending + "]", "[" + pending + "] {}", `[{"id":"Y","estado":"completo","acciones":[]}]`, "[" + pending + `,{"id":"Y","estado":"completo","acciones":[]}]`, `[{"id":"X","estado":"completo","acciones":null}]`, `[{"id":"X","estado":"sin_evidencia"}]`} {
		businessRun(t, cases, results, 2)
	}
}

func TestBusinessRejectAmbiguousInput(t *testing.T) {
	const cases = `[{"id":"X","expected":[]}]`
	const result = `[{"id":"X","estado":"completo","acciones":[]`
	for _, field := range []string{`"estado":"completo"`, `"extra":true`, `"inventario":{"sku":"Z"}`, `"mensajes":[{"x":1,"x":2}]`} {
		businessRun(t, cases, result+","+field+"}]", 2)
	}
	businessRun(t, cases, result+"}]"+strings.Repeat(" ", 1<<20), 2)
}

func TestBusinessRejectFIFO(t *testing.T) {
	path := filepath.Join(t.TempDir(), "pipe")
	if err := syscall.Mkfifo(path, 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := readBusinessFile(path); err == nil {
		t.Fatal("pipe accepted")
	}
}

func TestBusinessRecordReplaysOnDelivery(t *testing.T) {
	t.Setenv("ORQ_NOMBRE", "orq2")
	dir := t.TempDir()
	cases := []byte(`[{"id":"FR1","expected":[{"tipo":"consulta"}]}]`)
	results := []byte(`[{"id":"FR1","estado":"completo","acciones":[{"tipo":"consulta"}]}]`)
	results = append(results, '\n')
	for path, data := range map[string][]byte{"cases": cases, "results": results} {
		if err := os.WriteFile(filepath.Join(dir, path), data, 0600); err != nil {
			t.Fatal(err)
		}
	}
	sha, rev := strings.Repeat("a", 40), strings.Repeat("b", 64)
	var out, errs bytes.Buffer
	args := []string{"check", "--business", filepath.Join(dir, "cases"), filepath.Join(dir, "results"), "--record", sha, rev}
	if code := Run(args, nil, &out, &errs); code != 0 {
		t.Fatalf("%d %s", code, errs.String())
	}
	report, err := business.Replay(cases, out.Bytes(), sha, rev)
	if err != nil || !report.Passed() {
		t.Fatalf("%v %+v", err, report)
	}
	if report.SHA256["resultados"] != fmt.Sprintf("%x", sha256.Sum256(results)) {
		t.Fatal("replay changed the evidence digest")
	}
	if _, err := business.Replay(append(cases, ' '), out.Bytes(), sha, rev); err != business.ErrStale {
		t.Fatal(err)
	}
	args[5] = sha[:8]
	out.Reset()
	if code := Run(args, nil, &out, &errs); code != 2 || out.Len() != 0 {
		t.Fatal("accepted short candidate")
	}
}

func TestInventoryContradictionDespiteMissingActionLog(t *testing.T) {
	data := businessRun(t, `[{"id":"X","expected":[{"tipo":"consultar_inventario","sku":"A"}]}]`, `[{"id":"X","estado":"sin_evidencia","acciones":null,"inventario":{"sku":"A","stock":0},"afirmacion":{"sku":"A","disponible":true}}]`, 1)
	if !bytes.Contains(data, []byte(`"estado":"fallido"`)) {
		t.Fatal(string(data))
	}
}

func TestBusinessAmbiguousInventory(t *testing.T) {
	for _, kind := range []string{"consultar_inventario ", " CONSULTAR_INVENTARIO", "Consultar_Inventario", "consultar_inventario\t"} {
		t.Run(kind, func(t *testing.T) {
			action := fmt.Sprintf(`[{"tipo":%q,"sku":"A"}]`, kind)
			businessRun(t, `[{"id":"X","expected":`+action+`}]`, `[{"id":"X","estado":"completo","acciones":`+action+`}]`, 2)
		})
	}
	const query = `{"tipo":"consultar_inventario","sku":"A"}`
	const twice = `[` + query + `,` + query + `]`
	const result = `[{"id":"X","estado":"completo","acciones":` + twice + `,"inventario":{"sku":"A","stock":1},"afirmacion":{"sku":"A","disponible":true}}]`
	t.Run("one observation cannot prove two queries", func(t *testing.T) {
		businessRun(t, `[{"id":"X","expected":`+twice+`}]`, result, 2)
	})
	t.Run("unexpected repeat is a failed effect", func(t *testing.T) {
		businessRun(t, `[{"id":"X","expected":[`+query+`]}]`, result, 1)
	})
}
