package config

import "strings"

// familias asocia el comienzo del nombre de un modelo con la familia que lo dibuja en el Studio.
var familias = []struct{ prefijo, familia string }{
	{"opus", "claude"}, {"sonnet", "claude"}, {"haiku", "claude"}, {"fable", "claude"}, {"claude", "claude"},
	{"gpt", "codex"}, {"codex", "codex"}, {"grok", "grok"}, {"deepseek", "deepseek"},
	{"kimi", "kimi"}, {"moonshot", "kimi"}, {"minimax", "minimax"}, {"abab", "minimax"},
}

// FamiliaDeModelo devuelve la familia del modelo por su nombre, o "" si no la reconoce.
func FamiliaDeModelo(modelo string) string {
	m := strings.ToLower(modelo)
	if m == "" {
		return ""
	}
	for _, f := range familias {
		if strings.HasPrefix(m, f.prefijo) {
			return f.familia
		}
	}
	return ""
}
