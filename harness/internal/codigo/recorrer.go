package codigo

import (
	"go/ast"
	"go/token"
	"go/types"
	"sort"
	"strings"
	"unicode"
	"unicode/utf8"
)

// llamadaInterfaz es una llamada a un método de interfaz: no se sabe qué tipo la atiende.
type llamadaInterfaz struct {
	de, metodo string
	iface      *types.Interface
	archivo    string
	linea      int
}

// idFuncion da un nombre estable a una función o método, igual en el paquete y en su variante
// de pruebas: ruta.Func o ruta.Tipo.Metodo.
func idFuncion(f *types.Func) (id, nombre string) {
	f = f.Origin()
	nombre = f.Name()
	if r := f.Signature().Recv(); r != nil {
		t := r.Type()
		if p, ok := t.(*types.Pointer); ok {
			t = p.Elem()
		}
		if n, ok := types.Unalias(t).(*types.Named); ok {
			nombre = n.Obj().Name() + "." + nombre
		}
	}
	ruta := ""
	if f.Pkg() != nil {
		ruta = f.Pkg().Path()
	}
	return ruta + "." + nombre, nombre
}

func esInterfaz(f *types.Func) bool {
	r := f.Signature().Recv()
	return r != nil && types.IsInterface(r.Type())
}

// esPrueba: func TestXxx(t *testing.T) en un _test.go.
func esPrueba(d *ast.FuncDecl, archivo string) bool {
	if d.Recv != nil || !strings.HasSuffix(archivo, "_test.go") {
		return false
	}
	resto, ok := strings.CutPrefix(d.Name.Name, "Test")
	if !ok || d.Name.Name == "TestMain" {
		return false
	}
	r, _ := utf8.DecodeRuneInString(resto)
	return resto == "" || !unicode.IsLower(r)
}

// recorrer añade al índice las funciones declaradas en fs y sus llamadas directas.
func (c *cargador) recorrer(fs []*ast.File, info *types.Info, ruta string) {
	for _, f := range fs {
		for _, d := range f.Decls {
			switch d := d.(type) {
			case *ast.FuncDecl:
				obj, _ := info.Defs[d.Name].(*types.Func)
				if obj == nil {
					continue
				}
				id, nombre := idFuncion(obj)
				archivo, linea := c.relativo(d.Pos())
				c.idx.agregarFuncion(Funcion{ID: id, Paquete: ruta, Nombre: nombre, Archivo: archivo, Linea: linea,
					Prueba: esPrueba(d, archivo)})
				if d.Body != nil {
					c.cuerpo(id, d.Body, info)
				}
			case *ast.GenDecl:
				// Las variables de paquete también llaman o guardan funciones (tablas de comandos).
				if d.Tok != token.VAR {
					continue
				}
				id := ruta + ".init"
				archivo, linea := c.relativo(d.Pos())
				c.idx.agregarFuncion(Funcion{ID: id, Paquete: ruta, Nombre: "init", Archivo: archivo, Linea: linea})
				c.cuerpo(id, d, info)
			}
		}
	}
}

// llamado devuelve el identificador que nombra lo llamado en call.Fun, si lo hay.
func llamado(e ast.Expr) *ast.Ident {
	for {
		switch x := e.(type) {
		case *ast.ParenExpr:
			e = x.X
		case *ast.IndexExpr:
			e = x.X
		case *ast.IndexListExpr:
			e = x.X
		case *ast.Ident:
			return x
		case *ast.SelectorExpr:
			return x.Sel
		default:
			return nil
		}
	}
}

func (c *cargador) cuerpo(de string, n ast.Node, info *types.Info) {
	// Cierres locales (x := func(){...}): su cuerpo ya está dentro de esta función.
	cierres := map[types.Object]bool{}
	ast.Inspect(n, func(n ast.Node) bool {
		if a, ok := n.(*ast.AssignStmt); ok && len(a.Lhs) == len(a.Rhs) {
			for i, l := range a.Lhs {
				if _, lit := a.Rhs[i].(*ast.FuncLit); lit {
					if id, ok := l.(*ast.Ident); ok {
						if o := info.Defs[id]; o != nil {
							cierres[o] = true
						} else if o := info.Uses[id]; o != nil {
							cierres[o] = true
						}
					}
				}
			}
		}
		return true
	})
	llamados := map[*ast.Ident]bool{}
	ast.Inspect(n, func(n ast.Node) bool {
		call, ok := n.(*ast.CallExpr)
		if !ok {
			return true
		}
		if tv, ok := info.Types[call.Fun]; ok && tv.IsType() {
			return true // conversión
		}
		archivo, linea := c.relativo(call.Lparen)
		id := llamado(call.Fun)
		if id == nil {
			if _, lit := ast.Unparen(call.Fun).(*ast.FuncLit); !lit {
				c.idx.anotarSinResolver(de, "valor")
			}
			return true
		}
		llamados[id] = true
		switch o := info.Uses[id].(type) {
		case *types.Builtin, *types.TypeName:
		case *types.Func:
			if o.Pkg() != nil && o.Pkg().Path() == "reflect" && (o.Name() == "Call" || o.Name() == "CallSlice" || o.Name() == "MethodByName") {
				c.idx.anotarSinResolver(de, "reflexion")
				return true
			}
			if esInterfaz(o) {
				c.idx.anotarSinResolver(de, "interfaz")
				if it, ok := o.Signature().Recv().Type().Underlying().(*types.Interface); ok {
					c.interfaces = append(c.interfaces, llamadaInterfaz{de: de, metodo: o.Name(), iface: it, archivo: archivo, linea: linea})
				}
				return true
			}
			if c.propio(o) {
				a, _ := idFuncion(o)
				c.idx.agregarArista(Arista{De: de, A: a, Tipo: Llamada, Archivo: archivo, Linea: linea})
			}
		case *types.Var:
			if !cierres[o] {
				c.idx.anotarSinResolver(de, "valor")
			}
		default:
			c.idx.anotarSinResolver(de, "valor")
		}
		return true
	})
	// Una función nombrada sin llamarla se guarda como valor: se anota como referencia.
	ast.Inspect(n, func(n ast.Node) bool {
		id, ok := n.(*ast.Ident)
		if !ok || llamados[id] {
			return true
		}
		if o, ok := info.Uses[id].(*types.Func); ok && !esInterfaz(o) && c.propio(o) {
			archivo, linea := c.relativo(id.Pos())
			a, _ := idFuncion(o)
			c.idx.agregarArista(Arista{De: de, A: a, Tipo: Referencia, Archivo: archivo, Linea: linea})
		}
		return true
	})
}

func (c *cargador) propio(f *types.Func) bool {
	if f.Pkg() == nil {
		return false
	}
	p := f.Pkg().Path()
	return p == c.mod || strings.HasPrefix(p, c.mod+"/")
}

// posiblesPorInterfaz anota, sin seguirlas, las llamadas por interfaz que algún tipo del módulo
// podría atender: así la salida dice cuántas llamadas ocultas pueden llegar a cada método.
func (c *cargador) posiblesPorInterfaz() {
	// Tipos concretos del módulo por nombre de método, para no comprobarlos todos en cada llamada.
	porMetodo := map[string][]*types.Named{}
	rutas := make([]string, 0, len(c.base))
	for r := range c.base {
		rutas = append(rutas, r)
	}
	sort.Strings(rutas)
	for _, r := range rutas {
		s := c.base[r].Scope()
		for _, n := range s.Names() {
			tn, ok := s.Lookup(n).(*types.TypeName)
			if !ok || tn.IsAlias() {
				continue
			}
			nt, ok := tn.Type().(*types.Named)
			if !ok || types.IsInterface(nt) {
				continue
			}
			ms := types.NewMethodSet(types.NewPointer(nt))
			for i := range ms.Len() {
				m := ms.At(i).Obj().Name()
				porMetodo[m] = append(porMetodo[m], nt)
			}
		}
	}
	for _, l := range c.interfaces {
		for _, t := range porMetodo[l.metodo] {
			var concreto types.Type = t
			if !types.Implements(concreto, l.iface) {
				concreto = types.NewPointer(t)
				if !types.Implements(concreto, l.iface) {
					continue
				}
			}
			obj, _, _ := types.LookupFieldOrMethod(concreto, false, t.Obj().Pkg(), l.metodo)
			if f, ok := obj.(*types.Func); ok && c.propio(f) {
				a, _ := idFuncion(f)
				c.idx.agregarArista(Arista{De: l.de, A: a, Tipo: PorInterfaz, Archivo: l.archivo, Linea: l.linea})
			}
		}
	}
}
