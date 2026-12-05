package missioncontrol

import (
	"strings"
	"unicode"

	"github.com/charmbracelet/lipgloss"
)

const (
	CrimsonHex = "#c1121f"

	PrefixDecide  = "[!]"
	PrefixFail    = "[✗]"
	PrefixPass    = "[✓]"
	PrefixActive  = "[·]"
	PrefixUnknown = "[?]"
)

// AER Noir style tokens (DESIGN.md §2.2 Noir and app/globals.css).
// Only one chromatic hue (#c1121f) exists in the application, restricted to [!] and [✗].
var (
	ColorBG     = lipgloss.CompleteColor{TrueColor: "#0a0a09", ANSI256: "232", ANSI: "0"}
	ColorText   = lipgloss.CompleteColor{TrueColor: "#e9e7e1", ANSI256: "255", ANSI: "15"}
	ColorMuted  = lipgloss.CompleteColor{TrueColor: "#8b887f", ANSI256: "245", ANSI: "8"}
	ColorAccent = lipgloss.CompleteColor{TrueColor: CrimsonHex, ANSI256: "160", ANSI: "1"}
)

// NewPureRenderer provides a deterministic renderer for models without a terminal renderer.
func NewPureRenderer() *lipgloss.Renderer {
	// TrueColor is the zero color profile in the pinned Lip Gloss version.
	const trueColorProfile = 0
	r := &lipgloss.Renderer{}
	r.SetColorProfile(trueColorProfile)
	r.SetHasDarkBackground(true)
	return r
}

// Styles constructs Lip Gloss styles bound to an explicit, pure renderer.
type Styles struct {
	r *lipgloss.Renderer
}

// NewStyles returns a Styles set backed by r (or a pure TrueColor renderer when r is nil).
func NewStyles(r *lipgloss.Renderer) Styles {
	if r == nil {
		r = NewPureRenderer()
	}
	return Styles{r: r}
}

func isUrgentPrefix(prefix string) bool {
	return prefix == PrefixDecide || prefix == PrefixFail
}

// IsCrimsonColor reports whether a Lip Gloss terminal color resolves to AER crimson (#c1121f).
func IsCrimsonColor(c lipgloss.TerminalColor) bool {
	if cc, ok := c.(lipgloss.CompleteColor); ok {
		return strings.EqualFold(cc.TrueColor, CrimsonHex)
	}
	if sc, ok := c.(lipgloss.Color); ok {
		return strings.EqualFold(string(sc), CrimsonHex)
	}
	return false
}

// RowStyle returns the Lip Gloss style for a Focus List row or Dossier line given its status prefix.
// Crimson (#c1121f) is applied strictly to [!] and [✗].
func (s Styles) RowStyle(prefix string) lipgloss.Style {
	st := s.r.NewStyle().Background(ColorBG)
	switch prefix {
	case PrefixDecide, PrefixFail:
		return st.Foreground(ColorAccent).Bold(true)
	case PrefixUnknown:
		return st.Foreground(ColorMuted)
	default:
		return st.Foreground(ColorText)
	}
}

// CursorStyle styles the left-edge half-block cursor bar (▌) on the active row.
func (s Styles) CursorStyle(prefix string) lipgloss.Style {
	fg := ColorText
	if isUrgentPrefix(prefix) {
		fg = ColorAccent
	}
	return s.r.NewStyle().Foreground(fg).Background(ColorBG).Bold(isUrgentPrefix(prefix))
}

func (s Styles) MastheadStyle() lipgloss.Style {
	return s.r.NewStyle().Foreground(ColorText).Background(ColorBG)
}

func (s Styles) MastheadMetaStyle() lipgloss.Style {
	return s.r.NewStyle().Foreground(ColorMuted).Background(ColorBG)
}

func (s Styles) DividerStyle() lipgloss.Style {
	return s.r.NewStyle().Foreground(ColorMuted).Background(ColorBG)
}

func (s Styles) SectionHeaderStyle(urgent bool) lipgloss.Style {
	fg := ColorMuted
	if urgent {
		fg = ColorText
	}
	return s.r.NewStyle().Foreground(fg).Background(ColorBG)
}

func (s Styles) FooterValueStyle() lipgloss.Style {
	return s.r.NewStyle().Foreground(ColorText).Background(ColorBG)
}

func (s Styles) KeyBarStyle() lipgloss.Style {
	return s.r.NewStyle().Foreground(ColorMuted).Background(ColorBG)
}

func (s Styles) BlankLineStyle() lipgloss.Style {
	return s.r.NewStyle().Foreground(ColorText).Background(ColorBG)
}

// padCell truncates with a single ellipsis rune (…) or right-pads with spaces to exact cell width.
func padCell(s string, width int) string {
	if width <= 0 {
		return ""
	}
	// Keep padding safe if a caller supplies text outside the snapshot boundary.
	s = sanitizeSingleLine(s)
	w := lipgloss.Width(s)
	if w == width {
		return s
	}
	if w < width {
		return s + strings.Repeat(" ", width-w)
	}
	if width == 1 {
		return "…"
	}
	var b strings.Builder
	used := 0
	for _, r := range s {
		rw := lipgloss.Width(string(r))
		if used+rw > width-1 {
			break
		}
		b.WriteRune(r)
		used += rw
	}
	b.WriteRune('…')
	used += 1
	if used < width {
		b.WriteString(strings.Repeat(" ", width-used))
	}
	return b.String()
}

func sanitizeSingleLine(s string) string {
	return strings.Map(func(r rune) rune {
		if unicode.In(r, unicode.Cc, unicode.Cf, unicode.Zl, unicode.Zp) {
			return '?'
		}
		return r
	}, s)
}

func joinLeftRight(left, right string, width int) string {
	if width <= 0 {
		return ""
	}
	lw := lipgloss.Width(left)
	rw := lipgloss.Width(right)
	if lw+rw+1 <= width {
		return left + strings.Repeat(" ", width-lw-rw) + right
	}
	if rw < width-4 {
		leftBudget := width - rw - 2
		return padCell(left, leftBudget) + "  " + right
	}
	return padCell(left+"  "+right, width)
}
