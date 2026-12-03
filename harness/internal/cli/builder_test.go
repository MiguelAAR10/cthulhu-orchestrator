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
	clon, tickets, _, err = parseBuilderRun([]string{"--clone", "rel", "--", "true"})
	if err != nil || !filepath.IsAbs(clon) || tickets != "" {
		t.Fatalf("a relative clone becomes absolute; tickets are optional: %q %q %v", clon, tickets, err)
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
