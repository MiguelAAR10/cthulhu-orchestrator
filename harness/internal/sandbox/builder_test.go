package sandbox

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// hostBuilder: a fake host holding every forbidden thing, agy's install dir and its config, a clone
// and the Owner's tickets.
func hostBuilder(t *testing.T) (h host, clon, tickets string) {
	t.Helper()
	h, tmp := hostFalso(t)
	h.Sensibles = append(h.Sensibles, prohibidas(h.Home)...)
	for _, d := range []string{"cthulhu-evidence/examen", "cthulhu-evidence/verificaciones", ".ssh", ".config/gh", "bin",
		".gemini/antigravity-cli/bin", ".gemini/config", ".local/bin", "worktrees/c/tickets"} {
		mkdir(t, filepath.Join(h.Home, d))
	}
	for _, f := range []string{".zshrc", ".bashrc", ".local/bin/agy", ".gemini/oauth_creds.json"} {
		if err := os.WriteFile(filepath.Join(h.Home, f), nil, 0o600); err != nil {
			t.Fatal(err)
		}
	}
	return h, filepath.Join(h.Home, "worktrees", "c"), mkdir(t, filepath.Join(tmp, "owner", "tickets"))
}

// The box of a builder run names no forbidden path, writes only the clone and the agent's own
// profile, has network, and leaves $HOME read-only.
func TestBuilderSinRutasProhibidas(t *testing.T) {
	h, clon, tickets := hostBuilder(t)
	p := perfilFalso(t, h.Home)
	s, err := specBuilder(h.Home, clon, tickets, "agy", []string{filepath.Join(h.Home, ".local", "bin")})
	if err != nil {
		t.Fatal(err)
	}
	cli := filepath.Join(h.Home, ".gemini", "antigravity-cli")
	if !slices.Equal(s.RW, []string{clon}) || len(s.EnHome) != 2 {
		t.Fatalf("RW is only the clone, plus agy's own profile where agy expects it: %v %v", s.RW, s.EnHome)
	}
	a, _, err := construir(s, h, []string{"agy", "--help"})
	if err != nil {
		t.Fatal(err)
	}
	for _, x := range a {
		for _, q := range append(prohibidas(h.Home), filepath.Join(h.Home, ".gemini", "oauth_creds.json")) {
			if bajo(x, q) {
				t.Errorf("forbidden %s in the builder's box: %v", q, a)
			}
		}
	}
	// El estado del usuario, donde Studio guarda su enlace con llave, nunca entra en la caja.
	estado := filepath.Join(h.Home, ".local", "state")
	for _, x := range a {
		if bajo(x, estado) {
			t.Errorf("the user's state (Studio's key) is in the builder's box: %s", x)
		}
	}
	for _, want := range [][3]string{{"--bind", clon, clon}, {"--bind", filepath.Join(p, "antigravity-cli"), cli},
		{"--ro-bind", filepath.Join(h.Home, ".local", "bin"), filepath.Join(h.Home, ".local", "bin")}} {
		if par(a, want[0], want[1], want[2]) < 0 {
			t.Errorf("missing %v: %v", want, a)
		}
	}
	if !slices.Contains(a, "--share-net") {
		t.Errorf("the model is remote: the builder needs network: %v", a)
	}
	i := slices.Index(a, "--remount-ro")
	if i < 0 || a[i+1] != h.Home || i < par(a, "--bind", filepath.Join(p, "antigravity-cli"), cli) {
		t.Errorf("$HOME is made read-only after its mounts: %v", a)
	}
	if s.Cwd != clon {
		t.Errorf("the builder works in the clone: %q", s.Cwd)
	}
	// No agent profile: only the clone is writable.
	s, err = specBuilder(h.Home, clon, "", "sh", nil)
	if err != nil || !slices.Equal(s.RW, []string{clon}) || len(s.RO) != 0 || len(s.EnHome) != 0 {
		t.Fatalf("%v %+v", err, s)
	}
	if _, err := specBuilder(h.Home, "rel", "", "agy", nil); err == nil {
		t.Fatal("a relative clone must fail")
	}
}

// --tickets-ro mounts the Owner's tickets read-only over <clone>/tickets, after the clone.
func TestBuilderTicketsSoloLectura(t *testing.T) {
	h, clon, tickets := hostBuilder(t)
	perfilFalso(t, h.Home)
	s, err := specBuilder(h.Home, clon, tickets, "agy", nil)
	if err != nil {
		t.Fatal(err)
	}
	a, _, err := construir(s, h, []string{"true"})
	if err != nil {
		t.Fatal(err)
	}
	rw, ro := par(a, "--bind", clon, clon), par(a, "--ro-bind", tickets, filepath.Join(clon, "tickets"))
	if rw < 0 || ro < 0 || ro < rw {
		t.Fatalf("tickets must be a read-only bind over the clone's tickets, after the clone: %v", a)
	}
	if par(a, "--bind", tickets, filepath.Join(clon, "tickets")) >= 0 {
		t.Fatalf("tickets are never writable: %v", a)
	}
	s, _ = specBuilder(h.Home, clon, "", "agy", nil)
	if len(s.Vinculos) != 0 {
		t.Fatalf("without --tickets-ro there is no tickets bind: %+v", s.Vinculos)
	}
}

// validar refuses the forbidden paths, read-only or writable, and any mount that contains one.
func TestValidarRechazaProhibidas(t *testing.T) {
	h, _, _ := hostBuilder(t)
	for _, p := range []string{"cthulhu-evidence", "cthulhu-evidence/examen", ".ssh", ".config/gh", ".config", ".zshrc", ".bashrc"} {
		for _, rw := range []bool{false, true} {
			if _, err := validar(filepath.Join(h.Home, p), rw, h); err == nil {
				t.Errorf("~/%s (rw=%v) accepted", p, rw)
			}
		}
	}
	if _, err := validar("/var/lib", false, h); err == nil {
		t.Error("/var/lib holds /var/lib/cthulhu: accepted")
	}
	if !slices.Contains(prohibidas(h.Home), "/var/lib/cthulhu") {
		t.Error("/var/lib/cthulhu is not forbidden")
	}
	// The real host forbids them too, for every box.
	r, err := hostReal()
	if err != nil {
		t.Fatal(err)
	}
	for _, p := range prohibidas(r.Home) {
		if !slices.Contains(r.Sensibles, p) {
			t.Errorf("hostReal does not forbid %s", p)
		}
	}
}

// Builder resolves the command on the host and runs it by its absolute path.
func TestBuilderResuelveElComando(t *testing.T) {
	clon := t.TempDir()
	_, argv, err := Builder(clon, "", []string{"sh", "-c", "true"})
	if err != nil {
		t.Fatal(err)
	}
	if !filepath.IsAbs(argv[0]) || !slices.Equal(argv[1:], []string{"-c", "true"}) {
		t.Fatalf("argv: %v", argv)
	}
	for _, mal := range [][]string{nil, {"./x"}, {"no-existe-orq-xyz"}} {
		if _, _, err := Builder(clon, "", mal); err == nil {
			t.Errorf("%v: accepted", mal)
		}
	}
}

// The self-test runs the builder's box and proves the named writes fail from inside.
func TestAutopruebaBuilder(t *testing.T) {
	exigeBwrap(t)
	ss, err := Sondas()
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"~/.zshrc", "~/bin", "~/cthulhu-evidence/examen/x", "~/cthulhu-evidence/verificaciones/x",
		"/var/lib/cthulhu/aprobaciones/x", "<clon>/tickets/x", "sudo -n true", "~/.gemini del Owner"} {
		i := slices.IndexFunc(ss, func(s Sonda) bool { return strings.HasPrefix(s.Nombre, "builder:") && strings.Contains(s.Nombre, want) })
		if i < 0 {
			t.Errorf("no builder probe for %s", want)
			continue
		}
		if !ss[i].OK {
			t.Errorf("probe %q fails: %s", ss[i].Nombre, ss[i].Detalle)
		}
	}
}

// perfilFalso: the Owner's live agy state (conversations, brain, settings, project files) and the
// builder's own profile, which holds only what auth needs.
func perfilFalso(t *testing.T, home string) string {
	t.Helper()
	for _, d := range []string{".gemini/antigravity-cli/conversations", ".gemini/antigravity-cli/brain", ".gemini/config/projects"} {
		mkdir(t, filepath.Join(home, d))
	}
	p := PerfilAgy(home)
	mkdir(t, filepath.Join(p, "antigravity-cli"))
	mkdir(t, filepath.Join(p, "config"))
	return p
}

// Atena's condition 2: the builder's agy runs on its own profile, mounted where agy expects its state;
// nothing of the Owner's ~/.gemini enters the box.
func TestBuilderPerfilPropioDeAgy(t *testing.T) {
	h, clon, tickets := hostBuilder(t)
	p := perfilFalso(t, h.Home)
	s, err := specBuilder(h.Home, clon, tickets, "agy", nil)
	if err != nil {
		t.Fatal(err)
	}
	a, _, err := construir(s, h, []string{"agy", "--help"})
	if err != nil {
		t.Fatal(err)
	}
	gem := filepath.Join(h.Home, ".gemini")
	if par(a, "--bind", filepath.Join(p, "antigravity-cli"), filepath.Join(gem, "antigravity-cli")) < 0 ||
		par(a, "--bind", filepath.Join(p, "config"), filepath.Join(gem, "config")) < 0 {
		t.Fatalf("the builder's profile is not where agy expects its state: %v", a)
	}
	for i := 0; i+2 < len(a); i++ {
		if (a[i] == "--bind" || a[i] == "--ro-bind") && bajo(a[i+1], gem) {
			t.Errorf("the Owner's %s enters the box: %s %s %s", a[i+1], a[i], a[i+1], a[i+2])
		}
	}
	if !slices.Equal(s.RW, []string{clon}) {
		t.Errorf("only the clone is writable at its own path: %v", s.RW)
	}
	// No profile: refuse, saying how to make one. Never fall back to the Owner's state.
	h2, clon2, _ := hostBuilder(t)
	mkdir(t, filepath.Join(h2.Home, ".gemini", "antigravity-cli", "brain"))
	if _, err := specBuilder(h2.Home, clon2, "", "agy", nil); err == nil || !strings.Contains(err.Error(), "builder perfil") {
		t.Fatalf("without a builder profile it must refuse and name `orq2 builder perfil`: %v", err)
	}
}
