package app

import (
	"context"
	"crypto/sha256"
	"fmt"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"strings"

	"orq/internal/config"
	"orq/internal/gitx"
	"orq/internal/ticket"
)

var deliverySHA = regexp.MustCompile(`^[0-9a-f]{40}$`)
var deliveryDigest = regexp.MustCompile(`^[0-9a-f]{64}$`)
var repositoryName = regexp.MustCompile(`^[A-Za-z0-9_.-]+/[A-Za-z0-9_.-]+$`)
var ticketNumber = regexp.MustCompile(`^[0-9]+`)
var lineNumber = regexp.MustCompile(`:[0-9]+$`)
var codeToken = regexp.MustCompile("\x60([^\x60]+)\x60")
var endZones = regexp.MustCompile(`(?:^|[.!?][[:space:]]+)Nothing\b`)
var shellFence = regexp.MustCompile("^(\x60{3,}|~{3,})")
var globEscapes = strings.NewReplacer("\\", "\\\\", "?", "\\?", "[", "\\[")

func (d *delivery) admit() *deliveryGuard {
	if !d.validBranch(d.Base) {
		return guard("base-unreadable", "invalid base branch")
	}
	origin, err := d.originURL()
	if err != nil {
		return guard("base-unreadable", "could not resolve origin")
	}
	d.origin = origin
	base, err := d.fetchHistory(false)
	if err != nil {
		return guard("base-unreadable", "could not fetch origin/"+d.Base)
	}
	d.baseSHA = base
	if !d.matchesOrigin() {
		return guard("repo", "origin does not match --repo")
	}
	if g := d.matchCandidate(); g != nil {
		return g
	}
	push, err := d.gh("api", "repos/"+d.Repo, "--jq", ".permissions.push")
	if err != nil || strings.TrimSpace(string(push)) != "true" {
		return guard("gh-account", "active account cannot push to the repository")
	}
	if g := d.checkReceipt(); g != nil {
		return g
	}
	return d.checkTicket()
}

func (d *delivery) validBranch(branch string) bool {
	if strings.HasPrefix(branch, "-") {
		return false
	}
	_, err := d.git("check-ref-format", "refs/heads/"+branch)
	return err == nil
}

func (d *delivery) matchesOrigin() bool {
	if !repositoryName.MatchString(d.Repo) {
		return false
	}
	push, err := d.git("remote", "get-url", "--push", "--all", "origin")
	if err != nil {
		return false
	}
	for _, out := range []string{d.origin, push} {
		url := strings.TrimSuffix(out, ".git")
		if strings.ContainsRune(url, '\n') || !(strings.HasSuffix(url, "/"+d.Repo) || strings.HasSuffix(url, ":"+d.Repo)) {
			return false
		}
	}
	return true
}

func (d *delivery) matchCandidate() *deliveryGuard {
	if !deliverySHA.MatchString(d.SHA) || !d.validBranch(d.Branch) || d.Branch == d.Base {
		return guard("sha", "expected a full SHA and a candidate branch distinct from the base")
	}
	ctx, cancel := context.WithTimeout(d.ctx, d.Timeout)
	defer cancel()
	if err := gitx.RechazarSuperficial(ctx, d.root); err != nil {
		return guard("shallow", "the Orchestrator checkout must have complete history")
	}
	if d.From != "" {
		clone, err := filepath.Abs(d.From)
		if err != nil {
			return guard("sha", "could not resolve the builder clone")
		}
		ref := "refs/heads/" + d.Branch
		if _, err := d.git("fetch", "--no-tags", "--recurse-submodules=no", clone, ref+":"+ref); err != nil {
			return guard("sha", "could not fetch the candidate branch from the builder clone")
		}
	}
	raw, err := os.ReadFile(d.Receipt)
	if err != nil || !receiptCommit(raw, d.SHA) {
		return guard("sha", "receipt commit does not match --sha")
	}
	d.receipt = raw
	tip, err := d.git("rev-parse", "--verify", "refs/heads/"+d.Branch+"^{commit}")
	if err != nil || tip != d.SHA {
		return guard("sha", "candidate branch tip does not match --sha")
	}
	return nil
}

func receiptCommit(raw []byte, sha string) bool {
	value := evidenceLine(raw, "**Commit:**")
	if value == sha {
		return true
	}
	return value == "`"+sha+"`" || strings.HasPrefix(value, "`"+sha+"` on ")
}

func (d *delivery) checkReceipt() *deliveryGuard {
	if unwrapCode(evidenceLine(d.receipt, "**Verify command:**")) != "make ci" {
		return guard("verify-command", "receipt must name make ci")
	}
	brief, err := os.ReadFile(d.Brief)
	declared := evidenceLine(d.receipt, "**Builder brief:**")
	briefHash, ok := strings.CutPrefix(declared, "sha256 ")
	if err != nil || !ok || unwrapCode(briefHash) != digest(brief) {
		return guard("brief-sha", "receipt hash does not match the builder brief")
	}
	mode := unwrapCode(evidenceLine(d.receipt, "**Mode:**"))
	if mode != "trusted-local" && mode != "isolated" {
		return guard("mode", "receipt must name trusted-local or isolated")
	}
	return nil
}

func (d *delivery) checkTicket() *deliveryGuard {
	if !relativeDeliveryPath(d.Ticket) || !strings.HasPrefix(d.Ticket, "tickets/") {
		return guard("ticket-not-ready", "expected a repository-relative ticket path under tickets/")
	}
	raw, err := d.authorityBytes("show", d.baseSHA+":"+d.Ticket)
	owner, ownerErr := config.Owner(d.root)
	if err != nil || ownerErr != nil {
		return guard("ticket-not-ready", "could not read the trusted ticket or the configured Owner")
	}
	checked := ticket.Check(string(raw), ticket.Opciones{Owner: owner})
	d.revision = checked.Revision
	// Keep the line-specific syntax error when another ticket check also rejects the body.
	d.businessID, err = ticket.BusinessEvidence(string(raw))
	if err != nil {
		return guard("ticket-not-ready", err.Error())
	}
	if !checked.Listo() {
		return guard("ticket-not-ready", "ticket on origin/"+d.Base+" is not approved at this revision")
	}
	d.fix = checked.Ceremonia == "fix"
	d.number = ticketNumber.FindString(path.Base(d.Ticket))
	d.title = ticketTitle(string(raw), d.Ticket)
	return d.checkScope(ticketZones(string(raw)))
}

func (d *delivery) checkScope(zones []string) *deliveryGuard {
	if len(zones) == 0 {
		return guard("zone-missing", "the approved ticket has no builder paths")
	}
	narrow := make([]string, 0, len(d.Zones))
	for _, requested := range d.Zones {
		z := strings.TrimSuffix(requested, "/")
		if !relativeDeliveryPath(z) || !inZones(zones, z) {
			return guard("zone-widens", displayPath(requested))
		}
		narrow = append(narrow, z)
	}
	if err := d.importCandidate(); err != nil {
		return guard("scope", "could not import the exact candidate into the private history store")
	}
	files, err := d.authorityBytes("diff", "--no-ext-diff", "--no-renames", "--ignore-submodules=none", "--name-only", "-z", d.baseSHA+"..."+d.SHA, "--")
	if err != nil {
		return guard("scope", "could not read changed paths")
	}
	for file := range strings.SplitSeq(strings.TrimSuffix(string(files), "\x00"), "\x00") {
		if file == "" {
			continue
		}
		group := protectedGroup(file)
		if group != "" && !protectedAllowed(zones, group, file) {
			return guard("protected-path", displayPath(file))
		}
		if !inZones(zones, file) || len(narrow) > 0 && !inZones(narrow, file) {
			return guard("scope", displayPath(file))
		}
	}
	return nil
}

func ticketTitle(raw, fallback string) string {
	for line := range strings.SplitSeq(raw, "\n") {
		if title, ok := strings.CutPrefix(strings.TrimSpace(line), "# "); ok {
			return title
		}
	}
	return fallback
}

func ticketZones(raw string) []string {
	for _, line := range deliveryLines([]byte(raw)) {
		marker, text, _ := strings.Cut(strings.TrimSpace(line), " ")
		switch marker {
		case "-", "*", "+":
		default:
			continue
		}
		text, ok := strings.CutPrefix(strings.TrimSpace(text), "Builder zone:")
		if !ok {
			continue
		}
		text = strings.TrimSpace(text)
		if stop := endZones.FindStringIndex(text); stop != nil {
			text = text[:stop[0]]
		}
		var zones []string
		for _, match := range codeToken.FindAllStringSubmatch(text, -1) {
			token := lineNumber.ReplaceAllString(match[1], "")
			z := strings.TrimSuffix(token, "/")
			if (strings.ContainsAny(token, "/.") || z == "Makefile") && relativeDeliveryPath(z) && !strings.ContainsAny(z, " \t") {
				zones = append(zones, z)
			}
		}
		return zones
	}
	return nil
}

func relativeDeliveryPath(p string) bool {
	return p != "" && p != "." && p != ".." && !strings.HasPrefix(p, "../") && !path.IsAbs(p) && path.Clean(p) == p
}

func inZones(zones []string, name string) bool {
	for _, zone := range zones {
		if zoneAllows(zone, name) {
			return true
		}
	}
	return false
}

func zoneAllows(zone, name string) bool {
	if !strings.Contains(zone, "*") {
		return name == zone || strings.HasPrefix(name, zone+"/")
	}
	return matchZone(strings.Split(zone, "/"), strings.Split(name, "/"))
}

func matchZone(pattern, name []string) bool {
	for len(pattern) != 0 {
		part := pattern[0]
		pattern = pattern[1:]
		if part == "**" {
			for i := range len(name) + 1 {
				if matchZone(pattern, name[i:]) {
					return true
				}
			}
			return false
		}
		if len(name) == 0 || name[0] == "**" {
			return false
		}
		ok, _ := path.Match(globEscapes.Replace(part), name[0])
		if !ok {
			return false
		}
		name = name[1:]
	}
	return len(name) == 0
}

// Business contracts are agreed on the trusted base, like tickets. A builder
// could otherwise pass the current replay while removing another ticket's
// obligations from the next base. An unnumbered ticket uses the parent path.
var businessContractPath = regexp.MustCompile(`^docs/deliveries/([0-9]+/)?business[.](json|sh)$`)

func protectedGroup(file string) string {
	if businessContractPath.MatchString(file) {
		return "docs/deliveries"
	}
	for _, group := range []string{"tickets", ".github", "Makefile", "criteria"} {
		if file == group || strings.HasPrefix(file, group+"/") {
			return group
		}
	}
	const prefix = ".agents/skills/verify-"
	if strings.HasPrefix(file, prefix) {
		return prefix
	}
	return ""
}

func protectedAllowed(zones []string, group, file string) bool {
	if group == "tickets" || group == "docs/deliveries" {
		return false
	}
	for _, zone := range zones {
		if (zone == group || strings.HasPrefix(zone, group+"/") || group == ".agents/skills/verify-" && strings.HasPrefix(zone, group)) && zoneAllows(zone, file) {
			return true
		}
	}
	return false
}

func displayPath(p string) string {
	if strings.ContainsAny(p, "\r\n\t") {
		return fmt.Sprintf("%q", p)
	}
	return p
}

func evidenceLine(raw []byte, label string) string {
	var found []string
	for _, line := range deliveryLines(raw) {
		line = strings.TrimSpace(line)
		if strings.HasPrefix(label, "**") {
			line = strings.TrimPrefix(line, "- ")
		}
		if val, ok := strings.CutPrefix(line, label); ok {
			found = append(found, strings.TrimSpace(val))
		}
	}
	if len(found) == 1 {
		return found[0]
	}
	return ""
}

func deliveryLines(raw []byte) []string {
	var result []string
	inCode := false
	for line := range strings.SplitSeq(string(raw), "\n") {
		if shellFence.MatchString(strings.TrimSpace(line)) {
			inCode = !inCode
			continue
		}
		if !inCode {
			result = append(result, line)
		}
	}
	return result
}

func unwrapCode(value string) string {
	if len(value) >= 2 && value[0] == '`' && value[len(value)-1] == '`' {
		return value[1 : len(value)-1]
	}
	return value
}

func digest(raw []byte) string { return fmt.Sprintf("%x", sha256.Sum256(raw)) }
