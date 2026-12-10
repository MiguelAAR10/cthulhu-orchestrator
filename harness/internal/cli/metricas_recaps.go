package cli

import (
	"cmp"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"syscall"

	"orq/internal/app"
)

const (
	recapDirectory = "docs/deliveries"
	recapName      = "recap-slice.md"
	recapPattern   = recapDirectory + "/*/" + recapName
	recapFileLimit = 1024
	recapByteLimit = 1 << 20
	recapNote      = "note: hours are duration, not efficiency; read them with size, risk, Owner minutes and repair rounds"
)

type recapRow struct{ metric, value, source string }

func printRecapMetrics(p app.Proyecto, stdout, stderr io.Writer) int {
	root, err := os.OpenRoot(p.Root)
	if err != nil {
		fmt.Fprintf(stderr, "refused %s: %v\n", recapDirectory, err)
		return 1
	}
	defer root.Close()

	paths, total, err := recapPaths(root)
	if err != nil {
		fmt.Fprintf(stderr, "refused %s: %v\n", recapDirectory, err)
		return 1
	}
	if total == 0 {
		fmt.Fprintf(stdout, "recaps: none (%s)\n", recapPattern)
		fmt.Fprintln(stdout, recapNote)
		return 0
	}
	fmt.Fprintf(stdout, "recaps: %d (%s)\n", total, recapPattern)
	code := 0
	for _, path := range paths {
		if err := printRecap(root, path, p, stdout); err != nil {
			writeRecapText(stderr, fmt.Sprintf("refused %s: %v\n", path, err))
			code = 1
		}
	}
	if total > recapFileLimit {
		fmt.Fprintf(stderr, "refused %s: more than %d recap files\n", recapDirectory, recapFileLimit)
		code = 1
	}
	fmt.Fprintln(stdout, recapNote)
	return code
}

func recapPaths(root *os.Root) ([]string, int, error) {
	dirs, err := fs.ReadDir(root.FS(), recapDirectory)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, 0, nil
	}
	if err != nil {
		return nil, 0, err
	}
	var paths []string
	total := 0
	for _, dir := range dirs {
		if !dir.IsDir() {
			continue
		}
		path := filepath.Join(recapDirectory, dir.Name(), recapName)
		if _, err := root.Lstat(path); errors.Is(err, fs.ErrNotExist) {
			continue
		}
		total++
		if total <= recapFileLimit {
			paths = append(paths, path)
		}
	}
	return paths, total, nil
}

func printRecap(root *os.Root, path string, p app.Proyecto, out io.Writer) error {
	raw, err := readRecap(root, path)
	if err != nil {
		return err
	}
	rows, err := parseRecapRows(raw)
	if err != nil {
		return err
	}
	id := filepath.Base(filepath.Dir(path))
	facts, err := p.ReadRecapFacts(id, parseRecapSource(rows[0].source))
	if err != nil {
		return err
	}
	hours := fmt.Sprintf("%.1f", float64(facts.Seconds)/3600)
	if !recapHoursMatch(rows[0].value, facts.Seconds) {
		return fmt.Errorf("hours mismatch: written %s, git %s", rows[0].value, hours)
	}

	line := func(metric, value string) {
		writeRecapText(out, fmt.Sprintf("%s · %s · %s\n", id, metric, value))
	}
	line("hours aprobado→merge (git)", hours)
	line("size (git)", fmt.Sprintf("%s files, +%s −%s", facts.Files, facts.Added, facts.Deleted))
	line("risk (ticket)", facts.Risk)
	line("value (ticket)", facts.Value)
	for _, row := range rows[1:] {
		line(row.metric, row.value)
	}
	return nil
}

// The CLI's identity writer localizes command names in its own prose.
// Keep those tokens literal in values and labels quoted from project files.
func writeRecapText(out io.Writer, text string) {
	for {
		i := strings.Index(text, "orq")
		if i < 0 {
			io.WriteString(out, text)
			return
		}
		io.WriteString(out, text[:i+2])
		text = text[i+2:]
	}
}

func readRecap(root *os.Root, path string) (string, error) {
	before, err := root.Lstat(path)
	if err != nil {
		return "", err
	}
	if !before.Mode().IsRegular() {
		return "", errors.New("recap must be a regular file")
	}
	// Nonblocking open also covers a file replaced with a FIFO after Lstat.
	f, err := root.OpenFile(path, os.O_RDONLY|syscall.O_NONBLOCK, 0)
	if err != nil {
		return "", err
	}
	defer f.Close()
	if err := checkRecapFile(f, before); err != nil {
		return "", err
	}
	raw, err := io.ReadAll(io.LimitReader(f, recapByteLimit))
	if err != nil {
		return "", err
	}
	if err := checkRecapFile(f, before); err != nil {
		return "", err
	}
	return string(raw), nil
}

func checkRecapFile(f *os.File, before os.FileInfo) error {
	info, err := f.Stat()
	if err != nil {
		return err
	}
	if !os.SameFile(before, info) || !info.Mode().IsRegular() {
		return errors.New("recap must be a regular file")
	}
	if info.Size() > recapByteLimit {
		return errors.New("recap exceeds 1 MiB")
	}
	return nil
}

var (
	recapHashToken = regexp.MustCompile(`\b[0-9a-fA-F]{7,40}\b`)
	recapPRToken   = regexp.MustCompile(`\bPR[ \t]+#([1-9][0-9]*)\b`)
	recapHeadToken = regexp.MustCompile("\\bhead[ \\t]+`?([0-9a-fA-F]{7,40})\\b")
	recapDecimal   = regexp.MustCompile(`^[+-]?(?:[0-9]+(?:\.[0-9]*)?|\.[0-9]+)$`)
)

func parseRecapSource(text string) app.RecapSource {
	var source app.RecapSource
	indices := recapHashToken.FindAllStringIndex(text, 2)
	if len(indices) == 0 {
		return source
	}
	source.Approved = text[indices[0][0]:indices[0][1]]
	if len(indices) == 1 {
		return source
	}
	source.Merge = text[indices[1][0]:indices[1][1]]
	reference := text[indices[1][1]:]
	if pr := recapPRToken.FindStringSubmatch(reference); pr != nil {
		source.PR = pr[1]
	} else if head := recapHeadToken.FindStringSubmatch(reference); head != nil {
		source.Head = head[1]
	}
	return source
}

func recapHoursMatch(written string, seconds int64) bool {
	if seconds < 0 || !recapDecimal.MatchString(written) {
		return false
	}
	whole, fraction, _ := strings.Cut(strings.TrimLeft(written, "+-"), ".")
	hours, err := strconv.ParseInt("0"+whole, 10, 64)
	if err != nil {
		return false
	}
	const tolerance = 360 // 0.1 h in seconds
	if strings.HasPrefix(written, "-") {
		return compareRecapHours(hours, fraction, tolerance-seconds) <= 0
	}
	return compareRecapHours(hours, fraction, seconds-tolerance) >= 0 &&
		compareRecapHours(hours, fraction, seconds+tolerance) <= 0
}

// Compare decimal hours with a boundary in seconds by long division. This
// keeps the inclusive tolerance exact at the boundary and uses constant space.
func compareRecapHours(hours int64, fraction string, boundSeconds int64) int {
	if boundSeconds < 0 {
		return 1
	}
	if order := cmp.Compare(hours, boundSeconds/3600); order != 0 {
		return order
	}
	remainder := boundSeconds % 3600
	for i := 0; i < len(fraction); i++ {
		remainder *= 10
		if order := cmp.Compare(int64(fraction[i]-'0'), remainder/3600); order != 0 {
			return order
		}
		remainder %= 3600
	}
	return cmp.Compare(int64(0), remainder)
}
