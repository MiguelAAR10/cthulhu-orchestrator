// Package inventory preserves the original stock and availability checks.
package inventory

import (
	"encoding/json"
	"fmt"
	"strings"
)

type row = map[string]any

// ResultFields lists the result properties reserved for stock verification.
func ResultFields() []string { return []string{"inventario", "afirmacion"} }

// Check validates stock evidence in the original conversation format.
// An empty state means no stock check applies to this case.
func Check(expected []any, r row) (string, string, error) {
	sku, err := inventorySKU(expected, true)
	if err != nil {
		return "", "", err
	}
	if observed, ok := r["acciones"].([]any); ok {
		if _, err := inventorySKU(observed, false); err != nil {
			return "", "", err
		}
	}
	if sku != "" {
		return checkInventory(sku, r)
	}
	if r["inventario"] != nil || r["afirmacion"] != nil {
		return "", "", fmt.Errorf("evidencia de inventario sin consulta esperada")
	}
	return "", "", nil
}

func inventorySKU(list []any, expectation bool) (string, error) {
	sku := ""
	for _, item := range list {
		a, _ := item.(row)
		kind, _ := a["tipo"].(string)
		if strings.EqualFold(kind, "consultar_inventario") && kind != "consultar_inventario" {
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
