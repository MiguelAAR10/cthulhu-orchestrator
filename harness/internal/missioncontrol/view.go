package missioncontrol

import (
	"fmt"
	"slices"
	"strings"

	"github.com/charmbracelet/lipgloss"

	"orq/internal/panel"
)

var dreamerLogo = [3]string{
	" ▄████▄   ",
	"██▄██▄██  ",
	"▀▄▀▄▄▀▄▀  ",
}

// View renders the current Mission Control frame (Variant B Focus List, or the active drill-down sheet)
// at the exact configured width and height without performing any I/O.
func (m Model) View() string {
	w := m.width
	if w <= 0 {
		w = 100
	}
	h := m.height
	if h <= 0 {
		h = 30
	}

	top := m.renderMasthead(w, h)
	bottom := m.renderFooter(w, h)

	bodyHeight := h - len(top) - len(bottom)
	if bodyHeight < 1 {
		// Ultra-short fallback: truncate concatenated chrome cleanly to h lines.
		all := append(top, bottom...)
		if len(all) > h {
			all = all[:h]
		}
		return strings.Join(all, "\n")
	}

	var body []string
	if m.inspecting && len(m.rows) > 0 && m.cursor >= 0 && m.cursor < len(m.rows) {
		body = m.renderDrillDown(w, bodyHeight, m.rows[m.cursor])
	} else {
		body = m.renderFocusListViewport(w, bodyHeight)
	}

	out := make([]string, 0, h)
	out = append(out, top...)
	out = append(out, body...)
	out = append(out, bottom...)
	if len(out) > h {
		out = out[:h]
	}
	for len(out) < h {
		out = append(out, BlankLineStyle().Render(strings.Repeat(" ", w)))
	}
	return strings.Join(out, "\n")
}

func (m Model) renderMasthead(w, h int) []string {
	productName := formatOptionalText(m.snapshot.Product.Name)
	ramStr := formatRAM(m.snapshot.Resources)
	agentsCount := formatAgentsShort(m.snapshot.Resources.LiveAgents)

	divider := DividerStyle().Render(strings.Repeat("─", w))

	if h < 24 {
		left := "▛▪▪▟  CTHULHU · " + productName
		right := fmt.Sprintf("RAM %s · AGENTS %s  ", ramStr, agentsCount)
		line := MastheadStyle().Render(joinLeftRight(left, right, w))
		return []string{line, divider}
	}

	l1Left := dreamerLogo[0] + "CTHULHU · " + productName
	l1Right := fmt.Sprintf("RAM %s · AGENTS %s  ", ramStr, agentsCount)
	line1 := MastheadStyle().Render(joinLeftRight(l1Left, l1Right, w))

	priorities := formatStringList(m.snapshot.Priorities)
	purpose := formatOptionalText(m.snapshot.Product.Purpose)
	line2Raw := dreamerLogo[1] + "NOW   " + priorities + " · PURPOSE " + purpose
	line2 := MastheadStyle().Render(padCell(line2Raw, w))

	liveDetail := formatAgentsNames(m.snapshot.Resources.LiveAgents)
	feedTail := "read-only"
	if m.lastErr != nil {
		feedTail = "refresh error: " + m.lastErr.Error()
	}
	line3Raw := dreamerLogo[2] + "FEED  panel.Snapshot v1 · live: " + liveDetail + " · " + feedTail
	line3 := MastheadMetaStyle().Render(padCell(line3Raw, w))

	return []string{line1, line2, line3, divider}
}

type bodyLine struct {
	rendered string
	rowIdx   int // -1 for headers/spacers
}

func (m Model) renderFocusListBodyLines(w int) []bodyLine {
	var lines []bodyLine
	rowIdx := 0
	pendingByWS := pendingDecisionMap(m.snapshot.Decisions.Value)

	// 1. NEEDS YOU (decisions)
	c1, c2, c3 := decisionCols(w)
	decUrgent := len(m.snapshot.Decisions.Value) > 0 || m.snapshot.Decisions.Value == nil
	decHeaderTitle := "! NEEDS YOU"
	if m.snapshot.Decisions.Value != nil {
		if len(m.snapshot.Decisions.Value) > 0 {
			decHeaderTitle = fmt.Sprintf("! NEEDS YOU (%d)", len(m.snapshot.Decisions.Value))
		} else {
			decHeaderTitle = "· NEEDS YOU (0)"
			decUrgent = false
		}
	}
	decHeaderPlain := "  " + padCell(decHeaderTitle, c1+2) + "  " + padCell("ACTION", c2) + "  " + padCell("SOURCE", c3) + "  "
	lines = append(lines, bodyLine{
		rendered: SectionHeaderStyle(decUrgent).Render(padCell(decHeaderPlain, w)),
		rowIdx:   -1,
	})

	if m.snapshot.Decisions.Value == nil {
		plain := "    " + padCell(PrefixUnknown+" "+formatUnknown(m.snapshot.Decisions.Source), w-6) + "  "
		lines = append(lines, bodyLine{
			rendered: RowStyle(PrefixUnknown, false).Render(padCell(plain, w)),
			rowIdx:   -1,
		})
	} else if len(m.snapshot.Decisions.Value) == 0 {
		plain := "    " + padCell(PrefixPass+" none ("+nonEmptySource(m.snapshot.Decisions.Source)+")", w-6) + "  "
		lines = append(lines, bodyLine{
			rendered: RowStyle(PrefixPass, false).Render(padCell(plain, w)),
			rowIdx:   -1,
		})
	} else {
		for _, d := range m.snapshot.Decisions.Value {
			idx := rowIdx
			rowIdx++
			wsID := nonEmptyOrUnknown(d.WorkstreamID.Value, d.WorkstreamID.Source)
			wsTitle := lookupWorkstreamTitle(m.snapshot.Workstreams.Value, d.WorkstreamID.Value)
			col1Text := PrefixDecide + " " + wsID
			if wsTitle != "" && wsTitle != wsID {
				col1Text = PrefixDecide + " " + wsID + "  " + wsTitle
			}
			action := nonEmptyOrUnknown(d.Kind.Value, d.Kind.Source)
			src := nonEmptySource(d.Kind.Source)
			content := padCell(col1Text, c1) + "  " + padCell(action, c2) + "  " + padCell(src, c3) + "  "
			lines = append(lines, bodyLine{
				rendered: m.styleRowLine(idx, PrefixDecide, content, w),
				rowIdx:   idx,
			})
		}
	}

	lines = append(lines, bodyLine{rendered: BlankLineStyle().Render(strings.Repeat(" ", w)), rowIdx: -1})

	// 2. WORKSTREAMS
	w1, w2, w3, w4 := workstreamCols(w)
	wsHeaderTitle := "· WORKSTREAMS"
	if m.snapshot.Workstreams.Value != nil {
		wsHeaderTitle = fmt.Sprintf("· WORKSTREAMS (%d)", len(m.snapshot.Workstreams.Value))
	}
	wsHeaderPlain := "  " + padCell(wsHeaderTitle, w1+2) + "  " + padCell("BRANCH", w2) + "  " + padCell("OWNER", w3) + "  " + padCell("STATE", w4) + "  "
	lines = append(lines, bodyLine{
		rendered: SectionHeaderStyle(false).Render(padCell(wsHeaderPlain, w)),
		rowIdx:   -1,
	})

	if m.snapshot.Workstreams.Value == nil {
		idx := rowIdx
		rowIdx++
		content := padCell(PrefixUnknown+" "+formatUnknown(m.snapshot.Workstreams.Source), w-6) + "  "
		lines = append(lines, bodyLine{
			rendered: m.styleRowLine(idx, PrefixUnknown, content, w),
			rowIdx:   idx,
		})
	} else if len(m.snapshot.Workstreams.Value) == 0 {
		idx := rowIdx
		rowIdx++
		content := padCell(PrefixActive+" none ("+nonEmptySource(m.snapshot.Workstreams.Source)+")", w-6) + "  "
		lines = append(lines, bodyLine{
			rendered: m.styleRowLine(idx, PrefixActive, content, w),
			rowIdx:   idx,
		})
	} else {
		for _, ws := range m.snapshot.Workstreams.Value {
			idx := rowIdx
			rowIdx++
			prefix, stateDisplay := classifyWorkstreamState(ws, pendingByWS[ws.ID.Value])
			label := workstreamDisplayLabel(ws)
			branch := formatOptionalText(ws.Branch)
			owner := formatOptionalText(ws.OwnerRole)

			cw2, cw3, cw4 := w2, w3, w4
			// Allow long provenance strings in STATE or OWNER to borrow unused padding from BRANCH when needed.
			if extra := lipgloss.Width(stateDisplay) - cw4; extra > 0 {
				if spare := cw2 - lipgloss.Width(branch); spare > 0 {
					take := min(extra, spare)
					cw2 -= take
					cw4 += take
				}
			}
			if extra := lipgloss.Width(owner) - cw3; extra > 0 {
				if spare := cw2 - lipgloss.Width(branch); spare > 0 {
					take := min(extra, spare)
					cw2 -= take
					cw3 += take
				}
			}

			content := padCell(label, w1) + "  " + padCell(branch, cw2) + "  " + padCell(owner, cw3) + "  " + padCell(stateDisplay, cw4) + "  "
			lines = append(lines, bodyLine{
				rendered: m.styleRowLine(idx, prefix, content, w),
				rowIdx:   idx,
			})
		}
	}

	lines = append(lines, bodyLine{rendered: BlankLineStyle().Render(strings.Repeat(" ", w)), rowIdx: -1})

	// 3. VERIFICATION EVIDENCE
	e1, e2, e3 := evidenceCols(w)
	evHeaderTitle := "· VERIFICATION EVIDENCE"
	if m.snapshot.Evidence.Value != nil {
		evHeaderTitle = fmt.Sprintf("· VERIFICATION EVIDENCE (%d)", len(m.snapshot.Evidence.Value))
	}
	evHeaderPlain := "  " + padCell(evHeaderTitle, e1+2) + "  " + padCell("ARTIFACT", e2) + "  " + padCell("VERDICT", e3) + "  "
	lines = append(lines, bodyLine{
		rendered: SectionHeaderStyle(false).Render(padCell(evHeaderPlain, w)),
		rowIdx:   -1,
	})

	if m.snapshot.Evidence.Value == nil {
		idx := rowIdx
		rowIdx++
		content := padCell(PrefixUnknown+" "+formatUnknown(m.snapshot.Evidence.Source), w-6) + "  "
		lines = append(lines, bodyLine{
			rendered: m.styleRowLine(idx, PrefixUnknown, content, w),
			rowIdx:   idx,
		})
	} else if len(m.snapshot.Evidence.Value) == 0 {
		idx := rowIdx
		rowIdx++
		content := padCell(PrefixActive+" none ("+nonEmptySource(m.snapshot.Evidence.Source)+")", w-6) + "  "
		lines = append(lines, bodyLine{
			rendered: m.styleRowLine(idx, PrefixActive, content, w),
			rowIdx:   idx,
		})
	} else {
		for _, ev := range m.snapshot.Evidence.Value {
			idx := rowIdx
			rowIdx++
			prefix, verdictDisplay := classifyEvidenceVerdict(ev.Verdict)
			sha := shortSHA(ev.SHA)
			artifact := formatOptionalText(ev.Path)

			ce2, ce3 := e2, e3
			if extra := lipgloss.Width(verdictDisplay) - ce3; extra > 0 {
				if spare := ce2 - lipgloss.Width(artifact); spare > 0 {
					take := min(extra, spare)
					ce2 -= take
					ce3 += take
				}
			}

			content := padCell(sha, e1) + "  " + padCell(artifact, ce2) + "  " + padCell(verdictDisplay, ce3) + "  "
			lines = append(lines, bodyLine{
				rendered: m.styleRowLine(idx, prefix, content, w),
				rowIdx:   idx,
			})
		}
	}

	lines = append(lines, bodyLine{rendered: BlankLineStyle().Render(strings.Repeat(" ", w)), rowIdx: -1})

	// 4. IDEA INBOX
	ideaHeaderTitle := "· IDEA INBOX"
	if m.snapshot.Ideas.Value != nil {
		ideaHeaderTitle = fmt.Sprintf("· IDEA INBOX (%d)", len(m.snapshot.Ideas.Value))
	}
	ideaHeaderPlain := "  " + padCell(ideaHeaderTitle, w-4) + "  "
	lines = append(lines, bodyLine{
		rendered: SectionHeaderStyle(false).Render(padCell(ideaHeaderPlain, w)),
		rowIdx:   -1,
	})

	if m.snapshot.Ideas.Value == nil {
		idx := rowIdx
		rowIdx++
		content := padCell(PrefixUnknown+" "+formatUnknown(m.snapshot.Ideas.Source), w-6) + "  "
		lines = append(lines, bodyLine{
			rendered: m.styleRowLine(idx, PrefixUnknown, content, w),
			rowIdx:   idx,
		})
	} else if len(m.snapshot.Ideas.Value) == 0 {
		idx := rowIdx
		rowIdx++
		content := padCell(PrefixActive+" none ("+nonEmptySource(m.snapshot.Ideas.Source)+")", w-6) + "  "
		lines = append(lines, bodyLine{
			rendered: m.styleRowLine(idx, PrefixActive, content, w),
			rowIdx:   idx,
		})
	} else {
		for _, idea := range m.snapshot.Ideas.Value {
			idx := rowIdx
			rowIdx++
			prefix := PrefixActive
			if strings.TrimSpace(idea) == "" {
				prefix = PrefixUnknown
			}
			text := nonEmptyOrUnknown(idea, m.snapshot.Ideas.Source)
			src := nonEmptySource(m.snapshot.Ideas.Source)
			inner := joinLeftRight(prefix+" "+text, src, w-6) + "  "
			lines = append(lines, bodyLine{
				rendered: m.styleRowLine(idx, prefix, inner, w),
				rowIdx:   idx,
			})
		}
	}

	return lines
}

func (m Model) renderFocusListViewport(w, bodyHeight int) []string {
	lines := m.renderFocusListBodyLines(w)
	if len(lines) <= bodyHeight {
		out := make([]string, 0, bodyHeight)
		for _, l := range lines {
			out = append(out, l.rendered)
		}
		blank := BlankLineStyle().Render(strings.Repeat(" ", w))
		for len(out) < bodyHeight {
			out = append(out, blank)
		}
		return out
	}

	// Scroll cleanly so the active cursor row (and its section header when right above) stays visible.
	activeLine := 0
	for i, l := range lines {
		if l.rowIdx == m.cursor {
			activeLine = i
			break
		}
	}
	targetTop := activeLine - 1
	if targetTop < 0 {
		targetTop = 0
	}
	start := 0
	if activeLine >= bodyHeight {
		start = activeLine - bodyHeight + 1
	}
	if targetTop < start {
		start = targetTop
	}
	if start+bodyHeight > len(lines) {
		start = len(lines) - bodyHeight
	}
	out := make([]string, 0, bodyHeight)
	for _, l := range lines[start : start+bodyHeight] {
		out = append(out, l.rendered)
	}
	return out
}

func (m Model) styleRowLine(idx int, prefix, content string, w int) string {
	selected := idx == m.cursor
	rs := RowStyle(prefix, selected)
	body := padCell(content, max(1, w-4))
	if selected {
		left := rs.Render("  ") + CursorStyle(prefix).Render("▌") + rs.Render(" "+body)
		return left
	}
	return rs.Render("    " + body)
}

func (m Model) renderFooter(w, h int) []string {
	rule := DividerStyle().Render(strings.Repeat("─", w))

	modelsText := formatModelsLine(m.snapshot.Models)
	modelsLine := FooterValueStyle().Render("  " + padCell("MODELS  "+modelsText, max(1, w-4)) + "  ")

	focusText := "none"
	focusPrefix := PrefixActive
	if len(m.rows) > 0 && m.cursor >= 0 && m.cursor < len(m.rows) {
		focusText = m.rows[m.cursor].Summary
		focusPrefix = m.rows[m.cursor].Prefix
	}
	focusStyle := RowStyle(focusPrefix, false)
	if !isUrgentPrefix(focusPrefix) {
		focusStyle = FooterValueStyle()
	}
	focusLine := focusStyle.Render("  " + padCell("FOCUS   "+focusText, max(1, w-4)) + "  ")

	kbLeft := "  j/k move · Tab · Enter sheet · Esc · g/G · r refresh · q quit"
	if m.inspecting {
		kbLeft = "  Esc back · j/k move · Tab section · r refresh · q quit"
	}
	kbRight := "READ-ONLY  "
	keyLine := KeyBarStyle().Render(joinLeftRight(kbLeft, kbRight, w))

	if h < 14 {
		return []string{rule, keyLine}
	}
	return []string{rule, modelsLine, focusLine, rule, keyLine}
}

func (m Model) renderDrillDown(w, bodyHeight int, row Row) []string {
	var rawLines []struct {
		text   string
		prefix string
	}
	add := func(prefix, text string) {
		rawLines = append(rawLines, struct {
			text   string
			prefix string
		}{text: text, prefix: prefix})
	}

	switch row.Section {
	case SectionNeedsYou:
		if row.Index >= 0 && row.Index < len(m.snapshot.Decisions.Value) {
			d := m.snapshot.Decisions.Value[row.Index]
			wsID := nonEmptyOrUnknown(d.WorkstreamID.Value, d.WorkstreamID.Source)
			kind := nonEmptyOrUnknown(d.Kind.Value, d.Kind.Source)
			add(PrefixDecide, fmt.Sprintf("! DECISION DOSSIER · %s", wsID))
			add("", "")
			add(PrefixDecide, fmt.Sprintf("Action      %s %s (%s)", PrefixDecide, kind, nonEmptySource(d.Kind.Source)))
			add(PrefixActive, fmt.Sprintf("Workstream  %s (%s)", wsID, nonEmptySource(d.WorkstreamID.Source)))
			if ws, ok := findWorkstream(m.snapshot.Workstreams.Value, d.WorkstreamID.Value); ok {
				add(PrefixActive, fmt.Sprintf("Title       %s (%s)", formatOptionalText(ws.Name), nonEmptySource(ws.Name.Source)))
				add(PrefixActive, fmt.Sprintf("Branch      %s (%s)", formatOptionalText(ws.Branch), nonEmptySource(ws.Branch.Source)))
				add(PrefixActive, fmt.Sprintf("Owner       %s (%s)", formatOptionalText(ws.OwnerRole), nonEmptySource(ws.OwnerRole.Source)))
				p, st := classifyWorkstreamState(ws, d.Kind.Value)
				add(p, fmt.Sprintf("State       %s (%s)", st, nonEmptySource(ws.State.Source)))
				add(PrefixActive, fmt.Sprintf("Activity    %s (%s)", formatOptionalText(ws.LastActivity), nonEmptySource(ws.LastActivity.Source)))
			}
		}

	case SectionWorkstreams:
		if m.snapshot.Workstreams.Value == nil || row.Index >= len(m.snapshot.Workstreams.Value) {
			add(PrefixUnknown, "· WORKSTREAM DOSSIER")
			add("", "")
			add(PrefixUnknown, fmt.Sprintf("Workstreams  %s %s", PrefixUnknown, formatUnknown(m.snapshot.Workstreams.Source)))
		} else {
			ws := m.snapshot.Workstreams.Value[row.Index]
			pending := pendingDecisionMap(m.snapshot.Decisions.Value)[ws.ID.Value]
			p, st := classifyWorkstreamState(ws, pending)
			add(p, fmt.Sprintf("· WORKSTREAM DOSSIER · %s", workstreamFocusLabel(ws)))
			add("", "")
			add(PrefixActive, "T·C·A·D·D STAGE STRIP")
			add(p, formatTCADDStrip(ws, pending))
			add("", "")
			add(PrefixActive, fmt.Sprintf("ID          %s (%s)", nonEmptyOrUnknown(ws.ID.Value, ws.ID.Source), nonEmptySource(ws.ID.Source)))
			add(PrefixActive, fmt.Sprintf("Name        %s (%s)", formatOptionalText(ws.Name), nonEmptySource(ws.Name.Source)))
			add(PrefixActive, fmt.Sprintf("Branch      %s (%s)", formatOptionalText(ws.Branch), nonEmptySource(ws.Branch.Source)))
			add(PrefixActive, fmt.Sprintf("Owner       %s (%s)", formatOptionalText(ws.OwnerRole), nonEmptySource(ws.OwnerRole.Source)))
			add(p, fmt.Sprintf("State       %s (%s)", st, nonEmptySource(ws.State.Source)))
			add(PrefixActive, fmt.Sprintf("Activity    %s (%s)", formatOptionalText(ws.LastActivity), nonEmptySource(ws.LastActivity.Source)))
			for _, taskLine := range relatedBacklogLines(m.snapshot.Backlog, ws.ID.Value) {
				add(PrefixActive, taskLine)
			}
		}

	case SectionEvidence:
		if m.snapshot.Evidence.Value == nil || row.Index >= len(m.snapshot.Evidence.Value) {
			add(PrefixUnknown, "· VERIFICATION EVIDENCE DOSSIER")
			add("", "")
			add(PrefixUnknown, fmt.Sprintf("Evidence  %s %s", PrefixUnknown, formatUnknown(m.snapshot.Evidence.Source)))
		} else {
			ev := m.snapshot.Evidence.Value[row.Index]
			p, vd := classifyEvidenceVerdict(ev.Verdict)
			add(p, "· VERIFICATION EVIDENCE DOSSIER")
			add("", "")
			add(PrefixActive, fmt.Sprintf("Commit SHA  %s (%s)", formatOptionalText(ev.SHA), nonEmptySource(ev.SHA.Source)))
			add(p, fmt.Sprintf("Verdict     %s (%s)", vd, nonEmptySource(ev.Verdict.Source)))
			add(PrefixActive, fmt.Sprintf("Artifact    %s (%s)", formatOptionalText(ev.Path), nonEmptySource(ev.Path.Source)))
		}

	case SectionIdeas:
		add(row.Prefix, "· IDEA INBOX DOSSIER")
		add("", "")
		if m.snapshot.Ideas.Value == nil {
			add(PrefixUnknown, fmt.Sprintf("Inbox   %s %s", PrefixUnknown, formatUnknown(m.snapshot.Ideas.Source)))
		} else if row.Index >= 0 && row.Index < len(m.snapshot.Ideas.Value) {
			idea := nonEmptyOrUnknown(m.snapshot.Ideas.Value[row.Index], m.snapshot.Ideas.Source)
			add(PrefixActive, fmt.Sprintf("Idea    %s %s", PrefixActive, idea))
			add(PrefixActive, fmt.Sprintf("Source  %s", nonEmptySource(m.snapshot.Ideas.Source)))
		} else {
			add(PrefixActive, fmt.Sprintf("Inbox   %s none (%s)", PrefixActive, nonEmptySource(m.snapshot.Ideas.Source)))
		}
	}

	out := make([]string, 0, bodyHeight)
	for i := 0; i < bodyHeight; i++ {
		if i < len(rawLines) {
			item := rawLines[i]
			plain := "  " + padCell(item.text, max(1, w-4)) + "  "
			st := SheetSurfaceStyle()
			if isUrgentPrefix(item.prefix) {
				st = RowStyle(item.prefix, true)
			}
			out = append(out, st.Render(padCell(plain, w)))
		} else {
			out = append(out, SheetSurfaceStyle().Render(strings.Repeat(" ", w)))
		}
	}
	return out
}

func formatTCADDStrip(ws panel.WorkstreamV1, pendingDecisionKind string) string {
	t, c, a, d1, d2 := PrefixUnknown, PrefixUnknown, PrefixUnknown, PrefixUnknown, PrefixUnknown
	if ws.State.Value != nil && strings.TrimSpace(*ws.State.Value) != "" {
		upper := strings.ToUpper(strings.TrimSpace(*ws.State.Value))
		switch {
		case pendingDecisionKind == "approveCard":
			t, c, a, d1, d2 = PrefixPass, PrefixPass, PrefixDecide, PrefixActive, PrefixActive
		case pendingDecisionKind == "acceptOrReject":
			t, c, a, d1, d2 = PrefixPass, PrefixPass, PrefixPass, PrefixPass, PrefixDecide
		case upper == "BLOQUEADO" || upper == "FAIL" || upper == "FALLO" || upper == "RECHAZADO":
			t, c, a, d1, d2 = PrefixPass, PrefixPass, PrefixPass, PrefixFail, PrefixActive
		case upper == "IMPLEMENTANDO":
			t, c, a, d1, d2 = PrefixPass, PrefixPass, PrefixPass, PrefixActive, PrefixActive
		case upper == "VERIFICADO":
			t, c, a, d1, d2 = PrefixPass, PrefixPass, PrefixPass, PrefixPass, PrefixPass
		case upper == "INTEGRANDO" || upper == "CERRANDO":
			t, c, a, d1, d2 = PrefixPass, PrefixPass, PrefixPass, PrefixPass, PrefixActive
		case upper == "ACEPTADO" || upper == "PASS" || upper == "PASO" || upper == "DONE":
			t, c, a, d1, d2 = PrefixPass, PrefixPass, PrefixPass, PrefixPass, PrefixPass
		default:
			t, c, a, d1, d2 = PrefixActive, PrefixActive, PrefixActive, PrefixActive, PrefixActive
		}
	}
	return fmt.Sprintf("%s T·Translate  %s C·Context  %s A·Analyze  %s D·Develop  %s D·Doc&Demo", t, c, a, d1, d2)
}

func relatedBacklogLines(backlog panel.BacklogV1, wsID string) []string {
	if backlog.Items.Value == nil || wsID == "" {
		return nil
	}
	var out []string
	for _, item := range backlog.Items.Value {
		if item.ID.Value == wsID || strings.HasPrefix(item.ID.Value, wsID+"/") {
			status := formatOptionalText(item.Status)
			title := formatOptionalText(item.Title)
			out = append(out, fmt.Sprintf("Task        %s · %s · %s", item.ID.Value, title, status))
		}
	}
	return out
}

func findWorkstream(list []panel.WorkstreamV1, id string) (panel.WorkstreamV1, bool) {
	for _, ws := range list {
		if ws.ID.Value == id {
			return ws, true
		}
	}
	return panel.WorkstreamV1{}, false
}

func decisionCols(w int) (int, int, int) {
	if w >= 100 {
		c1, c2 := 28, 18
		return c1, c2, max(10, w-4-c1-2-c2-2-2)
	}
	c1, c2 := 25, 16
	return c1, c2, max(8, w-4-c1-2-c2-2-2)
}

func workstreamCols(w int) (int, int, int, int) {
	if w >= 100 {
		w1, w2, w3 := 24, 20, 20
		return w1, w2, w3, max(12, w-4-w1-2-w2-2-w3-2-2)
	}
	w1, w2, w3 := 16, 15, 13
	return w1, w2, w3, max(12, w-4-w1-2-w2-2-w3-2-2)
}

func evidenceCols(w int) (int, int, int) {
	if w >= 100 {
		e1, e2 := 26, 40
		return e1, e2, max(12, w-4-e1-2-e2-2-2)
	}
	e1, e2 := 25, 21
	return e1, e2, max(12, w-4-e1-2-e2-2-2)
}

func formatRAM(res panel.ResourcesV1) string {
	if res.RAMFreeBytes.Value == nil && res.RAMTotalBytes.Value == nil {
		return formatUnknown(res.RAMFreeBytes.Source)
	}
	if res.RAMFreeBytes.Value == nil {
		return formatUnknown(res.RAMFreeBytes.Source) + "/" + formatSingleBytes(*res.RAMTotalBytes.Value) + " free"
	}
	if res.RAMTotalBytes.Value == nil {
		return formatSingleBytes(*res.RAMFreeBytes.Value) + "/" + formatUnknown(res.RAMTotalBytes.Source) + " free"
	}
	free := *res.RAMFreeBytes.Value
	total := *res.RAMTotalBytes.Value
	ref := max(free, total)
	switch {
	case ref >= 1<<30:
		return fmt.Sprintf("%.1f/%.1fG free", float64(free)/(1<<30), float64(total)/(1<<30))
	case ref >= 1<<20:
		return fmt.Sprintf("%.1f/%.1fM free", float64(free)/(1<<20), float64(total)/(1<<20))
	case ref >= 1<<10:
		return fmt.Sprintf("%.1f/%.1fK free", float64(free)/(1<<10), float64(total)/(1<<10))
	default:
		return fmt.Sprintf("%d/%dB free", free, total)
	}
}

func formatSingleBytes(b uint64) string {
	switch {
	case b >= 1<<30:
		return fmt.Sprintf("%.1fG", float64(b)/(1<<30))
	case b >= 1<<20:
		return fmt.Sprintf("%.1fM", float64(b)/(1<<20))
	case b >= 1<<10:
		return fmt.Sprintf("%.1fK", float64(b)/(1<<10))
	default:
		return fmt.Sprintf("%dB", b)
	}
}

func formatAgentsShort(agents panel.Sourced[[]panel.AgentV1]) string {
	if agents.Value == nil {
		return "unknown"
	}
	return fmt.Sprintf("%d LIVE", len(agents.Value))
}

func formatAgentsNames(agents panel.Sourced[[]panel.AgentV1]) string {
	if agents.Value == nil {
		return formatUnknown(agents.Source)
	}
	if len(agents.Value) == 0 {
		return "none"
	}
	names := make([]string, 0, len(agents.Value))
	for _, a := range agents.Value {
		names = append(names, nonEmptyOrUnknown(a.Name.Value, a.Name.Source))
	}
	return strings.Join(names, ", ")
}

func formatStringList(list panel.Sourced[[]string]) string {
	if list.Value == nil {
		return formatUnknown(list.Source)
	}
	if len(list.Value) == 0 {
		return "none (" + nonEmptySource(list.Source) + ")"
	}
	return strings.Join(list.Value, " · ")
}

func formatModelsLine(models panel.Sourced[map[string]string]) string {
	if models.Value == nil {
		return formatUnknown(models.Source)
	}
	if len(models.Value) == 0 {
		return "none (" + nonEmptySource(models.Source) + ")"
	}
	keys := make([]string, 0, len(models.Value))
	for k := range models.Value {
		keys = append(keys, k)
	}
	slices.Sort(keys)
	pairs := make([]string, 0, len(keys))
	for _, k := range keys {
		val := strings.TrimSpace(models.Value[k])
		if val == "" {
			val = "unknown"
		}
		pairs = append(pairs, k+":"+val)
	}
	return strings.Join(pairs, " · ") + " (" + nonEmptySource(models.Source) + ")"
}
