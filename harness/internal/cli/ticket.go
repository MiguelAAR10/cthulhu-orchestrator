package cli

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"unicode/utf8"

	"orq/internal/config"
	"orq/internal/orqdir"
	"orq/internal/ticket"
)

const usoTicket = `usage: orq ticket check [--ready] [--repo PATH] TICKET.md
         exit 0 complete (a complete draft too) · 1 a problem, each one named with its section · 2 unreadable input or a wrong call
         --ready     exit 0 only when complete, approved by the Owner, and the approval is current
         --repo PATH every backticked path in the Acceptance criterion or the Flow must exist in PATH (a missing one is a warning)
       orq ticket check --capabilities capabilities.json   (alias --capacidades; external skills: drift is a warning, exit 0; 2 unreadable)
       orq ticket canvas TICKET.md [-o OUT.html]          (the Owner's page, generated from the ticket; a fix gets none)`

// runTicket validates a ticket file against the Owner's format. Exit 0 complete, 1 incomplete
// (every problem named with its section), 2 unreadable input or a wrong call: 1 always means the
// ticket, never the call. Warnings (models, ungrounded paths) never change the exit code.
func runTicket(args []string, stdout, stderr io.Writer) int {
	if len(args) > 0 && args[0] == "canvas" {
		return runCanvas(args[1:], stdout, stderr)
	}
	if len(args) == 3 && args[0] == "check" && args[1] == "--capacidades" {
		return runCapacidades(args[2], stdout, stderr)
	}
	if len(args) < 2 || args[0] != "check" {
		fmt.Fprintln(stderr, usoTicket)
		return 2
	}
	ready, repo, ruta := false, "", ""
	for i := 1; i < len(args); i++ {
		switch a := args[i]; {
		case a == "--ready":
			ready = true
		case a == "--repo" && i+1 < len(args):
			i++
			repo = args[i]
		case strings.HasPrefix(a, "-") || ruta != "":
			fmt.Fprintln(stderr, usoTicket)
			return 2
		default:
			ruta = a
		}
	}
	if ruta == "" {
		fmt.Fprintln(stderr, usoTicket)
		return 2
	}
	if repo != "" {
		if st, err := os.Stat(repo); err != nil || !st.IsDir() {
			fmt.Fprintf(stderr, "orq ticket check: --repo %s is not a directory\n", repo)
			return 2
		}
	}
	raw, err := leerTicket(ruta)
	if err != nil {
		fmt.Fprintf(stderr, "orq ticket check: %v\n", err)
		return 2
	}
	root, _ := orqdir.Root() // outside a repository only the user layer counts
	owner, errOwner := config.Owner(root)
	// The models catalog is read only when the ticket names models, and a bad one is a warning:
	// models are a suggestion and never block a ticket.
	var (
		cfg      config.Config
		errCfg   error
		cargada  bool
		avisoCfg string
	)
	modelos := func(nombre, rol string) (bool, error) {
		if !cargada {
			cfg, errCfg = config.Cargar(root)
			cargada = true
			if errCfg != nil {
				avisoCfg = fmt.Sprintf("cannot read the models catalog (%v); models not checked", errCfg)
			}
		}
		if errCfg != nil {
			return false, nil
		}
		err := cfg.Modelos.Usable(nombre, rol)
		return err != nil && cfg.Modelos.Desconocido(err), err
	}
	r := ticket.Check(string(raw), ticket.Opciones{Modelos: modelos, Owner: owner})
	if r.Estado == "approved" && errOwner != nil {
		fmt.Fprintf(stderr, "orq ticket check: cannot read who the Owner is: %v\n", errOwner)
		return 2
	}
	avisos := r.Avisos
	if avisoCfg != "" {
		avisos = append([]ticket.Hallazgo{{Seccion: "Models per role", Problema: avisoCfg}}, avisos...)
	}
	if repo != "" {
		for _, p := range ticket.Rutas(string(raw)) {
			donde := p
			if !filepath.IsAbs(p) {
				donde = filepath.Join(repo, p)
			}
			if _, err := os.Stat(donde); err != nil {
				avisos = append(avisos, ticket.Hallazgo{Seccion: "Grounding", Problema: fmt.Sprintf("`%s` is cited in the Acceptance criterion or the Flow but does not exist in %s", p, repo)})
			}
		}
	}
	for _, a := range avisos {
		fmt.Fprintf(stdout, "warning: %s\n", a)
	}
	if !r.Completo() {
		fmt.Fprintf(stdout, "ticket incomplete: %s\n", ruta)
		for _, h := range r.Hallazgos {
			fmt.Fprintf(stdout, "  %s\n", h)
		}
		fmt.Fprintf(stdout, "%d problem(s); the template is templates/ticket.md\n", len(r.Hallazgos))
		return 1
	}
	aprobador := ""
	if errOwner == nil {
		aprobador = " · approver " + owner
	}
	if ready && !r.Listo() {
		fmt.Fprintf(stdout, "ticket not ready: %s · status %s · revision %s%s\n", ruta, r.Estado, r.Revision, aprobador)
		fmt.Fprintln(stdout, "  Status: --ready needs status approved, by the Owner, on this revision; a draft is not handed off")
		return 1
	}
	estado := "complete"
	if ready {
		estado = "ready"
	}
	fmt.Fprintf(stdout, "ticket %s: %s · status %s · ceremony %s · revision %s%s\n", estado, ruta, r.Estado, r.Ceremonia, r.Revision, aprobador)
	return 0
}

// runCapacidades compares each external skill's SKILL.md with the digest recorded in capabilities.json.
// It only reads. A changed or missing skill is a warning and exit 0: re-read it before relying on it.
func runCapacidades(ruta string, stdout, stderr io.Writer) int {
	raw, err := leerTicket(ruta)
	if err != nil {
		fmt.Fprintf(stderr, "orq ticket check --capabilities: %v\n", err)
		return 2
	}
	cs, err := ticket.LeerCapacidades(raw)
	if err != nil {
		fmt.Fprintf(stderr, "orq ticket check --capabilities: %s: %v\n", ruta, err)
		return 2
	}
	avisos := 0
	for _, c := range cs {
		actual, err := c.Digest()
		switch {
		case err != nil:
			avisos++
			fmt.Fprintf(stdout, "warning: %s: cannot read %s (%v)\n", c.Name, c.Archivo(), err)
		case actual != c.SHA256:
			avisos++
			fmt.Fprintf(stdout, "warning: %s: SKILL.md changed since %s (recorded %s…, now %s…); re-read it before relying on it, then record the new digest\n",
				c.Name, c.Recorded, c.SHA256[:12], actual[:12])
		default:
			fmt.Fprintf(stdout, "ok       %s · %s · recorded %s\n", c.Name, c.Origin, c.Recorded)
		}
	}
	fmt.Fprintf(stdout, "%d external skill(s), %d warning(s)\n", len(cs), avisos)
	return 0
}

// maxTicket bounds what is read: a ticket is a page of Markdown, not a data dump.
const maxTicket = 1 << 20

func leerTicket(ruta string) ([]byte, error) {
	st, err := os.Stat(ruta)
	if err != nil {
		return nil, err
	}
	if !st.Mode().IsRegular() {
		return nil, fmt.Errorf("%s is not a regular file", ruta)
	}
	if st.Size() > maxTicket {
		return nil, fmt.Errorf("%s is %d bytes; a ticket is at most %d", ruta, st.Size(), maxTicket)
	}
	raw, err := os.ReadFile(ruta)
	if err != nil {
		return nil, err
	}
	if !utf8.Valid(raw) || bytes.IndexByte(raw, 0) >= 0 {
		return nil, fmt.Errorf("%s is not UTF-8 text", ruta)
	}
	return raw, nil
}

// runModelos shows the models catalog: the proposal for each role with its reason, the
// key-decision-only models, and every subscription with what is available. --json is for the skill.
func runModelos(args []string, stdout, stderr io.Writer) int {
	comoJSON := len(args) == 1 && args[0] == "--json"
	if len(args) > 1 || len(args) == 1 && !comoJSON {
		fmt.Fprintln(stderr, "usage: orq modelos [--json]")
		return 1
	}
	root, _ := orqdir.Root()
	cfg, err := config.Cargar(root)
	if err != nil {
		fmt.Fprintln(stderr, "orq:", err)
		return 1
	}
	m := cfg.Modelos
	var props []config.Propuesta
	for _, rol := range config.RolesModelo {
		p, _ := m.Proponer(rol)
		props = append(props, p)
	}
	if comoJSON {
		enc := json.NewEncoder(stdout)
		enc.SetIndent("", "  ")
		enc.Encode(struct {
			Propuestas    []config.Propuesta            `json:"propuestas"`
			DecisionClave []string                      `json:"decision_clave"`
			Suscripciones map[string]config.Suscripcion `json:"suscripciones"`
		}{props, m.DecisionClave(), m.Suscripciones})
		return 0
	}
	fmt.Fprintln(stdout, "proposal per role (suggestion; configurable: the Owner may pick another model or none, nothing is blocked;")
	fmt.Fprintln(stdout, "only available models are offered, the first one is proposed):")
	for _, p := range props {
		if p.Modelo == "" {
			fmt.Fprintf(stdout, "  %-7s none available\n", p.Rol)
			continue
		}
		alt := ""
		if len(p.Alternativas) > 0 {
			alt = " · also " + strings.Join(p.Alternativas, ", ")
		}
		fmt.Fprintf(stdout, "  %-7s %-22s %s%s\n", p.Rol, p.Suscripcion+"/"+p.Modelo, p.Motivo, alt)
	}
	if dc := m.DecisionClave(); len(dc) > 0 {
		fmt.Fprintf(stdout, "one key decision only (name the decision and tell the Owner first): %s\n", strings.Join(dc, ", "))
	}
	fmt.Fprintln(stdout, "\nsubscriptions:")
	for _, sn := range nombresOrdenados(m.Suscripciones) {
		s := m.Suscripciones[sn]
		marcas := []string{"cli " + s.CLI, disponible(s.Activa())}
		if s.SoloLectura {
			marcas = append(marcas, "read-only")
		}
		if s.SoloDecisionClave {
			marcas = append(marcas, "key decision only")
		}
		fmt.Fprintf(stdout, "  %s (%s)\n", sn, strings.Join(marcas, ", "))
		for _, mn := range nombresOrdenados(s.Modelos) {
			mc := s.Modelos[mn]
			var roles []string
			for _, rol := range config.RolesModelo {
				if r := mc.Roles[rol]; r > 0 {
					roles = append(roles, fmt.Sprintf("%s:%d", rol, r))
				}
			}
			fmt.Fprintf(stdout, "    %-15s %-13s %-30s %s\n", mn, disponible(mc.Activo()), strings.Join(roles, " "), mc.Nota)
		}
	}
	fmt.Fprintln(stdout, "\nchange it in the modelos block of the user or project config (orq2 only); see orq config ver for the files")
	return 0
}

func disponible(b bool) string {
	if b {
		return "available"
	}
	return "not available"
}

func nombresOrdenados[V any](m map[string]V) []string {
	ns := make([]string, 0, len(m))
	for n := range m {
		ns = append(ns, n)
	}
	slices.Sort(ns)
	return ns
}
