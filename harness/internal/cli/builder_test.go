package cli

import (
	"bytes"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func TestParseBuilderRun(t *testing.T) {
	clon, tickets, argv, err := parseBuilderRun([]string{"--clone", "/c", "--tickets-ro=/t", "--", "agy", "--clone", "x"})
	if err != nil {
		t.Fatal(err)
	}
	if clon != "/c" || tickets != "/t" || !slices.Equal(argv, []string{"agy", "--clone", "x"}) {
		t.Fatalf("%q %q %v", clon, tickets, argv)
	}
	clon, tickets, _, err = parseBuilderRun([]string{"--clone", "rel", "--sin-tickets", "--", "true"})
	if err != nil || !filepath.IsAbs(clon) || tickets != "" {
		t.Fatalf("a relative clone becomes absolute; --sin-tickets means no tickets bind: %q %q %v", clon, tickets, err)
	}
	// The launcher always protects tickets (Atena's condition 4): without --tickets-ro it refuses,
	// unless --sin-tickets says the repo has none; both at once are a contradiction.
	for _, mal := range [][]string{{"--clone", "/c", "--", "true"}, {"--clone", "/c", "--tickets-ro", "/t", "--sin-tickets", "--", "true"},
		{"--clone", "/c", "--sin-tickets=x", "--", "true"}} {
		if _, _, _, err := parseBuilderRun(mal); err == nil {
			t.Errorf("must fail: %v", mal)
		}
	}
	if _, _, _, err := parseBuilderRun([]string{"--clone", "/c", "--", "true"}); err == nil || !strings.Contains(err.Error(), "--tickets-ro") {
		t.Errorf("the refusal names --tickets-ro: %v", err)
	}
	for _, mal := range [][]string{{"--", "true"}, {"--clone", "/c"}, {"--clone", "/c", "--"}, {"--clone"},
		{"--clone", "/c", "--rw", "/x", "--", "true"}, {"--clone", "/c", "--red", "--", "true"}} {
		if _, _, _, err := parseBuilderRun(mal); err == nil {
			t.Errorf("must fail: %v", mal)
		}
	}
}

// For real: the builder writes in its clone, not in the Owner's tickets nor in $HOME.
func TestBuilderRunEscribeSoloElClon(t *testing.T) {
	if os.Getenv("ORQ_SIN_BWRAP") == "1" {
		t.Skip("ORQ_SIN_BWRAP=1")
	}
	clon, tickets := t.TempDir(), t.TempDir()
	os.WriteFile(filepath.Join(tickets, "01.md"), []byte("ticket"), 0o644)
	var out, errb bytes.Buffer
	code := runBuilder([]string{"run", "--clone", clon, "--tickets-ro", tickets, "--", "sh", "-c",
		`echo hola > hello.txt && cat tickets/01.md && ! touch tickets/x 2>/dev/null && ! touch ~/.zshrc 2>/dev/null`}, nil, &out, &errb)
	if code != 0 || strings.TrimSpace(out.String()) != "ticket" {
		t.Fatalf("exit %d: %s %s", code, out.String(), errb.String())
	}
	if raw, _ := os.ReadFile(filepath.Join(clon, "hello.txt")); strings.TrimSpace(string(raw)) != "hola" {
		t.Fatalf("hello.txt in the clone: %q", raw)
	}
	if _, err := os.Stat(filepath.Join(tickets, "x")); err == nil {
		t.Fatal("the builder wrote in the Owner's tickets")
	}
}

// Without --tickets-ro or --sin-tickets nothing runs: the box is never opened.
func TestBuilderRunSinTicketsSeNiega(t *testing.T) {
	clon := t.TempDir()
	var out, errb bytes.Buffer
	if code := runBuilder([]string{"run", "--clone", clon, "--", "sh", "-c", "echo hola > hello.txt"}, nil, &out, &errb); code == 0 {
		t.Fatalf("ran without --tickets-ro: %s", out.String())
	}
	if _, err := os.Stat(filepath.Join(clon, "hello.txt")); err == nil {
		t.Fatal("the command ran")
	}
	if !strings.Contains(errb.String(), "--tickets-ro") || !strings.Contains(errb.String(), "--sin-tickets") {
		t.Fatalf("the refusal says what to pass: %s", errb.String())
	}
}
