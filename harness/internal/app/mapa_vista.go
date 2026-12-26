package app

import (
	"cmp"
	"context"
	"path"
	"slices"
	"strings"

	"orq/internal/arquitectura"
	"orq/internal/identidad"
	"orq/internal/mapa"
	"orq/internal/proyectos"
)

// VistaMapa une el mapa adoptado con los hechos: misiones, agentes, código y pruebas. Lo que no
// consta va vacío y se explica en Falta. Ningún porcentaje sale de una opinión.
type VistaMapa struct {
	Ejemplo     bool              `json:"datos_de_ejemplo,omitempty"`
	Adoptado    bool              `json:"adoptado"`
	Propuesta   bool              `json:"propuesta,omitempty"` // lo que se ve es una propuesta: nadie la ha adoptado
	Version     int               `json:"version,omitempty"`
	Huella      string            `json:"huella,omitempty"`
	Propuestos  []MapaPropuesto   `json:"propuestos"`
	Producto    VistaProducto     `json:"producto"`
	Componentes []VistaComponente `json:"componentes"`
	Reglas      []VistaRegla      `json:"reglas"`
	Funciones   []VistaFuncion    `json:"funciones"`
	SinFuncion  []MisionMapa      `json:"misiones_sin_funcion"` // misiones que ninguna función reclama
	// Vinculos son misiones entregadas que declaran una función del mapa y esperan al responsable.
	Vinculos []VinculoPropuesto `json:"vinculos_propuestos"`
	Falta    []string           `json:"falta"`
	C4       VistaC4            `json:"c4"`
}

type VinculoPropuesto struct {
	Mision      string `json:"mision"`
	Funcion     string `json:"funcion"`
	Procedencia string `json:"procedencia"`
	Orden       string `json:"orden"` // la que decide el responsable, en su terminal
}

type MapaPropuesto struct {
	Version int      `json:"version"`
	Huella  string   `json:"huella"`
	Resumen []string `json:"resumen"`
	Orden   string   `json:"orden"` // la que decide el responsable, en su terminal
}

type VistaProducto struct {
	Nombre    string      `json:"nombre"`
	Que       string      `json:"que"`
	ParaQuien string      `json:"para_quien"`
	Citas     []mapa.Cita `json:"citas"`
}

// Avance cuenta misiones. Porcentaje es nil si no hay ninguna o si falta saber cómo acabó alguna.
type Avance struct {
	Integradas int  `json:"integradas"`
	Total      int  `json:"total"`
	Porcentaje *int `json:"porcentaje"`
}

type VistaComponente struct {
	ID        string   `json:"id"`
	Nombre    string   `json:"nombre"`
	Proposito string   `json:"proposito"`
	Rutas     []string `json:"rutas"`
	Funciones []string `json:"funciones"`
	Reglas    []string `json:"reglas"`
	Deducido  bool     `json:"deducido"` // sale de las carpetas, nadie lo ha descrito
	Avance    Avance   `json:"avance"`
}

type VistaRegla struct {
	ID         string      `json:"id"`
	Texto      string      `json:"texto"`
	Componente string      `json:"componente"`
	Codigo     []mapa.Cita `json:"codigo"`
	Pruebas    []mapa.Cita `json:"pruebas"`
	EnDuda     bool        `json:"en_duda"` // cambió algo de lo que cita
}

type VistaFuncion struct {
	ID          string       `json:"id"`
	Nombre      string       `json:"nombre"`
	Proposito   string       `json:"proposito"`
	Componentes []string     `json:"componentes"`
	Reglas      []string     `json:"reglas"`
	Depende     []string     `json:"depende_de"`
	Estado      string       `json:"estado"`
	Avance      Avance       `json:"avance"`
	Misiones    []MisionMapa `json:"misiones"`
	Cercanas    []MisionMapa `json:"misiones_cercanas"` // tocan los mismos archivos; no cuentan en el avance
	Agentes     []string     `json:"agentes"`
	Codigo      []mapa.Cita  `json:"codigo"`
	Pruebas     []mapa.Cita  `json:"pruebas"`
	EnDuda      bool         `json:"en_duda"`
}

type MisionMapa struct {
	ID        string `json:"id"`
	Titulo    string `json:"titulo"`
	Estado    string `json:"estado"`
	Integrada bool   `json:"integrada"`
}

// Estados de una función, de más a menos urgente.
const (
	FuncionParada   = "parada"
	FuncionDecides  = "espera tu decisión"
	FuncionEnMarcha = "en marcha"
	FuncionProbada  = "con código y prueba"
	FuncionSinTest  = "con código, sin prueba citada"
	FuncionPrevista = "prevista"
)

// VistaC4 son los cuatro niveles: contexto, contenedores, componentes y código. Los dos primeros
// los declara el mapa; los otros dos salen de leer el código.
type VistaC4 struct {
	Personas     []mapa.Vecino     `json:"personas"`
	Sistemas     []mapa.Vecino     `json:"sistemas"`
	Contenedores []mapa.Contenedor `json:"contenedores"`
	Componentes  []ComponenteC4    `json:"componentes"`
	Relaciones   []RelacionC4      `json:"relaciones"`
	SinSitio     []string          `json:"modulos_sin_componente"`
	Revision     string            `json:"revision"`
	Omitido      []string          `json:"omitido"`
}

type ComponenteC4 struct {
	ID       string                 `json:"id"`
	Nombre   string                 `json:"nombre"`
	Modulos  []ModuloC4             `json:"modulos"`
	Archivos int                    `json:"archivos"`
	Lineas   int                    `json:"lineas"`
	Codigo   []arquitectura.Funcion `json:"codigo"`
}

type ModuloC4 struct {
	ID        string `json:"id"`
	Nombre    string `json:"nombre"`
	Ruta      string `json:"ruta"`
	Proposito string `json:"proposito"`
	Parte     bool   `json:"parte"` // solo algunos de sus archivos son de este componente
}

// RelacionC4 cuenta cuántas veces un módulo de De importa uno de A.
type RelacionC4 struct {
	De    string `json:"de"`
	A     string `json:"a"`
	Veces int    `json:"veces"`
}

func (m MisionStudio) integradaYa() bool { return strings.HasPrefix(m.Estado, "Integrada en ") }

func (m MisionStudio) cuentaEnMapa() bool {
	return m.Estado != "Cancelada" && m.Estado != "Descartada" && m.Estado != "Se volvió a proponer"
}

func enMapa(m MisionStudio) MisionMapa {
	if m.Ilegible {
		return MisionMapa{m.ID, m.Titulo, Desconocido, false}
	}
	return MisionMapa{m.ID, m.Titulo, m.Estado, m.integradaYa()}
}

func avanceDe(ms []MisionStudio) Avance {
	var a Avance
	sabe := true
	for _, m := range ms {
		if !m.cuentaEnMapa() {
			continue
		}
		a.Total++
		sabe = sabe && m.Estado != Desconocido && !m.Ilegible
		if m.integradaYa() {
			a.Integradas++
		}
	}
	if sabe && a.Total > 0 {
		p := a.Integradas * 100 / a.Total
		a.Porcentaje = &p
	}
	return a
}

func estadoFuncion(f VistaFuncion, ms []MisionStudio) string {
	hay := func(si func(MisionStudio) bool) bool { // de una ilegible no se deduce nada
		return slices.ContainsFunc(ms, func(m MisionStudio) bool { return !m.Ilegible && si(m) })
	}
	switch {
	case hay(func(m MisionStudio) bool { return m.Detenida && !m.Terminada }):
		return FuncionParada
	case hay(func(m MisionStudio) bool { return m.TuTurno }):
		return FuncionDecides
	case hay(func(m MisionStudio) bool { return m.Viva }):
		return FuncionEnMarcha
	case len(f.Codigo) == 0:
		return FuncionPrevista
	case len(f.Pruebas) == 0:
		return FuncionSinTest
	}
	return FuncionProbada
}

// contiene dice si una ruta es la otra o está dentro de ella.
func contiene(carpeta, ruta string) bool {
	return carpeta == "." || carpeta == ruta || strings.HasPrefix(ruta, carpeta+"/")
}

// MapaProducto solo lee. codigo es la lectura de arquitectura del mismo proyecto; falloCodigo, por
// qué no se pudo hacer. orden da el texto para adoptar una propuesta.
func (s Encargos) MapaProducto(ctx context.Context, codigo arquitectura.Mapa, falloCodigo error, orden func(huella string) string) (VistaMapa, error) {
	if EsEjemplo(s.root) {
		m, citas := mapaEjemplo()
		v, err := s.vistaMapa(mapa.Version{Numero: 1, Huella: "ejemplo", Estado: mapa.Vigente}, m, citas, codigo, falloCodigo, orden)
		v.Ejemplo = true
		return v, err
	}
	version, m, citas, err := mapa.Actual(ctx, s.root)
	if err != nil {
		return VistaMapa{}, err
	}
	return s.vistaMapa(version, m, citas, codigo, falloCodigo, orden)
}

// MapaPropuesto enseña entera la última propuesta, marcada como tal. Falso si no hay ninguna.
func (s Encargos) MapaPropuesto(ctx context.Context, codigo arquitectura.Mapa, falloCodigo error, orden func(huella string) string) (VistaMapa, bool, error) {
	version, m, citas, err := mapa.UltimaPropuesta(ctx, s.root)
	if err != nil || version.Huella == "" {
		return VistaMapa{}, false, err
	}
	v, err := s.vistaMapa(version, m, citas, codigo, falloCodigo, orden)
	return v, err == nil, err
}

func (s Encargos) vistaMapa(version mapa.Version, m mapa.Mapa, citas map[string]mapa.Cita, codigo arquitectura.Mapa, falloCodigo error, orden func(huella string) string) (VistaMapa, error) {
	v := VistaMapa{Propuestos: []MapaPropuesto{}, Vinculos: []VinculoPropuesto{}, Componentes: []VistaComponente{}, Reglas: []VistaRegla{}, Funciones: []VistaFuncion{}, SinFuncion: []MisionMapa{}, Falta: []string{}}
	versiones, err := mapa.Versiones(s.root)
	if err != nil {
		return v, err
	}
	for _, x := range versiones {
		if x.Estado == mapa.Propuesto && (x.Numero > version.Numero || x.Huella == version.Huella) { // una anterior al vigente ya quedó atrás
			v.Propuestos = append(v.Propuestos, MapaPropuesto{x.Numero, x.Huella, x.Resumen, orden(x.Huella[:12])})
		}
	}
	lista, omitidas, err := s.Studio()
	if err != nil {
		return v, err
	}
	if EsEjemplo(s.root) {
		lista = MisionesEjemplo()
	}
	misiones := map[string]MisionStudio{}
	for _, x := range lista {
		misiones[x.ID] = x
	}
	if version.Huella != "" && !EsEjemplo(s.root) { // el ejemplo no tiene misiones reales que vincular
		if m, v.Vinculos, err = s.enlazar(m); err != nil {
			return v, err
		}
	}
	buscar := func(id string) MisionStudio {
		x, ok := misiones[id]
		if !ok { // Studio recorta las más antiguas
			var err error
			if x, err = s.StudioDe(id); err != nil {
				x = MisionStudio{ID: id, Titulo: "Misión que no consta en este proyecto", Estado: Desconocido}
			}
			misiones[id] = x
		}
		return x
	}
	relee := func(cs []string) ([]mapa.Cita, bool) {
		out, duda := []mapa.Cita{}, false
		for _, c := range cs {
			out = append(out, citas[c])
			duda = duda || citas[c].Estado == mapa.CitaCambio
		}
		return out, duda
	}
	v.Adoptado, v.Version, v.Huella = version.Estado == mapa.Vigente, version.Numero, version.Huella
	v.Propuesta = version.Estado == mapa.Propuesto
	v.Producto = VistaProducto{Nombre: m.Producto.Nombre, Que: m.Producto.Que, ParaQuien: cmp.Or(m.Producto.ParaQuien, Desconocido)}
	v.Producto.Citas, _ = relee(m.Producto.Citas)
	if version.Huella == "" {
		v.Producto.Nombre, v.Producto.Que = path.Base(s.root), Desconocido
		if p, err := proyectos.De(s.root); err == nil && p != nil {
			v.Producto.Nombre, v.Producto.Que = p.Nombre, cmp.Or(p.Proposito, Desconocido)
		}
		v.Falta = append(v.Falta, "No hay un mapa adoptado: las funciones y las reglas no se conocen, y los componentes salen solo de las carpetas")
		for _, c := range codigo.Componentes {
			v.Componentes = append(v.Componentes, VistaComponente{ID: c.ID, Nombre: c.Nombre, Proposito: cmp.Or(c.Proposito, Desconocido), Rutas: []string{c.Ruta}, Funciones: []string{}, Reglas: []string{}, Deducido: true})
		}
	}
	for _, r := range m.Reglas {
		x := VistaRegla{ID: r.ID, Texto: r.Texto, Componente: r.Componente}
		var a, b bool
		x.Codigo, a = relee(r.Codigo)
		x.Pruebas, b = relee(r.Pruebas)
		x.EnDuda = a || b
		v.Reglas = append(v.Reglas, x)
	}
	reclamadas := map[string]bool{}
	for _, f := range m.Funciones {
		for _, id := range f.Misiones {
			reclamadas[id] = true
		}
	}
	for _, f := range m.Funciones {
		x := VistaFuncion{ID: f.ID, Nombre: f.Nombre, Proposito: f.Proposito, Componentes: f.Componentes, Reglas: lleno(f.Reglas), Depende: lleno(f.Depende), Misiones: []MisionMapa{}, Cercanas: []MisionMapa{}, Agentes: []string{}}
		var a, b bool
		x.Codigo, a = relee(f.Codigo)
		x.Pruebas, b = relee(f.Pruebas)
		x.EnDuda = a || b
		var suyas []MisionStudio
		for _, id := range f.Misiones {
			suyas = append(suyas, buscar(id))
		}
		for _, ms := range suyas {
			x.Misiones = append(x.Misiones, enMapa(ms))
			for _, a := range ms.Agentes {
				if quien := a.Rol + " · " + a.Modelo; a.Rol != "Cthulhu" && !slices.Contains(x.Agentes, quien) {
					x.Agentes = append(x.Agentes, quien)
				}
			}
		}
		for _, ms := range lista {
			if !reclamadas[ms.ID] && slices.ContainsFunc(ms.Toca, func(t string) bool {
				return slices.ContainsFunc(x.Codigo, func(c mapa.Cita) bool { return contiene(path.Clean(t), c.Ruta) })
			}) {
				x.Cercanas = append(x.Cercanas, enMapa(ms))
			}
		}
		x.Avance, x.Estado = avanceDe(suyas), estadoFuncion(x, suyas)
		v.Funciones = append(v.Funciones, x)
	}
	for _, c := range m.Componentes {
		x := VistaComponente{ID: c.ID, Nombre: c.Nombre, Proposito: c.Proposito, Rutas: c.Rutas, Funciones: []string{}, Reglas: []string{}}
		var suyas []MisionStudio
		visto := map[string]bool{}
		for _, f := range m.Funciones {
			if !slices.Contains(f.Componentes, c.ID) {
				continue
			}
			x.Funciones = append(x.Funciones, f.ID)
			for _, id := range f.Misiones {
				if !visto[id] { // una misión de dos funciones cuenta una vez
					visto[id], suyas = true, append(suyas, buscar(id))
				}
			}
		}
		for _, r := range m.Reglas {
			if r.Componente == c.ID {
				x.Reglas = append(x.Reglas, r.ID)
			}
		}
		x.Avance = avanceDe(suyas)
		v.Componentes = append(v.Componentes, x)
	}
	for _, ms := range lista {
		if !reclamadas[ms.ID] {
			v.SinFuncion = append(v.SinFuncion, enMapa(ms))
		}
	}
	if omitidas > 0 {
		v.Falta = append(v.Falta, "Las misiones cerradas más antiguas no se cotejaron con las funciones")
	}
	v.C4 = verC4(m, codigo)
	if falloCodigo != nil {
		v.Falta = append(v.Falta, "No se pudo leer el código: "+falloCodigo.Error())
	}
	if len(m.Personas)+len(m.Sistemas) == 0 {
		v.Falta = append(v.Falta, "Contexto: el mapa no dice quién lo usa ni con qué sistemas habla")
	}
	if len(m.Contenedores) == 0 {
		v.Falta = append(v.Falta, "Contenedores: el mapa no dice qué se ejecuta por separado")
	}
	return v, nil
}

func lleno(s []string) []string {
	if s == nil {
		return []string{}
	}
	return s
}

// verC4 reparte lo leído del código entre los componentes del mapa. Gana la ruta más concreta.
func verC4(m mapa.Mapa, codigo arquitectura.Mapa) VistaC4 {
	v := VistaC4{Personas: m.Personas, Sistemas: m.Sistemas, Contenedores: m.Contenedores, Componentes: []ComponenteC4{}, Relaciones: []RelacionC4{}, SinSitio: []string{}, Revision: codigo.Revision, Omitido: lleno(codigo.Omitido)}
	if v.Personas == nil {
		v.Personas = []mapa.Vecino{}
	}
	if v.Sistemas == nil {
		v.Sistemas = []mapa.Vecino{}
	}
	if v.Contenedores == nil {
		v.Contenedores = []mapa.Contenedor{}
	}
	if len(m.Componentes) == 0 { // sin mapa, cada módulo es su propio componente
		for _, c := range codigo.Componentes {
			m.Componentes = append(m.Componentes, mapa.Componente{ID: c.ID, Nombre: c.Nombre, Rutas: []string{c.Ruta}})
		}
	}
	donde := func(ruta string) int {
		mejor, largo := -1, -1
		for i, c := range m.Componentes {
			for _, r := range c.Rutas {
				n := len(r)
				if r == "." {
					n = 0
				}
				if contiene(r, ruta) && n > largo {
					mejor, largo = i, n
				}
			}
		}
		return mejor
	}
	for _, c := range m.Componentes {
		v.Componentes = append(v.Componentes, ComponenteC4{ID: c.ID, Nombre: c.Nombre, Modulos: []ModuloC4{}, Codigo: []arquitectura.Funcion{}})
	}
	suyo := map[string]int{}
	for _, c := range codigo.Componentes {
		i := donde(c.Ruta)
		suyo[c.ID] = i
		if i >= 0 {
			x := &v.Componentes[i]
			x.Modulos = append(x.Modulos, ModuloC4{c.ID, c.Nombre, c.Ruta, c.Proposito, false})
			x.Archivos, x.Lineas = x.Archivos+c.Archivos, x.Lineas+c.Lineas
		}
		repartido := false
		for j, k := range m.Componentes { // archivos sueltos de este módulo que son de otro componente
			if j != i && slices.ContainsFunc(k.Rutas, func(r string) bool { return r != c.Ruta && path.Dir(r) == c.Ruta && path.Ext(r) != "" }) {
				v.Componentes[j].Modulos = append(v.Componentes[j].Modulos, ModuloC4{c.ID, c.Nombre, c.Ruta, c.Proposito, true})
				repartido = true
			}
		}
		if i < 0 && !repartido {
			v.SinSitio = append(v.SinSitio, c.Ruta)
		}
		for _, f := range c.Funciones {
			if j := donde(f.Ruta); j >= 0 {
				v.Componentes[j].Codigo = append(v.Componentes[j].Codigo, f)
			}
		}
	}
	veces := map[[2]int]int{}
	for _, r := range codigo.Relaciones {
		a, okA := suyo[r.De]
		b, okB := suyo[r.A]
		if okA && okB && a >= 0 && b >= 0 && a != b {
			veces[[2]int{a, b}]++
		}
	}
	for a := range m.Componentes {
		for b := range m.Componentes {
			if n := veces[[2]int{a, b}]; n > 0 {
				v.Relaciones = append(v.Relaciones, RelacionC4{m.Componentes[a].ID, m.Componentes[b].ID, n})
			}
		}
	}
	return v
}

// enlazar suma al mapa los vínculos misión–función adoptados y propone los que declaran las tarjetas
// de misiones entregadas. Los propuestos no cuentan hasta que el responsable los adopta.
func (s Encargos) enlazar(m mapa.Mapa) (mapa.Mapa, []VinculoPropuesto, error) {
	vigentes, err := mapa.Vinculos(s.root)
	if err != nil {
		return m, nil, err
	}
	estados, err := s.Listar()
	if err != nil {
		return m, nil, err
	}
	var declaradas []mapa.Declarada
	for _, e := range estados {
		if e.Resultado == "entregado" && e.Propuesta.Funcion != "" {
			declaradas = append(declaradas, mapa.Declarada{Mision: e.ID, Funcion: e.Propuesta.Funcion})
		}
	}
	m, propuestos := mapa.Enlazar(m, declaradas, vigentes)
	out := []VinculoPropuesto{}
	for _, p := range propuestos {
		out = append(out, VinculoPropuesto{p.Mision, p.Funcion, p.Procedencia, identidad.Comando() + " mapa vincular " + p.Mision + " " + p.Funcion})
	}
	return m, out, nil
}
