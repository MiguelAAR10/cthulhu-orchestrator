package cli

import (
	"strings"
	"unicode"
)

// Match business vocabulary independently of specialist and risk routing.
// Aliases are project-owned phrases. Legacy cards fall back to topical
// tags and title terms. A technical label alone cannot select a rule.
func brainForNeed(need string) (brainSelection, error) {
	args, err := brainArgs("need")
	if err != nil || len(args) == 0 {
		return brainSelection{}, err
	}
	words := brainWords(need)
	phrase := " " + strings.Join(words, " ") + " "
	terms := make(map[string]bool, len(words))
	for _, word := range words {
		if len(word) >= 3 && !strings.Contains(" api servidor backend frontend interfaz asistente asistentes agente agentes modelo modelos datos testing pruebas prueba implementa implementar corrige desde para del con una por los las que como sin sobre explicame explica quiero necesito cuando hacer hay sistema requiere exige puede debe solo tener entre antes despues cambio ", " "+word+" ") {
			terms[strings.TrimSuffix(word, "s")] = true
		}
	}
	return selectBrain(args[1], args[3], func(m map[string]string) bool {
		if _, ok := m["aliases"]; ok {
			for _, alias := range brainList(m["aliases"]) {
				if a := strings.Join(brainWords(alias), " "); a != "" && strings.Contains(phrase, " "+a+" ") {
					return true
				}
			}
			return false
		}
		for _, word := range brainWords(m["title"] + " " + m["tags"]) {
			if terms[strings.TrimSuffix(word, "s")] {
				return true
			}
		}
		return false
	})
}

var brainAccents = strings.NewReplacer("á", "a", "é", "e", "í", "i", "ó", "o", "ú", "u", "ü", "u")

func brainWords(text string) []string {
	return strings.FieldsFunc(brainAccents.Replace(strings.ToLower(text)), func(r rune) bool { return !unicode.IsLetter(r) && !unicode.IsNumber(r) })
}
