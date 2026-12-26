package app

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"os"
	"path"
	"reflect"
	"slices"
	"strconv"
	"strings"
	"time"

	"orq/internal/arquitectura"
	"orq/internal/gitx"
	"orq/internal/identidad"
)

// FichaTicket es una misión contada en seis vistas. Todo sale de la tarjeta, el diario y Git: lo
// que nadie registró va en Desconocido y nunca se rellena.
type FichaTicket struct {
	ID           string            `json:"id"`
	Titulo       string            `json:"titulo"`
	Estado       string            `json:"estado"`
	TeToca       bool              `json:"te_toca"`
	Rotulo       string            `json:"rotulo,omitempty"` // «Datos de ejemplo» cuando lo son
	Negocio      FichaNegocio      `json:"negocio"`
	Arquitectura FichaArquitectura `json:"arquitectura"`
	Ejecucion    FichaEjecucion    `json:"ejecucion"`
	Entrega      FichaEntrega      `json:"entrega"`
	Validar      FichaValidar      `json:"validar"`
	Historia     FichaHistoria     `json:"historia"`
	Desconocido  []string          `json:"desconocido"`
}

type FichaNegocio struct {
	ParaQue    string         `json:"para_que"`
	Que        string         `json:"que"`
	Hoy        string         `json:"hoy,omitempty"`
	Criterios  []string       `json:"termina_cuando"`
	Reglas     []string       `json:"reglas"`
	Prioridad  string         `json:"prioridad"`
	Fuente     *FuenteTarjeta `json:"fuente,omitempty"`
	Necesidad  string         `json:"necesidad,omitempty"` // la del plan al que pertenece
	Plan       string         `json:"plan,omitempty"`
	Orden      int            `json:"orden,omitempty"`
	Total      int            `json:"total,omitempty"`
	Despues    []Previa       `json:"despues_de,omitempty"`
	Aprobacion *Aprobacion    `json:"aprobacion,omitempty"`
}

type FichaArquitectura struct {
	Base        string            `json:"base,omitempty"`
	Revision    string            `json:"revision_leida,omitempty"` // el commit del que salen los componentes
	Toca        []string          `json:"toca"`
	NoToca      []string          `json:"no_toca"`
	Citas       []string          `json:"citas"`
	Componentes []FichaComponente `json:"componentes"`
	Relaciones  []FichaRelacion   `json:"relaciones"`
	Nuevas      []string          `json:"sin_componente"` // rutas del alcance o del cambio que no están en la revisión leída
}

type FichaComponente struct {
	ID        string   `json:"id"`
	Nombre    string   `json:"nombre"`
	Capa      string   `json:"capa"`
	Proposito string   `json:"proposito,omitempty"`
	Ruta      string   `json:"ruta"`
	Papel     string   `json:"papel"` // cambia, permitido o vecino
	Archivos  []string `json:"archivos"`
}

type FichaRelacion struct {
	De string `json:"de"`
	A  string `json:"a"`
}

type FichaEjecucion struct {
	Pasos          []FichaPaso   `json:"pasos"`
	Agentes        []FichaAgente `json:"agentes"`
	Etapas         []FichaEtapa  `json:"etapas"`
	Elecciones     []Decision    `json:"elecciones"` // pasos que eligió el orquestador y por qué
	Skills         []string      `json:"skills"`
	Consumo        []string      `json:"consumo"`
	Construcciones int           `json:"construcciones"`
	Fallos         int           `json:"fallos"`
	TrabajoS       int64         `json:"trabajo_s"`
	EsperaS        int64         `json:"espera_s"`
	Incompleto     bool          `json:"tiempos_incompletos"` // hubo cortes o esperas sin hora
	Causa          string        `json:"causa,omitempty"`
	Siguiente      string        `json:"siguiente,omitempty"`
}

type FichaPaso struct {
	Clave  string `json:"clave"`
	Nombre string `json:"nombre"`
	Estado string `json:"estado"`
	Veces  int    `json:"veces"`
}

type FichaAgente struct {
	Rol      string     `json:"rol"`
	Modelo   string     `json:"modelo"`
	Estado   string     `json:"estado"`
	Haciendo string     `json:"haciendo,omitempty"`
	Desde    *time.Time `json:"desde,omitempty"`
}

type FichaEtapa struct {
	Clave  string     `json:"clave"`
	Nombre string     `json:"nombre"`
	Estado string     `json:"estado"`
	Inicio *time.Time `json:"inicio,omitempty"`
	Fin    *time.Time `json:"fin,omitempty"`
	Por    string     `json:"por,omitempty"`
	Causa  string     `json:"causa,omitempty"`
}

type FichaEntrega struct {
	Entregada bool           `json:"entregada"`
	Cierre    *time.Time     `json:"cierre,omitempty"`
	Criterios []Respaldo     `json:"criterios"`
	Controles []FichaControl `json:"controles"`
	Veredicto string         `json:"veredicto"`
	Archivos  []FichaArchivo `json:"archivos"`
	Capturas  []string       `json:"capturas"` // imágenes que añadió o cambió la propia entrega
	Commit    string         `json:"commit,omitempty"`
	Rama      string         `json:"rama,omitempty"`
	Informe   string         `json:"informe,omitempty"`
}

type FichaControl struct {
	Nombre      string `json:"nombre"`
	Obligatorio bool   `json:"obligatorio"`
	Resultado   string `json:"resultado"`
	Paso        bool   `json:"paso"`
}

type FichaArchivo struct {
	Ruta     string `json:"ruta"`
	Estado   string `json:"estado"` // nuevo, cambiado o borrado
	Mas      *int   `json:"mas"`    // nil: no es texto
	Menos    *int   `json:"menos"`
	esImagen bool
}

type FichaValidar struct {
	Lista bool        `json:"lista"` // hay una entrega que probar
	Aviso string      `json:"aviso"`
	Pasos []FichaGuia `json:"pasos"`
	Casos []FichaCaso `json:"casos"`
}

type FichaGuia struct {
	Texto string `json:"texto"`
	Orden string `json:"orden,omitempty"` // para copiar. Studio no la ejecuta
}

// FichaCaso repite un criterio aprobado. Aquí no se inventan casos de uso.
type FichaCaso struct {
	Caso     string `json:"caso"`
	Origen   string `json:"origen"`
	Agentes  string `json:"agentes"` // qué comprobaron ya
	Pregunta string `json:"pregunta"`
}

type FichaHistoria struct {
	Antes     string         `json:"antes,omitempty"` // resumen de la versión anterior a esta
	Versiones []FichaVersion `json:"versiones"`       // la última primero
}

type FichaVersion struct {
	ID        string    `json:"id"`
	Titulo    string    `json:"titulo"`
	Resultado string    `json:"resultado"`
	Motivo    string    `json:"motivo,omitempty"`
	Commit    string    `json:"commit,omitempty"`
	Ultimo    time.Time `json:"ultimo"`
	Cambia    []string  `json:"cambia"` // secciones distintas de la versión anterior
	Vigente   bool      `json:"vigente"`
	Esta      bool      `json:"esta"`
}

// Ficha lee una misión sin cambiar nada. Un fallo en una vista no oculta las demás.
func (s Encargos) Ficha(ctx context.Context, id string) (FichaTicket, error) {
	if EsEjemplo(s.root) {
		for _, m := range MisionesEjemplo() {
			if m.ID == id {
				f := fichaDe(m)
				f.Rotulo = RotuloEjemplo
				f.Entrega.Criterios = respaldosEjemplo(m)
				f.casos()
				f.Desconocido = append(f.Desconocido, "componentes, controles, archivos y versiones: la misión es de ejemplo")
				return f, nil
			}
		}
		return FichaTicket{}, os.ErrNotExist
	}
	v, err := s.StudioDe(id)
	if err != nil {
		return FichaTicket{}, err
	}
	f := fichaDe(v)
	e, err := s.leer(id)
	if err != nil {
		f.falta("casi toda la ficha: " + err.Error())
		return f, nil
	}
	ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	f.negocio(s, e)
	f.entrega(ctx, s, e)
	f.arquitectura(ctx, s, e)
	f.validar(e)
	f.historia(s, e)
	for _, h := range e.Propuesta.HabilidadesFijas {
		f.Ejecucion.Skills = append(f.Ejecucion.Skills, fmt.Sprintf("%s v%d", h.Nombre, h.Version))
	}
	f.falta("usuarios a los que sirve: la tarjeta no los pide")
	f.falta("herramientas que usó cada agente: el motor no las registra")
	return f, nil
}

func (f *FichaTicket) falta(que string) { f.Desconocido = append(f.Desconocido, que) }

func enLista[T any](v []T) []T { return append([]T{}, v...) }

// fichaDe pone lo que ya calcula Studio, con las mismas palabras.
func fichaDe(v MisionStudio) FichaTicket {
	f := FichaTicket{ID: v.ID, Titulo: v.Titulo, Estado: v.Estado, TeToca: v.TuTurno, Desconocido: []string{}}
	f.Negocio = FichaNegocio{ParaQue: v.ParaQue, Que: v.Instrucciones, Reglas: enLista(v.Reglas), Prioridad: cmp.Or(v.Prioridad, Desconocido), Criterios: []string{}}
	for _, c := range (propuestaEncargo{TarjetaEncargo: TarjetaEncargo{Fin: v.Fin}}).criterios() {
		f.Negocio.Criterios = append(f.Negocio.Criterios, c.texto)
	}
	f.Arquitectura = FichaArquitectura{Toca: enLista(v.Toca), NoToca: enLista(v.NoToca), Citas: []string{}, Componentes: []FichaComponente{}, Relaciones: []FichaRelacion{}, Nuevas: []string{}}
	x := FichaEjecucion{Pasos: []FichaPaso{}, Agentes: []FichaAgente{}, Etapas: []FichaEtapa{}, Elecciones: enLista(v.Decisiones), Skills: []string{}, Consumo: enLista(v.Consumo),
		Construcciones: v.Construcciones, Fallos: v.Fallos, TrabajoS: int64(v.Trabajo.Seconds()), EsperaS: int64(v.Espera.Seconds()),
		Incompleto: v.SinMedir > 0 || v.EsperaIncompleta, Causa: v.Causa, Siguiente: v.Siguiente}
	for _, p := range v.Pasos {
		x.Pasos = append(x.Pasos, FichaPaso(p))
	}
	for _, a := range v.Agentes {
		x.Agentes = append(x.Agentes, FichaAgente{a.Rol, cmp.Or(a.Modelo, Desconocido), a.Estado, a.Haciendo, hora(a.Desde)})
	}
	for _, h := range v.DetalleStudio.Historia {
		x.Etapas = append(x.Etapas, FichaEtapa{h.Clave, h.Nombre, h.Estado, hora(h.Inicio), hora(h.Fin), h.Por, h.Causa})
	}
	f.Ejecucion = x
	if len(v.Consumo) == 0 {
		f.falta("tokens y coste")
	}
	f.Entrega = FichaEntrega{Cierre: hora(v.Cierre), Criterios: []Respaldo{}, Controles: []FichaControl{}, Veredicto: Desconocido, Archivos: []FichaArchivo{}, Capturas: []string{},
		Commit: v.Commit, Rama: v.Rama, Informe: v.Informe}
	f.Validar = FichaValidar{Aviso: "Todavía no hay una entrega que probar.", Pasos: []FichaGuia{}, Casos: []FichaCaso{}}
	f.Historia = FichaHistoria{Versiones: []FichaVersion{}}
	return f
}

func (f *FichaTicket) negocio(s Encargos, e EstadoEncargo) {
	p, n := e.Propuesta, &f.Negocio
	n.Hoy, n.Fuente, n.Aprobacion = p.Hoy, p.Fuente, e.Aprobacion
	n.Plan, n.Orden, n.Total, n.Despues = p.Plan, p.Orden, p.Total, p.Despues
	if p.Hoy == "" {
		f.falta("qué existía antes de empezar: la tarjeta no lo dice")
	}
	if p.Plan != "" {
		if g, err := s.leerPlan(p.Plan); err == nil {
			n.Necesidad = g.Necesidad
		} else {
			f.falta("necesidad del plan: " + err.Error())
		}
	}
}

func (f *FichaTicket) entrega(ctx context.Context, s Encargos, e EstadoEncargo) {
	x := &f.Entrega
	x.Entregada = e.Resultado == "entregado"
	x.Criterios = e.respaldos()
	x.Veredicto = cmp.Or(e.Veredicto, Desconocido)
	if e.Propuesta.Ruta == rutaArreglo {
		x.Veredicto = "sin revisor: es un arreglo"
	}
	for _, c := range e.Calidad.Controles {
		x.Controles = append(x.Controles, FichaControl{c.Nombre, c.Obligatorio, c.texto(), c.Exit != nil && *c.Exit == 0})
	}
	if len(x.Controles) == 0 && e.Comprobacion != "" { // misiones anteriores a los controles con nombre
		x.Controles = append(x.Controles, FichaControl{nombreComando, true, e.Comprobacion, e.Comprobacion == "exit 0"})
	}
	if e.Commit == "" {
		return
	}
	archivos, err := cambiados(ctx, s.root, e.Propuesta.Base, e.Commit)
	if err != nil {
		f.falta("archivos cambiados: " + err.Error())
		return
	}
	x.Archivos = archivos
	for _, a := range archivos {
		if a.esImagen && a.Estado != "borrado" {
			x.Capturas = append(x.Capturas, a.Ruta)
		}
	}
	if len(x.Capturas) == 0 {
		f.falta("capturas: la entrega no incluye imágenes")
	}
}

var tiposImagen = map[string]string{".png": "image/png", ".jpg": "image/jpeg", ".jpeg": "image/jpeg", ".webp": "image/webp", ".gif": "image/gif"}

func cambiados(ctx context.Context, root, base, commit string) ([]FichaArchivo, error) {
	estados, err := gitx.Bytes(ctx, root, "diff", "--name-status", "--no-renames", "-z", base, commit, "--")
	if err != nil {
		return nil, err
	}
	nombre := map[string]string{"A": "nuevo", "D": "borrado"}
	estado := map[string]string{}
	campos := strings.Split(strings.TrimSuffix(string(estados), "\x00"), "\x00")
	for i := 0; i+1 < len(campos); i += 2 {
		estado[campos[i+1]] = cmp.Or(nombre[campos[i]], "cambiado")
	}
	numeros, err := gitx.Bytes(ctx, root, "diff", "--numstat", "--no-renames", "--no-ext-diff", "--no-textconv", "-z", base, commit, "--")
	if err != nil {
		return nil, err
	}
	out := []FichaArchivo{}
	for _, l := range strings.Split(strings.TrimSuffix(string(numeros), "\x00"), "\x00") {
		c := strings.SplitN(l, "\t", 3)
		if len(c) != 3 {
			continue
		}
		a := FichaArchivo{Ruta: c[2], Estado: cmp.Or(estado[c[2]], "cambiado"), esImagen: tiposImagen[strings.ToLower(path.Ext(c[2]))] != ""}
		if n, err := strconv.Atoi(c[0]); err == nil {
			a.Mas = &n
		}
		if n, err := strconv.Atoi(c[1]); err == nil {
			a.Menos = &n
		}
		out = append(out, a)
	}
	return out, nil
}

const maxCaptura = 8 << 20

// Captura da una imagen de la entrega y su tipo. Solo las que lista la ficha, leídas del commit.
func (s Encargos) Captura(ctx context.Context, id, ruta string) ([]byte, string, error) {
	e, err := s.leer(id)
	if err != nil {
		return nil, "", err
	}
	if e.Commit == "" {
		return nil, "", os.ErrNotExist
	}
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	archivos, err := cambiados(ctx, s.root, e.Propuesta.Base, e.Commit)
	if err != nil {
		return nil, "", err
	}
	if !slices.ContainsFunc(archivos, func(a FichaArchivo) bool { return a.Ruta == ruta && a.esImagen && a.Estado != "borrado" }) {
		return nil, "", os.ErrNotExist
	}
	objeto := e.Commit + ":" + ruta
	tam, err := gitx.Principal(ctx, s.root, "cat-file", "-s", objeto)
	if err != nil {
		return nil, "", err
	}
	if n, err := strconv.Atoi(tam); err != nil || n > maxCaptura {
		return nil, "", errors.New("la captura es demasiado grande")
	}
	raw, err := gitx.Bytes(ctx, s.root, "cat-file", "blob", objeto)
	return raw, tiposImagen[strings.ToLower(path.Ext(ruta))], err
}

// arquitectura sitúa el alcance y el cambio en los componentes del último commit, con sus vecinos.
func (f *FichaTicket) arquitectura(ctx context.Context, s Encargos, e EstadoEncargo) {
	x := &f.Arquitectura
	x.Base, x.Citas = e.Propuesta.Base, enLista(e.Propuesta.Citas)
	m, err := arquitectura.Leer(ctx, s.root)
	if err != nil {
		f.falta("componentes: " + err.Error())
		return
	}
	x.Revision = m.Revision
	dueno := func(ruta string) int { // el componente más profundo que la contiene
		mejor := -1
		for i, c := range m.Componentes {
			if (c.Ruta == "." || incluida(ruta, []string{c.Ruta})) && (mejor < 0 || len(c.Ruta) > len(m.Componentes[mejor].Ruta) || m.Componentes[mejor].Ruta == ".") {
				mejor = i
			}
		}
		return mejor
	}
	papel, suyos := map[int]string{}, map[int][]string{}
	for _, a := range f.Entrega.Archivos {
		if i := dueno(a.Ruta); i >= 0 {
			papel[i], suyos[i] = "cambia", append(suyos[i], a.Ruta)
		} else {
			x.Nuevas = append(x.Nuevas, a.Ruta)
		}
	}
	for _, t := range e.Propuesta.Toca {
		hallado := false
		for i, c := range m.Componentes { // una carpeta permitida puede contener varios
			if incluida(c.Ruta, []string{t}) {
				papel[i], hallado = cmp.Or(papel[i], "permitido"), true
			}
		}
		if i := dueno(t); !hallado && i >= 0 {
			papel[i], hallado = cmp.Or(papel[i], "permitido"), true
		}
		if !hallado && !slices.Contains(x.Nuevas, t) {
			x.Nuevas = append(x.Nuevas, t)
		}
	}
	indice := map[string]int{}
	for i, c := range m.Componentes {
		indice[c.ID] = i
	}
	propios := map[int]bool{}
	for i := range papel {
		propios[i] = true
	}
	for _, r := range m.Relaciones {
		de, hay1 := indice[r.De]
		a, hay2 := indice[r.A]
		if hay1 && hay2 && (propios[de] || propios[a]) {
			papel[de], papel[a] = cmp.Or(papel[de], "vecino"), cmp.Or(papel[a], "vecino")
			x.Relaciones = append(x.Relaciones, FichaRelacion(r))
		}
	}
	for i, c := range m.Componentes {
		if papel[i] != "" {
			x.Componentes = append(x.Componentes, FichaComponente{c.ID, c.Nombre, c.Capa, c.Proposito, c.Ruta, papel[i], enLista(suyos[i])})
		}
	}
}

// casos repite cada obligación de la entrega como algo que probar, con lo que ya la comprobó.
func (f *FichaTicket) casos() {
	for _, r := range f.Entrega.Criterios {
		c := FichaCaso{Caso: r.Texto, Origen: "tarjeta · " + r.Clase, Agentes: "sin comprobar", Pregunta: "¿Lo ves cumplido?"}
		if r.Clase == "Regla" {
			c.Pregunta = "¿Sigue sin romperse?"
		}
		if len(r.Pruebas) > 0 {
			c.Agentes = strings.Join(r.Pruebas, " · ")
		}
		f.Validar.Casos = append(f.Validar.Casos, c)
	}
}

func (f *FichaTicket) validar(e EstadoEncargo) {
	f.casos()
	if e.Resultado != "entregado" {
		return
	}
	v := &f.Validar
	v.Lista, v.Aviso = true, "Los casos salen de la tarjeta que aprobaste. Nadie los ha contrastado con usuarios reales."
	if _, err := os.Stat(e.Carpeta); err == nil {
		v.Pasos = append(v.Pasos, FichaGuia{"Entra en la carpeta donde está la entrega.", "cd " + enTerminal([]string{e.Carpeta})})
	} else {
		v.Pasos = append(v.Pasos, FichaGuia{"Su carpeta ya no está. Abre la entrega en otra.", "git worktree add --detach ../prueba-" + e.ID + " " + e.Commit + " && cd ../prueba-" + e.ID})
	}
	v.Pasos = append(v.Pasos,
		FichaGuia{"Repite la comprobación que aprobaste.", enTerminal(e.Propuesta.Comando)},
		FichaGuia{"Usa el resultado como lo haría una persona y recorre los casos, primero los que nadie comprobó.", ""},
		FichaGuia{"Mira qué cambió.", "git diff " + e.Propuesta.Base + " " + e.Commit},
		FichaGuia{"Si algo no te convence, descártala con tu motivo.", identidad.Comando() + " encargo descartar " + e.ID + " 'MOTIVO'"})
	f.falta("cómo se abre el producto para usarlo: la tarjeta no lo dice")
}

func (f *FichaTicket) historia(s Encargos, e EstadoEncargo) {
	todas, err := s.propuestas()
	if err != nil {
		f.falta("versiones: " + err.Error())
		return
	}
	vigente := vigenteDe(e.ID, todas)
	for id := vigente; id != ""; {
		i := slices.IndexFunc(todas, func(x EstadoEncargo) bool { return x.ID == id })
		if i < 0 || len(f.Historia.Versiones) > len(todas) {
			f.falta("la versión " + id + " no se puede leer")
			break
		}
		x := todas[i]
		motivo, _ := enClaro(x.Motivo)
		v := FichaVersion{x.ID, x.Propuesta.Titulo, x.Resultado, motivo, x.Commit, x.ultimo, []string{}, x.ID == vigente, x.ID == e.ID}
		id = x.Propuesta.Renueva
		if j := slices.IndexFunc(todas, func(y EstadoEncargo) bool { return y.ID == id }); id != "" && j >= 0 {
			v.Cambia = distinto(todas[j].Propuesta, x.Propuesta)
			if v.Esta {
				f.Historia.Antes = fmt.Sprintf("La versión anterior, %s, quedó en «%s».", todas[j].ID, todas[j].Resultado)
				if m, _ := enClaro(todas[j].Motivo); m != "" {
					f.Historia.Antes += " " + m
				}
			}
		}
		f.Historia.Versiones = append(f.Historia.Versiones, v)
	}
}

// distinto nombra las secciones de la tarjeta que cambian entre dos versiones.
func distinto(a, b propuestaEncargo) []string {
	out := []string{}
	for _, c := range []struct {
		nombre string
		a, b   any
	}{
		{"título", a.Titulo, b.Titulo}, {"para qué", a.ParaQue, b.ParaQue}, {"qué se hace", a.Instrucciones, b.Instrucciones}, {"qué hay hoy", a.Hoy, b.Hoy},
		{"qué toca", enLista(a.Toca), enLista(b.Toca)}, {"qué no toca", enLista(a.NoToca), enLista(b.NoToca)}, {"cuándo termina", a.TarjetaEncargo.Fin, b.TarjetaEncargo.Fin},
		{"reglas", enLista(a.Reglas), enLista(b.Reglas)}, {"comprobación", enLista(a.Comando), enLista(b.Comando)}, {"controles", enLista(a.Controles), enLista(b.Controles)},
		{"commit de partida", a.Base, b.Base},
	} {
		if !reflect.DeepEqual(c.a, c.b) {
			out = append(out, c.nombre)
		}
	}
	return out
}

// respaldosEjemplo: en la tienda de muestra, lo que terminó con la comprobación en verde queda
// respaldado por el control «pruebas»; las reglas, por lo que vio el revisor. Lo demás, sin comprobar.
func respaldosEjemplo(m MisionStudio) []Respaldo {
	comprobada := slices.ContainsFunc(m.Evidencia, func(t string) bool { return strings.HasPrefix(t, "Comprobación: exit 0") })
	revisada := slices.Contains(m.Evidencia, "Revisión: aprobar")
	out := []Respaldo{}
	for _, c := range (propuestaEncargo{TarjetaEncargo: TarjetaEncargo{Fin: m.Fin, Reglas: m.Reglas}}).criterios() {
		r := Respaldo{ID: c.id, Clase: c.clase, Texto: c.texto, Pruebas: []string{}, Controles: []string{}}
		switch {
		case c.clase == "Regla" && revisada:
			r.Pruebas = []string{"el revisor observó: la regla se cumple"}
		case c.clase != "Regla" && comprobada:
			r.Pruebas, r.Controles = []string{"control «pruebas», pasó. La tarjeta se lo asigna a esta obligación"}, []string{"pruebas"}
		}
		out = append(out, r)
	}
	return out
}
