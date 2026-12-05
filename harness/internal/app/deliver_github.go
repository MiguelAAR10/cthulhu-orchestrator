package app

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"path/filepath"
	"slices"
	"strconv"

	"orq/internal/ghx"
)

type deliveryPR struct {
	Number     int
	State      string
	HeadRefOID string
}

func (d *delivery) findPR() (bool, *deliveryGuard) {
	data, err := d.gh("pr", "list", "--repo", d.Repo, "--head", d.Branch, "--base", d.Base, "--state", "all", "--json", "number,state,headRefOid")
	var matches []deliveryPR
	if err != nil || json.Unmarshal(data, &matches) != nil || matches == nil {
		return false, guard("pr-state", "could not read pull requests for this branch and base")
	}
	if len(matches) == 0 {
		return false, nil
	}
	if len(matches) != 1 || matches[0].State != "OPEN" || matches[0].Number <= 0 {
		return false, guard("pr-state", "expected exactly one open pull request or none")
	}
	d.pr = matches[0].Number
	return true, nil
}

func (d *delivery) push() *deliveryGuard {
	ref := "refs/heads/" + d.Branch
	if _, err := d.git("push", "--no-follow-tags", "--recurse-submodules=no", "origin", d.SHA+":"+ref); err != nil {
		return guard("push", "could not publish the exact SHA without forcing")
	}
	return nil
}

func (d *delivery) publish(open bool) *DeliverResult {
	if err := d.writeArtifact("receipt", ".md", d.receipt); err != nil {
		return d.publishRefusal("evidence", "could not write the receipt copy")
	}
	body, err := filepath.Abs(d.artifact("receipt", ".md"))
	if err != nil {
		return d.publishRefusal("evidence", "could not locate the receipt copy")
	}
	if open {
		if _, err := d.gh("pr", "edit", strconv.Itoa(d.pr), "--repo", d.Repo, "--body-file", body); err != nil {
			return d.publishRefusal("pr-edit", "could not update the pull request body")
		}
		return nil
	}
	return d.createPR(body)
}

func (d *delivery) publishRefusal(name, reason string) *DeliverResult {
	result := d.refuse(guard(name, reason))
	return &result
}

func (d *delivery) createPR(body string) *DeliverResult {
	_, err := d.gh("pr", "create", "--repo", d.Repo, "--base", d.Base, "--head", d.Branch, "--title", d.title, "--body-file", body)
	if errors.Is(err, ghx.ErrSinRespuesta) {
		for range 3 {
			if !d.waitForPoll() {
				break
			}
			if open, _ := d.findPR(); open {
				return nil
			}
		}
		result := d.unknown("could not confirm pull request creation")
		return &result
	}
	if err != nil {
		return d.publishRefusal("pr-create", "could not create the pull request")
	}
	found, g := d.findPR()
	if g != nil {
		result := d.refuse(g)
		return &result
	}
	if !found {
		return d.publishRefusal("pr-state", "created pull request is not visible")
	}
	return nil
}

type branchProtection struct {
	Required struct {
		Strict   bool
		Contexts []string
	} `json:"required_status_checks"`
	Admins struct {
		Enabled bool
	} `json:"enforce_admins"`
	ForcePushes struct {
		Enabled *bool
	} `json:"allow_force_pushes"`
}

func (d *delivery) requiredChecks() ([]string, *deliveryGuard) {
	var protection branchProtection
	reply, err := d.gh("api", "repos/"+d.Repo+"/branches/"+url.PathEscape(d.Base)+"/protection")
	if err != nil || json.Unmarshal(reply, &protection) != nil || !protection.sufficient() {
		return nil, guard("branch-unprotected", "requires strict checks including ci, enforced for admins, with force pushes disabled")
	}
	return protection.checkNames(), nil
}

func (p branchProtection) sufficient() bool {
	return p.Required.Strict && p.Admins.Enabled && p.ForcePushes.Enabled != nil &&
		!*p.ForcePushes.Enabled && slices.Contains(p.Required.Contexts, "ci")
}

func (p branchProtection) checkNames() []string {
	names := []string{"ci"}
	for _, context := range p.Required.Contexts {
		if !slices.Contains(names, context) {
			names = append(names, context)
		}
	}
	return names
}

type prChecks struct {
	HeadRefOID        string
	MergeStateStatus  string
	StatusCheckRollup []struct {
		Name, Status, Conclusion string
	}
}

func (d *delivery) readChecks() (prChecks, error) {
	var checks prChecks
	reply, err := d.gh("pr", "view", strconv.Itoa(d.pr), "--repo", d.Repo, "--json", "headRefOid,statusCheckRollup,mergeStateStatus")
	if err != nil {
		return checks, err
	}
	err = json.Unmarshal(reply, &checks)
	return checks, err
}

func (p prChecks) successful(name string) bool {
	found := false
	for _, check := range p.StatusCheckRollup {
		if check.Name != name {
			continue
		}
		if check.Status != "COMPLETED" || check.Conclusion != "SUCCESS" {
			return false
		}
		found = true
	}
	return found
}

func (d *delivery) remotePRState() (string, error) {
	raw, err := d.gh("pr", "view", strconv.Itoa(d.pr), "--repo", d.Repo, "--json", "state,mergeCommit")
	if err != nil {
		return "", err
	}
	var pr struct{ State string }
	if err := json.Unmarshal(raw, &pr); err != nil {
		return "", err
	}
	switch pr.State {
	case "OPEN", "CLOSED", "MERGED":
	default:
		return "", errors.New("invalid pull request state")
	}
	return pr.State, nil
}

func (d *delivery) requestMerge() error {
	_, err := d.gh("pr", "merge", strconv.Itoa(d.pr), "--repo", d.Repo, "--merge", "--match-head-commit", d.SHA)
	return err
}

func (d *delivery) prDescription(state string) string {
	if state == "" {
		return "could not confirm the PR state or find the commit on the base"
	}
	return fmt.Sprintf("is %s and the commit is not confirmed on the base", state)
}
