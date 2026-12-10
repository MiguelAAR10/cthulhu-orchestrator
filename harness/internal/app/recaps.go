package app

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"syscall"
	"time"

	"orq/internal/config"
	"orq/internal/ghx"
	"orq/internal/gitx"
	"orq/internal/identidad"
	"orq/internal/orqdir"
	"orq/internal/ticket"
)

const recapDeadline = 5 * time.Second

// OpenMetrics opens the project without initializing .orq or the terminal.
func OpenMetrics() (Proyecto, error) {
	root, err := metricsRoot()
	if err != nil {
		return Proyecto{}, err
	}
	cfg, err := config.Cargar(root)
	if err != nil {
		return Proyecto{}, fmt.Errorf("orq: %w. Revísala con `orq config ver`", err)
	}
	return Proyecto{Root: root, Dir: filepath.Join(root, ".orq"), Cfg: cfg}, nil
}

func metricsRoot() (string, error) {
	if root := os.Getenv("ORQ_ROOT"); root != "" {
		return root, nil
	}
	common, err := recapGit("", "rev-parse", "--path-format=absolute", "--git-common-dir")
	if err != nil {
		return "", errors.New("orq: no estás dentro de un repositorio git")
	}
	root := filepath.Dir(common)
	if identidad.EsOrq2() {
		return metricsCloneRoot(root)
	}
	return root, nil
}

// Match orqdir's worker-clone resolution while keeping the Git discovery call
// under the metrics deadline. orqdir.Root does not take a context.
func metricsCloneRoot(root string) (string, error) {
	for dir := root; ; dir = filepath.Dir(dir) {
		path := filepath.Join(dir, ".git", orqdir.MarcaClon)
		raw, err := os.ReadFile(path)
		if err == nil {
			var marker struct{ Root string }
			if json.Unmarshal(raw, &marker) != nil || !filepath.IsAbs(marker.Root) {
				return "", fmt.Errorf("worker clone marker %s names no absolute project root", path)
			}
			if st, err := os.Stat(marker.Root); err != nil || !st.IsDir() {
				return "", fmt.Errorf("worker clone marker %s names an unavailable project %s", path, marker.Root)
			}
			return filepath.Clean(marker.Root), nil
		}
		if !errors.Is(err, os.ErrNotExist) && !errors.Is(err, syscall.ENOTDIR) {
			return "", fmt.Errorf("worker clone marker %s: %w", path, err)
		}
		if filepath.Dir(dir) == dir {
			return root, nil
		}
	}
}

// RecapSource identifies the two commits and the authority for the merge.
type RecapSource struct {
	Approved, Merge string
	PR, Head        string
}

// RecapFacts are the measurements and metadata proved by a recap's history.
type RecapFacts struct {
	Seconds               int64
	Files, Added, Deleted string
	Risk, Value           string
}

// ReadRecapFacts verifies the cited history before deriving any measurements.
func (p Proyecto) ReadRecapFacts(number string, source RecapSource) (RecapFacts, error) {
	approved, ok := resolveRecapCommit(p.Root, source.Approved)
	if !ok {
		return RecapFacts{}, unknownRecapCommit(source.Approved)
	}
	merge, ok := resolveRecapCommit(p.Root, source.Merge)
	if !ok {
		return RecapFacts{}, unknownRecapCommit(source.Merge)
	}
	if !p.isRecapApproval(number, approved) {
		return RecapFacts{}, fmt.Errorf("not the approved commit of ticket %s", number)
	}
	if !isRecapMerge(p.Root, approved, merge, source) {
		return RecapFacts{}, fmt.Errorf("not the merge commit of ticket %s", number)
	}
	return p.measureRecap(number, approved, merge)
}

func unknownRecapCommit(cite string) error {
	if cite == "" {
		cite = "unknown"
	}
	return fmt.Errorf("unknown commit %s", cite)
}

var recapHex = regexp.MustCompile(`^[0-9a-fA-F]{7,40}$`)

func resolveRecapCommit(root, cite string) (string, bool) {
	if !recapHex.MatchString(cite) {
		return "", false
	}
	oid, err := recapGit(root, "rev-parse", "--verify", "--end-of-options", strings.ToLower(cite)+"^{commit}")
	// A ref named with hexadecimal digits must not stand in for an object ID.
	return oid, err == nil && strings.HasPrefix(oid, strings.ToLower(cite))
}

func (p Proyecto) isRecapApproval(number, commit string) bool {
	raw, _, err := recapTicketAt(p.Root, commit, number)
	if err != nil {
		return false
	}
	options := ticket.Opciones{Owner: strings.TrimSpace(p.Cfg.Owner)}
	checked := ticket.Check(raw, options)
	if !checked.Listo() {
		return false
	}
	parents, err := recapGit(p.Root, "log", "-1", "--format=%P", commit, "--")
	if err != nil {
		return false
	}
	first, _, _ := strings.Cut(parents, " ")
	if first == "" {
		return true
	}
	previous, found, err := recapTicketAt(p.Root, first, number)
	if err != nil {
		return false
	}
	if !found {
		return true
	}
	parent := ticket.Check(previous, options)
	return !parent.Listo() || parent.Revision != checked.Revision
}

func isRecapMerge(root, approved, merge string, source RecapSource) bool {
	recorded := recapMergeOID(root, merge, source)
	if recorded != merge {
		return false
	}
	ctx, cancel := context.WithTimeout(context.Background(), recapDeadline)
	defer cancel()
	containsApproval, err := gitx.EsAncestro(ctx, root, approved, merge)
	return err == nil && containsApproval
}

var recapPR = regexp.MustCompile(`^[1-9][0-9]{0,19}$`)

func recapMergeOID(root, merge string, source RecapSource) string {
	if source.PR != "" {
		if !recapPR.MatchString(source.PR) {
			return ""
		}
		raw, err := ghx.Salida(context.Background(), root, recapDeadline, "pr", "view", source.PR, "--json", "mergeCommit")
		if err != nil {
			return ""
		}
		var reply struct {
			MergeCommit struct{ OID string }
		}
		if err := json.Unmarshal(raw, &reply); err != nil {
			return ""
		}
		return reply.MergeCommit.OID
	}
	head, ok := resolveRecapCommit(root, source.Head)
	if !ok {
		return ""
	}
	second, err := recapGit(root, "rev-parse", "--verify", merge+"^2")
	if err != nil || second != head {
		return ""
	}
	return merge
}

func recapTicketAt(root, commit, number string) (raw string, found bool, err error) {
	names, err := recapGitBytes(root, "ls-tree", "-z", "--name-only", commit, "--", "tickets/")
	if err != nil {
		return "", false, err
	}
	var path string
	for name := range strings.SplitSeq(string(names), "\x00") {
		prefix := "tickets/" + number + "-"
		if !strings.HasPrefix(name, prefix) || !strings.HasSuffix(name, ".md") || filepath.Dir(name) != "tickets" {
			continue
		}
		if path != "" {
			return "", false, errors.New("ambiguous ticket path")
		}
		path = name
	}
	if path == "" {
		return "", false, nil
	}
	blob, err := recapGitBytes(root, "cat-file", "blob", commit+":"+path)
	return string(blob), err == nil, err
}

func recapGit(root string, args ...string) (string, error) {
	raw, err := recapGitBytes(root, args...)
	return strings.TrimSpace(string(raw)), err
}

func recapGitBytes(root string, args ...string) ([]byte, error) {
	ctx, cancel := context.WithTimeout(context.Background(), recapDeadline)
	defer cancel()
	return gitx.Bytes(ctx, root, args...)
}
