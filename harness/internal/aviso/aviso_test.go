package aviso

import (
	"encoding/base64"
	"strings"
	"testing"
	"unicode/utf16"
)

func decodificar(t *testing.T, b64 string) string {
	t.Helper()
	raw, err := base64.StdEncoding.DecodeString(b64)
	if err != nil || len(raw)%2 != 0 {
		t.Fatalf("not UTF-16LE base64: %v", err)
	}
	u := make([]uint16, len(raw)/2)
	for i := range u {
		u[i] = uint16(raw[2*i]) | uint16(raw[2*i+1])<<8
	}
	return string(utf16.Decode(u))
}

// The command is built, never run here: the text travels encoded, so quotes and accents cannot
// break out of the PowerShell string.
func TestArgumentosCodificanElTexto(t *testing.T) {
	args := Argumentos("Cthulhu", "2 sesiones no volvieron: builder-s0, o'brien; $(rm) `x` «ñ»")
	if len(args) != 3 || args[0] != "-NoProfile" || args[1] != "-EncodedCommand" {
		t.Fatalf("%q", args)
	}
	ps := decodificar(t, args[2])
	for _, w := range []string{"System.Windows.Forms", "ShowBalloonTip", "'Cthulhu'", "'2 sesiones no volvieron: builder-s0, o''brien; $(rm) `x` «ñ»'"} {
		if !strings.Contains(ps, w) {
			t.Errorf("script lacks %q:\n%s", w, ps)
		}
	}
}

// A balloon holds 255 characters; a longer text is cut, never refused.
func TestTextoLargoSeRecorta(t *testing.T) {
	ps := decodificar(t, Argumentos("Cthulhu", strings.Repeat("x", 600))[2])
	if strings.Contains(ps, strings.Repeat("x", 256)) || !strings.Contains(ps, strings.Repeat("x", 200)+"") {
		t.Fatalf("text not cut to the balloon limit")
	}
}
