package cli

import (
	"bufio"
	"cmp"
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"math"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"time"

	"orq/internal/agente"
	"orq/internal/config"
	"orq/internal/discovery"
	"orq/internal/escriba"
	"orq/internal/identidad"
	"orq/internal/mapa"
	"orq/internal/orqdir"
)

const usoDiscovery = `  orq2 brain subir ARCHIVO --tipo reunion|daily|idea|research|entrevista|senal [--etiquetas a,b] [--origen TEXTO] [--modelo M] [--tope USD] [--sin-extraer]
  orq2 brain extraer HUELLA [--modelo M] [--tope USD] | resumen HUELLA [--borrador] | impacto ID
  orq2 brain vincular AFIRMACION   el responsable acepta sus vínculos con el mapa, en su terminal
`

// plazoBrain acota las lecturas locales (git, mapa). Las preguntas al modelo tienen su propio tope.
var plazoBrain = 5 * time.Minute

// repartirTope divide el tope en n importes de centavos enteros que suman exactamente el tope; el
// resto va a los primeros. Vacío: sin tope. Si no llega a un centavo por pregunta, se rechaza.
func repartirTope(tope string, n int) ([]string, error) {
	out := make([]string, n)
	if tope == "" {
		return out, nil
	}
	t, err := strconv.ParseFloat(tope, 64)
	if err != nil || t <= 0 || math.IsInf(t, 0) {
		return nil, fmt.Errorf("tope inválido %q: escribe dólares, por ejemplo 3 o 0.50", tope)
	}
	cents := int(math.Floor(t*100 + 1e-9))
	if cents < n {
		return nil, fmt.Errorf("el tope de %s USD no alcanza: hacen falta %d preguntas y al menos 0.01 USD para cada una", tope, n)
	}
	for i := range out {
		c := cents / n
		if i < cents%n {
			c++
		}
		out[i] = fmt.Sprintf("%d.%02d", c/100, c%100)
	}
	return out, nil
}

// preguntarEscriba es la sesión de Claude con la suscripción; las pruebas la cambian por un doble.
var preguntarEscriba = func(modelo, prompt string, entorno map[string]string, tope string) (string, error) {
	return agente.PreguntarConTope(context.Background(), modelo, prompt, entorno, tope)
}

// discoveryOrden atiende las órdenes de Discovery. Falso si no es una de ellas.
func (b brainAbierto) discoveryOrden(cmd string, args []string, in io.Reader, out io.Writer) (bool, error) {
	switch cmd {
	case "subir", "extraer", "resumen", "impacto", "vincular":
	default:
		return false, nil
	}
	if len(args) == 0 || strings.HasPrefix(args[0], "-") {
		return true, errors.New(strings.TrimSpace(strings.ReplaceAll(usoDiscovery, "orq2", identidad.Comando())))
	}
	fs := flag.NewFlagSet(cmd, flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	tipo := fs.String("tipo", "", "")
	etiquetas := fs.String("etiquetas", "", "")
	origen := fs.String("origen", "", "")
	modelo := fs.String("modelo", "", "")
	tope := fs.String("tope", "", "")
	sinExtraer := fs.Bool("sin-extraer", false, "")
	borrador := fs.Bool("borrador", false, "")
	if err := fs.Parse(args[1:]); err != nil || fs.NArg() != 0 {
		return true, errors.New(strings.TrimSpace(strings.ReplaceAll(usoDiscovery, "orq2", identidad.Comando())))
	}
	ctx, cancel := context.WithTimeout(context.Background(), plazoBrain)
	defer cancel()
	switch cmd {
	case "subir":
		return true, b.subir(ctx, args[0], *tipo, *etiquetas, *origen, *modelo, *tope, *sinExtraer, out)
	case "extraer":
		h, err := discovery.Buscar(b.dir, args[0])
		if err != nil {
			return true, err
		}
		return true, b.extraer(ctx, h, *modelo, *tope, out)
	case "resumen":
		if *borrador {
			if err := noEsResponsable(); err != nil {
				return true, err
			}
		}
		h, err := discovery.Buscar(b.dir, args[0])
		if err != nil {
			return true, err
		}
		return true, b.resumen(ctx, h, *borrador, out)
	case "impacto":
		ix, err := indiceBrain(ctx, &b)
		if err != nil {
			return true, err
		}
		mostrarImpacto(out, ix.Impacto(args[0]))
		return true, nil
	}
	return true, b.vincular(ctx, args[0], in, out)
}

func (b brainAbierto) subir(ctx context.Context, archivo, tipo, etiquetas, origen, modelo, tope string, sinExtraer bool, out io.Writer) error {
	info, err := os.Stat(archivo)
	if err != nil || !info.Mode().IsRegular() || info.Size() > discovery.MaxOriginal {
		return fmt.Errorf("%s no es un archivo normal de hasta %d KiB", archivo, discovery.MaxOriginal>>10)
	}
	raw, err := os.ReadFile(archivo)
	if err != nil {
		return err
	}
	o := discovery.Original{Tipo: tipo, Nombre: filepath.Base(archivo), Origen: cmp.Or(origen, "subido por el responsable desde "+filepath.Base(archivo))}
	for e := range strings.SplitSeq(etiquetas, ",") {
		if e = strings.TrimSpace(e); e != "" {
			o.Etiquetas = append(o.Etiquetas, e)
		}
	}
	if o, err = discovery.Subir(b.dir, raw, o); err != nil {
		return err
	}
	fmt.Fprintf(out, "📥 Original guardado, de solo lectura: %s · %s · %d líneas · huella %s\n", o.Nombre, o.Tipo, o.Lineas, o.Huella[:12])
	if sinExtraer {
		fmt.Fprintf(out, "Para extraer sus afirmaciones: %s brain extraer %s\n", identidad.Comando(), o.Huella[:12])
		return nil
	}
	return b.extraer(ctx, o.Huella, modelo, tope, out)
}

// extraer pide al Escriba las afirmaciones y se queda solo con las que Go puede comprobar.
func (b brainAbierto) extraer(ctx context.Context, huella, modelo, tope string, out io.Writer) error {
	if err := noEsResponsable(); err != nil {
		return err
	}
	o, lineas, intacto, err := discovery.Leer(b.dir, huella)
	if err != nil {
		return err
	}
	if !intacto {
		return fmt.Errorf("el original %s ya no coincide con su huella: no se extrae nada", huella[:12])
	}
	entorno := map[string]string{}
	if raiz, err := orqdir.Root(); err == nil {
		if cfg, err := config.Cargar(raiz); err == nil {
			modelo, entorno = cmp.Or(modelo, cfg.Rol("escriba").Modelo), cfg.Rol("escriba").Entorno
		}
	}
	if modelo == "" {
		return errors.New("no hay modelo para el escriba: configúralo (roles.escriba.modelo) o usa --modelo")
	}
	m, decisiones, err := mapaYDecisiones(ctx, &b)
	if err != nil {
		return err
	}
	nodos := discovery.Vinculables(m, decisiones)
	var lista strings.Builder
	for _, id := range slices.Sorted(func(yield func(string) bool) {
		for k := range nodos {
			if !yield(k) {
				return
			}
		}
	}) {
		fmt.Fprintf(&lista, "- %s: %s\n", id, nodos[id])
	}
	if lista.Len() == 0 {
		lista.WriteString("(ninguno: no hay mapa adoptado ni decisiones)\n")
	}
	// Un original largo se lee por tramos y un juez revisa las citas; el tope se reparte entre todas
	// las preguntas, no se multiplica.
	tramos := discovery.Tramos(lineas, discovery.TamTramo)
	topes, err := repartirTope(tope, len(tramos)+1)
	if err != nil {
		return err
	}
	pregunta := 0
	e := escriba.Escriba{Modelo: modelo, Ask: func(modelo, prompt string) (string, error) {
		t := topes[min(pregunta, len(topes)-1)]
		pregunta++
		return preguntarEscriba(modelo, prompt, entorno, t)
	}}
	var salidas []string
	for i, tramo := range tramos {
		if len(tramos) > 1 { // sin esto, el final de un tramo parece el final del original
			tramo = fmt.Sprintf("(Tramo %d de %d de un original de %d líneas. Lo que no ves sigue en otros tramos: no concluyas que falta.)\n%s", i+1, len(tramos), len(lineas), tramo)
		}
		s, err := e.Extraer(o.Tipo, lista.String(), tramo)
		if err != nil {
			return fmt.Errorf("tramo %d de %d: %w", i+1, len(tramos), err)
		}
		salidas = append(salidas, s)
	}
	salida := strings.Join(salidas, "\n")
	x, err := discovery.Validar(o, lineas, intacto, salida, modelo, nodos)
	for _, d := range x.Descartadas {
		fmt.Fprintf(out, "  ✗ descartada: %s · %s\n", d.Motivo, d.Propuesta)
	}
	if err != nil {
		return err
	}
	if pendientes := discovery.ParaJuzgar(x); pendientes != "" {
		juicio, err := e.Juzgar(pendientes)
		if err != nil {
			fmt.Fprintln(out, "  ⚠️ el juez de atribución no respondió: esas afirmaciones quedan sin juzgar:", err)
		} else {
			antes := len(x.Descartadas)
			n := discovery.AplicarJuicio(&x, juicio)
			for _, d := range x.Descartadas[antes:] {
				fmt.Fprintf(out, "  ✗ descartada: %s · %s\n", d.Motivo, d.Propuesta)
			}
			fmt.Fprintf(out, "⚖️ Juez: %d afirmaciones juzgadas contra su cita\n", n)
		}
	}
	c := discovery.CerrarAtribucion(&x)
	if err := discovery.GuardarExtraccion(b.dir, x); err != nil {
		return err
	}
	fmt.Fprintf(out, "✍️ Escriba (%s): %d afirmaciones con cita literal (%d respaldadas, %d insuficientes, %d ambiguas, %d sin juzgar), %d descartadas\n",
		modelo, len(x.Afirmaciones), c[discovery.Respaldado], c[discovery.Insuficiente], c[discovery.Ambiguo], c[discovery.Pendiente], len(x.Descartadas))
	// Leer un original largo puede durar más que el plazo de las lecturas locales: el resumen
	// empieza su propio plazo, o un git cortado por tiempo pasaría por «no hay commits».
	ctx, cancel := context.WithTimeout(context.Background(), plazoBrain)
	defer cancel()
	return b.resumen(ctx, huella, false, out)
}

func (b brainAbierto) resumen(ctx context.Context, huella string, borrador bool, out io.Writer) error {
	ix, err := indiceBrain(ctx, &b)
	if err != nil {
		return err
	}
	r, err := ix.Resumir(huella)
	if err != nil {
		return err
	}
	mostrarResumenBrain(out, r)
	if borrador {
		p, err := discovery.GuardarBorrador(b.dir, r.BorradorDe())
		if err != nil {
			return err
		}
		fmt.Fprintf(out, "📝 Borrador de tarjeta guardado sin proponer: %s\n", p)
	}
	return nil
}

// vincular acepta los vínculos de una afirmación. Una que contradice una decisión no se acepta:
// para cambiar la decisión hace falta una nota nueva que la reemplace.
func (b brainAbierto) vincular(ctx context.Context, id string, in io.Reader, out io.Writer) error {
	if err := soloOwner(in); err != nil {
		return err
	}
	ix, err := indiceBrain(ctx, &b)
	if err != nil {
		return err
	}
	i := slices.IndexFunc(ix.Afirmaciones, func(v discovery.Vista) bool { return v.ID == id })
	if i < 0 {
		return fmt.Errorf("no hay ninguna afirmación %q", id)
	}
	v := ix.Afirmaciones[i]
	switch v.Estado {
	case discovery.Desactualizado:
		return fmt.Errorf("%s está pendiente: su original ya no coincide con la huella", id)
	case discovery.EnDisputa:
		return motivoDisputa(ix, v)
	case discovery.Adoptado:
		return fmt.Errorf("%s ya está adoptada", id)
	}
	fmt.Fprintf(out, "%s · %s · %s · «%s» (%s)\n", v.ID, v.Clase, v.Horizonte, v.Texto, v.Fuente)
	for _, r := range v.Relaciones {
		fmt.Fprintf(out, "  %s %s · %s\n", r.Tipo, r.A, ix.Nodos[r.A].Nombre)
	}
	pide := "sí"
	if !discovery.Respaldada(v.Afirmacion) {
		pide = "sí, sin respaldo"
		fmt.Fprintf(out, "⚠️ Su cita no está respaldada (%s): adoptarla es tu revisión, no la del juez.\n", cmp.Or(v.Atribucion, discovery.Pendiente))
	}
	fmt.Fprintf(out, "👉 Escribe «%s» para aceptar estos vínculos: ", pide)
	linea, err := bufio.NewReader(in).ReadString('\n')
	if err != nil || !strings.EqualFold(strings.TrimSpace(linea), pide) {
		return errors.New("sin confirmación, no cambió nada")
	}
	if err := discovery.Adoptar(b.dir, v.ID, discovery.ClaveAdopcion(v.Afirmacion)); err != nil {
		return err
	}
	fmt.Fprintln(out, "Guardado.")
	return nil
}

// motivoDisputa dice por qué no se adopta, con la fuente real de la disputa: la propia cita o lo
// que contradice (una decisión, una regla o el código).
func motivoDisputa(ix *discovery.Indice, v discovery.Vista) error {
	if v.Atribucion == discovery.Ambiguo || v.Atribucion == discovery.Contradicho {
		return fmt.Errorf("%s no se adopta: su cita no sostiene con claridad lo que afirma (%s). Vuelve a extraerla o reescríbela", v.ID, v.Atribucion)
	}
	var contra []string
	decision := false
	for _, d := range ix.Disputas {
		if d.Afirmacion == v.ID {
			contra = append(contra, fmt.Sprintf("%s: %s (%s)", d.Contra, d.ContraTexto, d.FuenteContra))
			decision = decision || ix.Nodos[d.Contra].Tipo == "decision" || ix.Nodos[d.Contra].Tipo == "regla"
		}
	}
	if len(contra) == 0 {
		return fmt.Errorf("%s está en disputa y no se adopta", v.ID)
	}
	msg := fmt.Sprintf("%s está en disputa y no se adopta. Choca con %s", v.ID, strings.Join(contra, "; "))
	if decision {
		msg += fmt.Sprintf(". Para cambiar una decisión: %s brain anotar y %s brain adoptar NUEVA --reemplaza VIEJA", identidad.Comando(), identidad.Comando())
	}
	return errors.New(msg)
}

// mapaYDecisiones lee el mapa adoptado y las decisiones vigentes del Brain, sin cambiar nada.
func mapaYDecisiones(ctx context.Context, b *brainAbierto) (mapa.Mapa, []discovery.Decision, error) {
	raiz, err := orqdir.Root()
	if err != nil {
		return mapa.Mapa{}, nil, err
	}
	return mapaYDecisionesEn(ctx, raiz, b)
}

func mapaYDecisionesEn(ctx context.Context, raiz string, b *brainAbierto) (mapa.Mapa, []discovery.Decision, error) {
	_, m, _, err := mapa.Actual(ctx, raiz)
	if err != nil {
		return m, nil, err
	}
	var ds []discovery.Decision
	if b != nil {
		notas, _, err := b.notas()
		if err != nil {
			return m, nil, err
		}
		hoy := time.Now().Format(time.DateOnly)
		for nota, h := range notas {
			if currentCard(h, "", hoy) {
				ds = append(ds, discovery.Decision{Slug: nota, Titulo: h["title"], Fuente: h["source"]})
			}
		}
		slices.SortFunc(ds, func(a, b discovery.Decision) int { return strings.Compare(a.Slug, b.Slug) })
	}
	return m, ds, nil
}

// indiceBrain reconstruye el índice. Sin Brain, solo con el mapa: el impacto sigue sirviendo.
func indiceBrain(ctx context.Context, b *brainAbierto) (*discovery.Indice, error) {
	raiz, err := orqdir.Root()
	if err != nil {
		return nil, err
	}
	return indiceBrainEn(ctx, raiz, b)
}

// indiceBrainEn es el índice del proyecto con raíz raiz, sea cual sea la carpeta actual.
func indiceBrainEn(ctx context.Context, raiz string, b *brainAbierto) (*discovery.Indice, error) {
	v, m, citas, err := mapa.Actual(ctx, raiz)
	if err != nil {
		return nil, err
	}
	_, ds, err := mapaYDecisionesEn(ctx, raiz, b)
	if err != nil {
		return nil, err
	}
	e := discovery.Entrada{Mapa: m, Adoptado: v.Huella != "", Version: v.Numero, Decisiones: ds, Intactos: map[string]bool{}, Adopciones: map[string]string{}, Citas: citas}
	if b == nil {
		ix := discovery.Construir(e)
		ix.Incompleto = append(ix.Incompleto, "Este proyecto no tiene Brain: faltan las afirmaciones y las decisiones")
		ix.SinBrain = true
		return ix, nil
	}
	if e.Originales, err = discovery.Originales(b.dir); err != nil {
		return nil, err
	}
	for _, o := range e.Originales {
		_, _, e.Intactos[o.Huella], _ = discovery.Leer(b.dir, o.Huella)
	}
	if e.Extracciones, err = discovery.Extracciones(b.dir); err != nil {
		return nil, err
	}
	if e.Adopciones, err = discovery.Adopciones(b.dir); err != nil {
		return nil, err
	}
	return discovery.Construir(e), nil
}

// indiceProyecto abre el Brain si lo hay. Lo usan Studio y retomar.
func indiceProyecto(ctx context.Context) (*discovery.Indice, error) {
	raiz, err := orqdir.Root()
	if err != nil {
		return nil, err
	}
	return indiceProyectoEn(ctx, raiz)
}

// indiceProyectoEn abre el Brain y el mapa del proyecto con raíz raiz. Studio lo usa con el
// proyecto elegido en ?p=, no con la carpeta desde la que arrancó.
func indiceProyectoEn(ctx context.Context, raiz string) (*discovery.Indice, error) {
	b, err := abrirBrainDe(raiz)
	if err != nil {
		if args, e := brainArgsDe(raiz, "brain"); e == nil && len(args) == 0 {
			return indiceBrainEn(ctx, raiz, nil)
		}
		return nil, err
	}
	defer b.root.Close()
	return indiceBrainEn(ctx, raiz, &b)
}

func lista(as []discovery.Afectado) string {
	var s []string
	for _, a := range as {
		s = append(s, fmt.Sprintf("%s «%s»", a.ID, a.Nombre))
	}
	return strings.Join(s, ", ")
}

func mostrarImpacto(out io.Writer, im discovery.Impacto) {
	if im.Encontrado && im.Tipo != "" { // con varios nodos (un resumen) no hay uno que nombrar
		fmt.Fprintf(out, "Si cambia %s (%s «%s»):\n", im.Nodo, im.Tipo, im.Nombre)
	}
	for _, g := range []struct {
		que string
		as  []discovery.Afectado
	}{{"capacidades", im.Capacidades}, {"reglas", im.Reglas}, {"componentes", im.Componentes}, {"otros", im.Otros}} {
		if len(g.as) > 0 {
			fmt.Fprintf(out, "  %s: %s\n", g.que, lista(g.as))
		}
	}
	if im.Encontrado && len(im.Capacidades)+len(im.Reglas)+len(im.Componentes)+len(im.Otros) == 0 {
		fmt.Fprintln(out, "  nada depende de él en el grafo")
	}
	for _, f := range im.Incompleto {
		fmt.Fprintln(out, "  ⚠️ grafo incompleto:", f)
	}
}

func mostrarResumenBrain(out io.Writer, r discovery.Resumen) {
	var hs []string
	for _, h := range discovery.Horizontes {
		if n := r.PorHorizonte[h]; n > 0 {
			hs = append(hs, fmt.Sprintf("%s %d", h, n))
		}
	}
	fmt.Fprintf(out, "\n📥 Llegó: %s «%s» · %s · %d afirmaciones (%s)\n", r.Original.Tipo, r.Original.Nombre, r.Original.Fecha.Format(time.DateOnly), len(r.Afirmaciones), strings.Join(hs, ", "))
	if !r.Intacto {
		fmt.Fprintln(out, "  ⚠️ el original ya no coincide con su huella: todo queda pendiente")
	}
	for _, v := range r.Afirmaciones {
		etiquetas := []string{v.Horizonte, v.Naturaleza, v.Clase, v.Madurez, v.Capa, v.Estado, v.Atribucion, map[string]string{
			discovery.CodigoProbado: "🟢 probado en código", discovery.CodigoParcial: "🟡 código sin prueba", discovery.CodigoCambio: "🟡 el código cambió", discovery.SinCodigo: "🔴 sin código"}[v.Codigo.Estado]}
		fmt.Fprintf(out, "  · %s [%s] %s (%s)\n", v.ID, strings.Join(slices.DeleteFunc(etiquetas, func(e string) bool { return e == "" }), " · "), v.Texto, v.Fuente)
		for _, rel := range v.Relaciones {
			fmt.Fprintf(out, "      %s %s\n", rel.Tipo, rel.A)
		}
	}
	fmt.Fprintln(out, "🎯 Afecta:")
	r.Afecta.Incompleto = nil // ya van en falta saber
	mostrarImpacto(out, r.Afecta)
	for _, d := range r.Contradice {
		fmt.Fprintf(out, "⚔️ En disputa: %s «%s» · %s\n   contra %s «%s» · %s. La decisión sigue como estaba.\n", d.Afirmacion, d.Texto, d.FuenteAfirmacion, d.Contra, d.ContraTexto, d.FuenteContra)
	}
	for _, f := range r.FaltaSaber {
		fmt.Fprintln(out, "❓ Falta saber:", f)
	}
	fmt.Fprintln(out, "👉 Recomendación:", r.Recomendacion)
}

// verDiscovery completa «brain ver»: lo que llegó y lo que espera, para retomar sin leer todo.
func (b brainAbierto) verDiscovery(out io.Writer) {
	ix, err := indiceBrain(context.Background(), &b)
	if err != nil {
		fmt.Fprintln(out, "\nDiscovery: no se pudo leer:", err)
		return
	}
	p := ix.Panorama()
	if len(p.Originales) == 0 {
		fmt.Fprintf(out, "\nDiscovery: vacío. Para subir una reunión: %s brain subir ARCHIVO --tipo reunion\n", identidad.Comando())
		return
	}
	fmt.Fprintf(out, "\nDiscovery · %d originales\n", len(p.Originales))
	for _, o := range p.Originales {
		nota := fmt.Sprintf("%d afirmaciones", o.Afirmaciones)
		switch {
		case !o.Intacto:
			nota += " · el original cambió: pendiente"
		case !o.Extraido:
			nota = "sin extraer"
		}
		fmt.Fprintf(out, "  %s · %s · %s · %s · %s\n", o.Huella[:12], o.Tipo, o.Nombre, o.Fecha.Format(time.DateOnly), nota)
	}
	var hs []string
	for _, h := range discovery.Horizontes {
		hs = append(hs, fmt.Sprintf("%s %d", h, len(p.PorHorizonte[h])))
	}
	fmt.Fprintln(out, "Por horizonte:", strings.Join(hs, " · "))
	for _, d := range p.EnDisputa {
		fmt.Fprintf(out, "En disputa: %s contra %s «%s»\n", d.Afirmacion, d.Contra, d.ContraTexto)
	}
	if n := len(p.Pendientes); n > 0 {
		fmt.Fprintf(out, "Pendientes: %d (las propuestas las acepta el responsable con %s brain vincular ID)\n", n, identidad.Comando())
	}
	for _, f := range p.Incompleto {
		fmt.Fprintln(out, "Incompleto:", f)
	}
}

// DiscoveryRelevo es lo mínimo que una sesión nueva necesita saber de Discovery.
type DiscoveryRelevo struct {
	Originales   int                 `json:"originales"`
	PorHorizonte map[string]int      `json:"por_horizonte"`
	EnDisputa    []discovery.Disputa `json:"en_disputa"`
	Pendientes   int                 `json:"pendientes"`
	Incompleto   []string            `json:"incompleto"`
	Ver          string              `json:"ver"`
}

func discoveryRelevo() *DiscoveryRelevo {
	ix, err := indiceProyecto(context.Background())
	if err != nil {
		return nil
	}
	p := ix.Panorama()
	r := &DiscoveryRelevo{Originales: len(p.Originales), PorHorizonte: map[string]int{}, EnDisputa: p.EnDisputa, Pendientes: len(p.Pendientes), Incompleto: p.Incompleto, Ver: identidad.Comando() + " brain ver"}
	for h, vs := range p.PorHorizonte {
		r.PorHorizonte[h] = len(vs)
	}
	return r
}
