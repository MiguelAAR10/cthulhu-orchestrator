package codigo

import (
	"go/ast"
	"go/token"
	"go/types"
	"sort"
	"strconv"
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

// invocaArgumentos son funciones de la biblioteca estándar que llaman en el acto a la función
// que reciben: un literal pasado a ellas se trata como invocado (subpruebas, ordenaciones).
var invocaArgumentos = map[string]bool{
	"(*testing.T).Run": true, "(*testing.B).Run": true, "(*testing.F).Fuzz": true,
	"(*sync.Once).Do": true, "(*sync.WaitGroup).Go": true,
	"sort.Slice": true, "sort.SliceStable": true, "sort.Search": true,
	"slices.SortFunc": true, "slices.SortStableFunc": true, "slices.IndexFunc": true,
	"slices.ContainsFunc": true, "slices.DeleteFunc": true, "slices.BinarySearchFunc": true,
}

// ligaduras da las variables locales asignadas una sola vez, y a un literal de función: solo
// entonces se sabe qué se ejecuta al llamarlas. Cualquier otra asignación o &v las descarta.
func ligaduras(n ast.Node, info *types.Info) map[types.Object]*ast.FuncLit {
	asignaciones := map[types.Object]int{}
	lits := map[types.Object]*ast.FuncLit{}
	objeto := func(e ast.Expr) types.Object {
		id, ok := ast.Unparen(e).(*ast.Ident)
		if !ok {
			return nil
		}
		if o := info.Defs[id]; o != nil {
			return o
		}
		return info.Uses[id]
	}
	ast.Inspect(n, func(n ast.Node) bool {
		switch x := n.(type) {
		case *ast.AssignStmt:
			for i, l := range x.Lhs {
				o := objeto(l)
				if o == nil {
					continue
				}
				asignaciones[o]++
				if len(x.Lhs) == len(x.Rhs) && x.Tok == token.DEFINE {
					if lit, ok := ast.Unparen(x.Rhs[i]).(*ast.FuncLit); ok {
						lits[o] = lit
					}
				}
			}
		case *ast.ValueSpec:
			for i, nombre := range x.Names {
				o := info.Defs[nombre]
				if o == nil {
					continue
				}
				asignaciones[o]++
				if len(x.Names) == len(x.Values) {
					if lit, ok := ast.Unparen(x.Values[i]).(*ast.FuncLit); ok {
						lits[o] = lit
					}
				}
			}
		case *ast.UnaryExpr:
			if x.Op == token.AND {
				if o := objeto(x.X); o != nil {
					asignaciones[o] += 2 // su dirección escapa: puede cambiar en cualquier sitio
				}
			}
		}
		return true
	})
	for o := range lits {
		if asignaciones[o] != 1 {
			delete(lits, o)
		}
	}
	return lits
}

// cuerpo recorre una declaración. Cada literal de función es su propio nodo (Dueño$1, Dueño$1$1):
// se enlaza como llamada solo si se invoca en el acto, por una variable ligada o por una de
// invocaArgumentos; si no, quien lo crea o lo pasa queda unido por una referencia.
func (c *cargador) cuerpo(de string, n ast.Node, info *types.Info) {
	ligadas := ligaduras(n, info)
	ligado := map[*ast.FuncLit]bool{}
	for _, lit := range ligadas {
		ligado[lit] = true
	}
	ids := map[*ast.FuncLit]string{}
	c.procesar(de, n, info, ligadas, ligado, ids, map[*ast.FuncLit]bool{})
}

func (c *cargador) idLiteral(dueño string, lit *ast.FuncLit, ids map[*ast.FuncLit]string) string {
	if id, ok := ids[lit]; ok {
		return id
	}
	c.literales[dueño]++
	id := dueño + "$" + strconv.Itoa(c.literales[dueño])
	ids[lit] = id
	return id
}

func (c *cargador) procesar(de string, raiz ast.Node, info *types.Info, ligadas map[types.Object]*ast.FuncLit,
	ligado map[*ast.FuncLit]bool, ids map[*ast.FuncLit]string, invocados map[*ast.FuncLit]bool) {
	llamados := map[*ast.Ident]bool{}
	ast.Inspect(raiz, func(n ast.Node) bool {
		if n == nil {
			return false
		}
		switch x := n.(type) {
		case *ast.FuncLit:
			id := c.idLiteral(de, x, ids)
			dueño := c.idx.funciones[de]
			archivo, linea := c.relativo(x.Pos())
			c.idx.agregarFuncion(Funcion{ID: id, Paquete: dueño.Paquete, Nombre: dueño.Nombre + strings.TrimPrefix(id, de),
				Archivo: archivo, Linea: linea})
			switch {
			case invocados[x]:
				c.idx.agregarArista(Arista{De: de, A: id, Tipo: Llamada, Archivo: archivo, Linea: linea})
			case !ligado[x]:
				c.idx.agregarArista(Arista{De: de, A: id, Tipo: Referencia, Archivo: archivo, Linea: linea})
			}
			c.procesar(id, x.Body, info, ligadas, ligado, ids, invocados)
			return false
		case *ast.CallExpr:
			c.llamada(de, x, info, ligadas, ids, invocados, llamados)
		case *ast.Ident:
			if llamados[x] {
				return true
			}
			archivo, linea := c.relativo(x.Pos())
			switch o := info.Uses[x].(type) {
			case *types.Func:
				// Una función nombrada sin llamarla se guarda como valor: se anota como referencia.
				if !esInterfaz(o) && c.propio(o) {
					a, _ := idFuncion(o)
					c.idx.agregarArista(Arista{De: de, A: a, Tipo: Referencia, Archivo: archivo, Linea: linea})
				}
			case *types.Var:
				if lit := ligadas[o]; lit != nil {
					c.idx.agregarArista(Arista{De: de, A: c.idLiteral(de, lit, ids), Tipo: Referencia, Archivo: archivo, Linea: linea})
				}
			}
		}
		return true
	})
}

func (c *cargador) llamada(de string, call *ast.CallExpr, info *types.Info, ligadas map[types.Object]*ast.FuncLit,
	ids map[*ast.FuncLit]string, invocados map[*ast.FuncLit]bool, llamados map[*ast.Ident]bool) {
	if tv, ok := info.Types[call.Fun]; ok && tv.IsType() {
		return // conversión
	}
	archivo, linea := c.relativo(call.Lparen)
	if lit, ok := ast.Unparen(call.Fun).(*ast.FuncLit); ok {
		invocados[lit] = true // func(){...}(), también con go y defer
		return
	}
	id := llamado(call.Fun)
	if id == nil {
		c.idx.anotarSinResolver(de, "valor")
		return
	}
	llamados[id] = true
	switch o := info.Uses[id].(type) {
	case *types.Builtin, *types.TypeName:
	case *types.Func:
		if invocaArgumentos[o.Origin().FullName()] {
			for _, a := range call.Args {
				if lit, ok := ast.Unparen(a).(*ast.FuncLit); ok {
					invocados[lit] = true
				}
			}
		}
		if o.Pkg() != nil && o.Pkg().Path() == "reflect" && (o.Name() == "Call" || o.Name() == "CallSlice" || o.Name() == "MethodByName") {
			c.idx.anotarSinResolver(de, "reflexion")
			return
		}
		if esInterfaz(o) {
			c.idx.anotarSinResolver(de, "interfaz")
			if it, ok := o.Signature().Recv().Type().Underlying().(*types.Interface); ok {
				c.interfaces = append(c.interfaces, llamadaInterfaz{de: de, metodo: o.Name(), iface: it, archivo: archivo, linea: linea})
			}
			return
		}
		if c.propio(o) {
			a, _ := idFuncion(o)
			c.idx.agregarArista(Arista{De: de, A: a, Tipo: Llamada, Archivo: archivo, Linea: linea})
		}
	case *types.Var:
		if lit := ligadas[o]; lit != nil {
			c.idx.agregarArista(Arista{De: de, A: c.idLiteral(de, lit, ids), Tipo: Llamada, Archivo: archivo, Linea: linea})
			return
		}
		c.idx.anotarSinResolver(de, "valor")
	default:
		c.idx.anotarSinResolver(de, "valor")
	}
}

func (c *cargador) propio(f *types.Func) bool {
	if f.Pkg() == nil {
		return false
	}
	return c.propioRuta(f.Pkg().Path())
}

func (c *cargador) propioRuta(p string) bool { return p == c.mod || strings.HasPrefix(p, c.mod+"/") }

// candidatos guarda los tipos con nombre de un paquete comprobado (base, variante de pruebas o
// paquete _test) y las instancias de genéricos del módulo que aparecen en él.
func (c *cargador) candidatos(pkg *types.Package, info *types.Info) {
	if pkg == nil {
		return
	}
	s := pkg.Scope()
	for _, n := range s.Names() {
		tn, ok := s.Lookup(n).(*types.TypeName)
		if !ok || tn.IsAlias() {
			continue
		}
		if nt, ok := tn.Type().(*types.Named); ok && !types.IsInterface(nt) && nt.TypeParams().Len() == 0 {
			c.tipos = append(c.tipos, nt)
		}
	}
	for _, inst := range info.Instances {
		nt, ok := inst.Type.(*types.Named)
		if !ok || types.IsInterface(nt) || nt.Obj().Pkg() == nil || !c.propioRuta(nt.Obj().Pkg().Path()) {
			continue
		}
		clave := types.TypeString(nt, nil)
		if _, visto := c.instancias[clave]; !visto {
			c.instancias[clave] = nt
		}
	}
}

// posiblesPorInterfaz anota, sin seguirlas, las llamadas por interfaz que algún tipo del módulo
// podría atender: así la salida dice cuántas llamadas ocultas pueden llegar a cada método.
// Límite: un genérico solo cuenta con las instancias escritas en el código.
func (c *cargador) posiblesPorInterfaz() error {
	tipos := append([]*types.Named{}, c.tipos...)
	claves := make([]string, 0, len(c.instancias))
	for k := range c.instancias {
		claves = append(claves, k)
	}
	sort.Strings(claves)
	for _, k := range claves {
		tipos = append(tipos, c.instancias[k])
	}
	// Tipos concretos por nombre de método, para no comprobarlos todos en cada llamada.
	porMetodo := map[string][]*types.Named{}
	for _, nt := range tipos {
		ms := types.NewMethodSet(types.NewPointer(nt))
		for i := range ms.Len() {
			m := ms.At(i).Obj().Name()
			porMetodo[m] = append(porMetodo[m], nt)
		}
	}
	type par struct {
		i *types.Interface
		t *types.Named
	}
	cache := map[par]types.Type{} // qué receptor implementa la interfaz, o nil
	for n, l := range c.interfaces {
		if n%1024 == 0 {
			if err := c.ctx.Err(); err != nil {
				return err
			}
		}
		for _, t := range porMetodo[l.metodo] {
			concreto, visto := cache[par{l.iface, t}]
			if !visto {
				switch {
				case types.Implements(t, l.iface):
					concreto = t
				case types.Implements(types.NewPointer(t), l.iface):
					concreto = types.NewPointer(t)
				}
				cache[par{l.iface, t}] = concreto
			}
			if concreto == nil {
				continue
			}
			obj, _, _ := types.LookupFieldOrMethod(concreto, false, t.Obj().Pkg(), l.metodo)
			if f, ok := obj.(*types.Func); ok && c.propio(f) {
				a, _ := idFuncion(f)
				c.idx.agregarArista(Arista{De: l.de, A: a, Tipo: PorInterfaz, Archivo: l.archivo, Linea: l.linea})
			}
		}
	}
	return nil
}
