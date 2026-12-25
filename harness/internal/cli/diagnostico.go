package cli

import (
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"slices"
	"strings"
	"time"

	"orq/internal/app"
	"orq/internal/arquitectura"
	"orq/internal/habilidades"
	"orq/internal/identidad"
)

const usoDiagnostico = `  orq2 diagnostico [--json]                                     qué hace este producto, qué está en riesgo, qué no se sabe y tres mejoras, con citas
`

// HechoDiagnostico es algo comprobable. Citas lleva ruta:línea, encargo:ID, nota:NOMBRE o skill:NOMBRE.
type HechoDiagnostico struct {
	Texto string   `json:"texto"`
	Citas []string `json:"citas"`
}

// MejoraDiagnostico es una candidata que sale de un hecho. Go la ordena por una regla fija: si
// conviene de verdad lo juzga Atena con el responsable.
type MejoraDiagnostico struct {
	HechoDiagnostico
	Porque    string `json:"por_que"`
	Comprobar string `json:"como_comprobarla"`
	clase     int
}

type Diagnostico struct {
	Proyecto    string              `json:"proyecto"`
	Revision    string              `json:"revision"`
	Hace        []HechoDiagnostico  `json:"que_hace"`
	Riesgos     []HechoDiagnostico  `json:"en_riesgo"`
	Desconocido []HechoDiagnostico  `json:"no_se_sabe"`
	Mejoras     []MejoraDiagnostico `json:"mejoras_candidatas"`
}

// Orden fijo: primero lo que ya costó trabajo y está parado, luego lo que puede fallar, luego lo que falta saber.
const (
	mejoraParada = iota
	mejoraEntregada
	mejoraConflicto
	mejoraVencida
	mejoraRecomendada
	mejoraPrueba
	mejoraSkill
	mejoraMapa
)

func citasDe(ss []app.ProductSource) []string {
	out := []string{}
	for _, s := range ss {
		out = append(out, fmt.Sprintf("%s:%d", s.Path, s.Line))
	}
	return out
}

// diagnosticar lee el proyecto de la carpeta actual sin cambiar nada ni llamar a ningún modelo.
func diagnosticar(ctx context.Context, nombre string, s app.Encargos, mapa arquitectura.Mapa, falloMapa error, ahora time.Time) Diagnostico {
	d := Diagnostico{Proyecto: nombre, Revision: mapa.Revision, Hace: []HechoDiagnostico{}, Riesgos: []HechoDiagnostico{}, Desconocido: []HechoDiagnostico{}, Mejoras: []MejoraDiagnostico{}}
	cmd := identidad.Comando()
	riesgo := func(texto string, citas ...string) HechoDiagnostico {
		h := HechoDiagnostico{texto, citas}
		d.Riesgos = append(d.Riesgos, h)
		return h
	}
	duda := func(texto string, citas ...string) {
		if citas == nil {
			citas = []string{}
		}
		d.Desconocido = append(d.Desconocido, HechoDiagnostico{texto, citas})
	}
	mejora := func(clase int, h HechoDiagnostico, texto, porque, comprobar string) {
		d.Mejoras = append(d.Mejoras, MejoraDiagnostico{HechoDiagnostico{texto, h.Citas}, porque, comprobar, clase})
	}
	d.producto(mejora, riesgo, duda)
	d.trabajo(s, cmd, mejora, riesgo, duda)

	_, vencen, falla := decisionesHoy(ahora)
	if falla != "" {
		duda(falla)
	}
	for _, c := range vencen {
		h := riesgo("Decisión «"+c.Titulo+"»: "+c.Estado, c.Cita)
		mejora(mejoraVencida, h, "Revisar la decisión «"+c.Titulo+"»: renovarla o retirarla", c.Estado, c.Orden+" enseña la fecha nueva, o que está retirada")
	}

	if falloMapa != nil {
		duda("Arquitectura: " + falloMapa.Error())
	} else {
		d.codigo(ctx, s.Raiz(), mapa, mejora, riesgo, duda)
	}
	d.skills(s.Raiz(), cmd, mejora, riesgo, duda)

	slices.SortStableFunc(d.Mejoras, func(a, b MejoraDiagnostico) int { return a.clase - b.clase })
	d.Mejoras = tresMejoras(d.Mejoras)
	return d
}

// tresMejoras elige una de cada clase antes de repetir: tres del mismo tipo taparían lo demás.
func tresMejoras(ms []MejoraDiagnostico) []MejoraDiagnostico {
	unas, resto := []MejoraDiagnostico{}, []MejoraDiagnostico{}
	for i, m := range ms {
		if i == 0 || ms[i-1].clase != m.clase {
			unas = append(unas, m)
		} else {
			resto = append(resto, m)
		}
	}
	unas = append(unas, resto...)
	return unas[:min(3, len(unas))]
}

type (
	anotarMejora = func(clase int, h HechoDiagnostico, texto, porque, comprobar string)
	anotarRiesgo = func(texto string, citas ...string) HechoDiagnostico
	anotarDuda   = func(texto string, citas ...string)
)

func (d *Diagnostico) producto(mejora anotarMejora, riesgo anotarRiesgo, duda anotarDuda) {
	r, err := resumeProduct("")
	if err != nil {
		duda("Mapa del producto: " + err.Error())
		return
	}
	d.Revision = cmp.Or(d.Revision, r.Revision)
	for _, c := range r.Claims {
		citas := citasDe(c.Sources)
		switch {
		case c.State == "conflicting" || c.Kind == "conflict":
			h := riesgo(c.Text, citas...)
			mejora(mejoraConflicto, h, "Resolver la contradicción: "+c.Text, "Dos fuentes del proyecto dicen cosas distintas", "Las dos citas dicen lo mismo y una prueba falla si vuelven a separarse")
		case c.Kind == "recommendation":
			mejora(mejoraRecomendada, HechoDiagnostico{Citas: citas}, c.Text, "La recomendó la última lectura del producto. Es una hipótesis", "Escribe antes qué se vería distinto, y míralo en las citas después del cambio")
		case c.State == "unknown" || c.State == "hypothesis":
			duda(c.Text, citas...)
		case c.Kind == "capability" || c.Kind == "process":
			d.Hace = append(d.Hace, HechoDiagnostico{c.Text, citas})
		}
	}
	for _, v := range r.Review {
		duda("Hay que volver a mirar esta afirmación del mapa ("+v.ID+"): cambió lo que citaba", citasDe(v.Sources)...)
	}
	if len(r.Claims)+len(r.Review) == 0 {
		duda("No hay mapa del producto guardado: qué hace sale solo del README")
	}
	if len(r.Claims) == 0 {
		mejora(mejoraMapa, HechoDiagnostico{Citas: []string{"README.md:1"}}, "Pedir a Atena el mapa del producto y guardarlo", "Sin él, cada pregunta sobre el producto se responde desde cero", identidad.Comando()+" producto --retomar devuelve «reviewed»")
	}
}

func (d *Diagnostico) trabajo(s app.Encargos, cmd string, mejora anotarMejora, riesgo anotarRiesgo, duda anotarDuda) {
	ms, _, err := s.Studio()
	if err != nil {
		duda("Misiones: " + err.Error())
		return
	}
	for _, m := range ms {
		cita, ver := "encargo:"+m.ID, cmd+" encargo ver "+m.ID
		switch {
		case m.Ilegible:
			duda("No se puede leer el encargo "+m.ID, cita)
		case m.Detenida && !m.Terminada:
			causa := cmp.Or(m.Causa, m.Bloqueo, m.Estado)
			h := riesgo("«"+m.Titulo+"» está parada: "+causa, cita)
			mejora(mejoraParada, h, "Resolver o cancelar «"+m.Titulo+"»", causa, ver+" ya no dice que está detenida")
		case m.TuTurno && m.Terminada:
			h := riesgo("«"+m.Titulo+"» está terminada y sin integrar: cuanto más espere, más fácil es que choque", cita)
			mejora(mejoraEntregada, h, "Decidir si se integra «"+m.Titulo+"»", "El trabajo ya está hecho y todavía no le sirve a nadie", "git branch --contains "+cmp.Or(m.Commit, "COMMIT")+" nombra la rama principal, o la misión consta como descartada")
		}
	}
	if len(ms) == 0 {
		duda("No hay misiones registradas: no se sabe cuánto cuesta un cambio aquí")
	}
}

func (d *Diagnostico) codigo(ctx context.Context, raiz string, mapa arquitectura.Mapa, mejora anotarMejora, riesgo anotarRiesgo, duda anotarDuda) {
	if len(d.Hace) == 0 {
		if texto, linea := arquitectura.Resumen(ctx, raiz); texto != "" {
			d.Hace = append(d.Hace, HechoDiagnostico{"Según el README: " + texto, []string{fmt.Sprintf("README.md:%d", linea)}})
		} else {
			duda("Qué hace el producto: no hay mapa ni un README que lo cuente")
		}
	}
	usan := map[string]int{}
	for _, r := range mapa.Relaciones {
		usan[r.A]++
	}
	solos, err := arquitectura.SinPruebas(ctx, raiz, mapa)
	if err != nil {
		duda("Qué partes tienen pruebas: " + err.Error())
	}
	slices.SortStableFunc(solos, func(a, b arquitectura.Componente) int {
		return cmp.Or(usan[b.ID]-usan[a.ID], b.Lineas-a.Lineas)
	})
	for _, c := range solos[:min(3, len(solos))] {
		cita := c.Ruta
		if len(c.Funciones) > 0 {
			cita = fmt.Sprintf("%s:%d", c.Funciones[0].Ruta, c.Funciones[0].Linea)
		}
		h := riesgo(fmt.Sprintf("No encontré pruebas de %s por su carpeta ni por su nombre. Líneas: %d. Otras partes que la usan: %d", c.Ruta, c.Lineas, usan[c.ID]), cita)
		mejora(mejoraPrueba, h, "Escribir la primera prueba de "+c.Ruta, fmt.Sprintf("Otras partes que dependen de ella: %d", usan[c.ID]), "La prueba nueva falla si se rompe a propósito lo que hay en "+cita)
	}
	if n := len(solos) - 3; n > 0 {
		duda(fmt.Sprintf("Otras %d partes tampoco tienen pruebas reconocibles", n))
	}
	for _, o := range mapa.Omitido {
		duda("Sin leer en la arquitectura: " + o)
	}
}

func (d *Diagnostico) skills(raiz, cmd string, mejora anotarMejora, riesgo anotarRiesgo, duda anotarDuda) {
	hs, err := habilidades.Listar(raiz)
	if err != nil {
		duda("Skills: " + err.Error())
		return
	}
	for _, h := range hs {
		if h.Origen == "personal" || h.Estado != habilidades.Problemas {
			continue // las personales no son de este producto
		}
		r := riesgo("La skill "+h.Nombre+" tiene problemas: "+h.Motivo, "skill:"+h.Nombre)
		mejora(mejoraSkill, r, "Arreglar o retirar la skill "+h.Nombre, h.Motivo, cmd+" skills comprobar ya no la nombra")
	}
}

// diagnosticoAqui abre la carpeta actual. Lo usan la orden y las pruebas.
func diagnosticoAqui(ctx context.Context) (Diagnostico, error) {
	s, err := app.AbrirEncargos()
	if err != nil {
		return Diagnostico{}, err
	}
	if err := os.Chdir(s.Raiz()); err != nil {
		return Diagnostico{}, err
	}
	var p paginaStudio
	p.elegir(s, baseDe(s.Raiz()), "")
	nombre := baseDe(s.Raiz())
	for _, x := range p.Proyectos {
		if x.Ruta == s.Raiz() {
			nombre = x.Nombre
		}
	}
	mapa, falla := arquitectura.Leer(ctx, s.Raiz())
	return diagnosticar(ctx, nombre, s, mapa, falla, time.Now()), nil
}

func baseDe(ruta string) string { return ruta[strings.LastIndex(ruta, "/")+1:] }

func runDiagnostico(args []string, out, errs io.Writer) int {
	enJSON := slices.Equal(args, []string{"--json"})
	var d Diagnostico
	var err error
	if len(args) > 0 && !enJSON {
		err = errors.New(strings.ReplaceAll(strings.TrimSpace(usoDiagnostico), "orq2", identidad.Comando()))
	} else {
		ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
		defer cancel()
		d, err = diagnosticoAqui(ctx)
	}
	if err == nil && enJSON {
		enc := json.NewEncoder(out)
		enc.SetEscapeHTML(false)
		enc.SetIndent("", "  ")
		err = enc.Encode(d)
	} else if err == nil {
		d.mostrar(out)
	}
	if err != nil {
		fmt.Fprintln(errs, identidad.Comando()+" diagnostico:", err)
		return 1
	}
	return 0
}

const maxHechos = 5 // por apartado en la terminal; --json los da todos

func (d Diagnostico) mostrar(out io.Writer) {
	fmt.Fprintf(out, "%s · commit %s\n", unaLinea(d.Proyecto, 60), cmp.Or(d.Revision[:min(12, len(d.Revision))], app.Desconocido))
	lista := func(titulo, vacio string, hs []HechoDiagnostico) {
		fmt.Fprintln(out, "\n"+titulo)
		if len(hs) == 0 {
			fmt.Fprintln(out, "  "+vacio)
		}
		for _, h := range hs[:min(maxHechos, len(hs))] {
			fmt.Fprintln(out, "  - "+unaLinea(h.Texto, 240)+citadas(h.Citas))
		}
		if n := len(hs) - maxHechos; n > 0 {
			fmt.Fprintf(out, "  … y %d más con --json\n", n)
		}
	}
	lista("Qué hace", "Desconocido.", d.Hace)
	lista("Qué está en riesgo", "Nada que estas comprobaciones vean. No quiere decir que no haya riesgos.", d.Riesgos)
	lista("Qué no se sabe", "Nada pendiente en lo que se miró.", d.Desconocido)
	fmt.Fprintln(out, "\nMejoras candidatas")
	if len(d.Mejoras) == 0 {
		fmt.Fprintln(out, "  Ninguna sale de los datos.")
	}
	for i, m := range d.Mejoras {
		fmt.Fprintf(out, "  %d. %s%s\n     Por qué: %s\n     Cómo comprobarla: %s\n", i+1, unaLinea(m.Texto, 240), citadas(m.Citas), unaLinea(m.Porque, 240), unaLinea(m.Comprobar, 240))
	}
	fmt.Fprintln(out, "\nSon hechos ordenados por una regla fija. Cuál conviene lo valora Atena contigo: /cthulhu qué conviene mejorar")
}

func citadas(cs []string) string {
	if len(cs) == 0 {
		return ""
	}
	return " [" + unaLinea(strings.Join(cs, ", "), 160) + "]"
}
