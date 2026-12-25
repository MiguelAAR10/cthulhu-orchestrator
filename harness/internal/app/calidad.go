package app

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"unicode"

	"orq/internal/diario"
	"orq/internal/gitx"
	"orq/internal/identidad"
	"orq/internal/orqdir"
)

// Control es una comprobación con nombre que declara el proyecto. Se guarda fuera de Git, donde
// ningún constructor escribe, y se copia en la tarjeta: el sí cubre esa lista exacta.
type Control struct {
	Nombre      string   `json:"nombre"`
	Comando     []string `json:"comando"`
	Obligatorio bool     `json:"obligatorio"`
}

type resultadoControl struct {
	Nombre      string `json:"nombre"`
	Obligatorio bool   `json:"obligatorio"`
	Exit        *int   `json:"exit"` // nil: no llegó a correr
}

// observacion es lo que el revisor dice haber visto de un criterio, por su número.
type observacion struct {
	Criterio  int    `json:"criterio"`
	Control   string `json:"control,omitempty"`
	Evidencia string `json:"evidencia"`
}

type calidadEncargo struct {
	Controles     []resultadoControl `json:"controles,omitempty"`
	Observaciones []observacion      `json:"observaciones,omitempty"`
}

const nombreComando = "comprobación"

func rutaCalidad(raiz string) string { return filepath.Join(raiz, ".orq", "calidad.json") }

func validarControles(cs []Control) error {
	vistos := map[string]bool{nombreComando: true}
	for _, c := range cs {
		if c.Nombre == "" || strings.TrimSpace(c.Nombre) != c.Nombre || strings.IndexFunc(c.Nombre, func(r rune) bool { return !unicode.IsPrint(r) }) >= 0 || vistos[c.Nombre] {
			return fmt.Errorf("nombre de control vacío, reservado, repetido o inválido: %q", c.Nombre)
		}
		vistos[c.Nombre] = true
		if len(c.Comando) == 0 || strings.TrimSpace(c.Comando[0]) == "" || slices.ContainsFunc(c.Comando, func(a string) bool { return strings.ContainsRune(a, 0) }) {
			return fmt.Errorf("el control %s necesita comando (argv)", c.Nombre)
		}
	}
	return nil
}

// RaizControles da la carpeta del proyecto. Solo vale el checkout principal: los controles se
// declaran una vez por proyecto.
func RaizControles(ctx context.Context) (string, error) {
	raiz, err := gitx.Principal(ctx, ".", "rev-parse", "--show-toplevel")
	if err != nil {
		return "", err
	}
	dirs, err := gitx.Principal(ctx, ".", "rev-parse", "--path-format=absolute", "--git-dir", "--git-common-dir")
	if err != nil {
		return "", err
	}
	if d := strings.Split(dirs, "\n"); len(d) != 2 || d[0] != d[1] {
		return "", errors.New("usa calidad desde el checkout principal: los controles se declaran una vez por proyecto")
	}
	return raiz, nil
}

// LeerControles devuelve los declarados, en el orden en que corren. Sin archivo no hay ninguno.
func LeerControles(raiz string) ([]Control, error) {
	raw, err := os.ReadFile(rutaCalidad(raiz))
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return InterpretarControles(raw)
}

func InterpretarControles(raw []byte) ([]Control, error) {
	var d struct {
		Controles []Control `json:"controles"`
	}
	if err := objetoEncargo(raw, &d); err != nil {
		return nil, fmt.Errorf("controles ilegibles: %w", err)
	}
	return d.Controles, validarControles(d.Controles)
}

// GuardarControles se llama solo con el sí del responsable en su terminal.
func GuardarControles(raiz string, cs []Control) error {
	if err := validarControles(cs); err != nil {
		return err
	}
	if err := (Proyecto{Root: raiz}).Excluir(); err != nil {
		return err
	}
	raw, err := json.MarshalIndent(map[string]any{"controles": cs}, "", "  ")
	if err != nil {
		return err
	}
	if err = os.MkdirAll(filepath.Dir(rutaCalidad(raiz)), 0700); err != nil {
		return err
	}
	return orqdir.WriteAtomic(rutaCalidad(raiz), append(raw, '\n'))
}

func (p propuestaEncargo) lineaControles() string {
	if len(p.Controles) == 0 {
		return ""
	}
	var b strings.Builder
	b.WriteString("🛡️ Controles, en este orden y antes de lo anterior:\n")
	for _, c := range p.Controles {
		tipo := "obligatorio"
		if !c.Obligatorio {
			tipo = "solo informa"
		}
		fmt.Fprintf(&b, "   - %s: %q (%s)\n", c.Nombre, c.Comando, tipo)
	}
	b.WriteString("   - claves en el cambio y controles sin debilitar (siempre)\n")
	return b.String()
}

// controlesVigentes compara lo aprobado, o lo que se va a aprobar, con lo declarado hoy.
func (s Encargos) controlesVigentes(e EstadoEncargo) error {
	hoy, err := LeerControles(s.root)
	if err != nil {
		return err
	}
	if !slices.EqualFunc(hoy, e.Propuesta.Controles, func(a, b Control) bool {
		return a.Nombre == b.Nombre && a.Obligatorio == b.Obligatorio && slices.Equal(a.Comando, b.Comando)
	}) {
		return fmt.Errorf("los controles del proyecto cambiaron desde la tarjeta %s y su sí ya no vale. Déjalos como estaban o haz otra tarjeta con %s encargo renovar %s", e.ID, identidad.Comando(), e.ID)
	}
	return nil
}

// controles son los declarados y, al final, la comprobación propia de la tarjeta.
func (p propuestaEncargo) controles() []Control {
	return append(slices.Clone(p.Controles), Control{nombreComando, p.Comando, true})
}

func comillas(v string) string { return "'" + strings.ReplaceAll(v, "'", `'\''`) + "'" }

func rutaResultados(e EstadoEncargo) string { return strings.TrimSuffix(e.Log, ".log") + ".controles" }

// comandoControles los corre todos en la misma copia. Antes de cada uno se restaura el commit: uno
// no puede cambiar lo que ve el siguiente. Se conserva lo ignorado, como las dependencias instaladas.
// exec evita que un comando se tome por una orden interna del shell.
func (e EstadoEncargo) comandoControles() []string {
	if len(e.Propuesta.Controles) == 0 {
		return e.Propuesta.Comando
	}
	var b strings.Builder
	fmt.Fprintf(&b, "r=%s\nf=0\n: > \"$r\" || exit 97\n", comillas(rutaResultados(e)))
	fmt.Fprintf(&b, `corre() {
  i=$1; ob=$2; n=$3; shift 3
  git reset -q --hard %s && git clean -fdq || exit 97
  printf '\n== control: %%s\n' "$n"
  ( exec "$@" ) </dev/null
  c=$?
  printf '%%s %%s\n' "$i" "$c" >> "$r" || exit 97
  [ "$c" -lt 128 ] || exit "$c"
  [ "$c" -eq 0 ] || [ "$ob" = no ] || f=1
}
`, comillas(e.Commit))
	for i, c := range e.Propuesta.controles() {
		ob := "si"
		if !c.Obligatorio {
			ob = "no"
		}
		fmt.Fprintf(&b, "corre %d %s %s", i, ob, comillas(c.Nombre))
		for _, a := range c.Comando {
			b.WriteString(" " + comillas(a))
		}
		b.WriteString("\n")
	}
	b.WriteString("exit $f\n")
	return []string{"sh", "-c", b.String()}
}

// cerrarControles guarda cada resultado en el diario. Con salida 0, todo obligatorio debe constar.
func (e EstadoEncargo) cerrarControles(code int, fin *diario.Evento) error {
	out := []resultadoControl{}
	if len(e.Propuesta.Controles) == 0 {
		out = append(out, resultadoControl{nombreComando, true, &code})
	} else {
		raw, err := os.ReadFile(rutaResultados(e))
		if err != nil {
			return err
		}
		exits := map[int]int{}
		for _, l := range strings.Split(strings.TrimSpace(string(raw)), "\n") {
			var i, c int
			if n, _ := fmt.Sscanf(l, "%d %d", &i, &c); n == 2 {
				exits[i] = c
			}
		}
		for i, c := range e.Propuesta.controles() {
			r := resultadoControl{Nombre: c.Nombre, Obligatorio: c.Obligatorio}
			if v, ok := exits[i]; ok {
				r.Exit = &v
			}
			if code == 0 && c.Obligatorio && (r.Exit == nil || *r.Exit != 0) {
				return fmt.Errorf("el control obligatorio %s no consta como pasado", c.Nombre)
			}
			out = append(out, r)
		}
	}
	return anotarCalidad(fin, "controles", out)
}

// anotarCalidad lo guarda como texto: el diario lo devuelve igual al leerlo.
func anotarCalidad(fin *diario.Evento, clave string, v any) error {
	raw, err := json.Marshal(v)
	if err != nil {
		return err
	}
	if fin.Datos == nil {
		fin.Datos = map[string]any{}
	}
	fin.Datos[clave] = string(raw)
	return nil
}

// recogerCalidad rehace el estado desde el diario. Uno antiguo no trae nada y queda sin comprobar.
func (e *EstadoEncargo) recogerCalidad(v diario.Evento) {
	switch e.Etapa {
	case "construir", "reparar":
		if v.Resultado == "ok" {
			e.Calidad = calidadEncargo{} // otro commit: lo comprobado antes ya no cuenta
		}
	case "comprobar":
		e.Calidad = calidadEncargo{}
		_ = json.Unmarshal([]byte(dataString(v, "controles")), &e.Calidad.Controles)
	case "revisar":
		e.Calidad.Observaciones = nil
		if v.Resultado == "ok" {
			_ = json.Unmarshal([]byte(dataString(v, "observaciones")), &e.Calidad.Observaciones)
		}
	}
}

func (c resultadoControl) texto() string {
	switch {
	case c.Exit == nil:
		return "no llegó a correr"
	case *c.Exit == 0:
		return "pasó"
	case *c.Exit == 127:
		return "falta el programa (exit 127)"
	}
	return fmt.Sprintf("falló (exit %d)", *c.Exit)
}

func (c calidadEncargo) paso(nombre string) bool {
	return slices.ContainsFunc(c.Controles, func(r resultadoControl) bool { return r.Nombre == nombre && r.Exit != nil && *r.Exit == 0 })
}

type criterio struct{ clase, texto string }

// criterios son cada línea de «termina cuando» y cada regla.
func (p propuestaEncargo) criterios() []criterio {
	var out []criterio
	for _, l := range strings.Split(p.Fin, "\n") {
		if l = strings.TrimSpace(l); l != "" {
			out = append(out, criterio{"Termina cuando", l})
		}
	}
	for _, r := range p.Reglas {
		out = append(out, criterio{"Regla", strings.Join(strings.Fields(r), " ")})
	}
	return out
}

// pedirEvidencia es lo que se añade al revisor.
func (e EstadoEncargo) pedirEvidencia() string {
	var b strings.Builder
	b.WriteString("En «observaciones» pon, por cada criterio que hayas comprobado tú, su número y qué viste, con archivo y línea. Si un control lo demuestra, pon además su nombre exacto en «control». No incluyas los que no pudiste comprobar.\nCriterios:\n")
	for i, c := range e.Propuesta.criterios() {
		fmt.Fprintf(&b, "%d. %s: %s\n", i+1, c.clase, c.texto)
	}
	b.WriteString("Controles:\n")
	for _, c := range e.Calidad.Controles {
		fmt.Fprintf(&b, "- %s: %s\n", c.Nombre, c.texto())
	}
	return b.String() + "\n"
}

// Respaldo es un criterio de la tarjeta y lo que lo demuestra. Sin pruebas, está sin comprobar.
type Respaldo struct {
	Clase   string   `json:"clase"` // Termina cuando o Regla
	Texto   string   `json:"texto"`
	Pruebas []string `json:"pruebas"`
}

func (e EstadoEncargo) respaldos() []Respaldo {
	out := []Respaldo{}
	todos := e.Propuesta.criterios()
	unico := len(todos)-len(e.Propuesta.Reglas) == 1 // con varios, el comando no dice cuál demuestra
	for i, c := range todos {
		pruebas := []string{}
		for _, o := range e.Calidad.Observaciones {
			if o.Criterio != i+1 || strings.TrimSpace(o.Evidencia) == "" {
				continue
			}
			t := "el revisor observó: " + strings.Join(strings.Fields(o.Evidencia), " ")
			if e.Calidad.paso(o.Control) {
				t = "control «" + o.Control + "», pasó · " + t
			}
			pruebas = append(pruebas, t)
		}
		if len(pruebas) == 0 && unico && c.clase == "Termina cuando" && e.Calidad.paso(nombreComando) {
			pruebas = append(pruebas, "control «"+nombreComando+"», pasó. Es el que la tarjeta asigna a este criterio, nadie más lo observó")
		}
		out = append(out, Respaldo{c.clase, c.texto, pruebas})
	}
	return out
}

// sinRespaldo son las reglas y criterios de lo entregado que nada demuestra. Vacío si no se entregó.
func (e EstadoEncargo) sinRespaldo() []string {
	var out []string
	if e.Resultado == "entregado" {
		for _, r := range e.respaldos() {
			if len(r.Pruebas) == 0 {
				out = append(out, r.Clase+": "+r.Texto)
			}
		}
	}
	return out
}

func entregadoSin(n int) string { return fmt.Sprintf("Entregado, %d sin comprobar", n) }

// AvisoSinComprobar dice cuánto se entregó sin evidencia y qué es. Vacío si no falta nada. No
// impide entregar: eso lo decide el responsable.
func (e EstadoEncargo) AvisoSinComprobar() string {
	falta := e.sinRespaldo()
	if len(falta) == 0 {
		return ""
	}
	return entregadoSin(len(falta)) + ": " + strings.Join(falta, " · ")
}

// evidencia une cada criterio con lo que lo respalda.
func (e EstadoEncargo) evidencia() string {
	var b strings.Builder
	b.WriteString("\n## Evidencia por criterio\n\n")
	for _, r := range e.respaldos() {
		if len(r.Pruebas) == 0 {
			r.Pruebas = []string{"**sin comprobar**"}
		}
		fmt.Fprintf(&b, "- %s: %s\n  - %s\n", r.Clase, r.Texto, strings.Join(r.Pruebas, "\n  - "))
	}
	if len(e.Calidad.Controles) > 0 {
		b.WriteString("\n## Controles\n\n")
		for _, c := range e.Calidad.Controles {
			tipo := "obligatorio"
			if !c.Obligatorio {
				tipo = "solo informa"
			}
			fmt.Fprintf(&b, "- %s (%s): %s\n", c.Nombre, tipo, c.texto())
		}
	}
	return b.String()
}

// revisarCambio mira el cambio antes de correr nada: claves y controles debilitados, los haya
// declarado el proyecto o no. Devuelve los problemas para quien repara, nunca una clave.
func (e EstadoEncargo) revisarCambio(ctx context.Context) ([]string, error) {
	// Commit a commit: una clave borrada después sigue en la historia de la rama.
	raw, err := gitx.Bytes(ctx, e.Carpeta, append(append([]string{"log", "--format="}, opcionesDiff...), e.Propuesta.Base+".."+e.Commit, "--")...)
	if err != nil {
		return nil, err
	}
	males := buscarClaves(raw)
	debiles, err := e.debilitados(ctx)
	return append(males, debiles...), err
}

var opcionesDiff = []string{"-p", "-U0", "--text", "--no-color", "--no-renames", "--no-ext-diff", "--no-textconv", "--src-prefix=a/", "--dst-prefix=b/"}

var (
	archivoControl = regexp.MustCompile(`^(GNUmakefile|[Mm]akefile|.*\.mk|\.golangci\..*|staticcheck\.conf|\.eslintrc.*|eslint\.config\..*|\.eslintignore|biome\.jsonc?|tsconfig.*\.json|(jest|vitest|playwright)\.config\..*|\.?ruff\.toml|\.?mypy\.ini|pytest\.ini|tox\.ini|setup\.cfg|\.flake8|conftest\.py|\.npmrc)$`)
	archivoScript  = regexp.MustCompile(`\.(sh|bash|py|[cm]?[jt]s|rb|pl)$`)
	archivoPrueba  = regexp.MustCompile(`(_test\.go|\.(test|spec)\.[cm]?[jt]sx?|(^|/)test_[^/]*\.py|_test\.py)$`)
	marcaSalto     = regexp.MustCompile(`\bt\.Skip(f|Now)?\(|\b(it|test|describe)\.(skip|only|todo)\b|\b(xit|xdescribe)\(|pytest\.mark\.(skip|xfail)|pytest\.skip\(|unittest\.skip|//\s*nolint|//\s*lint:ignore|eslint-disable|@ts-(ignore|nocheck|expect-error)|#\s*type:\s*ignore|#\s*noqa`)
)

// loAprueba dice si la tarjeta ya cubre ese cambio en un control o en una prueba. Solo cuenta sin
// controles declarados: quien los declara pide que ninguna tarjeta los afloje. Saltar una prueba no
// lo cubre nunca. Tocar una prueba no es permiso para borrarla: la tarjeta tiene que decirlo.
func (p propuestaEncargo) loAprueba(estado, ruta string) bool {
	switch {
	case len(p.Controles) > 0:
		return false
	case !archivoPrueba.MatchString(ruta):
		return estado == "A" || slices.Contains(p.Toca, ruta) // lo que no existía no controlaba nada
	}
	return slices.Contains(p.Toca, ruta) && mandaBorrar(p.Titulo+"\n"+p.Instrucciones+"\n"+p.Fin, ruta)
}

var borrarNegado = regexp.MustCompile(`(?i)(^|\s)(no|sin|nunca|ni)(\s+[^\s,:;.()]+){0,3}\s+$`)

// mandaBorrar busca «borra RUTA». Entre el verbo y la ruta solo caben artículos y otras rutas: así
// «elimina el duplicado en x_test.go» no vale. Ante la duda, no lo manda.
func mandaBorrar(texto, ruta string) bool {
	re := regexp.MustCompile("(?i)\\b(?:borra|elimina|quita|retira)[rn]?(?:\\s+(?:el|la|los|las|y|e|archivos?|ficheros?|pruebas?|tests?|\\S*[./]\\S*[^\\s.:;]))*\\s+[\"'«`]*(?:" +
		regexp.QuoteMeta(ruta) + "|" + regexp.QuoteMeta(path.Base(ruta)) + ")(?:$|[^\\w./-]|\\.(?:\\s|$))")
	return slices.ContainsFunc(re.FindAllStringIndex(texto, -1), func(m []int) bool { return !borrarNegado.MatchString(texto[:m[0]]) })
}

// debilitados detecta las formas conocidas de que un cambio pase a base de aflojar su control.
func (e EstadoEncargo) debilitados(ctx context.Context) ([]string, error) {
	p := e.Propuesta
	raw, err := gitx.Bytes(ctx, e.Carpeta, "diff", "--name-status", "--no-renames", "-z", p.Base, e.Commit, "--")
	if err != nil {
		return nil, err
	}
	var males []string
	campos := strings.Split(strings.TrimSuffix(string(raw), "\x00"), "\x00")
	for i := 0; i+1 < len(campos); i += 2 {
		estado, ruta := campos[i], campos[i+1]
		nombre := path.Base(ruta)
		usado := slices.ContainsFunc(p.controles(), func(c Control) bool {
			for i, a := range c.Comando { // un script que se ejecuta, no un dato que se lee
				if path.Clean(a) == ruta && (i == 0 || archivoScript.MatchString(ruta)) {
					return true
				}
			}
			return false
		})
		salida := "" // sin controles declarados, cómo aprobarlo si era lo que se quería
		if len(p.Controles) == 0 {
			salida = ". Si es lo que se quiere, otra tarjeta tiene que nombrar esa ruta en «toca»"
		}
		switch {
		case p.loAprueba(estado, ruta):
		case usado && !archivoPrueba.MatchString(ruta) || archivoControl.MatchString(nombre):
			males = append(males, fmt.Sprintf("%q define o ajusta un control y el cambio lo modifica: devuélvelo a como estaba%s", ruta, salida))
		case estado == "D" && archivoPrueba.MatchString(ruta):
			if salida != "" {
				salida += fmt.Sprintf(" y decir «Borra %s»", ruta)
			}
			males = append(males, fmt.Sprintf("se borró la prueba %q%s", ruta, salida))
		case nombre == "package.json" || nombre == "pyproject.toml":
			antes, _ := gitx.Bytes(ctx, e.Carpeta, "show", p.Base+":"+ruta) // si no existía, vacío
			ahora, _ := gitx.Bytes(ctx, e.Carpeta, "show", e.Commit+":"+ruta)
			if ajustes(nombre, antes) != ajustes(nombre, ahora) {
				males = append(males, fmt.Sprintf("%q cambia los scripts o ajustes de los controles: devuélvelos a como estaban%s", ruta, salida))
			}
		}
	}
	raw, err = gitx.Bytes(ctx, e.Carpeta, append(append([]string{"diff"}, opcionesDiff...), p.Base, e.Commit, "--")...)
	if err != nil {
		return nil, err
	}
	for _, l := range lineasNuevas(raw) {
		if m := marcaSalto.FindString(l.texto); m != "" {
			males = append(males, fmt.Sprintf("%s:%d añade %q, que salta una comprobación", l.ruta, l.numero, m))
		}
	}
	return males, nil
}

// ajustes aparta las dependencias, que sí pueden cambiar, de lo que gobierna los controles.
func ajustes(nombre string, raw []byte) string {
	if nombre == "package.json" {
		var d map[string]json.RawMessage
		if json.Unmarshal(raw, &d) != nil {
			return string(raw)
		}
		out := ""
		for _, k := range []string{"scripts", "jest", "vitest", "eslintConfig", "eslintIgnore"} {
			var v any
			_ = json.Unmarshal(d[k], &v)
			limpio, _ := json.Marshal(v)
			out += k + string(limpio)
		}
		return out
	}
	out, dentro := "", false
	for _, l := range strings.Split(string(raw), "\n") {
		if t := strings.TrimSpace(l); strings.HasPrefix(t, "[") {
			dentro = strings.HasPrefix(t, "[tool.") || strings.HasPrefix(t, "[[tool.")
		}
		if dentro {
			out += l + "\n"
		}
	}
	return out
}
