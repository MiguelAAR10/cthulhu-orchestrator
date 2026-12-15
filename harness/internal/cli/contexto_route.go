package cli

import (
	"bytes"
	"flag"
	"fmt"
	"io"
	"slices"
	"strings"

	"orq/internal/app"
	"orq/internal/ticket"
)

func runContextoRoute(args []string, out, errs io.Writer) int {
	return routeContext(args, out, errs, "")
}
func routeContext(args []string, out, errs io.Writer, sha string) int {
	return routeWithBrain(args, out, errs, sha, brainSelection{})
}
func routeWithBrain(args []string, out, errs io.Writer, sha string, selection brainSelection) int {
	fs := flag.NewFlagSet("contexto", flag.ContinueOnError)
	fs.SetOutput(errs)
	intent := fs.String("route", "", "meeting | learning | research | fix | feature")
	scope := fs.String("scope", "unknown", "greenfield | brownfield | small (brownfield, un Given/When/Then concreto, un repo, ≤3 archivos, sin decisión abierta)")
	risk := fs.String("risk", "unknown", "none o "+strings.Join(ticket.Riesgos, ","))
	domains := fs.String("domain", "", "ui,backend,ai,production,recovery")
	brain := fs.String("brain", "", "directorio local de un proyecto Brain")
	project := fs.String("project", "", "id del README del proyecto")
	topic := fs.String("topic", "", "etiqueta exacta")
	if err := fs.Parse(args); err != nil {
		return 2
	}
	// Repeating a flag must never silently erase a risk or change the project.
	count := 0
	for _, arg := range args {
		if strings.HasPrefix(arg, "-") {
			count++
		}
	}
	risks := strings.Split(*risk, ",")
	areas := strings.Split(*domains, ",")
	if fs.NArg() != 0 || count != fs.NFlag() || !slices.Contains([]string{"meeting", "learning", "research", "fix", "feature"}, *intent) ||
		!slices.Contains([]string{"small", "brownfield", "greenfield", "unknown"}, *scope) ||
		(*risk != "none" && *risk != "unknown" && !validRouteList(risks, ticket.Riesgos)) ||
		(*domains != "" && !validRouteList(areas, []string{"ui", "backend", "ai", "production", "recovery"})) {
		fs.Usage()
		return 2
	}

	if *brain != "" || *topic != "" || *project != "" {
		var err error
		selection, err = brainByTopic(*brain, *project, *topic)
		if err != nil {
			fmt.Fprintln(errs, err)
			return 2
		}
	}
	cards := selection.Render()
	if selection.Blocked != "" && (*intent == "feature" || *intent == "fix") {
		fmt.Fprint(errs, cards)
		return 2
	}
	var summary bytes.Buffer
	target := out
	if sha != "" {
		out = &summary
	}
	route := *intent
	specialists := []string{*intent}
	var criteria []string
	fmt.Fprintf(out, "%s → ", *intent)
	switch *intent {
	case "meeting":
		fmt.Fprintln(out, "reunión · Identifica fecha, origen, temas, propuestas y preguntas. Guardar o publicar requiere autorización aparte.")
	case "learning":
		fmt.Fprintln(out, "answer · Explica en español con código y pruebas en disco (path:line). Solo lectura, sin ticket.")
	case "research":
		fmt.Fprintln(out, "investigación · Contrasta fuentes, fecha, evidencia y límites. Separa hipótesis de hechos. Sin ticket.")
	default:
		route, specialists, criteria = deliveryRoute(out, *scope, *risk, areas)
	}
	fmt.Fprintf(out, "Especialistas sugeridos · %s\n", strings.Join(specialists, ", "))
	fmt.Fprintln(out, "Solo orientación, sin permisos. Prevalecen el ticket aprobado vigente y sus decisiones. Ante conflicto, cita ambas fuentes y consulta al Owner.")
	if sha != "" {
		if err := app.RecordWorkflow(sha, "ruta", map[string]any{
			"intent": *intent, "route": route, "brain": selection.Bound, "refs": len(selection.Cards), "selection": selection.Digest, "incomplete": selection.Blocked != "",
			"specialists": strings.Join(specialists, ","), "criteria": strings.Join(criteria, ","),
		}); err != nil {
			fmt.Fprintln(errs, err)
			return 2
		}
		if _, err := summary.WriteTo(target); err != nil {
			fmt.Fprintln(errs, err)
			return 2
		}
	}
	fmt.Fprint(target, cards)
	return 0
}

func validRouteList(values, allowed []string) bool {
	for _, value := range values {
		if !slices.Contains(allowed, value) {
			return false
		}
	}
	return true
}

func deliveryRoute(out io.Writer, scope, risk string, areas []string) (string, []string, []string) {
	ceremony := "slice"
	if scope == "greenfield" {
		ceremony = "project"
	} else if scope == "small" && risk == "none" {
		ceremony = "fix"
	}
	fmt.Fprintf(out, "%s · scope=%s risk=%s · skills/cthulhu/ceremonies.md\n", ceremony, scope, risk)
	if scope == "unknown" || risk == "unknown" {
		fmt.Fprintln(out, "Aclara alcance y riesgo antes de cerrar la ruta. Greenfield exige project. Una slice con riesgo exige ADR.")
	}
	if slices.Contains(areas, "ui") {
		fmt.Fprintln(out, "Comprueba el estado afectado en el dispositivo del usuario y registra la evidencia.")
	}
	var specialists, criteria []string
	selectSpecialist := func(role, file string) {
		specialists = append(specialists, role)
		criteria = append(criteria, file)
	}
	if ceremony == "fix" {
		fmt.Fprintln(out, "Confirma el resultado esperado y reproduce el fallo o cambio con datos reales. Máximo tres preguntas.")
	} else {
		fmt.Fprintln(out, "Contrasta docs/PRODUCT.md y docs/BACKLOG.md. Aclara actores, permisos, efectos y exclusiones antes de proponer opciones.")
		selectSpecialist("product", "product")
	}
	for _, d := range []struct{ key, role, file string }{
		{"ui", "frontend", "frontend-ux"},
		{"backend", "backend", "backend"},
		{"ai", "ai", "ai-agents"},
		{"recovery", "recovery", "brownfield-recovery"},
	} {
		if slices.Contains(areas, d.key) {
			selectSpecialist(d.role, d.file)
		}
	}
	selectSpecialist("quality", "quality-testing")
	// Slices and projects require an NFR.
	if ceremony != "fix" || slices.Contains(areas, "production") {
		selectSpecialist("production", "production")
	}
	fmt.Fprintf(out, "Ticket · %s\n", strings.Join(ticket.Requeridas(ceremony, risk != "unknown" && risk != "none"), ", "))
	fmt.Fprintf(out, "Entrega · criteria/%s.md\n", strings.Join(criteria, ".md, criteria/"))
	fmt.Fprintln(out, "Antes de construir verifica orq2 ticket check --ready <ticket>. Prueba roja primero y verifica el efecto observable.")
	fmt.Fprintln(out, "Comprensión · Identifica quién tiene el problema y qué resultado podrá comprobar. Conserva cada obligación crítica del ticket con su caso y evidencia, incluso sin referencias de Brain.")
	return ceremony, specialists, criteria
}
