// Package business checks recorded effects against ordered expectations.
package business

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"reflect"
	"slices"
	"strings"
	"unicode/utf8"
)

const MaxBytes = 1 << 20

func (r Report) Passed() bool {
	for _, obligation := range r.Obligaciones {
		if obligation.Estado != "aprobado" {
			return false
		}
	}
	return len(r.Casos) > 0 && r.Resumen["aprobados"] == len(r.Casos)
}

// Without a supervisor match, a matching example is useful feedback but
// must never satisfy a critical obligation. Keep failures and gaps visible.
func (r *Report) RequireCapture() {
	for i, item := range r.Obligaciones {
		if item.Estado == "aprobado" {
			r.Obligaciones[i].Estado = "pendiente"
			r.Obligaciones[i].Motivo = "Falta una captura supervisada."
		}
	}
}

type Report struct {
	Origin       string            `json:"origen,omitempty"`
	Operation    string            `json:"operacion,omitempty"`
	Historical   bool              `json:"historico,omitempty"`
	Credited     bool              `json:"acreditada"`
	SHA256       map[string]string `json:"sha256"`
	Resumen      map[string]int    `json:"resumen"`
	Obligaciones []Case            `json:"obligaciones,omitempty"`
	Casos        []Case            `json:"casos"`
}

type Case struct {
	Obligacion string `json:"obligacion,omitempty"`
	ID         string `json:"id"`
	Estado     string `json:"estado"`
	Motivo     string `json:"motivo"`
}

type row = map[string]any

// Evaluate compares recorded effects in case order. Messages are never evidence.
func Evaluate(caseData, resultData []byte) (Report, error) {
	var empty Report
	cases, obligations, err := contract(caseData)
	if err != nil {
		return empty, err
	}
	results, err := rows(resultData, "resultados", resultFields()...)
	if err != nil {
		return empty, err
	}
	byID := make(map[string]row)
	for _, r := range results {
		byID[r["id"].(string)] = r
	}
	report := Report{
		SHA256:  map[string]string{"casos": fmt.Sprintf("%x", sha256.Sum256(caseData)), "resultados": fmt.Sprintf("%x", sha256.Sum256(resultData))},
		Resumen: map[string]int{"total": len(cases), "aprobados": 0, "fallidos": 0, "pendientes": 0},
	}
	for _, c := range cases {
		id := c["id"].(string)
		r, ok := byID[id]
		if !ok {
			return empty, fmt.Errorf("falta resultado para %s", id)
		}
		delete(byID, id)
		state, reason, err := compareBusiness(c, r)
		if err != nil {
			return empty, fmt.Errorf("%s: %w", id, err)
		}
		obligation, _ := c["obligacion"].(string)
		report.Casos = append(report.Casos, Case{ID: id, Estado: state, Motivo: reason, Obligacion: obligation})
		report.Resumen[state+"s"]++
	}
	for id := range byID {
		return empty, fmt.Errorf("resultado sin caso: %s", id)
	}
	report.Obligaciones = coverage(obligations, report.Casos)
	return report, nil
}

// encoding/json silently keeps the last value of duplicate keys. Walk the
// validated token stream first so even nested action data is unambiguous.
func uniqueKeys(d *json.Decoder, depth int) bool {
	if depth > 64 {
		return false
	}
	token, err := d.Token()
	if err != nil {
		return false
	}
	if token != json.Delim('{') && token != json.Delim('[') {
		return true
	}
	seen := map[string]bool{}
	for d.More() {
		if token == json.Delim('{') {
			key, err := d.Token()
			name, ok := key.(string)
			if err != nil || !ok || seen[name] {
				return false
			}
			seen[name] = true
		}
		if !uniqueKeys(d, depth+1) {
			return false
		}
	}
	_, err = d.Token()
	return err == nil
}

func rows(data []byte, path string, allowed ...string) ([]row, error) {
	if len(data) > MaxBytes {
		return nil, fmt.Errorf("%s supera %d bytes", path, MaxBytes)
	}
	keys := json.NewDecoder(bytes.NewReader(data))
	keys.UseNumber()
	if !utf8.Valid(data) || !json.Valid(data) || !uniqueKeys(keys, 0) {
		return nil, fmt.Errorf("%s: JSON inválido, demasiado profundo o con claves duplicadas", path)
	}
	var rows []row
	d := json.NewDecoder(bytes.NewReader(data))
	d.UseNumber() // Preserve integer precision and distinguish 1 from 1.0.
	if d.Decode(&rows) != nil || len(rows) == 0 {
		return nil, fmt.Errorf("%s: se requiere una lista JSON no vacía de objetos", path)
	}
	seen := map[string]bool{}
	for i, row := range rows {
		id, _ := row["id"].(string)
		if strings.TrimSpace(id) == "" || seen[id] {
			return nil, fmt.Errorf("%s: ID vacío, inválido o duplicado en fila %d", path, i+1)
		}
		for field := range row {
			if !slices.Contains(allowed, field) {
				return nil, fmt.Errorf("%s: campo desconocido %q en %s", path, field, id)
			}
		}
		seen[id] = true
	}
	return rows, nil
}

func actionList(value any) ([]any, error) {
	list, ok := value.([]any)
	if !ok {
		return nil, fmt.Errorf("se requiere una lista de acciones")
	}
	for _, item := range list {
		action, _ := item.(row)
		kind, _ := action["tipo"].(string)
		if kind == "" || kind != strings.TrimSpace(kind) {
			return nil, fmt.Errorf("acción sin tipo válido")
		}
	}
	return list, nil
}

func compareBusiness(c, r row) (string, string, error) {
	expected, err := actionList(c["expected"])
	if err != nil {
		return "", "", err
	}
	state, reason, err := checkEvidence(expected, c, r)
	if err != nil {
		return "", "", err
	}
	actions, present := r["acciones"]
	if r["estado"] == "sin_evidencia" && present && actions == nil {
		if state == "fallido" {
			return state, reason, nil
		}
		return "pendiente", "Falta el registro de acciones.", nil
	}
	if r["estado"] != "completo" {
		return "", "", fmt.Errorf("estado de evidencia incoherente")
	}
	observed, err := actionList(actions)
	if err != nil {
		return "", "", err
	}

	if len(expected) != len(observed) {
		return "fallido", fmt.Sprintf("Acciones esperadas (%d) y registradas (%d) en distinta cantidad.", len(expected), len(observed)), nil
	}
	for i, action := range expected {
		if !reflect.DeepEqual(action, observed[i]) {
			return "fallido", fmt.Sprintf("La acción %d difiere en tipo, datos u orden.", i+1), nil
		}
	}
	return state, reason, nil
}
