package arquitectura

import (
	"go/ast"
	"go/parser"
	"go/token"
	"path"
	"regexp"
	"slices"
	"strconv"
	"strings"
)

func moduloGo(texto string) string {
	for _, l := range strings.Split(texto, "\n") {
		if c := strings.Fields(l); len(c) >= 2 && c[0] == "module" {
			return strings.Trim(c[1], `"`)
		}
	}
	return ""
}

func leerGo(a archivo) (hallado, error) {
	var h hallado
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, a.ruta, a.texto, parser.ParseComments|parser.SkipObjectResolution)
	if err != nil {
		return h, err
	}
	h.proposito = limpio(f.Doc.Text())
	for _, i := range f.Imports {
		if v, err := strconv.Unquote(i.Path.Value); err == nil {
			h.imports = append(h.imports, v)
		}
	}
	if ast.IsGenerated(f) {
		return h, nil
	}
	for _, d := range f.Decls {
		fd, ok := d.(*ast.FuncDecl)
		if !ok {
			continue
		}
		esMain := f.Name.Name == "main" && fd.Name.Name == "main" && fd.Recv == nil
		h.entrada = h.entrada || esMain
		nombre, publica := fd.Name.Name, fd.Name.IsExported()
		if fd.Recv != nil && len(fd.Recv.List) > 0 {
			tipo := fd.Recv.List[0].Type
			for seguir := true; seguir; {
				switch t := tipo.(type) {
				case *ast.StarExpr:
					tipo = t.X
				case *ast.IndexExpr:
					tipo = t.X
				case *ast.IndexListExpr:
					tipo = t.X
				default:
					seguir = false
				}
			}
			if id, ok := tipo.(*ast.Ident); ok {
				nombre, publica = id.Name+"."+nombre, publica && id.IsExported()
			}
		}
		if !publica && !esMain {
			continue
		}
		// Primero la entrada, luego lo que hace más.
		peso := fset.Position(fd.End()).Line - fset.Position(fd.Pos()).Line
		if esMain {
			peso += 1 << 20
		}
		h.funciones = append(h.funciones, funcion{Funcion{Nombre: nombre, Ruta: a.ruta, Linea: fset.PositionFor(fd.Name.Pos(), false).Line, Doc: limpio(fd.Doc.Text())}, peso})
	}
	return h, nil
}

var (
	pyDef    = regexp.MustCompile(`^(?:async\s+)?(?:def|class)\s+([A-Za-z]\w*)`)
	pyImport = regexp.MustCompile(`^\s*import\s+(.+)`)
	pyFrom   = regexp.MustCompile(`^\s*from\s+(\.*[\w.]*)\s+import\s+(.+)`)
	pyMain   = regexp.MustCompile(`^if\s+__name__\s*==`)

	jsDef    = regexp.MustCompile(`^\s*export\s+(?:default\s+)?(?:async\s+)?(?:abstract\s+)?(?:function\s*\*?|class)\s*([A-Za-z_$][\w$]*)`)
	jsFlecha = regexp.MustCompile(`^\s*export\s+(?:const|let|var)\s+([A-Za-z_$][\w$]*)[^=]*=\s*(?:async\s*)?(?:function\b|\(|[A-Za-z_$][\w$]*\s*=>|(?:React\.)?(?:memo|forwardRef)\b)`)
	jsImport = regexp.MustCompile(`(?m)(?:^\s*(?:import|export)\b[^'";]*?|\bfrom\s*|\brequire\s*\(\s*|\bimport\s*\(\s*)['"]([^'"\n]+)['"]`)
	jsDoc    = regexp.MustCompile(`(?s)^\s*/\*\*?(.*?)\*/`)
)

func leerPython(a archivo) hallado {
	var h hallado
	lineas := strings.Split(strings.ReplaceAll(a.texto, "\r\n", "\n"), "\n")
	h.proposito = docPython(lineas, 0)
	cierre := "" // dentro de un texto de varias líneas
	for i, l := range lineas {
		if cierre != "" {
			if strings.Contains(l, cierre) {
				cierre = ""
			}
			continue
		}
		if m := pyDef.FindStringSubmatch(l); m != nil {
			fin := i
			for fin < len(lineas)-1 && fin < i+40 && !strings.HasSuffix(strings.TrimSpace(sinComentario(lineas[fin])), ":") {
				fin++
			}
			h.funciones = append(h.funciones, funcion{Funcion{Nombre: m[1], Ruta: a.ruta, Linea: i + 1, Doc: docPython(lineas, fin+1)}, largo(lineas, i)})
		} else if m := pyFrom.FindStringSubmatch(l); m != nil {
			// «from a import b» puede nombrar un módulo o algo dentro de a.
			sep := "."
			if strings.HasSuffix(m[1], ".") {
				sep = ""
			}
			for _, n := range strings.Split(strings.Trim(sinComentario(m[2]), " ()\\"), ",") {
				if c := strings.Fields(n); len(c) > 0 {
					h.imports = append(h.imports, m[1]+sep+c[0])
				}
			}
			h.imports = append(h.imports, m[1])
		} else if m := pyImport.FindStringSubmatch(l); m != nil {
			for _, n := range strings.Split(sinComentario(m[1]), ",") {
				if c := strings.Fields(n); len(c) > 0 {
					h.imports = append(h.imports, c[0])
				}
			}
		} else if pyMain.MatchString(l) {
			h.entrada = true
		}
		for _, q := range []string{`"""`, `'''`} {
			if strings.Count(l, q)%2 == 1 {
				cierre = q
				break
			}
		}
	}
	return h
}

func sinComentario(l string) string { l, _, _ = strings.Cut(l, "#"); return l }

// largo cuenta las líneas hasta la siguiente que empieza en el margen.
func largo(lineas []string, i int) int {
	n := 1
	for _, l := range lineas[i+1:] {
		if l != "" && !strings.ContainsAny(l[:1], " \t)#}]") {
			break
		}
		n++
	}
	return n
}

func docPython(lineas []string, desde int) string {
	for i := desde; i < len(lineas); i++ {
		l := strings.TrimSpace(lineas[i])
		if l == "" || strings.HasPrefix(l, "#") {
			continue
		}
		l = strings.TrimLeft(l, "rRuU")
		for _, q := range []string{`"""`, `'''`} {
			if resto, ok := strings.CutPrefix(l, q); ok {
				texto, _, _ := strings.Cut(strings.Join(append([]string{resto}, lineas[i+1:min(i+15, len(lineas))]...), "\n"), q)
				return limpio(texto)
			}
		}
		return ""
	}
	return ""
}

func leerJS(a archivo) hallado {
	var h hallado
	texto := strings.ReplaceAll(a.texto, "\r\n", "\n")
	if m := jsDoc.FindStringSubmatch(texto); m != nil {
		if d := docJS(m[1]); !strings.Contains(strings.ToLower(d), "eslint") && !strings.Contains(strings.ToLower(d), "copyright") {
			h.proposito = d
		}
	}
	for _, m := range jsImport.FindAllStringSubmatch(texto, -1) {
		h.imports = append(h.imports, m[1])
	}
	lineas := strings.Split(texto, "\n")
	for i, l := range lineas {
		m := jsDef.FindStringSubmatch(l)
		if m == nil {
			m = jsFlecha.FindStringSubmatch(l)
		}
		if m == nil || m[1] == "extends" {
			continue
		}
		doc := ""
		if i > 0 && strings.HasSuffix(strings.TrimSpace(lineas[i-1]), "*/") {
			for j := i - 1; j >= max(0, i-40); j-- {
				if k := strings.Index(lineas[j], "/*"); k >= 0 {
					doc = docJS(strings.TrimSuffix(strings.TrimSpace(strings.Join(lineas[j:i], "\n")[k+2:]), "*/"))
					break
				}
			}
		}
		h.funciones = append(h.funciones, funcion{Funcion{Nombre: m[1], Ruta: a.ruta, Linea: i + 1, Doc: doc}, largo(lineas, i)})
	}
	return h
}

func docJS(s string) string {
	var out []string
	for _, l := range strings.Split(s, "\n") {
		l = strings.TrimSpace(strings.TrimLeft(strings.TrimSpace(l), "*"))
		if strings.HasPrefix(l, "@") {
			break
		}
		out = append(out, l)
	}
	return limpio(strings.Join(out, " "))
}

// resolvedor convierte un import en la carpeta del proyecto a la que apunta. Lo externo no resuelve.
type resolvedor struct {
	archivos, carpetas map[string]bool
	modulos, paquetes  map[string]string // nombre → carpeta
}

func (r resolvedor) resolver(desde, imp string) (string, bool) {
	switch lenguaje(desde) {
	case "go":
		return r.porNombre(r.modulos, imp, func(p string) (string, bool) { return p, r.carpetas[p] })
	case "py":
		return r.python(desde, imp)
	case "js":
		if strings.HasPrefix(imp, ".") {
			return r.js(path.Join(path.Dir(desde), imp))
		}
		for _, alias := range []string{"@/", "~/"} {
			if resto, ok := strings.CutPrefix(imp, alias); ok {
				return haciaArriba(desde, func(dir string) (string, bool) {
					if d, ok := r.js(path.Join(dir, "src", resto)); ok {
						return d, true
					}
					return r.js(path.Join(dir, resto))
				})
			}
		}
		return r.porNombre(r.paquetes, imp, func(p string) (string, bool) {
			for _, q := range []string{p, path.Join(p, "src")} {
				if d, ok := r.js(q); ok {
					return d, true
				}
			}
			return "", false
		})
	}
	return "", false
}

// porNombre usa el módulo de nombre más largo que contiene al import.
func (r resolvedor) porNombre(nombres map[string]string, imp string, buscar func(string) (string, bool)) (string, bool) {
	mejor, ok := "", false
	for n := range nombres {
		if (imp == n || strings.HasPrefix(imp, n+"/")) && len(n) > len(mejor) {
			mejor, ok = n, true
		}
	}
	if !ok {
		return "", false
	}
	return buscar(path.Join(nombres[mejor], strings.TrimPrefix(imp, mejor)))
}

func haciaArriba(desde string, buscar func(string) (string, bool)) (string, bool) {
	for dir := path.Dir(desde); ; dir = path.Dir(dir) {
		if d, ok := buscar(dir); ok {
			return d, true
		}
		if dir == "." || dir == "/" {
			return "", false
		}
	}
}

func (r resolvedor) js(p string) (string, bool) {
	exts := []string{".ts", ".tsx", ".js", ".jsx", ".mjs", ".cjs", ".mts", ".cts"}
	if r.archivos[p] || slices.ContainsFunc(exts, func(e string) bool {
		// En TypeScript se importa «x.js» y el archivo es «x.ts».
		return r.archivos[p+e] || strings.HasPrefix(path.Ext(p), ".js") && r.archivos[strings.TrimSuffix(p, path.Ext(p))+e]
	}) {
		return path.Dir(p), true
	}
	if slices.ContainsFunc(exts, func(e string) bool { return r.archivos[path.Join(p, "index"+e)] }) {
		return p, true
	}
	return "", false
}

func (r resolvedor) python(desde, imp string) (string, bool) {
	modulo := func(p string) (string, bool) {
		if r.archivos[p+".py"] {
			return path.Dir(p), true
		}
		return p, r.archivos[path.Join(p, "__init__.py")]
	}
	resto := strings.TrimLeft(imp, ".")
	partes := strings.ReplaceAll(resto, ".", "/")
	if puntos := len(imp) - len(resto); puntos > 0 {
		dir := path.Dir(desde)
		for range puntos - 1 {
			dir = path.Dir(dir)
		}
		return modulo(path.Join(dir, partes))
	}
	if partes == "" {
		return "", false
	}
	return haciaArriba(desde, func(dir string) (string, bool) {
		if d, ok := modulo(path.Join(dir, partes)); ok {
			return d, true
		}
		return modulo(path.Join(dir, "src", partes))
	})
}
