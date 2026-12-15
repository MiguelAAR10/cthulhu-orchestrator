package cli

import (
	"os"
	"path/filepath"
	"testing"
)

func TestBrainEvidenceDates(t *testing.T) {
	for _, level := range []string{"owner-direction", "owner-experience", "mixed", "relayed"} {
		m := map[string]string{
			"status": "adopted", "title": "Regla", "source": "Acta", "evidence_level": level,
			"captured": "2026-01-01", "stale_after": "2027-01-01", "tags": "[brain]",
		}
		for _, date := range []string{"", "2025-12-31", "2026-01-01", "2026-02-28", "2026-02-29", "2026-03-01"} {
			m["verified"] = date
			want := date == "2026-01-01" || date == "2026-02-28" || date == "" && level != "relayed"
			if currentCard(m, "brain", "2026-02-28") != want {
				t.Errorf("%s verified %q: want current=%v", level, date, want)
			}
		}
	}
}

func TestBrainRejectsAmbiguousStatus(t *testing.T) {
	dir := t.TempDir()
	root, err := os.OpenRoot(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer root.Close()
	for _, key := range []string{"status ", "'status'", "\"status\""} {
		body := "---\nstatus: adopted\n" + key + ": superseded\n---\n"
		if err := os.WriteFile(filepath.Join(dir, "note.md"), []byte(body), 0600); err != nil {
			t.Fatal(err)
		}
		if brainHeader(root, "note.md") != nil {
			t.Errorf("accepted conflicting key %q", key)
		}
	}
}
