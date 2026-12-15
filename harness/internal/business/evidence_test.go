package business

import (
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"testing"
)

func TestProjectEvidenceReplay(t *testing.T) {
	const contract = `{"obligaciones":["pago"],"casos":[{"id":"P","obligacion":"pago","expected":[],"evidencia_esperada":{"pago.id":9007199254740993,"saldo":{"importe":1,"pagado":true}}}]}`
	const complete = `"estado":"completo","acciones":[]`
	const proof = `"evidencia":{"saldo":{"pagado":true,"importe":1},"pago.id":9007199254740993}`
	for _, tc := range []struct{ name, result, want string }{
		{"match", complete + "," + proof, "aprobado"},
		{"messages only", complete + `,"mensajes":["pagado"]`, "pendiente"},
		{"partial", complete + `,"evidencia":{"saldo":null,"pago.id":9007199254740993}`, "pendiente"},
		{"precision and missing", complete + `,"evidencia":{"pago.id":9007199254740992}`, "fallido"},
		{"numeric representation", complete + "," + strings.Replace(proof, `"importe":1`, `"importe":1.0`, 1), "fallido"},
		{"missing actions", `"estado":"sin_evidencia","acciones":null,` + proof, "pendiente"},
		{"contradiction without actions", `"estado":"sin_evidencia","acciones":null,"evidencia":{"saldo":false}`, "fallido"},
		{"unexpected action", `"estado":"completo","acciones":[{"tipo":"reembolso"}],` + proof, "fallido"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			results := `[{"id":"P",` + tc.result + `}]`
			raw, err := Evaluate([]byte(contract), []byte(results))
			if err != nil || raw.Passed() != (tc.want == "aprobado") || raw.Casos[0].Estado != tc.want || raw.Obligaciones[0].Estado != tc.want {
				t.Fatalf("raw comparison: want %s, got %+v, %v", tc.want, raw, err)
			}
			record, err := json.Marshal(map[string]string{
				"sha": "candidate", "revision": "rev", "cases_sha256": fmt.Sprintf("%x", sha256.Sum256([]byte(contract))),
				"results_json": results,
			})
			if err != nil {
				t.Fatal(err)
			}
			report, err := Replay([]byte(contract), record, "candidate", "rev")
			wantObligation := tc.want
			if wantObligation == "aprobado" {
				wantObligation = "pendiente"
			}
			if err != nil || report.Origin != "historica" || !report.Historical || report.Credited || report.Passed() ||
				report.Casos[0].Estado != tc.want || report.Obligaciones[0].Estado != wantObligation {
				t.Fatalf("historical replay: want case %s, obligation %s, got %+v, %v", tc.want, wantObligation, report, err)
			}
			if _, err := Replay([]byte(strings.Replace(contract, "true", "false", 1)), record, "candidate", "rev"); !errors.Is(err, ErrStale) {
				t.Errorf("modified expectation: %v", err)
			}
		})
	}
}

func TestRejectAmbiguousEvidence(t *testing.T) {
	for _, tc := range []struct{ expected, observed string }{
		{"", `{"x":true}`},
		{`{}`, `{}`},
		{`null`, `{}`},
		{`{"x":null}`, `{"x":null}`},
		{`{" x":true}`, `{}`},
		{`{"x":true}`, `[]`},
		{`{"x":true}`, `{"x":true,"extra":false}`},
		{`{"x":true}`, `{"x":false,"x":true}`},
	} {
		c := `[{"id":"A","expected":[]`
		if tc.expected != "" {
			c += `,"evidencia_esperada":` + tc.expected
		}
		r := `[{"id":"A","estado":"completo","acciones":[],"evidencia":` + tc.observed + `}]`
		if _, err := Evaluate([]byte(c+`}]`), []byte(r)); err == nil {
			t.Errorf("accepted %+v", tc)
		}
	}
}

func TestEvidencePreservesInventory(t *testing.T) {
	const action = `[{"tipo":"consultar_inventario","sku":"A"}]`
	const c = `[{"id":"A","expected":` + action + `,"evidencia_esperada":{"tienda":"B"}}]`
	const stock = `,"inventario":{"sku":"A","stock":0},"afirmacion":{"sku":"A","disponible":false}`
	const proof = `,"evidencia":{"tienda":"B"}`
	for extra, want := range map[string]string{
		stock + proof: "aprobado",
		stock:         "pendiente",
		proof:         "pendiente",
		strings.Replace(stock, "false", "true", 1): "fallido",
		`,"evidencia":{"tienda":"C"}`:              "fallido",
	} {
		r := `[{"id":"A","estado":"completo","acciones":` + action + extra + `}]`
		report, err := Evaluate([]byte(c), []byte(r))
		if err != nil || report.Casos[0].Estado != want {
			t.Errorf("%s: %+v, %v", extra, report, err)
		}
	}
}
