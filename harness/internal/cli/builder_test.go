package cli

import (
	"bytes"
	"os"
	"os/exec"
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

// `orq2 builder perfil agy` makes the builder-only profile with only what agy's auth needs: the
// token file, copied byte for byte with mode 0600 into 0700 folders. Nothing else of the Owner's
// state, and the token is never printed.
func TestBuilderPerfilAgy(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	cli := filepath.Join(home, ".gemini", "antigravity-cli")
	token := []byte("SECRETO-token-de-prueba")
	for f, b := range map[string][]byte{"antigravity-oauth-token": token, "settings.json": []byte("{}"),
		"conversations/c1.pb": []byte("x"), "brain/b1/n.md": []byte("x")} {
		escribirT(t, filepath.Join(cli, f), b)
	}
	escribirT(t, filepath.Join(home, ".gemini", "config", "projects", "p.json"), []byte("{}"))
	var out, errb bytes.Buffer
	if code := runBuilder([]string{"perfil", "agy"}, nil, &out, &errb); code != 0 {
		t.Fatalf("exit %d: %s %s", code, out.String(), errb.String())
	}
	if strings.Contains(out.String()+errb.String(), "SECRETO") {
		t.Fatal("the token was printed")
	}
	p := filepath.Join(home, ".local", "share", "cthulhu", "agy-builder")
	raw, err := os.ReadFile(filepath.Join(p, "antigravity-cli", "antigravity-oauth-token"))
	if err != nil || !bytes.Equal(raw, token) {
		t.Fatalf("token: %v %q", err, raw)
	}
	if fi, _ := os.Stat(filepath.Join(p, "antigravity-cli", "antigravity-oauth-token")); fi.Mode().Perm() != 0o600 {
		t.Errorf("token mode %v, want 0600", fi.Mode().Perm())
	}
	for _, d := range []string{p, filepath.Join(p, "antigravity-cli"), filepath.Join(p, "config")} {
		if fi, err := os.Stat(d); err != nil || !fi.IsDir() || fi.Mode().Perm() != 0o700 {
			t.Errorf("%s: want a 0700 folder: %v", d, err)
		}
	}
	var hay []string
	filepath.WalkDir(p, func(q string, d os.DirEntry, err error) error {
		if err == nil && !d.IsDir() {
			hay = append(hay, strings.TrimPrefix(q, p+"/"))
		}
		return nil
	})
	if !slices.Equal(hay, []string{"antigravity-cli/antigravity-oauth-token"}) {
		t.Fatalf("the profile holds only the token: %v", hay)
	}
	// Again: the token is refreshed, the builder's own state is kept.
	token = []byte("SECRETO-renovado")
	escribirT(t, filepath.Join(cli, "antigravity-oauth-token"), token)
	escribirT(t, filepath.Join(p, "antigravity-cli", "conversations", "propia.pb"), []byte("x"))
	if code := runBuilder([]string{"perfil", "agy"}, nil, &out, &errb); code != 0 {
		t.Fatalf("second run: exit %d: %s", code, errb.String())
	}
	if raw, _ := os.ReadFile(filepath.Join(p, "antigravity-cli", "antigravity-oauth-token")); !bytes.Equal(raw, token) {
		t.Fatalf("token not refreshed: %q", raw)
	}
	if _, err := os.Stat(filepath.Join(p, "antigravity-cli", "conversations", "propia.pb")); err != nil {
		t.Fatal("the builder's own state was removed")
	}
	// No token (agy never signed in), or another agent: refuse.
	os.Remove(filepath.Join(cli, "antigravity-oauth-token"))
	errb.Reset()
	if code := runBuilder([]string{"perfil", "agy"}, nil, &out, &errb); code == 0 || !strings.Contains(errb.String(), "agy") {
		t.Fatalf("without a token: exit %d %s", code, errb.String())
	}
	if code := runBuilder([]string{"perfil", "codex"}, nil, &out, &errb); code == 0 {
		t.Fatal("an unknown agent must fail")
	}
}

// The profile's antigravity-cli folder is mounted read-write in every builder's box, so a builder can
// plant links there: the refresh must never write or chmod through them (Codex, builder.go:108). The
// planted temp name and the token's own name both point at a host file; after the refresh the host
// file is untouched and the token is a regular 0600 file.
func TestBuilderPerfilAgyNoSigueEnlaces(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	token := []byte("SECRETO-token-de-prueba")
	escribirT(t, filepath.Join(home, ".gemini", "antigravity-cli", "antigravity-oauth-token"), token)
	var out, errb bytes.Buffer
	if code := runBuilder([]string{"perfil", "agy"}, nil, &out, &errb); code != 0 {
		t.Fatalf("exit %d: %s", code, errb.String())
	}
	victimas := t.TempDir()
	dir := filepath.Join(home, ".local", "share", "cthulhu", "agy-builder", "antigravity-cli")
	dst := filepath.Join(dir, "antigravity-oauth-token")
	for _, n := range []string{"tmp", "token"} {
		v := filepath.Join(victimas, n)
		if err := os.WriteFile(v, []byte("del host"), 0o644); err != nil {
			t.Fatal(err)
		}
		os.Chmod(v, 0o644)
	}
	os.Remove(dst)
	for enlace, v := range map[string]string{dst + ".tmp": "tmp", dst: "token"} {
		if err := os.Symlink(filepath.Join(victimas, v), enlace); err != nil {
			t.Fatal(err)
		}
	}
	if code := runBuilder([]string{"perfil", "agy"}, nil, &out, &errb); code != 0 {
		t.Fatalf("refresh with planted links: exit %d: %s", code, errb.String())
	}
	for _, n := range []string{"tmp", "token"} {
		v := filepath.Join(victimas, n)
		raw, _ := os.ReadFile(v)
		fi, _ := os.Stat(v)
		if string(raw) != "del host" || fi.Mode().Perm() != 0o644 {
			t.Errorf("the refresh wrote or chmodded through a planted link: %s now %q mode %v", n, raw, fi.Mode().Perm())
		}
	}
	fi, err := os.Lstat(dst)
	if err != nil || !fi.Mode().IsRegular() || fi.Mode().Perm() != 0o600 {
		t.Fatalf("the token must be a regular 0600 file: %v %v", fi, err)
	}
	if raw, _ := os.ReadFile(dst); !bytes.Equal(raw, token) {
		t.Fatalf("token: %q", raw)
	}
}

func escribirT(t *testing.T, p string, b []byte) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, b, 0o600); err != nil {
		t.Fatal(err)
	}
}

// necesitaSystemd salta la prueba donde no hay systemd de usuario: sin su slice no se lanza ningún agente.
func necesitaSystemd(t *testing.T) {
	t.Helper()
	if err := exec.Command("systemd-run", "--user", "--scope", "--quiet", "true").Run(); err != nil {
		t.Skipf("requires systemd --user: %v", err)
	}
}
