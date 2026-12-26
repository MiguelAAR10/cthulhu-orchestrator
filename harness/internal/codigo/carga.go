package codigo

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"go/ast"
	"go/importer"
	"go/parser"
	"go/token"
	"go/types"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
)

// paqueteGo es lo que necesitamos de cada entrada de `go list -json`.
type paqueteGo struct {
	ImportPath   string
	Name         string
	Dir          string
	GoFiles      []string
	CgoFiles     []string
	TestGoFiles  []string
	XTestGoFiles []string
	Export       string
	Standard     bool
	ForTest      string
	Module       *struct{ Path string }
	Error        *struct{ Err string }
}

// entornoGo hace que `go list` no descargue nada ni cambie go.mod: sin red (GOPROXY=off), sin
// cambiar de toolchain, sin workspace, con go.mod de solo lectura y sin cgo (no ejecuta el
// compilador de C). -export sí compila las dependencias en la caché de Go (GOCACHE): escribe allí
// y en ningún otro sitio. Si el módulo necesita descargar algo, el índice falla y lo dice.
var entornoGo = []string{"GOWORK=off", "GOFLAGS=-mod=readonly", "GOPROXY=off", "GOTOOLCHAIN=local", "CGO_ENABLED=0"}

// Topes del índice: un módulo mayor falla con un mensaje claro en vez de agotar la máquina.
var (
	maxArchivos = 20000
	maxBytes    = int64(256 << 20)
	maxAristas  = 2_000_000
)

// rutaValida acepta solo rutas de importación corrientes: así ninguna puede leerse como opción
// de `go list` (empezar por «-») ni llevar espacios o caracteres raros.
func rutaValida(r string) bool {
	if r == "" || r[0] == '-' || r[0] == '/' || strings.Contains(r, "..") || strings.Contains(r, "//") {
		return false
	}
	for _, ch := range r {
		ok := ch >= 'a' && ch <= 'z' || ch >= 'A' && ch <= 'Z' || ch >= '0' && ch <= '9' || strings.ContainsRune("-._~/+", ch)
		if !ok {
			return false
		}
	}
	return true
}

// goList corre `go list` en dir y decodifica la secuencia de objetos JSON.
func goList(ctx context.Context, dir string, args ...string) ([]paqueteGo, error) {
	cmd := exec.CommandContext(ctx, "go", append([]string{"list", "-e"}, args...)...)
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), entornoGo...)
	var salida, errs bytes.Buffer
	cmd.Stdout, cmd.Stderr = &salida, &errs
	if err := cmd.Run(); err != nil {
		msg := strings.TrimSpace(errs.String())
		if strings.Contains(msg, "GOPROXY=off") || strings.Contains(msg, "module lookup disabled") || strings.Contains(msg, "GOTOOLCHAIN=local") {
			msg += " · el índice no descarga módulos ni toolchains: descárgalos antes con go mod download"
		}
		return nil, fmt.Errorf("go list: %v: %s", err, msg)
	}
	var out []paqueteGo
	dec := json.NewDecoder(&salida)
	for {
		var p paqueteGo
		if err := dec.Decode(&p); errors.Is(err, io.EOF) {
			return out, nil
		} else if err != nil {
			return nil, fmt.Errorf("go list: %w", err)
		}
		out = append(out, p)
	}
}

// modulo lee la ruta del módulo de dir/go.mod.
func modulo(dir string) (string, error) {
	raw, err := os.ReadFile(filepath.Join(dir, "go.mod"))
	if err != nil {
		return "", err
	}
	for _, l := range strings.Split(string(raw), "\n") {
		if m, ok := strings.CutPrefix(strings.TrimSpace(l), "module "); ok {
			return strings.Trim(strings.TrimSpace(m), `"`), nil
		}
	}
	return "", fmt.Errorf("%s/go.mod sin línea module", dir)
}

// cargador comprueba los tipos de los paquetes del módulo desde su código y los de fuera desde
// los datos de exportación que deja `go list -export`. Así solo usa la biblioteca estándar.
type cargador struct {
	raiz, mod string
	fset      *token.FileSet
	propios   map[string]paqueteGo
	externo   types.Importer
	base      map[string]*types.Package
	enCurso   map[string]bool
	archivos  map[string]*ast.File // ruta absoluta → archivo ya leído
	idx       *Indice
	ctx       context.Context
	fisica    string // raíz con los enlaces simbólicos resueltos
	bytes     int64
	literales map[string]int // literales de función numerados por dueño
	// tipos que pueden atender una llamada por interfaz: los de cada paquete comprobado (también
	// los de pruebas) y las instancias de genéricos que aparecen en el código (Caja[int])
	tipos      []*types.Named
	instancias map[string]*types.Named
	interfaces []llamadaInterfaz
}

// importador resuelve los paquetes propios con el cargador; variantes sustituye alguno (pruebas).
type importador struct {
	c         *cargador
	variantes map[string]*types.Package
}

func (im importador) Import(ruta string) (*types.Package, error) {
	if p := im.variantes[ruta]; p != nil {
		return p, nil
	}
	if _, ok := im.c.propios[ruta]; ok {
		return im.c.paqueteBase(ruta)
	}
	return im.c.externo.Import(ruta)
}

func cargar(ctx context.Context, raiz string) (*Indice, error) {
	raiz, err := filepath.Abs(raiz)
	if err != nil {
		return nil, err
	}
	fisica, err := filepath.EvalSymlinks(raiz)
	if err != nil {
		return nil, err
	}
	mod, err := modulo(raiz)
	if err != nil {
		return nil, err
	}
	campos := "-json=ImportPath,Name,Dir,GoFiles,CgoFiles,TestGoFiles,XTestGoFiles,Standard,ForTest,Module,Error"
	todos, err := goList(ctx, raiz, "-deps", "-test", campos, "--", "./...")
	if err != nil {
		return nil, err
	}
	c := &cargador{raiz: raiz, mod: mod, fset: token.NewFileSet(), propios: map[string]paqueteGo{},
		base: map[string]*types.Package{}, enCurso: map[string]bool{}, archivos: map[string]*ast.File{},
		idx: nuevoIndice(mod), ctx: ctx, fisica: fisica, literales: map[string]int{}, instancias: map[string]*types.Named{}}
	var fuera []string
	for _, p := range todos {
		if p.ForTest != "" || strings.Contains(p.ImportPath, " ") || strings.HasSuffix(p.ImportPath, ".test") {
			continue // variantes de prueba y binarios de prueba: las rehacemos aquí
		}
		if p.Error != nil {
			c.idx.anotarError(p.ImportPath + ": " + p.Error.Err)
		}
		switch {
		case !rutaValida(p.ImportPath):
			c.idx.anotarError(fmt.Sprintf("ruta de importación no válida, no se pasa a go list: %q", p.ImportPath))
		case p.Error != nil && p.Dir == "":
			// no existe o no se encuentra: nada que comprobar ni exportar
		case p.Module != nil && p.Module.Path == mod:
			c.propios[p.ImportPath] = p
		case p.ImportPath != "unsafe" && p.ImportPath != "C":
			fuera = append(fuera, p.ImportPath)
		}
	}
	exportes := map[string]string{}
	if len(fuera) > 0 {
		sort.Strings(fuera)
		ps, err := goList(ctx, raiz, append([]string{"-export", "-json=ImportPath,Export,Error", "--"}, fuera...)...)
		if err != nil {
			return nil, err
		}
		for _, p := range ps {
			if p.Error != nil {
				c.idx.anotarError(p.ImportPath + ": " + p.Error.Err)
			}
			exportes[p.ImportPath] = p.Export
		}
	}
	c.externo = importer.ForCompiler(c.fset, "gc", func(ruta string) (io.ReadCloser, error) {
		f := exportes[ruta]
		if f == "" {
			return nil, fmt.Errorf("sin datos de exportación para %s", ruta)
		}
		return os.Open(f)
	})
	rutas := make([]string, 0, len(c.propios))
	for r := range c.propios {
		rutas = append(rutas, r)
	}
	sort.Strings(rutas)
	for _, r := range rutas {
		if _, err := c.paqueteBase(r); err != nil {
			return nil, err
		}
	}
	for _, r := range rutas {
		if err := c.pruebas(r); err != nil {
			return nil, err
		}
	}
	if err := c.posiblesPorInterfaz(); err != nil {
		return nil, err
	}
	if n := c.idx.aristas; n > maxAristas {
		return nil, fmt.Errorf("el índice pasa de %d aristas (%d): demasiado grande", maxAristas, n)
	}
	c.idx.cerrar()
	return c.idx, nil
}

func (c *cargador) leer(dir string, nombres []string) ([]*ast.File, error) {
	var fs []*ast.File
	for _, n := range nombres {
		if err := c.ctx.Err(); err != nil {
			return nil, err
		}
		p := filepath.Join(dir, n)
		if f := c.archivos[p]; f != nil {
			fs = append(fs, f)
			continue
		}
		// Solo código del módulo: un enlace simbólico que sale de la raíz física no se lee.
		real, err := filepath.EvalSymlinks(p)
		if err != nil {
			return nil, err
		}
		if rel, err := filepath.Rel(c.fisica, real); err != nil || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
			return nil, fmt.Errorf("%s apunta fuera del módulo (%s): no se indexa", p, real)
		}
		st, err := os.Stat(real)
		if err != nil {
			return nil, err
		}
		c.bytes += st.Size()
		if len(c.archivos) >= maxArchivos || c.bytes > maxBytes {
			return nil, fmt.Errorf("el módulo pasa de %d archivos o %d MiB: demasiado grande para el índice", maxArchivos, maxBytes>>20)
		}
		f, err := parser.ParseFile(c.fset, p, nil, parser.SkipObjectResolution)
		if err != nil {
			c.idx.anotarError(err.Error()) // con un error de sintaxis queda un árbol parcial
			if f == nil {
				continue
			}
		}
		c.archivos[p] = f
		fs = append(fs, f)
	}
	return fs, nil
}

func nuevaInfo() *types.Info {
	return &types.Info{Types: map[ast.Expr]types.TypeAndValue{}, Defs: map[*ast.Ident]types.Object{},
		Uses: map[*ast.Ident]types.Object{}, Selections: map[*ast.SelectorExpr]*types.Selection{},
		Instances: map[*ast.Ident]types.Instance{}}
}

// comprobar pasa go/types; los errores de tipos no paran el índice, se cuentan.
func (c *cargador) comprobar(ruta string, fs []*ast.File, im importador) (*types.Package, *types.Info) {
	info := nuevaInfo()
	conf := types.Config{Importer: im, Error: func(err error) {
		c.idx.ErroresTipos++
		c.idx.anotarError(err.Error())
	}}
	pkg, _ := conf.Check(ruta, c.fset, fs, info)
	c.candidatos(pkg, info)
	return pkg, info
}

func (c *cargador) paqueteBase(ruta string) (*types.Package, error) {
	if p := c.base[ruta]; p != nil {
		return p, nil
	}
	if c.enCurso[ruta] {
		return nil, fmt.Errorf("ciclo de imports en %s", ruta)
	}
	c.enCurso[ruta] = true
	defer delete(c.enCurso, ruta)
	p := c.propios[ruta]
	fs, err := c.leer(p.Dir, append(append([]string{}, p.GoFiles...), p.CgoFiles...))
	if err != nil {
		return nil, err
	}
	pkg, info := c.comprobar(ruta, fs, importador{c: c})
	c.base[ruta] = pkg
	c.recorrer(fs, info, pkg.Path())
	return pkg, nil
}

// pruebas comprueba el paquete con sus _test.go internos y luego el paquete _test externo,
// que ve la variante con pruebas. Solo se recorren los archivos de prueba: el resto ya está.
func (c *cargador) pruebas(ruta string) error {
	p := c.propios[ruta]
	variantes := map[string]*types.Package{}
	if len(p.TestGoFiles) > 0 {
		todos := append(append(append([]string{}, p.GoFiles...), p.CgoFiles...), p.TestGoFiles...)
		fs, err := c.leer(p.Dir, todos)
		if err != nil {
			return err
		}
		pkg, info := c.comprobar(ruta, fs, importador{c: c})
		variantes[ruta] = pkg
		c.recorrer(fs[len(todos)-len(p.TestGoFiles):], info, ruta)
	}
	if len(p.XTestGoFiles) > 0 {
		fs, err := c.leer(p.Dir, p.XTestGoFiles)
		if err != nil {
			return err
		}
		_, info := c.comprobar(ruta+"_test", fs, importador{c: c, variantes: variantes})
		c.recorrer(fs, info, ruta+"_test")
	}
	return nil
}

func (c *cargador) relativo(pos token.Pos) (string, int) {
	p := c.fset.PositionFor(pos, false) // la posición real: una directiva //line no la cambia
	if r, err := filepath.Rel(c.raiz, p.Filename); err == nil {
		return filepath.ToSlash(r), p.Line
	}
	return p.Filename, p.Line
}
