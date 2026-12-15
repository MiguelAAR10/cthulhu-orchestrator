package business

import (
	"crypto/sha256"
	"fmt"
	"strings"
	"testing"
)

func TestCriticalCoverage(t *testing.T) {
	const cases = `{"obligaciones":["FR1","FR2"],"casos":[
 {"id":"a","obligacion":"FR1","expected":[]},
 {"id":"b","obligacion":"FR1","expected":[]},
 {"id":"c","obligacion":"FR2","expected":[{"tipo":"emitir_certificado"}]}]}`
	const ok = `[{"id":"a","estado":"completo","acciones":[]},{"id":"b","estado":"completo","acciones":[]},{"id":"c","estado":"completo","acciones":[{"tipo":"emitir_certificado"}]}]`
	for _, tc := range []struct {
		name, contract, results, first, last string
		pass                                 bool
	}{
		{"complete", cases, ok, "aprobado", "aprobado", true},
		{"missing", strings.Replace(cases, `"obligacion":"FR2"`, `"obligacion":"FR1"`, 1), ok, "aprobado", "pendiente", false},
		{"partial", cases, strings.Replace(ok, `"completo","acciones":[]`, `"sin_evidencia","acciones":null`, 1), "pendiente", "aprobado", false},
		{"contradiction", cases, strings.Replace(ok, `"acciones":[]`, `"acciones":[{"tipo":"extra"}]`, 1), "fallido", "aprobado", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			report, err := Evaluate([]byte(tc.contract), []byte(tc.results))
			if err != nil || report.Passed() != tc.pass ||
				report.SHA256["casos"] != fmt.Sprintf("%x", sha256.Sum256([]byte(tc.contract))) ||
				len(report.Obligaciones) != 2 || report.Obligaciones[0].Estado != tc.first ||
				report.Obligaciones[1].Estado != tc.last || report.Casos[0].Obligacion != "FR1" {
				t.Fatalf("%+v %v", report, err)
			}
		})
	}
	for _, bad := range []string{`"FR1","FR1"`, `"FR1"`, `"FR1"," FR2"`, `"FR1","FR2",""`, `"FR1","FR2",null`, ``} {
		if _, err := Evaluate([]byte(strings.Replace(cases, `"FR1","FR2"`, bad, 1)), []byte(ok)); err == nil {
			t.Errorf("accepted invalid list %q", bad)
		}
	}
}

func TestCoverageRejectsBypasses(t *testing.T) {
	const valid = `{"obligaciones":["FR1"],"casos":[{"id":"A","obligacion":"FR1","expected":[]}]}`
	const results = `[{"id":"A","acciones":[],"estado":"completo"}]`
	ids := make([]string, 257)
	for i := range ids {
		ids[i] = fmt.Sprintf(`"FR%d"`, i+1)
	}
	for _, bad := range []string{
		strings.Replace(valid, `"obligacion":"FR1",`, "", 1),
		strings.Replace(valid, `"obligacion":"FR1",`, `"obligacion":"XYZ","obligacion":"FR1",`, 1),
		strings.Replace(valid, `"casos"`, `"obligaciones":["FR1"],"casos"`, 1),
		strings.Replace(valid, `"FR1"`, strings.Join(ids, ","), 1),
		strings.Replace(valid, `"expected"`, `"optional":true,"expected"`, 1),
		`[{"id":"A","obligacion":"FR1","expected":[]}]`,
	} {
		if _, err := Evaluate([]byte(bad), []byte(results)); err == nil {
			t.Fatalf("accepted invalid contract %s", bad)
		}
	}
}
