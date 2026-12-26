package cli

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	indice "orq/internal/codigo"
	"orq/internal/identidad"
)

const usoCodigo = `  orq2 codigo quien-llama FUNC [--prof N] [--con-pruebas] [--json] [--dir MODULO]   quién llega a FUNC: directos y posibles
  orq2 codigo pruebas FUNC [--json] [--dir MODULO]   qué pruebas Test* alcanzan FUNC, directas y posibles
                                 No cambia el repo ni usa la red; go list compila dependencias en la caché de Go.
                                 Un worker solo puede indexar dentro de su checkout.
`

// limiteCodigo es lo que el índice no ve; toda respuesta lo repite.
const limiteCodigo = "las llamadas por interfaz y la reflexión no se siguen; lo que pasa por una función guardada como valor o un literal no invocado sale como posible, no como directo"

func runCodigo(args []string, out, errs io.Writer) int {
	if err := ordenCodigo(args, out); err != nil {
		var u errUsoCodigo
		if errors.As(err, &u) {
			fmt.Fprint(errs, strings.ReplaceAll(usoCodigo, "orq2", identidad.Comando()))
			return 2
		}
		fmt.Fprintln(errs, identidad.Comando()+" codigo:", err)
		return 1
	}
	return 0
}

type errUsoCodigo struct{}

func (errUsoCodigo) Error() string { return "uso" }

// RespuestaCodigo es la salida de `codigo quien-llama` y `codigo pruebas`, también en JSON.
type RespuestaCodigo struct {
	Pregunta        string             `json:"pregunta"`
	Semillas        []indice.Funcion   `json:"semillas"`
	Profundidad     int                `json:"profundidad,omitempty"`
	Funciones       []indice.Alcance   `json:"funciones"` // directos primero; posible=true después
	PruebasDirectas int                `json:"pruebas_directas"`
	PruebasPosibles int                `json:"pruebas_posibles"`
	Subgrafo        indice.Subgrafo    `json:"subgrafo"`
	SinResolver     indice.SinResolver `json:"sin_resolver"`
	// Parcial: el índice tuvo errores (tipos, paquetes, sintaxis); una respuesta vacía no prueba nada.
	Parcial  bool           `json:"parcial"`
	Limite   string         `json:"limite"`
	Indice   indice.Resumen `json:"indice"`
	Segundos float64        `json:"segundos"`
}

func ordenCodigo(args []string, out io.Writer) error {
	if len(args) < 2 || args[0] != "quien-llama" && args[0] != "pruebas" {
		return errUsoCodigo{}
	}
	cmd, nombre := args[0], ""
	prof, enJSON, conPruebas, dir := 3, false, false, ""
	for i := 1; i < len(args); i++ {
		switch a := args[i]; {
		case a == "--json":
			enJSON = true
		case a == "--con-pruebas" && cmd == "quien-llama":
			conPruebas = true
		case (a == "--prof" && cmd == "quien-llama" || a == "--dir") && i+1 < len(args):
			i++
			if a == "--dir" {
				dir = args[i]
				continue
			}
			n, err := strconv.Atoi(args[i])
			if err != nil || n < 0 {
				return errUsoCodigo{}
			}
			prof = n
		case !strings.HasPrefix(a, "-") && nombre == "":
			nombre = a
		default:
			return errUsoCodigo{}
		}
	}
	if nombre == "" {
		return errUsoCodigo{}
	}
	if dir == "" {
		var err error
		if dir, err = raizModulo("."); err != nil {
			return err
		}
	}
	if quien := comoWorker(); quien != "" {
		if err := dentroDelCheckout(dir); err != nil {
			return fmt.Errorf("%s: %w", quien, err)
		}
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
	defer cancel()
	inicio := time.Now()
	x, err := indice.Indexar(ctx, dir)
	if err != nil {
		return err
	}
	ids := x.Buscar(nombre)
	switch {
	case len(ids) == 0:
		return fmt.Errorf("ninguna función se llama %q en %s", nombre, x.Modulo)
	case len(ids) > 1:
		var cortos []string
		for _, id := range ids {
			f, _ := x.Funcion(id)
			cortos = append(cortos, f.Corto()+" ("+id+")")
		}
		return fmt.Errorf("%q es ambiguo, precisa una de: %s", nombre, strings.Join(cortos, " · "))
	}
	r := RespuestaCodigo{Pregunta: cmd + " " + nombre, Limite: limiteCodigo, Indice: x.Resumen()}
	r.Parcial = r.Indice.Parcial
	for _, id := range ids {
		f, _ := x.Funcion(id)
		r.Semillas = append(r.Semillas, f)
	}
	pruebas := x.PruebasQueCubren(ids)
	for _, a := range pruebas {
		if a.Posible {
			r.PruebasPosibles++
		} else {
			r.PruebasDirectas++
		}
	}
	if cmd == "pruebas" {
		r.Funciones = pruebas
	} else {
		r.Profundidad = prof
		for _, a := range x.Llamadores(ids, prof) {
			// sin --con-pruebas se omite todo el código de prueba: Test*, ayudantes y sus literales
			if conPruebas || !a.Prueba && !strings.HasSuffix(a.Archivo, "_test.go") {
				r.Funciones = append(r.Funciones, a)
			}
		}
	}
	nodos := append([]string{}, ids...)
	for _, a := range r.Funciones {
		nodos = append(nodos, a.ID)
	}
	r.SinResolver = x.Ocultos(nodos)
	if cmd == "quien-llama" {
		r.Subgrafo = x.Subgrafo(nodos)
	}
	r.Segundos = time.Since(inicio).Seconds()
	if enJSON {
		enc := json.NewEncoder(out)
		enc.SetEscapeHTML(false)
		enc.SetIndent("", "  ")
		return enc.Encode(r)
	}
	escribirCodigo(out, r)
	return nil
}

func escribirCodigo(out io.Writer, r RespuestaCodigo) {
	esPruebas := strings.HasPrefix(r.Pregunta, "pruebas")
	que := "quién llama a"
	if esPruebas {
		que = "qué pruebas alcanzan"
	}
	for _, s := range r.Semillas {
		fmt.Fprintf(out, "%s %s · %s:%d\n", que, s.Corto(), s.Archivo, s.Linea)
	}
	if r.Profundidad > 0 {
		fmt.Fprintf(out, "hasta %d saltos\n", r.Profundidad)
	}
	cortos := map[string]string{}
	for _, s := range r.Semillas {
		cortos[s.ID] = s.Corto()
	}
	for _, a := range r.Funciones {
		cortos[a.ID] = a.Corto()
	}
	linea := func(a indice.Alcance) {
		via, ok := cortos[a.Via]
		if !ok { // un intermedio que no se lista (en `pruebas`): su nombre corto sale del id
			via = a.Via[strings.LastIndex(a.Via, "/")+1:]
		}
		if a.Tipo == indice.Referencia {
			via += ", la guarda como valor"
		}
		fmt.Fprintf(out, "  %d  %-40s %s:%d   (→ %s)\n", a.Distancia, a.Corto(), a.Archivo, a.Linea, via)
	}
	var directos, posibles []indice.Alcance
	for _, a := range r.Funciones {
		if a.Posible {
			posibles = append(posibles, a)
		} else {
			directos = append(directos, a)
		}
	}
	fmt.Fprintf(out, "directos: %d\n", len(directos))
	if len(directos) == 0 {
		if r.Parcial {
			fmt.Fprintln(out, "  (nadie por llamadas directas · PARCIAL: el índice tiene errores, esto no prueba que no haya)")
		} else {
			fmt.Fprintln(out, "  (nadie por llamadas directas)")
		}
	}
	for _, a := range directos {
		linea(a)
	}
	if len(posibles) > 0 {
		fmt.Fprintf(out, "posibles, solo a través de una función guardada como valor o un literal no invocado: %d\n", len(posibles))
		for _, a := range posibles {
			linea(a)
		}
	}
	if !esPruebas {
		orden := identidad.Comando() + " codigo pruebas " + strings.TrimPrefix(r.Pregunta, "quien-llama ")
		fmt.Fprintf(out, "pruebas que llegan: %d directas · %d posibles → %s\n", r.PruebasDirectas, r.PruebasPosibles, orden)
	}
	fmt.Fprintf(out, "sin resolver: %d (%d llamadas por interfaz que podrían llegar aquí · %d sitios que la guardan como valor · %d reflexión en el módulo)\n",
		r.SinResolver.Total(), r.SinResolver.Interfaz, r.SinResolver.Valor, r.SinResolver.Reflexion)
	fmt.Fprintf(out, "límite: %s\n", r.Limite)
	fmt.Fprintf(out, "índice: %d funciones, %d llamadas, %d sin resolver en el módulo, %d errores, %.1f s\n",
		r.Indice.Funciones, r.Indice.Llamadas, r.Indice.SinResolver.Total(), r.Indice.Errores, r.Segundos)
	if r.Parcial {
		fmt.Fprintf(out, "PARCIAL: %d errores al indexar (%d de tipos). Primeros:\n", r.Indice.Errores, r.Indice.ErroresTipos)
		for _, a := range r.Indice.Avisos {
			fmt.Fprintf(out, "  - %s\n", a)
		}
	}
}

// dentroDelCheckout exige que dir, con los enlaces resueltos, esté dentro del checkout desde el
// que se trabaja (la carpeta con .git más cercana hacia arriba, también resuelta). Así un worker
// no indexa otro repositorio ni sale de su clon.
func dentroDelCheckout(dir string) error {
	wd, err := os.Getwd()
	if err != nil {
		return err
	}
	raiz := ""
	for d := wd; ; d = filepath.Dir(d) {
		if _, err := os.Lstat(filepath.Join(d, ".git")); err == nil {
			raiz = d
			break
		}
		if filepath.Dir(d) == d {
			return errors.New("sin checkout autorizado: no hay .git aquí ni más arriba")
		}
	}
	raiz, err = filepath.EvalSymlinks(raiz)
	if err != nil {
		return err
	}
	abs, err := filepath.Abs(dir)
	if err != nil {
		return err
	}
	real, err := filepath.EvalSymlinks(abs)
	if err != nil {
		return err
	}
	if rel, err := filepath.Rel(raiz, real); err != nil || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
		return fmt.Errorf("%s queda fuera del checkout %s", real, raiz)
	}
	return nil
}

// raizModulo busca go.mod hacia arriba desde dir; si no lo hay, prueba dir/harness.
func raizModulo(dir string) (string, error) {
	abs, err := filepath.Abs(dir)
	if err != nil {
		return "", err
	}
	for d := abs; ; d = filepath.Dir(d) {
		if _, err := os.Stat(filepath.Join(d, "go.mod")); err == nil {
			return d, nil
		}
		if filepath.Dir(d) == d {
			break
		}
	}
	if _, err := os.Stat(filepath.Join(abs, "harness", "go.mod")); err == nil {
		return filepath.Join(abs, "harness"), nil
	}
	return "", errors.New("no encuentro go.mod aquí ni más arriba; usa --dir MODULO")
}
