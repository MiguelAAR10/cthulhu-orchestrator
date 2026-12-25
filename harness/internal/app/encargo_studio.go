package app

import (
	"cmp"
	"context"
	"errors"
	"slices"
	"strings"
	"time"

	"orq/internal/gitx"
)

// MisionStudio es lo que una persona necesita para saber cómo va un encargo y qué le toca.
type MisionStudio struct {
	ID, Titulo, ParaQue, Estado, Responsable, Bloqueo string
	Evidencia, Reglas                                 []string
	Decisiones                                        []Decision
	Cambios, Commit, Rama, Informe, Proxima           string
	TuTurno, Terminada                                bool
	SinComprobar                                      int // reglas y criterios entregados sin evidencia
	Ultimo                                            time.Time
	DetalleStudio
}

const maxStudio = 30

// Studio lee los encargos sin cambiar nada. Primero va lo que espera al responsable. Devuelve
// también cuántos antiguos quedaron fuera.
func (s Encargos) Studio() ([]MisionStudio, int, error) {
	lista, err := s.Listar()
	if err != nil {
		return nil, 0, err
	}
	principal := s.principal()
	runs, _ := s.readRuns() // sin registro de agentes, ninguno figura trabajando
	guardadas, _ := s.propuestas()
	var out []MisionStudio
	for _, e := range lista {
		if e.Propuesta.Titulo == "" { // dañado: se rescata lo que aún se pueda leer, para reconocerlo
			leido, _ := s.leer(e.ID)
			e.Propuesta = leido.Propuesta
		}
		v := s.vista(e)
		v.integrada(principal, s.root)
		v.sustituida(e, guardadas)
		s.detallar(&v, e, runs)
		out = append(out, v)
	}
	out, sobran := elegirStudio(out)
	for i := range out {
		out[i].cambios(s.root)
	}
	return out, sobran, nil
}

// principal da la rama donde cuenta lo integrado. Sin saberla, nada figura como integrado.
func (s Encargos) principal() ramaPrincipal {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	p, _ := buscarPrincipal(ctx, s.root)
	return p
}

// elegirStudio ordena y recorta. Solo sobra lo que ya no espera nada de nadie.
func elegirStudio(ms []MisionStudio) ([]MisionStudio, int) {
	orden := func(m MisionStudio) int {
		switch {
		case m.TuTurno:
			return 0
		case !m.Terminada:
			return 1
		}
		return 2
	}
	slices.SortStableFunc(ms, func(a, b MisionStudio) int {
		return cmp.Or(orden(a)-orden(b), b.Ultimo.Compare(a.Ultimo))
	})
	n := len(ms)
	for n > maxStudio && orden(ms[n-1]) == 2 {
		n--
	}
	return ms[:n], len(ms) - n
}

func (s Encargos) vista(e EstadoEncargo) MisionStudio {
	p := e.Propuesta
	v := MisionStudio{ID: e.ID, Titulo: cmp.Or(p.Titulo, "Encargo ilegible"), ParaQue: p.ParaQue, Reglas: p.Reglas, Decisiones: e.Decisiones,
		Commit: e.Commit, Rama: e.Rama, Ultimo: e.ultimo, Cambios: p.Base, Proxima: "Ninguna por ahora. " + e.siguiente()}
	if e.HuellaInforme != "" {
		v.Informe = e.Informe
	}
	if e.Aprobacion != nil {
		desde := "la terminal"
		if e.Aprobacion.Via == "chat" {
			desde = "el chat"
		}
		v.Evidencia = append(v.Evidencia, "Tu sí: "+e.Aprobacion.Cuando.Local().Format("02/01 15:04")+", desde "+desde)
	}
	if e.Comprobacion != "" {
		v.Evidencia = append(v.Evidencia, "Comprobación: "+e.Comprobacion+" · "+strings.Join(p.Comando, " "))
	}
	if e.Veredicto != "" {
		v.Evidencia = append(v.Evidencia, "Revisión: "+e.Veredicto)
	}
	director := "Orquestador claude " + p.Config.Orquestador.Modelo
	switch e.Resultado {
	case "propuesto":
		v.Estado, v.Responsable, v.TuTurno = "Espera tu sí", "Tú", true
		v.Proxima = "Leer la tarjeta y decir sí o no"
		if falta := s.puedeEmpezar(e); falta != nil { // la misma regla que rechaza el sí
			v.Estado, v.Responsable, v.TuTurno, v.Bloqueo, v.Proxima = "Espera a otra tarjeta", "Cthulhu", false, falta.Error(), falta.Error()
			if errors.Is(falta, errRenovar) {
				v.Estado, v.Responsable, v.TuTurno = "Hay que ponerla al día", "Tú", true
			}
		}
	case "entregado":
		v.Estado, v.Responsable, v.TuTurno, v.Terminada = "Terminada", "Tú", true, true
		v.Proxima = e.siguiente()
		if v.SinComprobar = e.SinComprobar; v.SinComprobar > 0 {
			v.Estado = entregadoSin(v.SinComprobar)
			v.Evidencia = append(v.Evidencia, e.AvisoSinComprobar())
		}
	case descartado:
		v.Estado, v.Responsable, v.Terminada = "Descartada", "Nadie", true
		v.Bloqueo, v.Proxima = e.Motivo, "Ninguna"
	case "cancelado":
		v.Estado, v.Responsable, v.Terminada = "Cancelada", "Nadie", true
		v.Bloqueo, v.Proxima = e.Motivo, "Ninguna"
	case "bloqueado":
		v.Estado, v.Responsable, v.TuTurno = "Detenida en "+e.Etapa, "Tú", true
		v.Bloqueo, v.Proxima = e.Motivo, e.siguiente()
		if e.definitivo {
			v.Estado, v.Responsable, v.TuTurno, v.Terminada = "Cerrada en "+e.Etapa, "Nadie", false, true
		}
	case porDecidir:
		v.Estado, v.Responsable, v.Bloqueo = "Eligiendo el siguiente paso", director, e.Motivo
	default:
		v.Estado = "En " + e.Etapa
		if e.Resultado == esperandoTurno {
			v.Estado, v.Bloqueo = "Espera turno para "+e.Etapa, e.Motivo
		}
		switch e.Etapa {
		case "construir", "reparar":
			v.Responsable = "Constructor claude " + p.Config.Constructor.Modelo
		case "revisar":
			proveedor, revisor := p.revisor()
			v.Responsable = "Revisor " + proveedor + " " + revisor.Modelo
		default:
			v.Responsable = "Cthulhu"
		}
	}
	return v
}

// cambios resume el diff.
func (v *MisionStudio) cambios(root string) {
	base := v.Cambios
	v.Cambios = ""
	if v.Commit == "" {
		return
	}
	clave := claveCambios(root, base, v.Commit)
	if leido, ok := cambiosLeidos.Load(clave); ok {
		v.Cambios = leido.(string)
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	stat, err := gitx.Principal(ctx, root, "diff", "--stat", base, v.Commit, "--")
	if err != nil {
		v.Cambios = "No se pudo leer el cambio en Git"
		return
	}
	v.Cambios = strings.TrimRight(stat, "\n")
	cambiosLeidos.Store(clave, v.Cambios)
}

// sustituida quita de «Te toca» lo entregado que se volvió a proponer.
func (v *MisionStudio) sustituida(e EstadoEncargo, lista []EstadoEncargo) {
	if nueva := sustituta(e.ID, lista); nueva != "" && e.Resultado == "entregado" && v.TuTurno {
		v.TuTurno, v.Estado, v.Responsable, v.Proxima = false, "Se volvió a proponer", "Nadie", "Ninguna"
		v.Bloqueo = "La sustituye la tarjeta " + nueva + "."
	}
}

// integrada mira si lo entregado ya está en la rama principal, con la misma regla que medir.
// limpiar pide más: los commits exactos.
func (v *MisionStudio) integrada(principal ramaPrincipal, root string) {
	if v.Commit == "" || !v.Terminada || !v.TuTurno {
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if dentro, err := principal.integra(ctx, root, v.Commit); err == nil && dentro {
		v.TuTurno, v.Estado, v.Responsable, v.Proxima = false, "Integrada en "+principal.Nombre, "Nadie", "Ninguna"
	}
}
