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

// StyledSpan pairs a visual text run with the exact Lip Gloss style applied to it in View.
type StyledSpan struct {
	Text  string
	Style lipgloss.Style
}

// StyledLine is one full-width terminal row composed of styled spans.
type StyledLine struct {
	Spans []StyledSpan
}

// PlainText returns the unstyled text of the line.
func (l StyledLine) PlainText() string {
	var b strings.Builder
	for _, sp := range l.Spans {
		b.WriteString(sp.Text)
	}
	return b.String()
}

func singleSpanLine(st lipgloss.Style, text string, w int) StyledLine {
	return StyledLine{
		Spans: []StyledSpan{{Text: padCell(text, w), Style: st}},
	}
}

// View renders the current Mission Control frame (Variant B Focus List, or the active drill-down sheet)
// at the exact configured width and height without performing any I/O.
func (m Model) View() string {
	lines := m.StyledLines()
	out := make([]string, len(lines))
	for i, l := range lines {
		var b strings.Builder
		for _, sp := range l.Spans {
			b.WriteString(sp.Style.Render(sp.Text))
		}
		out[i] = b.String()
	}
	return strings.Join(out, "\n")
}

// StyledLines returns the exact styled lines rendered by View, enabling style assertions
// across both the Focus List and Dossier sheets without scraping ANSI sequences.
func (m Model) StyledLines() []StyledLine {
	w, h := m.effectiveDims()
	top, bottom := m.chromeLines(w, h)
	bodyHeight := max(1, h-len(top)-len(bottom))
	bodyWidth := w
	var inlineError string
	if h == 1 && w > 1 && m.lastErr != nil {
		message := " " + m.refreshError()
		errorWidth := min(w-1, lipgloss.Width(message))
		bodyWidth = w - errorWidth
		inlineError = padCell(message, errorWidth)
	}

	var body []StyledLine
	if m.inspecting && len(m.rows) > 0 && m.cursor >= 0 && m.cursor < len(m.rows) {
		body = m.renderDrillDown(bodyWidth, bodyHeight, m.rows[m.cursor])
	} else {
		body = m.renderFocusListViewport(bodyWidth, bodyHeight)
	}
	if inlineError != "" {
		body[0].Spans = append(body[0].Spans, StyledSpan{Text: inlineError, Style: m.styles.MastheadMetaStyle()})
	}

	out := make([]StyledLine, 0, h)
	out = append(out, top...)
	out = append(out, body...)
	out = append(out, bottom...)
	if len(out) > h {
		out = out[:h]
	}
	blank := singleSpanLine(m.styles.BlankLineStyle(), "", w)
	for len(out) < h {
		out = append(out, blank)
	}
	return out
}

func (m Model) effectiveDims() (int, int) {
	w := m.width
	if w <= 0 {
		w = 100
	}
	h := m.height
	if h <= 0 {
		h = 30
	}
	return w, h
}

func (m Model) chromeLines(w, h int) ([]StyledLine, []StyledLine) {
	if h <= 1 {
		return nil, nil
	}
	var errors []StyledLine
	if m.lastErr != nil && !m.refreshFitsFeed(w, h) {
		for _, part := range wrapRefreshError(m.refreshError(), w) {
			errors = append(errors, singleSpanLine(m.styles.MastheadMetaStyle(), part, w))
		}
		errors = errors[:min(len(errors), h-1)]
	}
	budget := h - 1 - len(errors)
	top := m.renderMasthead(w, h)
	bottom := m.renderFooter(w, h)

	// Remove footer chrome and dividers before cutting compact masthead data.
	if len(top)+len(bottom) > budget {
		keep := max(1, budget-len(top))
		bottom = bottom[len(bottom)-keep:]
	}
	if len(top)+len(bottom) > budget && h <= 6 {
		top = top[:len(top)-1]
		keep := min(len(bottom), max(0, budget-len(top)))
		bottom = bottom[len(bottom)-keep:]
	}
	if budget == 0 {
		return nil, errors
	}
	top = top[:min(len(top), budget-len(bottom))]
	return top, append(errors, bottom...)
}

func (m Model) refreshError() string {
	return sanitizeSingleLine("refresh error: " + m.lastErr.Error())
}

const feedPrefix = "FEED  panel.Snapshot v1"

func (m Model) refreshFitsFeed(w, h int) bool {
	if h < 24 || w < 20 {
		return false
	}
	live, _ := formatAgentsNames(m.snapshot.Resources.LiveAgents)
	return lipgloss.Width(feedPrefix+" · live: "+live+" · "+m.refreshError()) <= w-10
}

func wrapRefreshError(message string, width int) []string {
	var lines []string
	for _, part := range splitPreservingUnknown(message, width, true) {
		start, used := 0, 0
		for i, r := range part {
			cells := lipgloss.Width(string(r))
			if used > 0 && used+cells > width {
				lines = append(lines, part[start:i])
				start, used = i, 0
			}
			used += cells
		}
		lines = append(lines, part[start:])
	}
	return lines
}

func (m Model) renderMasthead(w, h int) []StyledLine {
	productName, prodNull := formatNullableText(m.snapshot.Product.Name)
	ramStr, ramNull := formatRAM(m.snapshot.Resources)
	agentsCount, agNull := formatAgentsShort(m.snapshot.Resources.LiveAgents)
	divider := singleSpanLine(m.styles.DividerStyle(), strings.Repeat("─", w), w)

	if w < 20 {
		left := "▛▪▪▟  CTHULHU · " + productName
		right := fmt.Sprintf("RAM %s · AGENTS %s  ", ramStr, agentsCount)
		return []StyledLine{singleSpanLine(m.styles.MastheadStyle(), joinLeftRight(left, right, w), w), divider}
	}

	if h < 24 {
		left := "▛▪▪▟  CTHULHU · " + productName
		ramSeg := "RAM " + ramStr
		agSeg := "AGENTS " + agentsCount
		right := ramSeg + " · " + agSeg + "  "

		if lipgloss.Width(left)+2+lipgloss.Width(right) <= w || (!prodNull && lipgloss.Width(right) <= w-20) {
			return []StyledLine{
				singleSpanLine(m.styles.MastheadStyle(), joinLeftRight(left, right, w), w),
				divider,
			}
		}

		if h == 2 && ramNull && lipgloss.Width(ramSeg) <= w {
			return []StyledLine{singleSpanLine(m.styles.MastheadStyle(), ramSeg, w), divider}
		}
		var out []StyledLine
		if lipgloss.Width(left)+2+lipgloss.Width(agSeg)+2 <= w {
			out = append(out, singleSpanLine(m.styles.MastheadStyle(), joinLeftRight(left, agSeg+"  ", w), w))
			out = append(out, m.wrapPrefixedLines(m.styles.MastheadStyle(), "", ramSeg, w, ramNull)...)
		} else {
			out = append(out, m.wrapPrefixedLines(m.styles.MastheadStyle(), "", left, w, prodNull)...)
			if lipgloss.Width("      "+ramSeg+" · "+agSeg) <= w {
				out = append(out, singleSpanLine(m.styles.MastheadStyle(), "      "+ramSeg+" · "+agSeg, w))
			} else {
				out = append(out, m.wrapPrefixedLines(m.styles.MastheadStyle(), "", ramSeg, w, ramNull)...)
				out = append(out, m.wrapPrefixedLines(m.styles.MastheadStyle(), "", agSeg, w, agNull)...)
			}
		}
		out = append(out, divider)
		return out
	}

	avail := max(10, w-10)
	type mastheadRow struct {
		text string
		meta bool
	}
	var logical []mastheadRow

	prodSeg := "CTHULHU · " + productName
	ramSeg := "RAM " + ramStr
	agSeg := "AGENTS " + agentsCount
	right := ramSeg + " · " + agSeg + "  "

	if lipgloss.Width(prodSeg)+2+lipgloss.Width(right) <= avail || (!prodNull && lipgloss.Width(right) <= avail-18) {
		logical = append(logical, mastheadRow{text: joinLeftRight(prodSeg, right, avail)})
	} else if prodNull && lipgloss.Width(prodSeg)+2+lipgloss.Width(agSeg)+2 <= avail {
		logical = append(logical, mastheadRow{text: joinLeftRight(prodSeg, agSeg+"  ", avail)})
		for _, part := range splitPreservingUnknown(ramSeg, avail, ramNull) {
			logical = append(logical, mastheadRow{text: part})
		}
	} else {
		for _, part := range splitPreservingUnknown(prodSeg, avail, prodNull) {
			logical = append(logical, mastheadRow{text: part})
		}
		if lipgloss.Width(ramSeg+" · "+agSeg) <= avail {
			logical = append(logical, mastheadRow{text: ramSeg + " · " + agSeg})
		} else {
			for _, part := range splitPreservingUnknown(ramSeg, avail, ramNull) {
				logical = append(logical, mastheadRow{text: part})
			}
			for _, part := range splitPreservingUnknown(agSeg, avail, agNull) {
				logical = append(logical, mastheadRow{text: part})
			}
		}
	}

	priorities, prioNull := formatStringList(m.snapshot.Priorities)
	purpose, purpNull := formatNullableText(m.snapshot.Product.Purpose)
	nowSeg := "NOW   " + priorities
	purpSeg := "PURPOSE " + purpose
	combined2 := nowSeg + " · " + purpSeg
	if lipgloss.Width(combined2) <= avail || (!purpNull && lipgloss.Width(nowSeg) <= avail-12) {
		logical = append(logical, mastheadRow{text: combined2})
	} else {
		for _, part := range splitPreservingUnknown(nowSeg, avail, prioNull) {
			logical = append(logical, mastheadRow{text: part})
		}
		for _, part := range splitPreservingUnknown(purpSeg, avail, purpNull) {
			logical = append(logical, mastheadRow{text: part})
		}
	}

	liveDetail, preserveLiveSource := formatAgentsNames(m.snapshot.Resources.LiveAgents)
	feedTail := "read-only"
	if m.lastErr != nil && m.refreshFitsFeed(w, h) {
		feedTail = m.refreshError()
	}
	feedFull := feedPrefix + " · live: " + liveDetail + " · " + feedTail
	if lipgloss.Width(feedFull) <= avail || !preserveLiveSource {
		logical = append(logical, mastheadRow{text: feedFull, meta: true})
	} else {
		logical = append(logical, mastheadRow{text: feedPrefix + " · " + feedTail, meta: true})
		for _, part := range splitPreservingUnknown("live: "+liveDetail, avail, true) {
			logical = append(logical, mastheadRow{text: part, meta: true})
		}
	}

	out := make([]StyledLine, 0, len(logical)+1)
	for i, lr := range logical {
		logoPrefix := "          "
		if i < len(dreamerLogo) {
			logoPrefix = dreamerLogo[i]
		}
		st := m.styles.MastheadStyle()
		if lr.meta {
			st = m.styles.MastheadMetaStyle()
		}
		out = append(out, singleSpanLine(st, logoPrefix+padCell(lr.text, avail), w))
	}
	out = append(out, divider)
	return out
}

func (m Model) wrapPrefixedLines(st lipgloss.Style, prefix, text string, w int, hasNull bool) []StyledLine {
	avail := max(1, w-lipgloss.Width(prefix))
	parts := splitPreservingUnknown(text, avail, hasNull)
	out := make([]StyledLine, 0, len(parts))
	for _, p := range parts {
		out = append(out, singleSpanLine(st, prefix+p, w))
	}
	return out
}

type bodyLine struct {
	line   StyledLine
	rowIdx int // -1 for headers/spacers
}

type indexedRow struct {
	idx int
	row Row
}

func (m Model) sectionRows(sec Section) []indexedRow {
	var out []indexedRow
	for i, r := range m.rows {
		if r.Section == sec {
			out = append(out, indexedRow{idx: i, row: r})
		}
	}
	return out
}

func (m Model) renderFocusListBodyLines(w int) []bodyLine {
	var lines []bodyLine
	blank := bodyLine{line: singleSpanLine(m.styles.BlankLineStyle(), "", w), rowIdx: -1}
	contentBudget := max(1, w-6)

	// 1. NEEDS YOU (decisions)
	c1, c2, c3 := decisionCols(w)
	decRows := m.sectionRows(SectionNeedsYou)
	decUrgent := len(decRows) > 0 || m.snapshot.Decisions.Value == nil
	decHeaderTitle := "! NEEDS YOU"
	if m.snapshot.Decisions.Value != nil {
		if len(decRows) > 0 {
			decHeaderTitle = fmt.Sprintf("! NEEDS YOU (%d)", len(decRows))
		} else {
			decHeaderTitle = "· NEEDS YOU (0)"
			decUrgent = false
		}
	}
	decHeaderPlain := "  " + padCell(decHeaderTitle, c1+2) + "  " + padCell("ACTION", c2) + "  " + padCell("SOURCE", c3) + "  "
	lines = append(lines, bodyLine{
		line:   singleSpanLine(m.styles.SectionHeaderStyle(decUrgent), decHeaderPlain, w),
		rowIdx: -1,
	})

	if len(decRows) == 0 {
		if m.snapshot.Decisions.Value == nil {
			msg := PrefixUnknown + " " + formatUnknown(m.snapshot.Decisions.Source)
			for _, part := range splitPreservingUnknown(msg, contentBudget, w >= 20) {
				lines = append(lines, bodyLine{
					line:   m.styleRowLine(false, PrefixUnknown, part+"  ", w),
					rowIdx: -1,
				})
			}
		} else {
			msg := PrefixPass + " none (" + nonEmptySource(m.snapshot.Decisions.Source) + ")"
			lines = append(lines, bodyLine{
				line:   m.styleRowLine(false, PrefixPass, padCell(msg, contentBudget)+"  ", w),
				rowIdx: -1,
			})
		}
	} else {
		for _, ir := range decRows {
			lines = append(lines, m.renderRowBodyLines(ir.idx, ir.row, []int{c1, c2, c3}, []int{0, 1, 2}, w)...)
		}
	}

	lines = append(lines, blank)

	// 2. WORKSTREAMS
	w1, w2, w3, w4 := workstreamCols(w)
	wsHeaderTitle := "· WORKSTREAMS"
	if m.snapshot.Workstreams.Value != nil {
		wsHeaderTitle = fmt.Sprintf("· WORKSTREAMS (%d)", len(m.snapshot.Workstreams.Value))
	}
	wsHeaderPlain := "  " + padCell(wsHeaderTitle, w1+2) + "  " + padCell("BRANCH", w2) + "  " + padCell("OWNER", w3) + "  " + padCell("STATE", w4) + "  "
	lines = append(lines, bodyLine{
		line:   singleSpanLine(m.styles.SectionHeaderStyle(false), wsHeaderPlain, w),
		rowIdx: -1,
	})
	for _, ir := range m.sectionRows(SectionWorkstreams) {
		lines = append(lines, m.renderRowBodyLines(ir.idx, ir.row, []int{w1, w2, w3, w4}, []int{1, 2, 0, 3}, w)...)
	}

	lines = append(lines, blank)

	// 3. VERIFICATION EVIDENCE
	e1, e2, e3 := evidenceCols(w)
	evHeaderTitle := "· VERIFICATION EVIDENCE"
	if m.snapshot.Evidence.Value != nil {
		evHeaderTitle = fmt.Sprintf("· VERIFICATION EVIDENCE (%d)", len(m.snapshot.Evidence.Value))
	}
	evHeaderPlain := "  " + padCell(evHeaderTitle, e1+2) + "  " + padCell("ARTIFACT", e2) + "  " + padCell("VERDICT", e3) + "  "
	lines = append(lines, bodyLine{
		line:   singleSpanLine(m.styles.SectionHeaderStyle(false), evHeaderPlain, w),
		rowIdx: -1,
	})
	for _, ir := range m.sectionRows(SectionEvidence) {
		lines = append(lines, m.renderRowBodyLines(ir.idx, ir.row, []int{e1, e2, e3}, []int{1, 0, 2}, w)...)
	}

	lines = append(lines, blank)

	// 4. IDEA INBOX
	ideaHeaderTitle := "· IDEA INBOX"
	if m.snapshot.Ideas.Value != nil {
		ideaHeaderTitle = fmt.Sprintf("· IDEA INBOX (%d)", len(m.snapshot.Ideas.Value))
	}
	ideaHeaderPlain := "  " + padCell(ideaHeaderTitle, max(1, w-4)) + "  "
	lines = append(lines, bodyLine{
		line:   singleSpanLine(m.styles.SectionHeaderStyle(false), ideaHeaderPlain, w),
		rowIdx: -1,
	})
	for _, ir := range m.sectionRows(SectionIdeas) {
		if len(ir.row.Cells) == 2 {
			inner := joinLeftRight(ir.row.Cells[0].Text, ir.row.Cells[1].Text, contentBudget) + "  "
			selected := ir.idx == m.cursor
			lines = append(lines, bodyLine{
				line:   m.styleRowLine(selected, ir.row.Prefix, inner, w),
				rowIdx: ir.idx,
			})
		} else {
			lines = append(lines, m.renderRowBodyLines(ir.idx, ir.row, []int{contentBudget}, []int{0}, w)...)
		}
	}

	return lines
}

func (m Model) renderRowBodyLines(idx int, row Row, baseWidths, donorOrder []int, w int) []bodyLine {
	selected := idx == m.cursor
	contentBudget := max(1, w-6)

	if w < 20 || len(row.Cells) == 0 {
		flat := row.Summary
		if len(row.Cells) > 0 {
			parts := make([]string, len(row.Cells))
			for i, c := range row.Cells {
				parts[i] = c.Text
			}
			flat = strings.Join(parts, "  ")
		}
		return []bodyLine{{
			line:   m.styleRowLine(selected, row.Prefix, flat, w),
			rowIdx: idx,
		}}
	}

	if len(row.Cells) == 1 {
		c := row.Cells[0]
		parts := splitPreservingUnknown(c.Text, contentBudget, c.HasNull)
		out := make([]bodyLine, 0, len(parts))
		for i, p := range parts {
			out = append(out, bodyLine{
				line:   m.styleRowLine(selected && i == 0, row.Prefix, padCell(p, contentBudget)+"  ", w),
				rowIdx: idx,
			})
		}
		return out
	}

	formatted := layoutRowCells(row.Cells, baseWidths, donorOrder, contentBudget)
	out := make([]bodyLine, 0, len(formatted))
	for i, content := range formatted {
		out = append(out, bodyLine{
			line:   m.styleRowLine(selected && i == 0, row.Prefix, content+"  ", w),
			rowIdx: idx,
		})
	}
	return out
}

func layoutRowCells(cells []Cell, baseWidths, donorOrder []int, contentBudget int) []string {
	widths := slices.Clone(baseWidths)

	// Pass 1: let null cells borrow unused trailing padding from other columns in donorOrder.
	for i, c := range cells {
		if !c.HasNull {
			continue
		}
		extra := lipgloss.Width(c.Text) - widths[i]
		if extra <= 0 {
			continue
		}
		for _, donor := range donorOrder {
			if donor == 0 || donor == i || donor >= len(cells) {
				continue
			}
			spare := widths[donor] - lipgloss.Width(cells[donor].Text)
			if spare > 0 {
				take := min(extra, spare)
				widths[donor] -= take
				widths[i] += take
				extra -= take
				if extra == 0 {
					break
				}
			}
		}
	}

	// Pass 2: if any null cell still needs space, shrink non-null columns down to minCol=6.
	const minNonNullCol = 6
	for i, c := range cells {
		if !c.HasNull {
			continue
		}
		extra := lipgloss.Width(c.Text) - widths[i]
		if extra <= 0 {
			continue
		}
		for _, donor := range donorOrder {
			if donor == i || donor >= len(cells) || cells[donor].HasNull {
				continue
			}
			shrinkable := widths[donor] - minNonNullCol
			if shrinkable > 0 {
				take := min(extra, shrinkable)
				widths[donor] -= take
				widths[i] += take
				extra -= take
				if extra == 0 {
					break
				}
			}
		}
	}

	allNullsFit := true
	for i, c := range cells {
		if c.HasNull && widths[i] < lipgloss.Width(c.Text) {
			allNullsFit = false
			break
		}
	}
	if allNullsFit {
		rendered := make([]string, len(cells))
		for i, c := range cells {
			rendered[i] = padCell(c.Text, widths[i])
		}
		return []string{strings.Join(rendered, "  ")}
	}

	// Pass 3: multiple null provenance strings exceed single-line width; pack onto continuation lines without truncating null sources.
	var lines []string
	cur := ""
	for _, c := range cells {
		token := c.Text
		if !c.HasNull && lipgloss.Width(token) > contentBudget {
			token = padCell(token, contentBudget)
		}
		for _, sub := range splitPreservingUnknown(token, contentBudget, c.HasNull) {
			if cur == "" {
				cur = sub
			} else if lipgloss.Width(cur)+2+lipgloss.Width(sub) <= contentBudget {
				cur += "  " + sub
			} else {
				lines = append(lines, padCell(cur, contentBudget))
				cur = sub
			}
		}
	}
	if cur != "" {
		lines = append(lines, padCell(cur, contentBudget))
	}
	return lines
}

func splitPreservingUnknown(s string, budget int, preserveNull bool) []string {
	s = sanitizeSingleLine(s)
	if budget <= 0 {
		return []string{""}
	}
	if !preserveNull || lipgloss.Width(s) <= budget {
		return []string{padCell(s, min(budget, lipgloss.Width(s)))}
	}
	words := strings.Fields(s)
	if len(words) <= 1 {
		return []string{padCell(s, budget)}
	}
	var out []string
	cur := ""
	for _, w := range words {
		if cur == "" {
			cur = w
		} else if lipgloss.Width(cur)+1+lipgloss.Width(w) <= budget {
			cur += " " + w
		} else {
			out = append(out, cur)
			cur = w
		}
	}
	if cur != "" {
		out = append(out, cur)
	}
	return out
}

func (m Model) renderFocusListViewport(w, bodyHeight int) []StyledLine {
	lines := m.renderFocusListBodyLines(w)
	activeLine := 0
	for i, l := range lines {
		if l.rowIdx == m.cursor {
			activeLine = i
			break
		}
	}
	start := max(0, activeLine-bodyHeight+1)
	end := min(len(lines), start+bodyHeight)
	out := make([]StyledLine, 0, bodyHeight)
	for _, l := range lines[start:end] {
		out = append(out, l.line)
	}
	blank := singleSpanLine(m.styles.BlankLineStyle(), "", w)
	for len(out) < bodyHeight {
		out = append(out, blank)
	}
	return out
}

func (m Model) styleRowLine(showCursor bool, prefix, content string, w int) StyledLine {
	rs := m.styles.RowStyle(prefix)
	if w <= 0 {
		return StyledLine{}
	}
	trimmed := strings.TrimLeft(sanitizeSingleLine(content), " ")

	switch w {
	case 1:
		if showCursor {
			return StyledLine{Spans: []StyledSpan{{Text: "▌", Style: m.styles.CursorStyle(prefix)}}}
		}
		return singleSpanLine(rs, trimmed, 1)
	case 2:
		if showCursor {
			return StyledLine{Spans: []StyledSpan{
				{Text: "▌", Style: m.styles.CursorStyle(prefix)},
				{Text: padCell(trimmed, 1), Style: rs},
			}}
		}
		return singleSpanLine(rs, " "+trimmed, 2)
	case 3:
		if showCursor {
			return StyledLine{Spans: []StyledSpan{
				{Text: " ", Style: rs},
				{Text: "▌", Style: m.styles.CursorStyle(prefix)},
				{Text: padCell(trimmed, 1), Style: rs},
			}}
		}
		return singleSpanLine(rs, "  "+trimmed, 3)
	case 4:
		if showCursor {
			return StyledLine{Spans: []StyledSpan{
				{Text: " ", Style: rs},
				{Text: "▌", Style: m.styles.CursorStyle(prefix)},
				{Text: " " + padCell(trimmed, 1), Style: rs},
			}}
		}
		return singleSpanLine(rs, "  "+trimmed, 4)
	}

	body := padCell(content, w-4)
	if showCursor {
		return StyledLine{
			Spans: []StyledSpan{
				{Text: "  ", Style: rs},
				{Text: "▌", Style: m.styles.CursorStyle(prefix)},
				{Text: " " + body, Style: rs},
			},
		}
	}
	return singleSpanLine(rs, "    "+body, w)
}

func (m Model) renderFooter(w, h int) []StyledLine {
	rule := singleSpanLine(m.styles.DividerStyle(), strings.Repeat("─", w), w)

	kbLeft := "  j/k move · Tab · Enter sheet · Esc · g/G · r refresh · q quit"
	if m.inspecting {
		kbLeft = "  Esc back · j/k scroll · g/G · Tab · r refresh · q quit"
	}
	kbRight := "READ-ONLY  "
	keyLine := singleSpanLine(m.styles.KeyBarStyle(), joinLeftRight(kbLeft, kbRight, w), w)

	if h < 14 {
		return []StyledLine{rule, keyLine}
	}

	modelsText := formatModelsLine(m.snapshot.Models)
	modelsLine := m.formatFooterBarLine(m.styles.FooterValueStyle(), "MODELS  ", modelsText, w)

	focusText := "none"
	focusPrefix := PrefixActive
	if len(m.rows) > 0 && m.cursor >= 0 && m.cursor < len(m.rows) {
		focusRow := m.rows[m.cursor]
		focusPrefix = focusRow.Prefix
		focusText = m.fitFocusSummary(focusRow, max(1, w-12))
	}
	focusStyle := m.styles.FooterValueStyle()
	if isUrgentPrefix(focusPrefix) {
		focusStyle = m.styles.RowStyle(focusPrefix)
	}
	footer := []StyledLine{rule, modelsLine}
	if w >= 20 && lipgloss.Width(focusText) > w-12 && strings.Contains(focusText, "unknown (") {
		footer = append(footer, m.wrapPrefixedLines(focusStyle, "  ", "FOCUS   "+focusText, w, true)...)
	} else {
		footer = append(footer, m.formatFooterBarLine(focusStyle, "FOCUS   ", focusText, w))
	}
	return append(footer, rule, keyLine)
}

func (m Model) formatFooterBarLine(st lipgloss.Style, label, value string, w int) StyledLine {
	if w < 5 {
		return singleSpanLine(st, strings.TrimSpace(label+value), w)
	}
	return singleSpanLine(st, "  "+padCell(label+value, w-4)+"  ", w)
}

func (m Model) fitFocusSummary(row Row, budget int) string {
	if lipgloss.Width(row.Summary) <= budget || !row.TailNull || row.FocusTail == "" {
		return row.Summary
	}
	if row.FocusHead == "" {
		return row.Summary
	}
	sep := " · "
	tailW := lipgloss.Width(sep + row.FocusTail)
	headBudget := budget - tailW
	if headBudget >= 4 {
		return padCell(row.FocusHead, headBudget) + sep + row.FocusTail
	}
	return row.Prefix + " " + row.FocusTail
}

type dossierItem struct {
	prefix string
	text   string
}

func (m Model) buildDrillDownItems(w int, row Row) []dossierItem {
	var raw []dossierItem
	add := func(prefix, text string) {
		raw = append(raw, dossierItem{prefix: prefix, text: sanitizeSingleLine(text)})
	}

	switch row.Section {
	case SectionNeedsYou:
		if row.Index >= 0 && row.Index < len(m.snapshot.Decisions.Value) {
			d := m.snapshot.Decisions.Value[row.Index]
			wsID := d.WorkstreamID.Value
			kind := d.Kind.Value
			add("", fmt.Sprintf("· DECISION DOSSIER · %s", wsID))
			add("", "")
			add(PrefixDecide, fmt.Sprintf("Action      %s %s (%s)", PrefixDecide, kind, nonEmptySource(d.Kind.Source)))
			add("", fmt.Sprintf("Workstream  %s (%s)", wsID, nonEmptySource(d.WorkstreamID.Source)))
			if ws, ok := findWorkstream(m.snapshot.Workstreams.Value, wsID); ok {
				add("", fmt.Sprintf("Title       %s", formatDossierSourcedText(ws.Name)))
				add("", fmt.Sprintf("Branch      %s", formatDossierSourcedText(ws.Branch)))
				add("", fmt.Sprintf("Owner       %s", formatDossierSourcedText(ws.OwnerRole)))
				p, st := formatDossierStatus(ws.State)
				add(p, fmt.Sprintf("Phase       %s", st))
				add("", fmt.Sprintf("Activity    %s", formatDossierSourcedText(ws.LastActivity)))
			}
		}

	case SectionWorkstreams:
		if m.snapshot.Workstreams.Value == nil {
			add("", "· WORKSTREAM DOSSIER")
			add("", "")
			add(PrefixUnknown, fmt.Sprintf("Workstreams  %s %s", PrefixUnknown, formatUnknown(m.snapshot.Workstreams.Source)))
		} else if len(m.snapshot.Workstreams.Value) == 0 || row.Index < 0 || row.Index >= len(m.snapshot.Workstreams.Value) {
			add("", "· WORKSTREAM DOSSIER")
			add("", "")
			add(PrefixActive, fmt.Sprintf("Workstreams  %s none (%s)", PrefixActive, nonEmptySource(m.snapshot.Workstreams.Source)))
		} else {
			ws := m.snapshot.Workstreams.Value[row.Index]
			focusLabel, _ := workstreamFocusLabel(ws)
			add("", fmt.Sprintf("· WORKSTREAM DOSSIER · %s", focusLabel))
			add("", "")
			add("", formatTCADDStrip())
			phasePrefix, phaseText := formatDossierStatus(ws.State)
			add(phasePrefix, fmt.Sprintf("Phase       %s", phaseText))
			if dec, hasDec := pendingDecisionMap(m.snapshot.Decisions.Value)[ws.ID.Value]; hasDec {
				add(PrefixDecide, fmt.Sprintf("Decision    %s %s (%s)", PrefixDecide, dec.Kind.Value, nonEmptySource(dec.Kind.Source)))
			}
			add("", "")
			add("", fmt.Sprintf("ID          %s (%s)", ws.ID.Value, nonEmptySource(ws.ID.Source)))
			add("", fmt.Sprintf("Name        %s", formatDossierSourcedText(ws.Name)))
			add("", fmt.Sprintf("Branch      %s", formatDossierSourcedText(ws.Branch)))
			add("", fmt.Sprintf("Owner       %s", formatDossierSourcedText(ws.OwnerRole)))
			add("", fmt.Sprintf("Activity    %s", formatDossierSourcedText(ws.LastActivity)))
			for _, taskItem := range relatedBacklogItems(m.snapshot.Backlog, ws.ID.Value) {
				add(taskItem.prefix, taskItem.text)
			}
		}

	case SectionEvidence:
		if m.snapshot.Evidence.Value == nil {
			add("", "· VERIFICATION EVIDENCE DOSSIER")
			add("", "")
			add(PrefixUnknown, fmt.Sprintf("Evidence  %s %s", PrefixUnknown, formatUnknown(m.snapshot.Evidence.Source)))
		} else if len(m.snapshot.Evidence.Value) == 0 || row.Index < 0 || row.Index >= len(m.snapshot.Evidence.Value) {
			add("", "· VERIFICATION EVIDENCE DOSSIER")
			add("", "")
			add(PrefixActive, fmt.Sprintf("Evidence  %s none (%s)", PrefixActive, nonEmptySource(m.snapshot.Evidence.Source)))
		} else {
			ev := m.snapshot.Evidence.Value[row.Index]
			p, vd := formatDossierStatus(ev.Verdict)
			add("", "· VERIFICATION EVIDENCE DOSSIER")
			add("", "")
			add("", fmt.Sprintf("Commit SHA  %s", formatDossierSourcedText(ev.SHA)))
			add(p, fmt.Sprintf("Verdict     %s", vd))
			add("", fmt.Sprintf("Artifact    %s", formatDossierSourcedText(ev.Path)))
		}

	case SectionIdeas:
		add("", "· IDEA INBOX DOSSIER")
		add("", "")
		if m.snapshot.Ideas.Value == nil {
			add(PrefixUnknown, fmt.Sprintf("Inbox   %s %s", PrefixUnknown, formatUnknown(m.snapshot.Ideas.Source)))
		} else if row.Index >= 0 && row.Index < len(m.snapshot.Ideas.Value) {
			add(PrefixActive, fmt.Sprintf("Idea    %s %s", PrefixActive, m.snapshot.Ideas.Value[row.Index]))
			add("", fmt.Sprintf("Source  %s", nonEmptySource(m.snapshot.Ideas.Source)))
		} else {
			add(PrefixActive, fmt.Sprintf("Inbox   %s none (%s)", PrefixActive, nonEmptySource(m.snapshot.Ideas.Source)))
		}
	}

	if w < 20 {
		return raw
	}
	budget := max(1, w-4)
	var expanded []dossierItem
	for _, item := range raw {
		sourced := strings.Contains(item.text, "unknown (") || strings.Contains(item.text, "none (")
		if sourced && lipgloss.Width(item.text) > budget {
			parts := splitPreservingUnknown(item.text, budget-4, true)
			for i, p := range parts {
				if i > 0 {
					p = "    " + p
				}
				expanded = append(expanded, dossierItem{prefix: item.prefix, text: p})
			}
			continue
		}
		expanded = append(expanded, item)
	}
	return expanded
}

func (m Model) renderDrillDown(w, bodyHeight int, row Row) []StyledLine {
	items := m.buildDrillDownItems(w, row)
	maxOff := max(0, len(items)-bodyHeight)
	start := min(max(0, m.sheetScroll), maxOff)

	out := make([]StyledLine, 0, bodyHeight)
	for i := 0; i < bodyHeight; i++ {
		idx := start + i
		if idx < len(items) {
			item := items[idx]
			st := m.styles.RowStyle(item.prefix)
			if w < 5 {
				out = append(out, singleSpanLine(st, strings.TrimSpace(item.text), w))
			} else {
				plain := "  " + padCell(item.text, w-4) + "  "
				out = append(out, singleSpanLine(st, plain, w))
			}
		} else {
			out = append(out, singleSpanLine(m.styles.RowStyle(""), "", w))
		}
	}
	return out
}

func formatTCADDStrip() string {
	return "T·C·A·D·D   T·Translate · C·Context · A·Analyze · D·Develop · D·Doc&Demo"
}

func relatedBacklogItems(backlog panel.BacklogV1, wsID string) []dossierItem {
	if backlog.Items.Value == nil {
		return []dossierItem{{
			prefix: PrefixUnknown,
			text:   fmt.Sprintf("Tasks       %s %s", PrefixUnknown, formatUnknown(backlog.Items.Source)),
		}}
	}
	var out []dossierItem
	for _, item := range backlog.Items.Value {
		if wsID != "" && (item.ID.Value == wsID || strings.HasPrefix(item.ID.Value, wsID+"/")) {
			prefix, statusDisp, _ := classifyRecordedStatus(item.Status)
			title, _ := formatNullableText(item.Title)
			out = append(out, dossierItem{
				prefix: prefix,
				text:   fmt.Sprintf("Task        %s · %s · %s", item.ID.Value, title, statusDisp),
			})
		}
	}
	if len(out) == 0 {
		return []dossierItem{{
			prefix: PrefixActive,
			text:   fmt.Sprintf("Tasks       %s none (%s)", PrefixActive, nonEmptySource(backlog.Items.Source)),
		}}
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
	w1, w2, w3 := 16, 14, 20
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

func formatRAM(res panel.ResourcesV1) (string, bool) {
	if res.RAMFreeBytes.Value == nil && res.RAMTotalBytes.Value == nil {
		return formatUnknown(res.RAMFreeBytes.Source) + "/" + formatUnknown(res.RAMTotalBytes.Source), true
	}
	if res.RAMFreeBytes.Value == nil {
		return formatUnknown(res.RAMFreeBytes.Source) + "/" + formatSingleBytes(*res.RAMTotalBytes.Value) + " free", true
	}
	if res.RAMTotalBytes.Value == nil {
		return formatSingleBytes(*res.RAMFreeBytes.Value) + "/" + formatUnknown(res.RAMTotalBytes.Source) + " free", true
	}
	free := *res.RAMFreeBytes.Value
	total := *res.RAMTotalBytes.Value
	ref := max(free, total)
	switch {
	case ref >= 1<<30:
		return fmt.Sprintf("%.1f/%.1fG free", float64(free)/(1<<30), float64(total)/(1<<30)), false
	case ref >= 1<<20:
		return fmt.Sprintf("%.1f/%.1fM free", float64(free)/(1<<20), float64(total)/(1<<20)), false
	case ref >= 1<<10:
		return fmt.Sprintf("%.1f/%.1fK free", float64(free)/(1<<10), float64(total)/(1<<10)), false
	default:
		return fmt.Sprintf("%d/%dB free", free, total), false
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

func formatAgentsShort(agents panel.Sourced[[]panel.AgentV1]) (string, bool) {
	if len(agents.Value) == 0 {
		return formatAgentsNames(agents)
	}
	return fmt.Sprintf("%d LIVE", len(agents.Value)), false
}

func formatAgentsNames(agents panel.Sourced[[]panel.AgentV1]) (string, bool) {
	if agents.Value == nil {
		return formatUnknown(agents.Source), true
	}
	if len(agents.Value) == 0 {
		return "none (" + nonEmptySource(agents.Source) + ")", true
	}
	names := make([]string, 0, len(agents.Value))
	for _, a := range agents.Value {
		names = append(names, a.Name.Value)
	}
	return sanitizeSingleLine(strings.Join(names, ", ")), false
}

func formatStringList(list panel.Sourced[[]string]) (string, bool) {
	if list.Value == nil {
		return formatUnknown(list.Source), true
	}
	if len(list.Value) == 0 {
		return "none (" + nonEmptySource(list.Source) + ")", false
	}
	return sanitizeSingleLine(strings.Join(list.Value, " · ")), false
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
		pairs = append(pairs, k+":"+strings.TrimSpace(models.Value[k]))
	}
	return sanitizeSingleLine(strings.Join(pairs, " · ")) + " (" + nonEmptySource(models.Source) + ")"
}
