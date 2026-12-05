package cli

import (
	"slices"
	"strings"
)

// usoAlias lists the English names; each maps to the Spanish command it names, which keeps working.
const usoAlias = `  English aliases (the Spanish names keep working):
    life = vida (register = registrar, close = cerrar; --purpose = --proposito, --for-owner = --para-owner)
    learn = aprender (--evidence = --evidencia) · metrics = metricas · models = modelos
    ticket check --capabilities = --capacidades
`

// usoAliasOrq2 lists the aliases of the orq2-only commands, shown only under orq2.
const usoAliasOrq2 = usoDeliverAyuda + `    dispatch = despachar · builder profile = builder perfil
` + resumenRun

// comandoAlias maps an English command to its Spanish name.
var comandoAlias = map[string]string{
	"life": "vida", "dispatch": "despachar", "metrics": "metricas", "learn": "aprender", "models": "modelos",
}

// subAlias maps, per Spanish command, an English subcommand to its Spanish name.
var subAlias = map[string]map[string]string{
	"vida":    {"register": "registrar", "close": "cerrar"},
	"builder": {"profile": "perfil"},
}

// flagAlias maps, per Spanish command, an English flag to its Spanish name.
var flagAlias = map[string]map[string]string{
	"ticket":   {"--capabilities": "--capacidades"},
	"vida":     {"--purpose": "--proposito", "--for-owner": "--para-owner"},
	"aprender": {"--evidence": "--evidencia"},
}

// flagsConValor lists, per Spanish command, the flags (Spanish names) that take the next token as their
// value: that token is a value, never a flag name, so it is never rewritten.
var flagsConValor = map[string][]string{
	"ticket":   {"--repo", "--capacidades", "-o"},
	"vida":     {"--panel", "--proposito", "--para-owner", "--cwd", "--transcripts", "--cada"},
	"aprender": {"--evidencia", "--fuente"},
}

// enEspanol rewrites the English aliases in args to the Spanish names the handlers read, so an alias
// reaches the same handler and the same worker rules. args is never modified.
func enEspanol(args []string) []string {
	if len(args) == 0 {
		return args
	}
	out := append([]string(nil), args...)
	if es, ok := comandoAlias[out[0]]; ok {
		out[0] = es
	}
	if len(out) > 1 {
		if es, ok := subAlias[out[0]][out[1]]; ok {
			out[1] = es
		}
	}
	flags := flagAlias[out[0]]
	for i := 1; i < len(out); i++ {
		if out[i] == "--" {
			break
		}
		nombre, valor, conIgual := strings.Cut(out[i], "=")
		if es, ok := flags[nombre]; ok {
			nombre = es
			if conIgual {
				out[i] = es + "=" + valor
			} else {
				out[i] = es
			}
		}
		if !conIgual && slices.Contains(flagsConValor[out[0]], nombre) {
			i++ // the next token is this flag's value
		}
	}
	return out
}
