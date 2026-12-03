package missioncontrol

import (
	"strings"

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

// Lip Gloss tokens from .cthulhu/tokens.md.
// Only one chromatic hue (#c1121f) exists in the application, restricted to [!] and [✗].
var (
	ColorBG      = lipgloss.CompleteColor{TrueColor: "#0a0a0a", ANSI256: "232", ANSI: "0"}
	ColorSurface = lipgloss.CompleteColor{TrueColor: "#131313", ANSI256: "233", ANSI: "0"}
	ColorText    = lipgloss.CompleteColor{TrueColor: "#ece7dc", ANSI256: "255", ANSI: "15"}
	ColorMuted   = lipgloss.CompleteColor{TrueColor: "#7d7970", ANSI256: "244", ANSI: "8"}
	ColorAccent  = lipgloss.CompleteColor{TrueColor: CrimsonHex, ANSI256: "160", ANSI: "1"}
	ColorOK      = lipgloss.CompleteColor{TrueColor: "#ece7dc", ANSI256: "255", ANSI: "15"}
	ColorWarn    = lipgloss.CompleteColor{TrueColor: "#c8bfa8", ANSI256: "187", ANSI: "7"}
	ColorFail    = lipgloss.CompleteColor{TrueColor: CrimsonHex, ANSI256: "160", ANSI: "1"}
)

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

// RowStyle returns the Lip Gloss style for a Focus List row given its status prefix and selection state.
// Crimson (#c1121f) is applied strictly to [!] and [✗] rows.
func RowStyle(prefix string, selected bool) lipgloss.Style {
	bg := ColorBG
	if selected {
		bg = ColorSurface
	}
	st := lipgloss.NewStyle().Background(bg)
	switch prefix {
	case PrefixDecide:
		return st.Foreground(ColorAccent).Bold(true)
	case PrefixFail:
		return st.Foreground(ColorFail).Bold(true)
	case PrefixPass:
		return st.Foreground(ColorOK)
	case PrefixUnknown:
		return st.Foreground(ColorMuted)
	default:
		return st.Foreground(ColorText)
	}
}

// CursorStyle styles the left-edge half-block cursor bar (▌) on the active row.
func CursorStyle(prefix string) lipgloss.Style {
	fg := ColorText
	if isUrgentPrefix(prefix) {
		fg = ColorAccent
	}
	return lipgloss.NewStyle().Foreground(fg).Background(ColorSurface).Bold(isUrgentPrefix(prefix))
}

func MastheadStyle() lipgloss.Style {
	return lipgloss.NewStyle().Foreground(ColorText).Background(ColorBG)
}

func MastheadMetaStyle() lipgloss.Style {
	return lipgloss.NewStyle().Foreground(ColorMuted).Background(ColorBG)
}

func DividerStyle() lipgloss.Style {
	return lipgloss.NewStyle().Foreground(ColorMuted).Background(ColorBG)
}

func SectionHeaderStyle(urgent bool) lipgloss.Style {
	fg := ColorMuted
	if urgent {
		fg = ColorText
	}
	return lipgloss.NewStyle().Foreground(fg).Background(ColorBG)
}

func FooterLabelStyle() lipgloss.Style {
	return lipgloss.NewStyle().Foreground(ColorMuted).Background(ColorBG)
}

func FooterValueStyle() lipgloss.Style {
	return lipgloss.NewStyle().Foreground(ColorText).Background(ColorBG)
}

func KeyBarStyle() lipgloss.Style {
	return lipgloss.NewStyle().Foreground(ColorMuted).Background(ColorBG)
}

func SheetSurfaceStyle() lipgloss.Style {
	return lipgloss.NewStyle().Foreground(ColorText).Background(ColorSurface)
}

func BlankLineStyle() lipgloss.Style {
	return lipgloss.NewStyle().Foreground(ColorText).Background(ColorBG)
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
