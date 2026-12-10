package panel

import (
	"encoding/hex"
	"encoding/json"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"syscall"
)

const evidenceLabel = "<evidence>"

var slugSeparators = regexp.MustCompile(`[^\p{L}\p{N}]+`)

type receiptKey struct{ ticket, branch string }
type integrationKey struct{ ticket, sha string }

type deliveryEvidence struct {
	product    string
	rows       []EvidenceV1
	scanned    bool
	incomplete map[string]bool
	current    map[receiptKey]string
	integrated map[integrationKey]string
}

func evidenceRoot() string {
	if dir, ok := os.LookupEnv("CTHULHU_EVIDENCE"); ok {
		return dir
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return ""
	}
	return filepath.Join(home, "cthulhu-evidence")
}

func (e deliveryEvidence) directorySource(nn string) string {
	return evidenceLabel + "/" + e.product + "/" + nn
}

func readDeliveryEvidence(root string, name *string, heads map[string]string, runs map[string]*recordedRun) deliveryEvidence {
	e := deliveryEvidence{product: "*"}
	if name == nil {
		return e
	}
	e.product = slugSeparators.ReplaceAllString(strings.ToLower(*name), "-")
	if root == "" {
		return e
	}
	root, err := filepath.Abs(root)
	if err != nil {
		return e
	}
	base, err := os.OpenFile(root, os.O_RDONLY|syscall.O_NOFOLLOW|syscall.O_DIRECTORY, 0)
	if err != nil {
		return e
	}
	defer base.Close()
	product, err := openEvidenceEntry(base, e.product, syscall.O_DIRECTORY)
	if os.IsNotExist(err) {
		e.scanned, e.rows = true, []EvidenceV1{}
		return e
	}
	if err != nil {
		return e
	}
	defer product.Close()
	dirs, err := evidenceEntries(product)
	if err != nil {
		return e
	}

	e.scanned = true
	e.incomplete = make(map[string]bool)
	e.current = make(map[receiptKey]string)
	e.integrated = make(map[integrationKey]string)
	tips := make(map[string]map[string]bool)
	for branch, run := range runs {
		if tip := heads[branch]; tip != "" {
			nn := runField(run.start, "ticket")
			if tips[nn] == nil {
				tips[nn] = make(map[string]bool)
			}
			tips[nn][tip] = true
		}
	}
	for _, entry := range dirs {
		nn := entry.Name()
		if validTicketNumber(nn) {
			e.readDeliveryDir(product, entry, root, heads, tips[nn])
		}
	}
	if len(e.rows) == 0 && len(e.incomplete) == 0 {
		e.rows = []EvidenceV1{}
	}
	return e
}

func (e *deliveryEvidence) readDeliveryDir(product *os.File, entry os.DirEntry, root string, heads map[string]string, tips map[string]bool) {
	nn := entry.Name()
	if !entry.IsDir() {
		e.incomplete[nn] = true
		return
	}
	dir, err := openEvidenceEntry(product, nn, syscall.O_DIRECTORY)
	if err != nil {
		e.incomplete[nn] = true
		return
	}
	defer dir.Close()
	entries, err := evidenceEntries(dir)
	if err != nil {
		e.incomplete[nn] = true
		return
	}

	source := e.directorySource(nn)
	for tip := range tips {
		name := "integrated-" + tip[:8] + ".txt"
		raw, err := readEvidenceFile(dir, name)
		if err == nil && validIntegration(string(raw), tip) {
			e.integrated[integrationKey{nn, tip}] = source + "/" + name
		}
	}
	for _, entry := range entries {
		name := entry.Name()
		if !entry.Type().IsRegular() || !strings.HasPrefix(name, "receipt-") || !strings.HasSuffix(name, ".md") {
			continue
		}
		if len(e.rows) == MaxRegistros {
			e.incomplete[nn] = true
			return
		}
		raw, err := readEvidenceFile(dir, name)
		if err != nil {
			e.incomplete[nn] = true
		}
		sha, branch := receiptCommit(string(raw))
		label := source + "/" + name
		row := EvidenceV1{
			SHA:     textValue(sha, label+"#Commit"),
			Path:    textValue(filepath.Join(root, e.product, nn, name), label),
			Verdict: receiptVerdict(dir, source, label, sha, branch, heads[branch]),
		}
		e.rows = append(e.rows, row)
		if sha != "" && strings.EqualFold(sha, heads[branch]) {
			key := receiptKey{nn, branch}
			if e.current[key] == "" {
				e.current[key] = row.SHA.Source
			}
		}
	}
}

// Open only single directory entries relative to already opened directories.
// Replacing a scanned entry with a symlink cannot redirect a later read.
func openEvidenceEntry(parent *os.File, name string, flags int) (*os.File, error) {
	fd, err := syscall.Openat(int(parent.Fd()), name, os.O_RDONLY|syscall.O_NOFOLLOW|syscall.O_NONBLOCK|syscall.O_CLOEXEC|flags, 0)
	if err != nil {
		return nil, err
	}
	return os.NewFile(uintptr(fd), name), nil
}

func evidenceEntries(dir *os.File) ([]os.DirEntry, error) {
	entries, err := readBoundedDir(dir)
	if err != nil {
		return nil, err
	}
	slices.SortFunc(entries, func(a, b os.DirEntry) int { return strings.Compare(a.Name(), b.Name()) })
	return entries, nil
}

func readEvidenceFile(dir *os.File, name string) ([]byte, error) {
	file, err := openEvidenceEntry(dir, name, 0)
	if err != nil {
		return nil, err
	}
	defer file.Close()
	if err := checkRegular(file); err != nil {
		return nil, err
	}
	return readBounded(file, MaxArchivo)
}

func receiptCommit(text string) (sha, branch string) {
	for line := range strings.SplitSeq(text, "\n") {
		line = strings.TrimSpace(line)
		line = strings.TrimSpace(strings.TrimPrefix(line, "- "))
		fields, ok := strings.CutPrefix(line, "**Commit:**")
		if !ok {
			continue
		}
		parts := strings.Fields(fields)
		if len(parts) == 0 {
			return "", ""
		}
		sha = unquoteReceiptField(parts[0])
		if !validHex(sha, 40) {
			return "", ""
		}
		if len(parts) == 3 && parts[1] == "on" {
			branch = unquoteReceiptField(parts[2])
		}
		return sha, branch
	}
	return "", ""
}

func unquoteReceiptField(field string) string {
	if inner, ok := strings.CutPrefix(field, "`"); ok {
		if inner, ok = strings.CutSuffix(inner, "`"); ok {
			return inner
		}
	}
	return field
}

func validHex(s string, size int) bool {
	if len(s) != size {
		return false
	}
	_, err := hex.DecodeString(s)
	return err == nil
}

func validIntegration(text, tip string) bool {
	line := strings.TrimSuffix(text, "\n")
	if strings.ContainsAny(line, "\r\n") {
		return false
	}
	fields := strings.Fields(line)
	if len(fields) != 10 || fields[0] != "integrated" || fields[1] != tip ||
		fields[2] != "base" || fields[4] != "ticket" || fields[6] != "review" || fields[8] != "pr" {
		return false
	}
	pr, err := strconv.Atoi(fields[9])
	return validHex(fields[3], 40) && validHex(fields[5], 64) && validHex(fields[7], 64) && err == nil && pr > 0
}

func receiptVerdict(dir *os.File, source, receipt, sha, branch, tip string) Sourced[*string] {
	if sha == "" || branch == "" {
		return textValue("", receipt+"#Commit")
	}
	ref := "refs/heads/" + branch
	switch match := tipMatch(sha, tip); match {
	case tipMissing:
		return textValue("", ref)
	case tipStale:
		return textValue("stale", ref+" = "+tip)
	}
	name := "exam-" + strings.ToLower(sha[:8]) + ".json"
	label := source + "/" + name
	raw, err := readEvidenceFile(dir, name)
	if err != nil {
		return textValue("", label)
	}
	return examVerdict(raw, sha, label)
}

type tipComparison int

const (
	tipMissing tipComparison = iota
	tipStale
	tipCurrent
)

func tipMatch(sha, tip string) tipComparison {
	if tip == "" {
		return tipMissing
	}
	if !strings.EqualFold(sha, tip) {
		return tipStale
	}
	return tipCurrent
}

func examVerdict(raw []byte, sha, source string) Sourced[*string] {
	var exam struct {
		SHA      string `json:"sha"`
		ExitCode *int   `json:"exit_code"`
	}
	if json.Unmarshal(raw, &exam) != nil || exam.ExitCode == nil || !strings.EqualFold(exam.SHA, sha) {
		return textValue("", source)
	}
	if *exam.ExitCode == 0 {
		return textValue("PASS", source+"#exit_code")
	}
	return textValue("FAIL", source+"#exit_code")
}
