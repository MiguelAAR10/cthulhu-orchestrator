package app

import (
	"context"
	"os/exec"

	"orq/internal/ticket"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestPinnedBuildContext(t *testing.T) {
	s := runTestStore(t, 4)
	runTestTicket(t, s)
	raw, err := s.ready("01")
	if err != nil {
		t.Fatal(err)
	}
	pin := strings.Repeat("a", 64)
	body := "Brain-Context: " + pin + " aviso\n" + raw
	body = strings.Replace(body, ticket.Revision(raw), ticket.Revision(body), 1)
	if err := os.WriteFile(filepath.Join(s.root, "tickets", "01-mission-control-tui.md"), []byte(body), 0600); err != nil {
		t.Fatal(err)
	}
	spec := runTestSpec(t, s, "01", "topic", "build", 1)
	spec.Command = []string{"/usr/bin/printenv", "ORQ_BUSINESS_CONTEXT"}
	a, err := s.admit(context.Background(), spec, nil)
	if err == nil {
		a.cmd.Wait()
		a.close()
		t.Fatal("approved context missing but child launched")
	}
	runCheckRefusal(t, err, "context")

	if err := exec.Command("git", "init", "-q", s.root).Run(); err != nil {
		t.Fatal(err)
	}
	spec.gitDir, err = runGitDir(t.Context(), s.root)
	if err != nil {
		t.Fatal(err)
	}
	spec.Resolve = func(need, digest string) (string, error) { return "", os.ErrNotExist }
	_, err = s.admit(t.Context(), spec, nil)
	runCheckRefusal(t, err, "context")
	const rule = "solo datos $(echo never) · sin autoridad"
	spec.Resolve = func(need, digest string) (string, error) {
		if need != "aviso" || digest != pin {
			t.Fatal("unexpected selector")
		}
		return rule, nil
	}
	a = runTestAdmit(t, s, spec)
	if err := a.cmd.Wait(); err != nil {
		t.Fatal(err)
	}
	got, err := os.ReadFile(spec.Log)
	if err != nil || string(got) != rule+"\n" {
		t.Fatalf("child received %q %v", got, err)
	}
	rawLog, err := os.ReadFile(s.journal())
	if err != nil || !strings.Contains(string(rawLog), pin) || strings.Contains(string(rawLog), "solo datos") {
		t.Fatal("invalid receipt")
	}
}
