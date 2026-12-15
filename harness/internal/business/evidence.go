package business

import (
	"fmt"
	"maps"
	"reflect"
	"slices"

	"orq/internal/business/inventory"
)

func resultFields() []string {
	return append([]string{"id", "estado", "acciones", "mensajes", "evidencia"}, inventory.ResultFields()...)
}

// Evidence declared by the project adds requirements to the legacy checks.
// A contradiction wins over missing evidence from either source.
func checkEvidence(actions []any, c, r row) (string, string, error) {
	state, reason, err := inventory.Check(actions, r)
	if err != nil {
		return "", "", err
	}
	if state == "" {
		state, reason = "aprobado", "Coinciden las acciones, sus datos y el orden."
	}
	raw, declared := c["evidencia_esperada"]
	observed, supplied := r["evidencia"]
	if !declared {
		if supplied {
			return "", "", fmt.Errorf("evidencia sin declaración en el caso")
		}
		return state, reason, nil
	}
	expected, ok := raw.(row)
	if !ok || len(expected) == 0 {
		return "", "", fmt.Errorf("evidencia_esperada requiere un objeto no vacío")
	}
	actual, ok := observed.(row)
	if supplied && !ok {
		return "", "", fmt.Errorf("evidencia requiere un objeto")
	}
	for key := range actual {
		if _, known := expected[key]; !known {
			return "", "", fmt.Errorf("evidencia no declarada: %q", key)
		}
	}
	for _, key := range slices.Sorted(maps.Keys(expected)) {
		if !contractID.MatchString(key) || expected[key] == nil {
			return "", "", fmt.Errorf("evidencia_esperada inválida para %q", key)
		}
		if state == "fallido" {
			continue
		}
		if actual[key] == nil {
			state, reason = "pendiente", fmt.Sprintf("Falta la evidencia %q.", key)
		} else if !reflect.DeepEqual(expected[key], actual[key]) {
			state, reason = "fallido", fmt.Sprintf("La evidencia %q difiere del valor esperado.", key)
		}
	}
	if state == "aprobado" {
		reason = "Coinciden las acciones y la evidencia requerida."
	}
	return state, reason, nil
}
