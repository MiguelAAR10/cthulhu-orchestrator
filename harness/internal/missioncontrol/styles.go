package missioncontrol

import (
	"io"
	"strings"

	"github.com/charmbracelet/lipgloss"
	"github.com/muesli/termenv"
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
	ColorBG      = lipgloss.CompleteColor{TrueColor: "#0a0a09", ANSI256: "232", ANSI: "0"}
	ColorSurface = lipgloss.CompleteColor{TrueColor: "#131313", ANSI256: "233", ANSI: "0"}
	ColorText    = lipgloss.CompleteColor{TrueColor: "#e9e7e1", ANSI256: "255", ANSI: "15"}
	ColorMuted   = lipgloss.CompleteColor{TrueColor: "#8b887f", ANSI256: "245", ANSI: "8"}
	ColorAccent  = lipgloss.CompleteColor{TrueColor: CrimsonHex, ANSI256: "160", ANSI: "1"}
)

type silentEnviron struct{}

func (silentEnviron) Environ() []string   { return nil }
func (silentEnviron) Getenv(string) string { return "" }

// NewPureRenderer builds a Lip Gloss renderer with a fixed colour profile and no environment or TTY probing.
func NewPureRenderer(profile termenv.Profile) *lipgloss.Renderer {
	r := lipgloss.NewRenderer(
		io.Discard,
		termenv.WithEnvironment(silentEnviron{}),
		termenv.WithProfile(profile),
		termenv.WithTTY(false),
	)
	r.SetColorProfile(profile)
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
		r = NewPureRenderer(termenv.TrueColor)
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

// RowStyle returns the Lip Gloss style for a Focus List row or Dossier line given its status prefix and surface state.
// Crimson (#c1121f) is applied strictly to [!] and [✗].
func (s Styles) RowStyle(prefix string, surface bool) lipgloss.Style {
	bg := ColorBG
	if surface {
		bg = ColorSurface
	}
	st := s.r.NewStyle().Background(bg)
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
	return s.r.NewStyle().Foreground(fg).Background(ColorSurface).Bold(isUrgentPrefix(prefix))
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
	s = strings.ReplaceAll(s, "\r\n", " ")
	s = strings.ReplaceAll(s, "\n", " ")
	s = strings.ReplaceAll(s, "\r", " ")
	s = strings.ReplaceAll(s, "\t", " ")
	return s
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
