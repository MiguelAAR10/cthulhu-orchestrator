package app

import (
	"context"
	"errors"
	"fmt"
	"path"
	"regexp"
	"slices"
	"strings"

	"orq/internal/gitx"
)

// Búsqueda sencilla de claves en lo que se va a subir. Dice dónde y de qué tipo, nunca el valor.
var tiposClave = []struct {
	nombre string
	re     *regexp.Regexp
}{
	{"clave privada", regexp.MustCompile(`-----BEGIN [A-Z ]*PRIVATE KEY`)},
	{"token de GitHub", regexp.MustCompile(`\b(gh[pousr]_[A-Za-z0-9]{30,}|github_pat_[A-Za-z0-9_]{30,})`)},
	{"clave de un proveedor de IA", regexp.MustCompile(`\bsk-[A-Za-z0-9_-]{24,}`)},
	{"clave de AWS", regexp.MustCompile(`\b(AKIA|ASIA)[A-Z0-9]{16}\b`)},
	{"clave de Google", regexp.MustCompile(`\bAIza[A-Za-z0-9_-]{35}`)},
	{"token de Slack", regexp.MustCompile(`\bxox[abprs]-[A-Za-z0-9-]{10,}`)},
	{"clave de Stripe", regexp.MustCompile(`\b[sr]k_live_[A-Za-z0-9]{16,}`)},
	{"clave de Linear", regexp.MustCompile(`\blin_(api|oauth)_[A-Za-z0-9]{20,}`)},
	{"token JWT", regexp.MustCompile(`\beyJ[A-Za-z0-9_-]{10,}\.eyJ[A-Za-z0-9_-]{10,}\.[A-Za-z0-9_-]{10,}`)},
	{"contraseña en una dirección", regexp.MustCompile(`[a-z][a-z0-9+]*://[^/\s:@"'<>${}]+:[^/\s@"'<>${}]{6,}@`)},
	{"clave asignada", regexp.MustCompile(`(?i)(secret|token|passw(or)?d|api_?key|private_?key|credential)[a-z0-9_]*["']?\s*[:=]+\s*["']?[A-Za-z0-9+/_-]*[0-9][A-Za-z0-9+/_=-]{15,}`)},
}

func clavesEnTexto(donde, texto string) []string {
	var hay []string
	for _, t := range tiposClave {
		if t.re.MatchString(texto) {
			hay = append(hay, donde+": "+t.nombre)
		}
	}
	return hay
}

func errClaves(hay []string) error {
	slices.Sort(hay)
	hay = slices.Compact(hay)
	return errors.New("parece que hay claves y no se publica:\n  " + strings.Join(hay, "\n  ") +
		"\nQuitarla en otro commit no basta, sigue en la historia. Si era real, cámbiala")
}

func archivoDeClaves(ruta string) bool {
	n := strings.ToLower(path.Base(ruta))
	if n == ".env" || strings.HasPrefix(n, ".env.") {
		return !slices.Contains([]string{".env.example", ".env.sample", ".env.template"}, n)
	}
	return slices.Contains([]string{"id_rsa", "id_ed25519", "id_ecdsa", ".netrc", ".npmrc", ".pypirc", "credentials.json"}, n) ||
		slices.Contains([]string{".pem", ".key", ".p12", ".pfx"}, path.Ext(n))
}

// clavesEnRango mira cada commit, no solo el resultado: lo borrado después también se sube.
func (s Encargos) clavesEnRango(ctx context.Context, rango string) ([]string, error) {
	mensajes, err := gitx.Principal(ctx, s.root, "log", "--no-show-signature", "--no-color", "--format=%B", rango)
	if err != nil {
		return nil, err
	}
	hay := clavesEnTexto("mensaje de un commit", mensajes)
	nombres, err := gitx.Principal(ctx, s.root, "log", "-m", "--no-show-signature", "--no-color", "--no-ext-diff", "--no-renames", "--diff-filter=d", "--format=", "--name-only", "-z", rango)
	if err != nil {
		return nil, err
	}
	for _, n := range strings.Split(nombres, "\x00") {
		n = strings.TrimSpace(n)
		if n != "" && archivoDeClaves(n) {
			hay = append(hay, fmt.Sprintf("%q: archivo de claves", n))
		}
	}
	cambio, err := gitx.Principal(ctx, s.root, "log", "-m", "-p", "-U0", "--text", "--no-show-signature", "--no-color", "--no-ext-diff", "--no-textconv", "--no-renames",
		"--src-prefix=a/", "--dst-prefix=b/", "--output-indicator-new=+", "--format=", rango)
	if err != nil {
		return nil, errors.New("no se pudo revisar si hay claves en el cambio")
	}
	archivo, cabecera := "", false
	for _, l := range strings.Split(cambio, "\n") {
		switch {
		case strings.HasPrefix(l, "diff --git "):
			cabecera = true
		case strings.HasPrefix(l, "@@"):
			cabecera = false
		case cabecera && strings.HasPrefix(l, "+++ "):
			archivo = strings.TrimPrefix(l, "+++ b/")
		case !cabecera && strings.HasPrefix(l, "+"):
			hay = append(hay, clavesEnTexto(archivo, l[1:])...)
		}
	}
	return hay, nil
}
