package app

import (
	"fmt"
	"reflect"
	"regexp"
	"strings"
	"time"

	"orq/internal/ticket"
)

func (p Proyecto) measureRecap(number, approved, merge string) (RecapFacts, error) {
	start, err := recapCommitDate(p.Root, approved)
	if err != nil {
		return RecapFacts{}, err
	}
	end, err := recapCommitDate(p.Root, merge)
	if err != nil {
		return RecapFacts{}, err
	}

	stats, err := recapGit(p.Root, "diff", "--shortstat", "--no-ext-diff", "--no-textconv", "--ignore-submodules=none", approved+".."+merge, "--")
	facts := RecapFacts{Seconds: end.Unix() - start.Unix(), Files: "0", Added: "0", Deleted: "0", Risk: "unknown", Value: "unknown"}
	if err != nil {
		facts.Files, facts.Added, facts.Deleted = "unknown", "unknown", "unknown"
	} else if stats != "" {
		facts.Files = recapStat(stats, recapFiles, "unknown")
		facts.Added = recapStat(stats, recapAdded, "0")
		facts.Deleted = recapStat(stats, recapDeleted, "0")
	}
	if raw, found, err := recapTicketAt(p.Root, merge, number); err == nil && found {
		parsed := ticket.Parse(raw)
		facts.Risk = recapTicketField(parsed, "Ceremony", "Risk:", "unrecorded")
		facts.Value = recapTicketField(parsed, "Type and value", "Value:", "unknown")
	}
	return facts, nil
}

func recapCommitDate(root, commit string) (time.Time, error) {
	raw, err := recapGit(root, "log", "-1", "--format=%cI", commit, "--")
	if err == nil {
		date, err := time.Parse(time.RFC3339, raw)
		if err == nil {
			return date, nil
		}
	}
	return time.Time{}, fmt.Errorf("unknown commit date %s", commit)
}

var (
	recapFiles   = regexp.MustCompile(`^(\d+)\s`)
	recapAdded   = regexp.MustCompile(`(\d+)\s[^0-9]*\(\+\)`)
	recapDeleted = regexp.MustCompile(`(\d+)\s[^0-9]*\(-\)`)
	ticketFence  = regexp.MustCompile("^(?:`{3,}|~{3,})")
)

func recapStat(raw string, pattern *regexp.Regexp, fallback string) string {
	if match := pattern.FindStringSubmatch(raw); match != nil {
		return match[1]
	}
	return fallback
}

func recapTicketField(parsed *ticket.Ticket, section, label, fallback string) string {
	// ticket.Parse owns the section grammar, but Ticket exposes no section
	// accessor. Read its string values without unsafe or a second ticket parser.
	sections := reflect.ValueOf(parsed).Elem().FieldByName("cuerpos")
	if !sections.IsValid() || sections.Type() != reflect.TypeFor[map[string][]string]() {
		return "unknown"
	}
	lines := sections.MapIndex(reflect.ValueOf(section))
	if !lines.IsValid() {
		return fallback
	}
	fence := ""
	for i := 0; i < lines.Len(); i++ {
		line := strings.TrimSpace(lines.Index(i).String())
		if marker := ticketFence.FindString(line); fence != "" {
			if strings.HasPrefix(marker, fence) && strings.TrimSpace(line[len(marker):]) == "" {
				fence = ""
			}
			continue
		} else if marker != "" {
			fence = marker
			continue
		}
		if value, ok := strings.CutPrefix(line, label); ok {
			if value = strings.TrimSpace(value); value != "" {
				return value
			}
		}
	}
	return fallback
}
