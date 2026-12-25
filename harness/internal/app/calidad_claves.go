package app

import (
	"fmt"
	"path"
	"regexp"
	"strings"
)

type lineaNueva struct {
	ruta   string
	numero int
	texto  string
}

var trozoDiff = regexp.MustCompile(`^@@ -\d+(?:,(\d+))? \+(\d+)(?:,(\d+))? @@`)

// lineasNuevas lee un diff sin contexto. Cuenta las líneas de cada trozo para que un texto añadido
// que parezca una cabecera no esconda lo que sigue.
func lineasNuevas(raw []byte) []lineaNueva {
	var out []lineaNueva
	ruta, numero, quitadas, puestas := "", 0, 0, 0
	for _, l := range strings.Split(string(raw), "\n") {
		switch {
		case quitadas > 0 && strings.HasPrefix(l, "-"):
			quitadas--
		case puestas > 0 && strings.HasPrefix(l, "+"):
			out = append(out, lineaNueva{ruta, numero, l[1:]})
			numero++
			puestas--
		case strings.HasPrefix(l, "+++ "):
			ruta = strings.TrimPrefix(strings.TrimSuffix(strings.Trim(l[4:], `"`), "\t"), "b/")
		default:
			if m := trozoDiff.FindStringSubmatch(l); m != nil {
				quitadas, puestas = 1, 1
				if m[1] != "" {
					fmt.Sscan(m[1], &quitadas)
				}
				fmt.Sscan(m[2], &numero)
				if m[3] != "" {
					fmt.Sscan(m[3], &puestas)
				}
			}
		}
	}
	return out
}

var claves = []struct {
	tipo string
	re   *regexp.Regexp
}{
	{"clave privada", regexp.MustCompile(`-----BEGIN [A-Z ]*PRIVATE KEY`)},
	{"clave de AWS", regexp.MustCompile(`\b(AKIA|ASIA)[A-Z0-9]{16}\b`)},
	{"token de GitHub", regexp.MustCompile(`\b(gh[pousr]_[A-Za-z0-9]{30,}|github_pat_[A-Za-z0-9_]{30,})`)},
	{"clave de un proveedor de IA", regexp.MustCompile(`\bsk-[A-Za-z0-9_-]{20,}`)},
	{"clave de Google", regexp.MustCompile(`\bAIza[A-Za-z0-9_-]{35}`)},
	{"token de Slack", regexp.MustCompile(`\bxox[abeprs]-[A-Za-z0-9-]{10,}`)},
	{"clave de Stripe", regexp.MustCompile(`\b[rs]k_live_[A-Za-z0-9]{16,}`)},
	{"clave de Linear", regexp.MustCompile(`\blin_(api|oauth)_[A-Za-z0-9]{20,}`)},
	{"token JWT", regexp.MustCompile(`\beyJ[A-Za-z0-9_-]{10,}\.eyJ[A-Za-z0-9_-]{10,}\.[A-Za-z0-9_-]{10,}`)},
	{"contraseña en una dirección", regexp.MustCompile(`\b[a-z][a-z0-9+.-]*://[^\s/:@"'<>{}$]+:[^\s/@"'<>{}$]{6,}@`)},
}

var (
	asignada = regexp.MustCompile(`(?i)(?:api[_-]?key|secret|token|passw(?:or)?d|contraseña)[a-z0-9_-]*["']?\s*(?::=|[:=])\s*["']([^"'\s]{16,})["']`)
	enEnv    = regexp.MustCompile(`^(?:export )?[A-Z0-9_]*(?:API_?KEY|SECRET|TOKEN|PASSWORD)[A-Z0-9_]*=([^\s"'$<]{16,})\s*$`)
	relleno  = regexp.MustCompile(`(?i)example|ejemplo|changeme|placeholder|xxxx|\$\{|<|your[_-]|tu[_-]`)
	secreto  = regexp.MustCompile(`^(\.env(\..+)?|id_(rsa|dsa|ecdsa|ed25519)|.*\.(pem|p12|pfx))$`)
	muestra  = regexp.MustCompile(`^\.env\.(example|sample|template|ejemplo)$`)
)

// buscarClaves dice dónde y de qué tipo. El valor no sale de aquí.
func buscarClaves(diff []byte) []string {
	var out []string
	visto := map[string]bool{}
	anotar := func(m string) {
		if !visto[m] {
			visto[m] = true
			out = append(out, m)
		}
	}
	for _, l := range lineasNuevas(diff) {
		if n := path.Base(l.ruta); secreto.MatchString(n) && !muestra.MatchString(n) {
			anotar(fmt.Sprintf("%s es un archivo de claves y no debe entrar en Git", l.ruta))
		}
		tipo := ""
		for _, c := range claves {
			if c.re.MatchString(l.texto) {
				tipo = c.tipo
				break
			}
		}
		if tipo == "" {
			for _, re := range []*regexp.Regexp{asignada, enEnv} {
				if m := re.FindStringSubmatch(l.texto); m != nil && !relleno.MatchString(m[1]) && strings.ContainsAny(m[1], "0123456789") {
					tipo = "valor que parece una clave"
				}
			}
		}
		if tipo != "" {
			anotar(fmt.Sprintf("%s:%d contiene una posible clave (%s). El valor no se muestra", l.ruta, l.numero, tipo))
		}
	}
	return out
}
