package ticket

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"
)

// Capacidad is one external skill the entry uses and never edits, with where it came from and the
// digest of its SKILL.md when it was recorded (skills/cthulhu/capabilities.json).
type Capacidad struct {
	Name     string `json:"name"`
	Path     string `json:"path"`             // its folder (or its SKILL.md), absolute or ~/…
	Origin   string `json:"origin,omitempty"` // upstream author or repo, when known
	SHA256   string `json:"sha256"`           // of its SKILL.md
	Recorded string `json:"recorded"`         // YYYY-MM-DD
	UsedFor  string `json:"used_for,omitempty"`
}

var hex64 = regexp.MustCompile(`^[0-9a-f]{64}$`)

// LeerCapacidades parses capabilities.json. Malformed means: not JSON, an unknown field, or an entry
// without name, path, a 64-hex sha256 or a real recorded date. A changed digest is not malformed.
func LeerCapacidades(raw []byte) ([]Capacidad, error) {
	var doc struct {
		Skills []Capacidad `json:"skills"`
	}
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&doc); err != nil {
		return nil, fmt.Errorf("capacidades: %w", err)
	}
	if dec.More() {
		return nil, errors.New("capacidades: content after the object")
	}
	for i, c := range doc.Skills {
		donde := fmt.Sprintf("capacidades: skills[%d]", i)
		switch {
		case strings.TrimSpace(c.Name) == "":
			return nil, errors.New(donde + ": name is empty")
		case strings.TrimSpace(c.Path) == "":
			return nil, fmt.Errorf("%s (%s): path is empty", donde, c.Name)
		case !hex64.MatchString(c.SHA256):
			return nil, fmt.Errorf("%s (%s): sha256 must be 64 lowercase hex characters", donde, c.Name)
		}
		if _, err := time.Parse("2006-01-02", c.Recorded); err != nil {
			return nil, fmt.Errorf("%s (%s): recorded %q is not a YYYY-MM-DD date", donde, c.Name, c.Recorded)
		}
	}
	return doc.Skills, nil
}

// Archivo is the SKILL.md whose digest is recorded.
func (c Capacidad) Archivo() string {
	p := c.Path
	if strings.HasPrefix(p, "~/") {
		if home, err := os.UserHomeDir(); err == nil {
			p = filepath.Join(home, p[2:])
		}
	}
	if strings.HasSuffix(p, ".md") {
		return p
	}
	return filepath.Join(p, "SKILL.md")
}

// Digest is the current sha256 of the skill's SKILL.md.
func (c Capacidad) Digest() (string, error) {
	raw, err := os.ReadFile(c.Archivo())
	if err != nil {
		return "", err
	}
	sum := sha256.Sum256(raw)
	return hex.EncodeToString(sum[:]), nil
}
