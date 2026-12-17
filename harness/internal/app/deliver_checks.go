package app

import (
	"encoding/json"
	"os"
	"path"
	"strings"
)

func (d *delivery) integrationChecks() *DeliverResult {
	var missing []string
	for _, check := range []func() []*deliveryGuard{d.baseGuards, d.examGuards, d.businessGuards, d.githubGuards, d.reviewGuards} {
		for _, g := range check() {
			if d.Merge {
				refusal := d.refuse(g)
				return &refusal
			}
			missing = append(missing, g.name)
			if g.name == "ci-not-green" || d.businessID != "" && strings.HasPrefix(g.name, "business-") {
				missing[len(missing)-1] += ": " + g.reason
			}
		}
	}
	if len(missing) == 0 {
		return nil
	}
	return &DeliverResult{State: DeliverPublished, Waiting: missing, NoCriticalRuleDeclared: d.businessID == ""}
}

func (d *delivery) examGuards() []*deliveryGuard {
	if d.fix {
		return nil
	}
	var exam struct {
		SHA, Base, Clone string
		Command          []string
		ExitCode         *int   `json:"exit_code"`
		Hash             string `json:"exam_sha256"`
	}
	raw, err := os.ReadFile(d.artifact("exam", ".json"))
	if err != nil {
		return []*deliveryGuard{guard("exam-missing", "could not read the exam run record")}
	}
	if json.Unmarshal(raw, &exam) != nil {
		return []*deliveryGuard{guard("exam-failed", "invalid exam run record")}
	}
	if exam.SHA != d.SHA {
		return []*deliveryGuard{guard("exam-other-sha", "exam record names another commit")}
	}
	if exam.ExitCode == nil || *exam.ExitCode != 0 {
		return []*deliveryGuard{guard("exam-failed", "exam record must report exit code 0")}
	}
	if exam.Base != d.baseSHA {
		return []*deliveryGuard{guard("exam-other-base", "exam record must name the authorized base commit")}
	}
	if !examCommand(exam.Clone, exam.Command) {
		return []*deliveryGuard{guard("exam-command", "rerun the sealed exam with bash .exam.sh <absolute clone>")}
	}
	if !d.trustedExamHash(exam.Hash) {
		return []*deliveryGuard{guard("exam-hash", "exam hash does not match the sealed hash on origin/"+d.Base)}
	}
	return nil
}

func (d *delivery) trustedExamHash(hash string) bool {
	if d.number == "" || !deliveryDigest.MatchString(hash) {
		return false
	}
	ref := d.baseSHA + ":" + path.Join("docs/deliveries", d.number, "exam.sha256")
	raw, err := d.authorityBytes("show", ref)
	items := strings.Fields(string(raw))
	return err == nil && len(items) > 0 && items[0] == hash
}

func (d *delivery) baseGuards() []*deliveryGuard {
	current, err := d.fetchHistory(false)
	if err != nil {
		return []*deliveryGuard{guard("base-unreadable", "could not refresh origin/"+d.Base)}
	}
	fresh, err := d.ancestor(current, d.SHA)
	if err != nil {
		return []*deliveryGuard{guard("base-unreadable", "could not check the ancestry of origin/"+d.Base)}
	}
	if current != d.baseSHA || !fresh {
		return []*deliveryGuard{guard("base-moved", "origin/"+d.Base+" changed or is not contained in the candidate")}
	}
	return nil
}

func (d *delivery) githubGuards() []*deliveryGuard {
	required, g := d.requiredChecks()
	if g != nil {
		return []*deliveryGuard{g}
	}
	checks, err := d.readChecks()
	if err != nil || checks.HeadRefOID != d.SHA {
		return []*deliveryGuard{guard("ci-other-sha", "could not verify the exact pull request head")}
	}
	var missing []*deliveryGuard
	for _, name := range required {
		if !checks.successful(name) {
			missing = append(missing, guard("ci-not-green", displayPath(name)))
		}
	}
	if checks.MergeStateStatus != "CLEAN" {
		missing = append(missing, guard("not-mergeable", "pull request merge state is not CLEAN"))
	}
	return missing
}

func (d *delivery) reviewGuards() []*deliveryGuard {
	raw, err := os.ReadFile(d.artifact("review", ".md"))
	if err != nil {
		return []*deliveryGuard{guard("review-missing", "could not read the review")}
	}
	for _, rule := range []struct{ label, value, failure, reason string }{
		{"Commit:", d.SHA, "review-other-sha", "review names another commit"},
		{"Base:", d.baseSHA, "review-other-base", "review names another base"},
		{"Ticket revision:", d.revision, "review-other-revision", "review names another ticket revision"},
		{"Verdict:", "accept", "review-not-accept", "review does not accept this delivery"},
	} {
		if evidenceLine(raw, rule.label) != rule.value {
			return []*deliveryGuard{guard(rule.failure, rule.reason)}
		}
	}
	d.reviewHash = digest(raw)
	return nil
}
