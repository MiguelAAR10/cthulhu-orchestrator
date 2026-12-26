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

const usoCodigo = `  orq2 codigo quien-llama FUNC [--prof N] [--con-pruebas] [--json] [--dir MODULO]   quién llega a FUNC por llamadas directas
  orq2 codigo pruebas FUNC [--json] [--dir MODULO]   qué pruebas Test* alcanzan FUNC. Solo lee el código
`

// limiteCodigo es lo que el índice no ve; toda respuesta lo repite.
const limiteCodigo = "no se siguen llamadas por interfaz, funciones guardadas como valor ni reflexión"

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
	Pregunta    string             `json:"pregunta"`
	Semillas    []indice.Funcion   `json:"semillas"`
	Profundidad int                `json:"profundidad,omitempty"`
	Funciones   []indice.Alcance   `json:"funciones"`
	Pruebas     int                `json:"pruebas"`
	Subgrafo    indice.Subgrafo    `json:"subgrafo"`
	SinResolver indice.SinResolver `json:"sin_resolver"`
	Limite      string             `json:"limite"`
	Indice      indice.Resumen     `json:"indice"`
	Segundos    float64            `json:"segundos"`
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
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
	defer cancel()
	inicio := time.Now()
	x, err := indice.Indexar(ctx, dir)
	if err != nil {
		return err
	}
	ids := x.Buscar(nombre)
	if len(ids) == 0 {
		return fmt.Errorf("ninguna función se llama %q en %s", nombre, x.Modulo)
	}
	r := RespuestaCodigo{Pregunta: cmd + " " + nombre, Limite: limiteCodigo, Indice: x.Resumen()}
	for _, id := range ids {
		f, _ := x.Funcion(id)
		r.Semillas = append(r.Semillas, f)
	}
	pruebas := x.PruebasQueCubren(ids)
	r.Pruebas = len(pruebas)
	if cmd == "pruebas" {
		r.Funciones = pruebas
	} else {
		r.Profundidad = prof
		for _, a := range x.Llamadores(ids, prof) {
			if conPruebas || !a.Prueba {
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
	que := "quién llama a"
	if strings.HasPrefix(r.Pregunta, "pruebas") {
		que = "qué pruebas alcanzan"
	}
	for _, s := range r.Semillas {
		fmt.Fprintf(out, "%s %s · %s:%d\n", que, s.Corto(), s.Archivo, s.Linea)
	}
	if r.Profundidad > 0 {
		fmt.Fprintf(out, "hasta %d saltos\n", r.Profundidad)
	}
	if len(r.Funciones) == 0 {
		fmt.Fprintln(out, "  (nadie, por llamadas directas)")
	}
	cortos := map[string]string{}
	for _, s := range r.Semillas {
		cortos[s.ID] = s.Corto()
	}
	for _, a := range r.Funciones {
		cortos[a.ID] = a.Corto()
	}
	for _, a := range r.Funciones {
		via, ok := cortos[a.Via]
		if !ok { // un intermedio que no se lista (en `pruebas`): su nombre corto sale del id
			via = a.Via[strings.LastIndex(a.Via, "/")+1:]
		}
		if a.Tipo == indice.Referencia {
			via += ", la guarda como valor"
		}
		fmt.Fprintf(out, "  %d  %-40s %s:%d   (→ %s)\n", a.Distancia, a.Corto(), a.Archivo, a.Linea, via)
	}
	if !strings.HasPrefix(r.Pregunta, "pruebas") {
		orden := identidad.Comando() + " codigo pruebas " + strings.TrimPrefix(r.Pregunta, "quien-llama ")
		fmt.Fprintf(out, "pruebas que llegan: %d → %s\n", r.Pruebas, orden)
	}
	fmt.Fprintf(out, "sin resolver: %d (%d por interfaz que podrían llegar aquí · %d sitios que la guardan como valor · %d reflexión en el módulo)\n",
		r.SinResolver.Total(), r.SinResolver.Interfaz, r.SinResolver.Valor, r.SinResolver.Reflexion)
	fmt.Fprintf(out, "límite: %s\n", r.Limite)
	fmt.Fprintf(out, "índice: %d funciones, %d llamadas, %d sin resolver en el módulo, %.1f s\n",
		r.Indice.Funciones, r.Indice.Llamadas, r.Indice.SinResolver.Total(), r.Segundos)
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
