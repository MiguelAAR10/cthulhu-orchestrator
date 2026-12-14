package cli

import (
	"fmt"
	"io"
	"strings"
	"unicode"

	"orq/internal/app"
)

// A suggestion only. A short request is never proof of small scope or low risk.
func workflowStart(need string, out, errs io.Writer, sha string) int {
	words := strings.FieldsFunc(strings.ToLower(need), func(r rune) bool { return !unicode.IsLetter(r) && !unicode.IsNumber(r) })
	seen := make(map[string]bool)
	for _, word := range words {
		seen[word] = true
	}
	has := func(options string) bool {
		for _, key := range strings.Fields(options) {
			if seen[key] {
				return true
			}
		}
		return false
	}
	type hints struct{ name, keys string }
	matches := func(groups ...hints) []string {
		var list []string
		for _, group := range groups {
			if has(group.keys) {
				list = append(list, group.name)
			}
		}
		return list
	}
	intents := matches(
		hints{"meeting", "reunión reunion transcripción transcripcion meeting acta"},
		hints{"learning", "explica explícame explicame entender aprender cómo qué why explain"},
		hints{"research", "investiga investigar compara comparar investigación investigacion research"},
		hints{"fix", "arregla arreglar corrige corregir cambia cambiar repara reparar fix"},
		hints{"feature", "implementa implementar crea crear conecta conectar construye construir añade agregar agrega integrar desarrollar build feature"},
	)
	// "Corrige el botón que no guarda" negates the observed behaviour.
	// Keep ambiguous instructions and negated actions out of the work queue.
	uncertain := len(intents) != 1 || has("nunca evita prohibido")
	for i, word := range words {
		if word != "no" {
			continue
		}
		if uncertain || intents[0] != "fix" || i < 2 || words[i-1] != "que" || i+1 >= len(words) {
			uncertain = true
			break
		}
		switch words[i+1] {
		case "guarda", "funciona", "abre", "carga", "responde", "aparece", "envía", "envia":
		default:
			uncertain = true
		}
	}
	if uncertain {
		fmt.Fprintln(errs, "Intención incierta. ¿Quieres registrar una reunión, entender, investigar, corregir o construir? Separa los objetivos antes de continuar.")
		return 2
	}
	args := []string{"--route", intents[0]}
	domains := matches(hints{"ui", "interfaz pantalla diseño botón boton color frontend ui"},
		hints{"backend", "api servidor backend datos"},
		hints{"ai", "modelo agente agentes chatbot ia ai"},
		hints{"production", "producción produccion despliegue deploy"},
	)
	risks := matches(hints{"data", "datos privacidad"},
		hints{"auth", "acceso permisos autenticación login"},
		hints{"money", "pago pagos cobro reembolso dinero"},
		hints{"external", "integrar conecta conectar externo externa"},
		hints{"schema", "esquema migración migracion"},
		hints{"irreversible", "eliminar borrar"},
	)
	if len(domains) > 0 {
		args = append(args, "--domain", strings.Join(domains, ","))
	}
	if len(risks) > 0 {
		args = append(args, "--risk", strings.Join(risks, ","))
	}
	topics := matches(hints{"brain", "brain memoria"},
		hints{"skills", "skill skills"},
		hints{"router", "router"},
		hints{"studio", "studio"},
		hints{"testing", "pruebas testing"},
	)
	topic := ""
	if len(topics) == 1 {
		topic = topics[0]
	} else if len(topics) == 0 && len(domains) == 1 {
		topic = domains[0]
	}
	if sha == "" {
		return routeContext(args, out, errs, "")
	}
	if intents[0] == "feature" {
		empty, err := app.WorkflowEmptyTree(sha)
		if err != nil {
			fmt.Fprintln(errs, err)
			return 2
		}
		if empty {
			args = append(args, "--scope", "greenfield")
		}
	}
	brain, err := brainArgs(topic)
	if err != nil {
		fmt.Fprintln(errs, err)
		return 2
	}
	return routeContext(append(args, brain...), out, errs, sha)
}
