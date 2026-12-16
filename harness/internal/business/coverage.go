package business

import (
	"bytes"
	"encoding/json"
	"fmt"
	"regexp"
	"slices"
	"unicode/utf8"
)

var contractID = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9_.-]{0,63}$`)

// The base defines the exhaustive list separately from its examples. Keep
// legacy arrays unscoped: no implicit claims about coverage of ticket prose.
func contract(data []byte) ([]row, []string, error) {
	fields := []string{"id", "expected", "titulo", "criterios", "skill", "evidencia_esperada"}
	if !bytes.HasPrefix(bytes.TrimSpace(data), []byte("{")) {
		cases, err := rows(data, "casos", fields...)
		return cases, nil, err
	}
	var doc map[string]json.RawMessage
	var ids []string
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.UseNumber()
	if len(data) > MaxBytes || !utf8.Valid(data) || !uniqueKeys(dec, 0) ||
		json.Unmarshal(data, &doc) != nil || len(doc) != 2 ||
		json.Unmarshal(doc["obligaciones"], &ids) != nil || len(ids) == 0 || len(ids) > 256 {
		return nil, nil, fmt.Errorf("se requieren obligaciones y casos válidos")
	}
	known := make(map[string]bool, len(ids))
	for _, id := range ids {
		if !contractID.MatchString(id) || known[id] {
			return nil, nil, fmt.Errorf("obligación inválida o duplicada: %q", id)
		}
		known[id] = true
	}
	cases, err := rows(doc["casos"], "casos", append(fields, "obligacion")...)
	if err != nil {
		return nil, nil, err
	}
	for _, c := range cases {
		id, _ := c["obligacion"].(string)
		if !known[id] {
			return nil, nil, fmt.Errorf("caso %s sin obligación declarada", c["id"])
		}
	}
	return cases, ids, nil
}

// DeclaresObligation checks an exact ID after validating the contract's expectations.
func DeclaresObligation(data []byte, id string) (bool, error) {
	cases, ids, err := contract(data)
	if err != nil {
		return false, err
	}
	for _, c := range cases {
		expected, err := actionList(c["expected"])
		if err == nil {
			_, _, err = checkEvidence(expected, c, nil)
		}
		if err != nil {
			return false, fmt.Errorf("%s: %w", c["id"], err)
		}
	}
	return slices.Contains(ids, id), nil
}

// Failure dominates missing evidence, and a single passing example cannot
// erase either condition. Preserve contract order even for uncovered IDs.
func coverage(ids []string, cases []Case) []Case {
	if len(ids) == 0 {
		return nil
	}
	byID := make(map[string]Case, len(ids))
	for _, c := range cases {
		previous := byID[c.Obligacion].Estado
		if previous == "fallido" || previous == "pendiente" && c.Estado == "aprobado" {
			continue
		}
		reason := "Todos los casos asociados están aprobados."
		if c.Estado != "aprobado" {
			reason = "Revisar caso " + c.ID + "."
		}
		byID[c.Obligacion] = Case{ID: c.Obligacion, Estado: c.Estado, Motivo: reason}
	}
	result := make([]Case, 0, len(ids))
	for _, id := range ids {
		item, ok := byID[id]
		if !ok {
			item = Case{ID: id, Estado: "pendiente", Motivo: "Falta un caso para esta obligación."}
		}
		result = append(result, item)
	}
	return result
}
