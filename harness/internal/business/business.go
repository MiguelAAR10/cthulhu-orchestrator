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

func (r Report) Passed() bool { return len(r.Casos) > 0 && r.Resumen["aprobados"] == len(r.Casos) }

type Report struct {
	SHA256  map[string]string `json:"sha256"`
	Resumen map[string]int    `json:"resumen"`
	Casos   []Case            `json:"casos"`
}

type Case struct {
	ID     string `json:"id"`
	Estado string `json:"estado"`
	Motivo string `json:"motivo"`
}

type row = map[string]any

// Evaluate compares recorded effects in case order. Messages are never evidence.
func Evaluate(caseData, resultData []byte) (Report, error) {
	var empty Report
	cases, caseHash, err := rows(caseData, "casos", "id", "expected", "titulo", "criterios", "skill")
	if err != nil {
		return empty, err
	}
	results, resultHash, err := rows(resultData, "resultados", "id", "estado", "acciones", "mensajes", "inventario", "afirmacion")
	if err != nil {
		return empty, err
	}
	byID := make(map[string]row)
	for _, r := range results {
		byID[r["id"].(string)] = r
	}
	report := Report{
		SHA256:  map[string]string{"casos": caseHash, "resultados": resultHash},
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
		report.Casos = append(report.Casos, Case{id, state, reason})
		report.Resumen[state+"s"]++
	}
	for id := range byID {
		return empty, fmt.Errorf("resultado sin caso: %s", id)
	}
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

func rows(data []byte, path string, allowed ...string) ([]row, string, error) {
	if len(data) > MaxBytes {
		return nil, "", fmt.Errorf("%s supera %d bytes", path, MaxBytes)
	}
	keys := json.NewDecoder(bytes.NewReader(data))
	keys.UseNumber()
	if !utf8.Valid(data) || !json.Valid(data) || !uniqueKeys(keys, 0) {
		return nil, "", fmt.Errorf("%s: JSON inválido, demasiado profundo o con claves duplicadas", path)
	}
	var rows []row
	d := json.NewDecoder(bytes.NewReader(data))
	d.UseNumber() // Preserve integer precision and distinguish 1 from 1.0.
	if d.Decode(&rows) != nil || len(rows) == 0 {
		return nil, "", fmt.Errorf("%s: se requiere una lista JSON no vacía de objetos", path)
	}
	seen := map[string]bool{}
	for i, row := range rows {
		id, _ := row["id"].(string)
		if strings.TrimSpace(id) == "" || seen[id] {
			return nil, "", fmt.Errorf("%s: ID vacío, inválido o duplicado en fila %d", path, i+1)
		}
		for field := range row {
			if !slices.Contains(allowed, field) {
				return nil, "", fmt.Errorf("%s: campo desconocido %q en %s", path, field, id)
			}
		}
		seen[id] = true
	}
	return rows, fmt.Sprintf("%x", sha256.Sum256(data)), nil
}

func inventorySKU(actions any, expectation bool) (string, error) {
	list, ok := actions.([]any)
	if !ok {
		return "", fmt.Errorf("se requiere una lista de acciones")
	}
	sku := ""
	for _, item := range list {
		a, _ := item.(row)
		kind, _ := a["tipo"].(string)
		if kind == "" || kind != strings.TrimSpace(kind) ||
			(strings.EqualFold(kind, "consultar_inventario") && kind != "consultar_inventario") {
			return "", fmt.Errorf("acción sin tipo válido")
		}
		if kind == "consultar_inventario" {
			// One stock observation cannot substantiate multiple queries.
			// Unexpected repeats in the log still fail the action comparison.
			if expectation && sku != "" {
				return "", fmt.Errorf("solo se admite una consulta de inventario por caso")
			}
			s, _ := a["sku"].(string)
			if strings.TrimSpace(s) == "" || sku != "" && sku != s {
				return "", fmt.Errorf("se requiere un único SKU de consulta por caso")
			}
			sku = s
		}
	}
	return sku, nil
}

func compareBusiness(c, r row) (string, string, error) {
	sku, err := inventorySKU(c["expected"], true)
	if err != nil {
		return "", "", err
	}
	actions, present := r["acciones"]
	if sku == "" && (r["inventario"] != nil || r["afirmacion"] != nil) {
		return "", "", fmt.Errorf("evidencia de inventario sin consulta esperada")
	}
	state, reason := "aprobado", "Coinciden las acciones, sus datos y el orden."
	if sku != "" {
		state, reason, err = checkInventory(sku, r)
		if err != nil {
			return "", "", err
		}
	}
	if r["estado"] == "sin_evidencia" && present && actions == nil {
		if state == "fallido" {
			return state, reason, nil
		}
		return "pendiente", "Falta el registro de acciones.", nil
	}
	if r["estado"] != "completo" {
		return "", "", fmt.Errorf("estado de evidencia incoherente")
	}
	if _, err := inventorySKU(actions, false); err != nil {
		return "", "", err
	}
	expected, observed := c["expected"].([]any), actions.([]any)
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

func evidence(value any, field string) (row, error) {
	if value == nil {
		return nil, nil
	}
	obj, ok := value.(row)
	if !ok {
		return nil, fmt.Errorf("se requiere un objeto para %s", field)
	}
	for key := range obj {
		if key != "sku" && key != field {
			return nil, fmt.Errorf("campo desconocido %q en evidencia de %s", key, field)
		}
	}
	if obj["sku"] != nil {
		s, _ := obj["sku"].(string)
		if strings.TrimSpace(s) == "" {
			return nil, fmt.Errorf("SKU inválido en evidencia de %s", field)
		}
	}
	return obj, nil
}

func checkInventory(sku string, r row) (string, string, error) {
	obs, err := evidence(r["inventario"], "stock")
	if err != nil {
		return "", "", err
	}
	claim, err := evidence(r["afirmacion"], "disponible")
	if err != nil {
		return "", "", err
	}
	n, _ := obs["stock"].(json.Number)
	stock, err := n.Int64()
	if obs["stock"] != nil && (err != nil || stock < 0) {
		return "", "", fmt.Errorf("stock debe ser un entero no negativo")
	}
	available, ok := claim["disponible"].(bool)
	if claim["disponible"] != nil && !ok {
		return "", "", fmt.Errorf("disponible debe ser booleano")
	}
	if obs["sku"] != nil && obs["sku"] != sku || claim["sku"] != nil && claim["sku"] != sku {
		return "fallido", "El SKU de la evidencia no coincide con la consulta.", nil
	}
	if obs["sku"] == nil || claim["sku"] == nil || obs["stock"] == nil || !ok {
		return "pendiente", "Falta inventario o afirmación de disponibilidad para el SKU.", nil
	}
	if available != (stock > 0) {
		return "fallido", "La disponibilidad afirmada contradice el stock.", nil
	}
	return "aprobado", "Coinciden las acciones, el SKU y la disponibilidad según el stock.", nil
}
