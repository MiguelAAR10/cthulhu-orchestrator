package cli

import (
	"strings"
	"unicode"
)

// Match business vocabulary independently of specialist and risk routing.
// Aliases are project-owned phrases. Legacy cards fall back to topical
// tags and title terms. A technical label alone cannot select a rule.
func brainForNeed(need string) (brainSelection, error) {
	return brainForContract(need, "")
}

// The approved body can add obligations, never optional fragments. A pin for
// a narrower objective must still cover every applicable obligation.
func brainForContract(need, body string) (brainSelection, error) {
	args, err := brainArgs("need")
	if err != nil || len(args) == 0 {
		return brainSelection{}, err
	}
	selected, required := brainMatcher(need), brainMatcher(body)
	return selectBrain(args[1], args[3], func(m map[string]string) bool {
		return selected(m) || (m["obligation"] != "" && required(m))
	})
}

func brainMatcher(need string) func(map[string]string) bool {
	words := brainWords(need)
	phrase := " " + strings.Join(words, " ") + " "
	terms := make(map[string]bool, len(words))
	for _, word := range words {
		if len(word) >= 3 && !technicalWord[word] && !strings.Contains(" testing pruebas prueba implementa implementar corrige desde para del con una por los las que como sin sobre explicame explica quiero necesito cuando hacer hay sistema requiere exige puede debe solo tener entre antes despues cambio ", " "+word+" ") {
			terms[strings.TrimSuffix(word, "s")] = true
		}
	}
	return func(m map[string]string) bool {
		// Some specialist hints also name a business capability. Keep exact
		// mentions in titles without treating technology tags as business terms.
		title := strings.Join(brainWords(m["title"]), " ")
		mixed := strings.TrimSuffix(title, "s")
		if title != "" && (!technicalWord[title] || mixed == "servicio" || mixed == "reintento") && strings.Contains(phrase, " "+title+" ") {
			return true
		}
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
	}
}

var brainAccents = strings.NewReplacer("á", "a", "é", "e", "í", "i", "ó", "o", "ú", "u", "ü", "u")

func brainWords(text string) []string {
	return strings.FieldsFunc(brainAccents.Replace(strings.ToLower(text)), func(r rune) bool { return !unicode.IsLetter(r) && !unicode.IsNumber(r) })
}

var technicalWord = func() map[string]bool {
	words := map[string]bool{}
	for _, group := range specialistHints {
		for _, w := range brainWords(group.keys) {
			words[w] = true
		}
	}
	return words
}()
