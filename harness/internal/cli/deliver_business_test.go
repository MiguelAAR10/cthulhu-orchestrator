package cli

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"orq/internal/ticket"
)

const acceptanceHeading = "## Acceptance criterion"
const noBusinessDeclaration = "business evidence: no critical rule declared\n"

func approveBusinessTicket(raw string) string {
	const approval = "Approved revision: "
	before, after, _ := strings.Cut(raw, approval)
	_, rest, _ := strings.Cut(after, "\n")
	return before + approval + ticket.Revision(raw) + "\n" + rest
}

func declareFR1(raw string) string {
	return approveBusinessTicket(strings.Replace(raw, acceptanceHeading, acceptanceHeading+"\nBusiness-Evidence: FR1", 1))
}

func TestDeliverTicketBusinessEvidenceSyntax(t *testing.T) {
	const line = "Business-Evidence: FR1"
	for _, tc := range []struct {
		name, before, after, bad string
	}{
		{"before first H2", "## Type and value", line + "\n\n## Type and value", line},
		{"wrong section", "## Functional requirements\n", "## Functional requirements\n" + line + "\n", line},
		{"unknown H2", "## Ceremony", "## Unknown\n" + line + "\n\n## Ceremony", line},
		{"heading alias", acceptanceHeading, "## Acceptance criteria\n" + line, line},
		{"bullet", acceptanceHeading, acceptanceHeading + "\n- " + line, "- " + line},
		{"bold", acceptanceHeading, acceptanceHeading + "\n**Business-Evidence**: FR1", "**Business-Evidence**: FR1"},
		{"underscores", acceptanceHeading, acceptanceHeading + "\n__Business-Evidence__: FR1", "__Business-Evidence__: FR1"},
		{"indented", acceptanceHeading, acceptanceHeading + "\n " + line, " " + line},
		{"two IDs", acceptanceHeading, acceptanceHeading + "\n" + line + " FR2", line + " FR2"},
		{"empty", acceptanceHeading, acceptanceHeading + "\nBusiness-Evidence:", "Business-Evidence:"},
		{"invalid ID", acceptanceHeading, acceptanceHeading + "\nBusiness-Evidence: _FR1", "Business-Evidence: _FR1"},
		{"tab separator", acceptanceHeading, acceptanceHeading + "\nBusiness-Evidence:\tFR1", "Business-Evidence:\tFR1"},
		{"double space", acceptanceHeading, acceptanceHeading + "\nBusiness-Evidence:  FR1", "Business-Evidence:  FR1"},
		{"repeat literal", acceptanceHeading, acceptanceHeading + "\n" + line + "\nBusiness-Evidence: FR2", "Business-Evidence: FR2"},
		{"repeat in prose", acceptanceHeading, acceptanceHeading + "\n" + line + "\nSee (Business-Evidence).", "See (Business-Evidence)."},
		{"repeat as ID", acceptanceHeading, acceptanceHeading + "\nBusiness-Evidence: Business-Evidence", "Business-Evidence: Business-Evidence"},
		{"backtick fence example", acceptanceHeading, acceptanceHeading + "\n```text\n> " + line + "\n```", "> " + line},
		{"tilde fence example", acceptanceHeading, acceptanceHeading + "\n~~~text\n`" + line + "`\n~~~", "`" + line + "`"},
		{"closed comment", acceptanceHeading, acceptanceHeading + "\n<!-- " + line + " -->", "<!-- " + line + " -->"},
		{"unclosed comment", acceptanceHeading, acceptanceHeading + "\n<!-- " + line, "<!-- " + line},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var want string
			f := deliveryWithCases(t, deliveryChange, func(raw string) string {
				raw = strings.Replace(raw, tc.before, tc.after, 1)
				before, _, ok := strings.Cut(ticket.RevisionBody(raw), "\n"+tc.bad+"\n")
				if !ok {
					t.Fatalf("missing malformed declaration %q", tc.bad)
				}
				want = fmt.Sprintf("refused ticket-not-ready: line %d: expected exactly one Business-Evidence: <ID> under ## Acceptance criterion", strings.Count(before, "\n")+2)
				return approveBusinessTicket(raw)
			}, "")
			f.ready()
			f.assertRejectedBeforePublish(want)
		})
	}
	t.Run("unrelated prose", func(t *testing.T) {
		f := deliveryWithCases(t, deliveryChange, func(raw string) string {
			const prose = "FR1 mentions business-evidence and Business-Evidences; ñBusiness-Evidence1 is a word."
			return approveBusinessTicket(strings.Replace(raw, acceptanceHeading, acceptanceHeading+"\n"+prose, 1))
		}, "")
		f.ready()
		f.expectHistoricalBusinessNotice("ready " + f.sha)
	})
	t.Run("comment without the token is rejected by existing admission", func(t *testing.T) {
		f := deliveryWithCases(t, deliveryChange, func(raw string) string {
			return approveBusinessTicket(strings.Replace(raw, acceptanceHeading, acceptanceHeading+"\n<!-- Historical comment -->", 1))
		}, "")
		f.ready()
		f.assertRejectedBeforePublish("refused ticket-not-ready: ticket on origin/main is not approved at this revision")
	})
}

func TestDeliverBusinessEvidenceBetweenBlocks(t *testing.T) {
	const declaration = "Business-Evidence: FR1"
	for _, block := range []struct{ name, before, after string }{
		{"inline", "```make ci``` must be green.", "```make ci``` output is attached."},
		{"four spaces", "    ```", "    ```"},
		{"list fences", "- ```\n  make ci\n  ```\n", "\n- ```\n  make test\n  ```"},
		{"raw HTML", "<div>\n```", "```\n</div>"},
	} {
		t.Run(block.name, func(t *testing.T) {
			for _, line := range []string{declaration, "- " + declaration} {
				t.Run(line, func(t *testing.T) {
					var lineNumber int
					f := deliveryWithCases(t, deliveryChange, func(raw string) string {
						wrapped := block.before + "\n" + line + "\n" + block.after
						raw = strings.Replace(raw, acceptanceHeading, acceptanceHeading+"\n"+wrapped, 1)
						before, _, ok := strings.Cut(ticket.RevisionBody(raw), "\n"+line+"\n")
						if !ok {
							t.Fatal("literal token missing from approved body")
						}
						lineNumber = strings.Count(before, "\n") + 2
						return approveBusinessTicket(raw)
					}, "")
					f.ready()
					if line == declaration {
						f.assertBusinessBlock("business-contract-missing: FR1: missing docs/deliveries/01/business.json on the trusted base")
					} else {
						f.assertRejectedBeforePublish(fmt.Sprintf("refused ticket-not-ready: line %d: expected exactly one Business-Evidence: <ID> under ## Acceptance criterion", lineNumber))
					}
				})
			}
		})
	}
}

func (f *deliveryFixture) assertRejectedBeforePublish(want string) {
	f.t.Helper()
	f.t.Setenv("GH_NOOP", "1")
	f.expectDelivery(1, want)
	f.expectDelivery(1, want, "--merge")
	if refs := gitT(f.t, f.root, "ls-remote", "--heads", "origin", deliveryBranch); refs != "" {
		f.t.Errorf("candidate published before admission: %s", refs)
	}
	if creates := f.calls("pr create "); creates != 0 {
		f.t.Errorf("pr create calls = %d, want 0", creates)
	}
	f.assertBaseIntact()
}

func (f *deliveryFixture) expectDelivery(code int, want string, args ...string) {
	f.t.Helper()
	out, errs, got := run(f.t, append(append([]string{}, f.args...), args...)...)
	line := out
	if code != 0 {
		line = errs
	}
	if got != code || line != want+"\n" {
		f.t.Errorf("exit %d, want %d, terminal line %q; stdout=%q stderr=%q", got, code, want, out, errs)
	}
}

func (f *deliveryFixture) assertBaseIntact() {
	f.t.Helper()
	tip := gitT(f.t, f.remote, "rev-parse", "refs/heads/main")
	merges := f.calls("pr merge ")
	if tip != f.base || merges != 0 {
		f.t.Errorf("base=%s want=%s; pr merge calls=%d, want 0", tip, f.base, merges)
		return
	}
	f.t.Logf("base intact (%s); pr merge calls=0", tip)
}

func (f *deliveryFixture) assertBusinessBlock(want string) {
	f.t.Helper()
	f.t.Setenv("GH_NOOP", "1")
	f.expectDelivery(0, "published "+f.sha+" · waiting: "+want)
	f.expectDelivery(1, "refused "+want, "--merge")
	f.assertBaseIntact()
}

func TestDeliverRequiresTicketBusinessEvidence(t *testing.T) {
	const contractPath = "docs/deliveries/01/business.json"
	const verifierPath = "docs/deliveries/01/business.sh"
	for _, tc := range []struct {
		name, cases, want string
	}{
		{"missing contract", "", "business-contract-missing: FR1: missing " + contractPath + " on the trusted base"},
		{"invalid JSON", "{", "business-invalid: FR1: invalid " + contractPath + " on the trusted base"},
		{"invalid expected action", strings.Replace(originCases, "[]", "[{}]", 1), "business-invalid: FR1: invalid " + contractPath + " on the trusted base"},
		{"invalid expected evidence", strings.Replace(originCases, "\"expected\"", "\"evidencia_esperada\":{},\"expected\"", 1), "business-invalid: FR1: invalid " + contractPath + " on the trusted base"},
		{"different ID", strings.ReplaceAll(originCases, "FR1", "FR2"), "business-obligation-uncovered: FR1: " + contractPath + " does not declare this obligation"},
		{"different ID case", strings.ReplaceAll(originCases, "FR1", "fr1"), "business-obligation-uncovered: FR1: " + contractPath + " does not declare this obligation"},
		{"legacy array", `[{"id":"FR1","expected":[]}]`, "business-obligation-uncovered: FR1: " + contractPath + " does not declare this obligation"},
		{"missing record", originCases, "business-missing: FR1: expected business record for this commit"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := deliveryWithCases(t, deliveryChange, declareFR1, tc.cases)
			f.ready()
			f.assertBusinessBlock(tc.want)
		})
	}
	t.Run("unreadable contract blob", func(t *testing.T) {
		f := deliveryWithCases(t, deliveryChange, declareFR1, originCases)
		f.ready()
		blob := gitT(t, f.root, "rev-parse", f.base+":"+contractPath)
		shim := filepath.Join(f.dir, "bin/git")
		f.write(shim, `#!/bin/sh
case "$*" in
  *" cat-file blob $DELIVERY_UNREADABLE_BLOB") echo "test: denied contract blob" >&2; exit 1;;
esac
PATH="$DELIVERY_ORIGINAL_PATH" exec git "$@"
`)
		if err := os.Chmod(shim, 0o755); err != nil {
			t.Fatal(err)
		}
		t.Setenv("DELIVERY_UNREADABLE_BLOB", blob)
		t.Setenv("DELIVERY_ORIGINAL_PATH", strings.SplitN(os.Getenv("PATH"), ":", 2)[1])
		f.assertBusinessBlock("business-invalid: FR1: cannot read " + contractPath + " on the trusted base")
	})
	t.Run("missing verifier", func(t *testing.T) {
		f := deliveryWithObservation(t, deliveryChange, declareFR1, originCases, "change\n", "")
		f.ready()
		f.assertBusinessBlock("business-contract-missing: FR1: missing " + verifierPath + " on the trusted base")
	})
	t.Run("three-digit ticket", func(t *testing.T) {
		f := deliveryWithNumber(t, "123", deliveryChange, declareFR1, "", "change\n", "")
		f.ready()
		f.assertBusinessBlock("business-unverified: FR1: tickets/123-mission-control-tui.md requires a two-digit ticket number for supervised capture")
	})
	for _, tc := range []struct{ name, want string }{
		{"corrupt record", "business-invalid: FR1: invalid business cases or record"},
		{"another SHA", "business-stale: FR1: business evidence names a different candidate, ticket revision or case digest"},
		{"another revision", "business-stale: FR1: business evidence names a different candidate, ticket revision or case digest"},
		{"valid external record", "business-unverified: FR1: expected a supervised business exam for this ticket and candidate"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := deliveryWithCases(t, deliveryChange, declareFR1, originCases)
			f.ready()
			record := map[string]string{
				"sha": f.sha, "revision": f.revision, "origin": "externa",
				"cases_sha256": fmt.Sprintf("%x", sha256.Sum256([]byte(originCases))), "results_json": originResults,
			}
			switch tc.name {
			case "another SHA":
				record["sha"] = f.base
			case "another revision":
				record["revision"] = strings.Repeat("0", 64)
			}
			raw, err := json.Marshal(record)
			if err != nil {
				t.Fatal(err)
			}
			if tc.name == "corrupt record" {
				raw = raw[:1]
			}
			f.write(f.evidenceFile("business", ".json"), string(raw))
			f.assertBusinessBlock(tc.want)
		})
	}
	t.Run("candidate adds contract", func(t *testing.T) {
		f := deliveryWithCases(t, contractPath, declareFR1, "")
		f.ready()
		f.assertRejectedBeforePublish("refused protected-path: " + contractPath)
	})
}

func TestDeliverBusinessDeclarationAbsent(t *testing.T) {
	t.Run("ready and integration", func(t *testing.T) {
		f := deliveryWithCases(t, deliveryChange, nil, "")
		const approvedRevision = "cc62e9364a610cd2ba5919f179223b9dc678329e815227f00edf55843fbfeecd"
		if f.revision != approvedRevision {
			t.Fatalf("historical approval revision = %s, want %s", f.revision, approvedRevision)
		}
		f.ready()
		f.expectHistoricalBusinessNotice("ready " + f.sha)
		var combined bytes.Buffer
		code := Run(f.args, nil, &combined, &combined)
		if want := noBusinessDeclaration + "ready " + f.sha + "\n"; code != 0 || combined.String() != want {
			t.Errorf("exit %d, combined output=%q, want %q", code, combined.String(), want)
		}
		f.expectHistoricalBusinessNotice("integrated "+f.sha, "--merge")
		out, errs, code := run(t, append(append([]string{}, f.args...), "--merge")...)
		if code != 0 || out != "integrated "+f.sha+" · already integrated\n" || errs != "" {
			t.Errorf("early reconciliation: exit %d stdout=%q stderr=%q", code, out, errs)
		}
	})
	t.Run("historical contract still blocks", func(t *testing.T) {
		f := deliveryWithCases(t, deliveryChange, nil, `[{"id":"C1","expected":[]}]`)
		f.ready()
		f.expectHistoricalBusinessNotice("published " + f.sha + " · waiting: business-missing")
		f.expectDelivery(1, "refused business-missing: expected business record for this commit", "--merge")
		f.assertBaseIntact()
	})
}

func (f *deliveryFixture) expectHistoricalBusinessNotice(terminal string, args ...string) {
	f.t.Helper()
	out, errs, code := run(f.t, append(append([]string{}, f.args...), args...)...)
	if code != 0 || out != terminal+"\n" || errs != noBusinessDeclaration {
		f.t.Errorf("exit %d stdout=%q stderr=%q, want stdout=%q stderr=%q", code, out, errs, terminal+"\n", noBusinessDeclaration)
	}
}

func TestDeliverRejectsUncoveredObligation(t *testing.T) {
	const cases = `{"obligaciones":["FR1","FR2"],"casos":[{"id":"confirm","obligacion":"FR1","expected":[{"tipo":"confirmar"}]}]}`
	f := deliveryWithCases(t, deliveryChange, nil, cases)
	f.ready()
	raw, err := json.Marshal(map[string]string{"sha": f.sha, "revision": f.revision, "cases_sha256": fmt.Sprintf("%x", sha256.Sum256([]byte(cases))), "results_json": `[{"id":"confirm","estado":"completo","acciones":[{"tipo":"confirmar"}]}]`})
	if err != nil {
		t.Fatal(err)
	}
	f.write(f.evidenceFile("business", ".json"), string(raw))
	f.call(1, "refused business-pending:", "--merge")
	result, err := os.ReadFile(f.evidenceFile("business-report", ".json"))
	if err != nil || !strings.Contains(string(result), `"id": "FR2"`) || !strings.Contains(string(result), `"estado": "pendiente"`) || f.calls("pr merge ") != 0 {
		t.Fatalf("expected pending report and no merge: %s %v", result, err)
	}
}

func TestDeliverReportsBusinessCoverageAndCredit(t *testing.T) {
	const cases = `{"obligaciones":["FR1","FR2"],"casos":[{"id":"C1","obligacion":"FR1","expected":[]}]}`
	f := deliveryWithCases(t, deliveryChange, declareFR1, cases)
	f.ready()
	raw, err := json.Marshal(map[string]string{
		"sha": f.sha, "revision": f.revision, "origin": "externa",
		"cases_sha256": fmt.Sprintf("%x", sha256.Sum256([]byte(cases))), "results_json": originResults,
	})
	if err != nil {
		t.Fatal(err)
	}
	f.write(f.evidenceFile("business", ".json"), string(raw))
	f.assertBusinessBlock("business-pending: FR1: Falta una captura supervisada. | FR2: Falta un caso para esta obligación. (see business-report-" + f.sha[:8] + ".json)")
}

// Cases 16, 24 and 25: a CR that survives the single normalization is signed,
// so the declaration or its heading is not literal and admission must refuse it.
func TestDeliverRejectsRetainedCR(t *testing.T) {
	const declaration = "Business-Evidence: FR1"
	crlf := func(raw string) string {
		return strings.ReplaceAll(strings.Replace(raw, acceptanceHeading, acceptanceHeading+"\n"+declaration, 1), "\n", "\r\n")
	}
	for _, tc := range []struct{ name, before, after string }{
		{"16 declaration CR CR LF", declaration + "\r\n", declaration + "\r\r\n"},
		{"24 heading CR CR LF", acceptanceHeading + "\r\n", acceptanceHeading + "\r\r\n"},
		{"25 CR space tab LF", declaration + "\r\n", declaration + "\r \t\n"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var want string
			f := deliveryWithCases(t, deliveryChange, func(raw string) string {
				raw = strings.Replace(crlf(raw), tc.before, tc.after, 1)
				before, _, ok := strings.Cut(ticket.RevisionBody(raw), declaration)
				if !ok {
					t.Fatal("missing declaration")
				}
				want = fmt.Sprintf("refused ticket-not-ready: line %d: expected exactly one Business-Evidence: <ID> under ## Acceptance criterion", strings.Count(before, "\n")+1)
				return approveBusinessTicket(raw)
			}, "")
			f.ready()
			f.assertRejectedBeforePublish(want)
		})
	}
	t.Run("15 normal CRLF control", func(t *testing.T) {
		f := deliveryWithCases(t, deliveryChange, func(raw string) string { return approveBusinessTicket(crlf(raw)) }, "")
		f.ready()
		f.assertBusinessBlock("business-contract-missing: FR1: missing docs/deliveries/01/business.json on the trusted base")
	})
}

// Case 14: capture resolves tickets/01.md or tickets/01-*.md, so a record for
// another path can never be produced and "missing" would send the author in circles.
func TestDeliverNamesTicketThatPreventsCapture(t *testing.T) {
	for _, name := range []string{"tickets/01evidencia.md", "tickets/nested/01-evidencia.md"} {
		t.Run(name, func(t *testing.T) {
			f := deliveryWithCases(t, deliveryChange, declareFR1, originCases)
			gitT(t, f.root, "switch", "-q", "main")
			if err := os.MkdirAll(filepath.Dir(filepath.Join(f.root, name)), 0o755); err != nil {
				t.Fatal(err)
			}
			gitT(t, f.root, "mv", deliveryTicket, name)
			f.rebaseCandidate()
			for i, arg := range f.args {
				if arg == deliveryTicket {
					f.args[i] = name
				}
			}
			f.ready()
			f.assertBusinessBlock("business-unverified: FR1: " + name + " cannot be resolved for supervised capture")
		})
	}
}

// rebaseCandidate publishes the staged base change and replays the candidate on it.
func (f *deliveryFixture) rebaseCandidate() {
	f.t.Helper()
	gitT(f.t, f.root, "commit", "-qm", "move ticket")
	gitT(f.t, f.root, "push", "-q", "origin", "main")
	f.base = gitT(f.t, f.root, "rev-parse", "HEAD")
	gitT(f.t, f.root, "switch", "-q", deliveryBranch)
	gitT(f.t, f.root, "rebase", "-q", "main")
	f.sha = gitT(f.t, f.root, "rev-parse", "HEAD")
	gitT(f.t, f.root, "switch", "-q", "main")
	f.receipt(f.sha, "make ci", "trusted-local")
	for i, arg := range f.args {
		if arg == "--sha" {
			f.args[i+1] = f.sha
		}
	}
}
