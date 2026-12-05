package cli

import (
	"fmt"
	"regexp"
	"strings"
)

const (
	recapMetricsHeading = "## Metrics for this slice"
	recapLearning       = "Owner minutes, learning and decisions"
	recapSupervision    = "Owner minutes, operational supervision"
)

func parseRecapRows(raw string) ([]recapRow, error) {
	var rows []recapRow
	ownerRows := make(map[string]bool, 2)
	for _, line := range recapTableLines(raw) {
		cells := recapCells(line)
		if len(cells) == 0 {
			break
		}
		metric := cells[0]
		if len(cells) < 2 || blankRecapValue(cells[1]) {
			return nil, blankRecapRow(metric)
		}
		row := recapRow{metric: metric, value: cells[1]}
		if len(cells) >= 3 {
			row.source = cells[2]
		}
		label, _, _ := strings.Cut(row.metric, " (")
		if label == recapLearning || label == recapSupervision {
			ownerRows[label] = true
		}
		rows = append(rows, row)
	}
	if len(rows) == 0 {
		return nil, blankRecapRow("metrics table")
	}
	for _, name := range []string{recapLearning, recapSupervision} {
		if !ownerRows[name] {
			return nil, blankRecapRow(name)
		}
	}
	return rows, nil
}

func blankRecapRow(metric string) error {
	return fmt.Errorf("blank row: %s", metric)
}

var recapPlaceholder = regexp.MustCompile(`^<[^<>]*>$`)

func blankRecapValue(value string) bool {
	switch value {
	case "", "yes / no", "yes / no, with the output path", "read / not read, each":
		return true
	default:
		return recapPlaceholder.MatchString(value)
	}
}

var (
	recapDivider = regexp.MustCompile(`^:?-{3,}:?$`)
	recapFence   = regexp.MustCompile("^(?:`{3,}|~{3,})")
)

func recapTableLines(raw string) []string {
	lines := strings.Split(raw, "\n")
	inSection := false
	fence := ""
	for i, line := range lines {
		line = strings.TrimSpace(line)
		if marker := recapFence.FindString(line); fence != "" {
			if strings.HasPrefix(marker, fence) && strings.TrimSpace(line[len(marker):]) == "" {
				fence = ""
			}
			continue
		} else if marker != "" {
			fence = marker
			continue
		}
		switch {
		case strings.HasPrefix(line, recapMetricsHeading):
			inSection = true
		case inSection && strings.HasPrefix(line, "## "):
			return nil
		case inSection && i+1 < len(lines) && isRecapTableHeader(line, lines[i+1]):
			return lines[i+2:]
		}
	}
	return nil
}

func isRecapTableHeader(header, divider string) bool {
	cells := recapCells(header)
	if len(cells) != 3 || cells[0] != "Metric" || cells[1] != "Value" || cells[2] != "Source" {
		return false
	}
	pieces := recapCells(divider)
	return len(pieces) == 3 && recapDivider.MatchString(pieces[0]) &&
		recapDivider.MatchString(pieces[1]) && recapDivider.MatchString(pieces[2])
}

// recapCells keeps the cell's Markdown as written, including pipes inside
// inline code and escaped pipes.
func recapCells(line string) []string {
	line = strings.TrimSpace(line)
	if !strings.Contains(line, "|") {
		return nil
	}
	line = strings.TrimPrefix(line, "|")
	var cells []string
	start, codeTicks := 0, 0
	for i := 0; i < len(line); {
		switch line[i] {
		case '\\':
			if i+1 < len(line) && codeTicks == 0 {
				i += 2
				continue
			}
		case '`':
			end := i + 1
			for end < len(line) && line[end] == '`' {
				end++
			}
			switch codeTicks {
			case 0:
				codeTicks = end - i
			case end - i:
				codeTicks = 0
			}
			i = end
			continue
		case '|':
			if codeTicks == 0 {
				cells = append(cells, strings.TrimSpace(line[start:i]))
				start = i + 1
			}
		}
		i++
	}
	if start < len(line) {
		cells = append(cells, strings.TrimSpace(line[start:]))
	}
	return cells
}
