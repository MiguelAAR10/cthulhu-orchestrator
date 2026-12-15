package app

import (
	"slices"
	"strings"
	"testing"
)

func TestDeliveryTicketZoneRules(t *testing.T) {
	source := "\nx Builder zone: `fake.go`\n-\n" +
		"```sh\n- Builder zone: `ignored.go`.\n```\n" +
		"- Builder zone: `app/front/**`, `app/src/deliver*.go:12`, `criteria/`, `Makefile`, `two words.go` and `description`. Nothing in `external/**`.\n"
	zones := ticketZones(source)
	if want := []string{"app/front/**", "app/src/deliver*.go", "criteria", "Makefile"}; !slices.Equal(zones, want) {
		t.Fatalf("zones = %q, want %q", zones, want)
	}
	for path, want := range map[string]bool{
		"app/front": true, "app/front/nested/file": true, "app/front-extra/file": false,
		"app/src/deliver.go": true, "app/src/deliver_test.go": true,
		"app/src/deliver_test*/example.go": false, "app/src/**": false,
		"app/src/deliver_test*.go": true, "app/src/deliver_sub/file.go": false,
		"criteria/file.md": true, "Makefile": true, "Makefile.copy": false,
		"external/file.go": false, "ignored.go": false,
	} {
		if got := inZones(zones, path); got != want {
			t.Errorf("%q allowed = %v, want %v", path, got, want)
		}
	}
	for _, p := range []string{"app", "app/front/another.go", "app/front/same.txt"} {
		if zoneAllows("app/front/**/same.go", p) {
			t.Errorf("recursive pattern accepted %q without the required suffix", p)
		}
	}
	if zoneAllows("app/*", "app/**") {
		t.Error("a single-segment glob accepted a recursive glob")
	}
}

func TestDeliveryNothingAuthorizesNoPaths(t *testing.T) {
	if got := ticketZones("- Builder zone: Nothing in `private/**`."); len(got) != 0 {
		t.Fatalf("negative scope authorized paths: %v", got)
	}
}

func TestDeliveryProtectedPathsRequireExplicitAuthority(t *testing.T) {
	for _, tt := range []struct {
		file, zone string
		want       bool
	}{
		{"tickets/01.md", "tickets/**", false},
		{"docs/deliveries/01/business.sh", "docs/**", false},
		{"docs/deliveries/01/business.json", "docs/**", false},
		{"docs/deliveries/02/business.json", "docs/deliveries/02/business.json", false},
		{"docs/deliveries/business.json", "docs/deliveries/**", false},
		{".github/workflows/ci.yml", ".github/workflows/ci.yml", true},
		{".github/workflows/ci.yml", "**/*.yml", false},
		{"Makefile", "Makefile", true},
		{"criteria/backend.md", "criteria/**", true},
		{".agents/skills/verify-one/SKILL.md", ".agents/skills/verify-*/**", true},
		{".agents/skills/verify-one/SKILL.md", ".agents/skills/**", false},
	} {
		group := protectedGroup(tt.file)
		if group == "" || protectedAllowed([]string{tt.zone}, group, tt.file) != tt.want {
			t.Errorf("%q with zone %q should authorize %v", tt.file, tt.zone, tt.want)
		}
	}
	for _, file := range []string{"docs/deliveries/01/notes.md", "docs/examples/business.json", "criteria.go", "tickets-extra/01.md", ".github-other/ci.yml", ".agents/skills/helper.md"} {
		if group := protectedGroup(file); group != "" {
			t.Errorf("%q incorrectly treated as protected: %q", file, group)
		}
	}
}

func TestDeliveryReceiptFields(t *testing.T) {
	sha := strings.Repeat("a", 40)
	for _, tt := range []struct {
		commit string
		want   bool
	}{
		{sha, true}, {"`" + sha + "`", true}, {"`" + sha + "` on `branch`", true},
		{sha + "0", false}, {"`" + sha + "0` on `branch`", false},
		{"`" + sha + "` and `another`", false},
		{sha + "\n- **Commit:** " + sha, false},
	} {
		raw := []byte("- **Commit:** " + tt.commit + "\n")
		if got := receiptCommit(raw, sha); got != tt.want {
			t.Errorf("%q -> receipt SHA matches %v, want %v", raw, got, tt.want)
		}
	}
	if got := evidenceLine([]byte("Verdict: accept\nVerdict: reject\n"), "Verdict:"); got != "" {
		t.Errorf("duplicate verdict yielded %q", got)
	}
	if got := evidenceLine([]byte("```\nVerdict: accept\n```\nVerdict: reject\n"), "Verdict:"); got != "reject" {
		t.Errorf("fenced example incorrectly won over the review: %q", got)
	}
}

func TestDeliveryProtectionRequiresAllSettings(t *testing.T) {
	for _, missing := range []string{"none", "strict", "admins", "force_true", "force_absent", "contexts_empty", "ci"} {
		t.Run(missing, func(t *testing.T) {
			var p branchProtection
			force := missing == "force_true"
			p.Required.Strict = missing != "strict"
			p.Admins.Enabled = missing != "admins"
			if missing != "force_absent" {
				p.ForcePushes.Enabled = &force
			}
			switch missing {
			case "contexts_empty":
			case "ci":
				p.Required.Contexts = []string{"lint"}
			default:
				p.Required.Contexts = []string{"lint", "ci", "lint"}
			}
			if got := p.sufficient(); got != (missing == "none") {
				t.Fatalf("protection accepted = %v", got)
			}
			if missing == "none" && !slices.Equal(p.checkNames(), []string{"ci", "lint"}) {
				t.Fatalf("unexpected required checks: %v", p.checkNames())
			}
		})
	}
}

func TestDeliveryChecksRequireEveryMatchingEntryToSucceed(t *testing.T) {
	type check = struct{ Name, Status, Conclusion string }
	green := check{"ci", "COMPLETED", "SUCCESS"}
	other := check{"lint", "COMPLETED", "FAILURE"}
	for _, tt := range []struct {
		name   string
		checks []check
		want   bool
	}{
		{"ci missing", []check{{"lint", "COMPLETED", "SUCCESS"}}, false},
		{"ci skipped", []check{{"ci", "COMPLETED", "SKIPPED"}}, false},
		{"ci green", []check{green, other}, true},
		{"both green", []check{green, green}, true},
		{"earlier failure", []check{{"ci", "COMPLETED", "FAILURE"}, green}, false},
		{"later pending", []check{green, {"ci", "PENDING", "SUCCESS"}}, false},
	} {
		t.Run(tt.name, func(t *testing.T) {
			p := prChecks{StatusCheckRollup: tt.checks}
			if got := p.successful("ci"); got != tt.want {
				t.Fatalf("ci success = %t, want %t for %v", got, tt.want, tt.checks)
			}
		})
	}
}
