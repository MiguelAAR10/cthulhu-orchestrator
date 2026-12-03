package sandbox

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// agentes: each agent CLI's own config/auth dirs under $HOME, mounted where it expects them, writable
// only if it must write there. agy writes its log, crashes, conversations and token in antigravity-cli;
// what the Owner's own agy later runs (bin shims, skills, updates) stays read-only inside it.
var agentes = map[string][]struct {
	Rel string
	RW  bool
}{"agy": {{".gemini/antigravity-cli", true}, {".gemini/config", false}, {".gemini/antigravity-cli/bin", false},
	{".gemini/antigravity-cli/skills", false}, {".gemini/antigravity-cli/updater", false}, {".gemini/antigravity-cli/builtin", false}}}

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
		p := filepath.Join(home, d.Rel)
		if _, err := os.Stat(p); err != nil {
			continue
		}
		if d.RW {
			s.RW = append(s.RW, p)
		} else {
			s.RO = append(s.RO, p)
		}
	}
	if tickets != "" {
		s.Vinculos = []Vinculo{{tickets, filepath.Join(clon, "tickets")}}
	}
	return s, nil
}
