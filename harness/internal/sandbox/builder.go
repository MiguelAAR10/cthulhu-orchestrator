package sandbox

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// agentes: each agent CLI's own profile, a folder of PerfilAgy (or its like) mounted read-write where the
// agent expects its state under $HOME. Never the Owner's own config: agy's live state holds his
// conversations, brain/ and settings of other projects (Atena's condition 2).
var agentes = map[string][]struct{ Rel, Destino string }{
	"agy": {{"antigravity-cli", ".gemini/antigravity-cli"}, {"config", ".gemini/config"}},
}

// PerfilAgy is the builder-only agy profile: made by `orq2 builder perfil`, holding only what agy's
// auth needs and, then, the builders' own agy state. agy hardcodes $HOME/.gemini, so the box mounts
// it there.
func PerfilAgy(home string) string {
	return filepath.Join(home, ".local", "share", "cthulhu", "agy-builder")
}

// AuthAgy is what agy's auth needs, relative to ~/.gemini: its OAuth token file, by name. Proven on
// 2026-12-02 with agy 1.5.22: a real `agy -p` runs on a profile holding only this file, and agy makes
// the rest (installation_id, config.json, projects/, builtin/) itself.
var AuthAgy = []string{"antigravity-cli/antigravity-oauth-token"}

// prohibidas never enter any box: Cthulhu's evidence and approvals, credentials, other tools' config
// and the Owner's shell rc files.
func prohibidas(home string) []string {
	out := []string{"/var/lib/cthulhu"}
	for _, p := range []string{"cthulhu-evidence", ".ssh", ".gnupg", ".config", ".claude", ".codex", ".grok", ".aws", ".docker",
		".netrc", ".git-credentials", ".zshrc", ".zshenv", ".zprofile", ".bashrc", ".bash_profile", ".profile"} {
		out = append(out, filepath.Join(home, p))
	}
	return out
}

// Builder is the box of a builder run: only the clone is writable, the command's install dir is
// read-only, the agent's own config sits where it expects it, the network is on and $HOME is read-only.
// With tickets, the Owner's tickets are mounted read-only over <clone>/tickets.
func Builder(clon, tickets string, argv []string) (Spec, []string, error) {
	if len(argv) == 0 || strings.Contains(argv[0], "/") {
		return Spec{}, nil, errors.New("sandbox: builder: name the command as found in PATH (agy, not a path)")
	}
	hs := Herramientas(argv[0])
	if len(hs) == 0 || hs[0].Motivo != "" {
		return Spec{}, nil, fmt.Errorf("sandbox: builder: %s cannot enter the box: %v", argv[0], hs)
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return Spec{}, nil, err
	}
	s, err := specBuilder(filepath.Clean(home), clon, tickets, argv[0], hs[0].RO)
	return s, append([]string{hs[0].Ruta}, argv[1:]...), err
}

func specBuilder(home, clon, tickets, agente string, ro []string) (Spec, error) {
	if !filepath.IsAbs(clon) {
		return Spec{}, fmt.Errorf("sandbox: builder: the clone must be absolute: %q", clon)
	}
	clon = filepath.Clean(clon)
	s := Spec{RW: []string{clon}, RO: ro, Cwd: clon, Net: true, HomeRO: true}
	for _, d := range agentes[agente] {
		p := filepath.Join(PerfilAgy(home), d.Rel)
		if fi, err := os.Stat(p); err != nil || !fi.IsDir() {
			return Spec{}, fmt.Errorf("sandbox: builder: no builder profile for %s (%s is missing); make it with `orq2 builder perfil %s`. The Owner's own state is never mounted", agente, p, agente)
		}
		s.EnHome = append(s.EnHome, Vinculo{p, filepath.Join(home, d.Destino)})
	}
	if tickets != "" {
		s.Vinculos = []Vinculo{{tickets, filepath.Join(clon, "tickets")}}
	}
	return s, nil
}
