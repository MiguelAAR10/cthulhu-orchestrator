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
	for i, word := range words {
		// Disambiguate each occurrence so a second, independent mention
		// still contributes its specialist. Keep the original words for
		// intent, negation and all risk signals.
		if describesBackend(words[i:]) {
			seen["backend"] = true
			continue
		}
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
		hints{"learning", "explica explícame explicame entender aprender comprender saber cómo qué why explain muéstrame muestrame enséñame enseñame demo"},
		hints{"research", "investiga investigar compara comparar investigación investigacion research explora explorar alternativas"},
		hints{"fix", "arregla arreglar corrige corregir cambia cambiar repara reparar fix"},
		hints{"feature", "implementa implementar crea crear conecta conectar construye construir añade agregar agrega integrar desarrollar build feature diseña diseñar incorpora incorporar"},
	)
	// A concrete symptom or desired outcome can stand on its own. Do not
	// infer a second intent from the object of a question or investigation.
	if len(intents) == 0 {
		if has("prueba pruebas testing verifica verificar comprueba comprobar valida validar") {
			intents = []string{"research"}
		} else if has("falla fallan roto rota") || has("no") && !has("quiero necesito necesitamos queremos gustaría gustaria") {
			intents = []string{"fix"}
		} else if has("quiero necesito necesitamos queremos gustaría gustaria") && len(words) > 1 {
			intents = []string{"feature"}
		}
	}
	// "Corrige el botón que no guarda" negates the observed behaviour.
	// Keep ambiguous instructions and negated actions out of the work queue.
	uncertain := len(intents) != 1 || has("nunca evita prohibido")
	for i, word := range words {
		if word != "no" {
			continue
		}
		if uncertain || (intents[0] != "fix" && intents[0] != "learning") || !observedFailure(words, i) {
			uncertain = true
			break
		}
	}
	if uncertain {
		fmt.Fprintln(errs, "Intención incierta. ¿Qué resultado concreto necesitas primero?")
		return 2
	}
	args := []string{"--route", intents[0]}
	domains := matches(specialistHints...)
	risks := matches(hints{"data", "datos privacidad personales salud"},
		hints{"auth", "acceso permisos autenticación autenticacion login contraseña seguridad"},
		hints{"money", "pago pagos cobro cobros reembolso dinero factura facturas"},
		hints{"external", "integrar conecta conectar externo externa webhook"},
		hints{"schema", "esquema migración migracion migraciones"},
		hints{"irreversible", "eliminar borrar irreversible"},
	)
	if len(domains) > 0 {
		args = append(args, "--domain", strings.Join(domains, ","))
	}
	if len(risks) > 0 {
		args = append(args, "--risk", strings.Join(risks, ","))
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
	selection, err := brainForNeed(need)
	if err != nil {
		selection = brainSelection{Bound: true, Blocked: "no se pudo verificar el Brain vinculado"}
	}
	return routeWithBrain(args, out, errs, sha, selection)
}

// Only accept "no" as part of a symptom, never as a negated instruction.
func observedFailure(words []string, i int) bool {
	if i == 0 || i+1 >= len(words) {
		return false
	}
	switch words[i+1] {
	case "guarda", "funciona", "abre", "carga", "responde", "aparece", "envía", "envia":
	default:
		return false
	}
	switch words[i-1] {
	case "que":
		return i >= 2
	case "botón", "boton", "formulario", "pantalla", "panel", "api", "servidor", "chatbot", "agente", "asistente", "aplicación", "aplicacion", "app":
		return true
	}
	return false
}

// A data model is not evidence of an LLM. A design can refer to an API
// or storage contract without involving a rendered surface.
func describesBackend(words []string) bool {
	if len(words) < 3 {
		return false
	}
	switch words[0] {
	case "modelo", "modelos":
		return words[1] == "de" && (words[2] == "datos" || words[2] == "dominio")
	case "diseño":
		if words[1] != "de" && words[1] != "del" {
			return false
		}
		target := words[2:]
		if len(target) > 1 && (target[0] == "la" || target[0] == "una" || target[0] == "un") {
			target = target[1:]
		}
		switch target[0] {
		case "modelo", "modelos":
			return describesBackend(target)
		case "base":
			return len(target) > 2 && target[1] == "de" && target[2] == "datos"
		case "api", "esquema", "servidor", "backend", "cola", "servicio":
			return true
		}
	}
	return false
}

type hints struct{ name, keys string }

var specialistHints = []hints{{"ui", "interfaz pantalla diseño botón boton color frontend ui ux formulario página pagina panel componente menú menu accesibilidad pantallas formularios páginas paginas botones paneles dashboard"},
	{"backend", "api servidor backend datos sql cache caché webhook endpoint servicio endpoints servicios migración migracion migraciones cola colas worker workers supervisor job jobs reintento reintentos persistencia concurrencia"},
	{"ai", "modelo modelos agente agentes chatbot ia ai llm prompt prompts asistente mcp asistentes chatbots llms langgraph"},
	{"production", "producción produccion despliegue deploy"},
	{"recovery", "heredado heredada legacy discrepancias contradictorios"},
}
