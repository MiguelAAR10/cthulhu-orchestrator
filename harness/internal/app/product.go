package app

import (
	"bytes"
	"context"
	"crypto/sha256"
	"fmt"
	"path"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"

	"orq/internal/gitx"
)

// ProductModel contains interpretations supplied by a reader, never authorizations.
type ProductModel struct {
	Schema   int            `json:"schema"`
	Project  string         `json:"project"`
	Revision string         `json:"revision"`
	Claims   []ProductClaim `json:"claims"`
}

type ProductClaim struct {
	ID      string          `json:"id"`
	Kind    string          `json:"kind"`
	State   string          `json:"state"`
	Text    string          `json:"text"`
	Sources []ProductSource `json:"sources"`
	Related []string        `json:"related"`
}

type ProductSource struct {
	Path string `json:"path"`
	Kind string `json:"kind"`
	Line int    `json:"line"`
}

type ProductReport struct {
	ProductModel
	Status       string          `json:"status"`
	Sources      []ProductSource `json:"sources"`
	Brain        []string        `json:"brain"`
	BrainDigest  string          `json:"brain_digest,omitempty"`
	BrainContext string          `json:"brain_context,omitempty"`
	Previous     string          `json:"previous,omitempty"`
	BrainChanged []string        `json:"brain_changed,omitempty"` // fichas que entraron, salieron o cambiaron desde la lectura guardada
	Pending      []string        `json:"pending,omitempty"`
	Review       []ProductReview `json:"review,omitempty"`
	blobs        map[string]string
}

// ProductReview says why a saved claim is in doubt, so a reader opens only what changed. Text is
// no longer backed: it is shown on request, never among the claims.
type ProductReview struct {
	ID        string          `json:"id"`
	Kind      string          `json:"kind"`
	Text      string          `json:"text,omitempty"`
	Sources   []ProductSource `json:"sources"`
	Changed   []string        `json:"changed,omitempty"`
	DependsOn []string        `json:"depends_on,omitempty"`
}

var productID = regexp.MustCompile(`^[a-z0-9][a-z0-9_-]{0,47}$`)

// ReadProduct inspects committed objects only. Even a "reviewed" report proves
// citation availability, never that the interpretation or running product is correct.
func ReadProduct(model *ProductModel) (ProductReport, error) { return ReadProductBrain(model, nil) }

// ReadProductBrain also accepts the selected Brain cards (path → content digest), so a claim can
// cite one with kind "brain" and line 1. Then only claims that depend on a changed card go stale.
func ReadProductBrain(model *ProductModel, brain map[string]string) (ProductReport, error) {
	var report ProductReport
	head, err := WorkflowHead()
	if err != nil {
		return report, fmt.Errorf("producto necesita un commit local")
	}
	common, err := WorkflowGitDir()
	if err != nil {
		return report, err
	}
	key := sha256.Sum256([]byte(common))
	project := fmt.Sprintf("%s-%x", filepath.Base(filepath.Dir(common)), key[:6])
	report = ProductReport{ProductModel: ProductModel{1, project, head, []ProductClaim{}}, Status: "inventory", Sources: []ProductSource{}, Brain: []string{}}
	if model != nil && (model.Schema != 1 || model.Project != project || model.Revision != head || len(model.Claims) == 0 || len(model.Claims) > 64) {
		return report, fmt.Errorf("modelo incompatible con proyecto, revisión o límite de 1–64 afirmaciones")
	}
	ctx, cancel := context.WithTimeout(context.Background(), gitx.Limite)
	defer cancel()
	files, err := gitx.ProductRead(ctx, "ls-tree", "--full-tree", "-r", "-z", head)
	if err != nil {
		return report, err
	}
	history, err := gitx.ProductRead(ctx, "rev-list", "-10", head)
	if err != nil {
		return report, err
	}
	blobs := map[string]string{}
	counts := map[string]int{}
	for entry := range strings.SplitSeq(string(files), "\x00") {
		meta, name, found := strings.Cut(entry, "\t")
		fields := strings.Fields(meta)
		if !found || len(fields) != 3 || !strings.HasPrefix(fields[0], "100") {
			continue
		}
		kind := sourceKind(name)
		if kind == "" {
			continue
		}
		blobs[name] = fields[2]
		if counts[kind] < 20 {
			report.Sources = append(report.Sources, ProductSource{name, kind, 1})
			counts[kind]++
		}
	}
	for _, sha := range strings.Fields(string(history)) {
		report.Sources = append(report.Sources, ProductSource{sha, "history", 1})
		blobs[sha] = "history"
	}
	for p, digest := range brain {
		blobs[brainKey(p)] = digest
	}
	report.blobs = blobs
	if model != nil {
		if err := checkClaims(ctx, model.Claims, blobs); err != nil {
			return report, err
		}
		report.Claims = model.Claims
		report.Status = "reviewed"
	}
	if current, e := WorkflowHead(); e != nil || head != current {
		return report, fmt.Errorf("cambió HEAD durante la lectura")
	}
	return report, nil
}

// This is a navigation hint based on filenames, not a classification of behaviour.
func sourceKind(name string) string {
	if len(name) > 240 || !utf8.ValidString(name) || strings.IndexFunc(name, unicode.IsControl) >= 0 || strings.Contains(name, "\\") {
		return ""
	}
	lower := strings.ToLower(name)
	for part := range strings.SplitSeq(lower, "/") {
		if part == "" || strings.HasPrefix(part, ".") || part == "node_modules" || part == "vendor" {
			return ""
		}
	}
	switch path.Ext(lower) {
	case ".md", ".rst", ".adoc", ".txt":
		return "doc"
	case ".go", ".ts", ".tsx", ".js", ".jsx", ".py", ".rb", ".java", ".php", ".cs", ".rs", ".kt", ".swift", ".vue", ".svelte", ".sql", ".sh", ".c", ".cpp", ".h", ".html", ".css":
		stem := strings.TrimSuffix(path.Base(lower), path.Ext(lower))
		if strings.Contains("/"+lower, "/tests/") || strings.Contains("/"+lower, "/test/") || strings.HasPrefix(stem, "test_") || strings.HasSuffix(stem, "_test") ||
			strings.HasSuffix(stem, ".test") || strings.HasSuffix(stem, ".spec") || strings.HasSuffix(stem, "test") && path.Ext(lower) == ".java" {
			return "test"
		}
		return "code"
	}
	return ""
}

func checkClaims(ctx context.Context, claims []ProductClaim, blobs map[string]string) error {
	ids := map[string]bool{}
	for _, c := range claims {
		if !productID.MatchString(c.ID) || ids[c.ID] {
			return fmt.Errorf("id de afirmación inválido o repetido")
		}
		ids[c.ID] = true
	}
	lines := map[string]int{}
	for i, c := range claims {
		if strings.TrimSpace(c.Text) == "" || len(c.Text) > 1024 || strings.IndexFunc(c.Text, unicode.IsControl) >= 0 ||
			!slices.Contains([]string{"actor", "process", "capability", "component", "rule", "decision", "conflict", "recommendation"}, c.Kind) ||
			!slices.Contains([]string{"implemented", "documented", "hypothesis", "unknown", "conflicting"}, c.State) ||
			len(c.Sources) == 0 || len(c.Sources) > 8 || len(c.Related) > 12 {
			return fmt.Errorf("afirmación inválida %s", c.ID)
		}
		for _, id := range c.Related {
			if id == c.ID || !ids[id] {
				return fmt.Errorf("relación inválida en %s", c.ID)
			}
		}
		if c.Related == nil {
			claims[i].Related = []string{}
		}
		seen := map[ProductSource]bool{}
		kinds := map[string]bool{}
		for _, ref := range c.Sources {
			if ref.Kind == "brain" {
				if blobs[brainKey(ref.Path)] == "" || seen[ref] || ref.Line != 1 {
					return fmt.Errorf("ficha de Brain no seleccionada o repetida en %s: %q", c.ID, ref.Path)
				}
				seen[ref] = true
				kinds[ref.Kind] = true
				continue
			}
			oid, ok := blobs[ref.Path]
			if !ok || seen[ref] || ref.Line < 1 {
				return fmt.Errorf("fuente ausente o repetida en %s: %q línea %d", c.ID, ref.Path, ref.Line)
			}
			seen[ref] = true
			kinds[ref.Kind] = true
			if oid == "history" {
				if ref.Kind != "history" || ref.Line != 1 {
					return fmt.Errorf("historial inválido en %s", c.ID)
				}
				continue
			}
			if ref.Kind != sourceKind(ref.Path) {
				return fmt.Errorf("tipo de fuente incorrecto en %s", c.ID)
			}
			if _, ok := lines[oid]; !ok {
				if len(lines) >= 64 {
					return fmt.Errorf("demasiados archivos citados")
				}
				body, err := gitx.ProductRead(ctx, "cat-file", "blob", oid)
				if err != nil || bytes.IndexByte(body, 0) >= 0 || !utf8.Valid(body) {
					return fmt.Errorf("texto de fuente inválido en %s", c.ID)
				}
				lines[oid] = bytes.Count(body, []byte{'\n'})
				if len(body) > 0 && body[len(body)-1] != '\n' {
					lines[oid]++
				}
			}
			if ref.Line > lines[oid] {
				return fmt.Errorf("línea inexistente en %s", c.ID)
			}
		}
		switch {
		case c.State == "implemented" && (!kinds["code"] || !kinds["test"]),
			c.State == "documented" && !kinds["doc"],
			(c.Kind == "conflict") != (c.State == "conflicting"),
			c.Kind == "conflict" && len(seen) < 2,
			c.Kind == "recommendation" && (c.State != "hypothesis" || len(c.Related) == 0):
			return fmt.Errorf("estado sin respaldo suficiente en %s", c.ID)
		}
	}
	return nil
}

// ProductSnapshot is a private reading aid, not evidence for accepting work.
// Save only the identities of cited sources, never the inventory or file bodies.
type ProductSnapshot struct {
	Model       ProductModel
	BrainDigest string
	Cited       map[string]string
	BrainCards  map[string]string `json:",omitempty"` // selected card → digest; absent in older saves
}

// brainKey keeps Brain cards apart from repository paths in the same table.
func brainKey(p string) string { return "brain:" + p }

func sourceKey(ref ProductSource) string {
	if ref.Kind == "brain" {
		return brainKey(ref.Path)
	}
	return ref.Path
}

func (r ProductReport) Snapshot() ProductSnapshot {
	s := ProductSnapshot{Model: r.ProductModel, BrainDigest: r.BrainDigest, Cited: map[string]string{}, BrainCards: map[string]string{}}
	for _, c := range r.Claims {
		for _, ref := range c.Sources {
			s.Cited[sourceKey(ref)] = r.blobs[sourceKey(ref)]
		}
	}
	for k, v := range r.blobs {
		if p, ok := strings.CutPrefix(k, "brain:"); ok {
			s.BrainCards[p] = v
		}
	}
	return s
}

// Resume drops changed claims and any claim depending on them through related. A changed Brain
// card only drops the claims that cite it; a save without card digests loses the whole topic.
// New files may still add contrary evidence.
func (r *ProductReport) Resume(s ProductSnapshot) error {
	m := s.Model
	if m.Schema != r.Schema || m.Project != r.Project || len(m.Claims) < 1 || len(m.Claims) > 64 || !revisionID.MatchString(m.Revision) {
		return fmt.Errorf("mapa guardado incompatible")
	}
	legacy := s.BrainDigest != r.BrainDigest && s.BrainCards == nil
	if s.BrainDigest != r.BrainDigest && !legacy {
		now := map[string]string{}
		for k, v := range r.blobs {
			if p, ok := strings.CutPrefix(k, "brain:"); ok {
				now[p] = v
			}
		}
		for p, v := range s.BrainCards {
			if now[p] != v {
				r.BrainChanged = append(r.BrainChanged, p)
			}
		}
		for p := range now {
			if _, ok := s.BrainCards[p]; !ok {
				r.BrainChanged = append(r.BrainChanged, p)
			}
		}
		slices.Sort(r.BrainChanged)
	}
	stale := map[string]bool{}
	for _, c := range m.Claims {
		if legacy {
			stale[c.ID] = true
		}
		for _, ref := range c.Sources {
			k := sourceKey(ref)
			if s.Cited[k] == "" || r.blobs[k] != s.Cited[k] {
				stale[c.ID] = true
			}
		}
	}
	for {
		before := len(stale)
		for _, c := range m.Claims {
			for _, id := range c.Related {
				if stale[id] {
					stale[c.ID] = true
				}
			}
		}
		if len(stale) == before {
			break
		}
	}
	r.Previous = m.Revision
	r.Status = "reviewed"
	for _, c := range m.Claims {
		if stale[c.ID] {
			r.Status = "partial"
			r.Pending = append(r.Pending, c.ID)
			if !legacy { // a save without card digests cannot say which claim depended on what
				v := ProductReview{ID: c.ID, Kind: c.Kind, Text: c.Text, Sources: c.Sources}
				for _, ref := range c.Sources {
					if k := sourceKey(ref); r.blobs[k] != s.Cited[k] && !slices.Contains(v.Changed, k) {
						v.Changed = append(v.Changed, k)
					}
				}
				for _, id := range c.Related {
					if stale[id] {
						v.DependsOn = append(v.DependsOn, id)
					}
				}
				r.Review = append(r.Review, v)
			}
		} else {
			r.Claims = append(r.Claims, c)
		}
	}
	ctx, cancel := context.WithTimeout(context.Background(), gitx.Limite)
	defer cancel()
	if err := checkClaims(ctx, r.Claims, r.blobs); err != nil {
		return err
	}
	if head, err := WorkflowHead(); err != nil || head != r.Revision {
		return fmt.Errorf("cambió HEAD al recuperar el mapa")
	}
	return nil
}

var revisionID = regexp.MustCompile("^[a-f0-9]{40}([a-f0-9]{24})?$")
