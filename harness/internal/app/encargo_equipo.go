package app

import (
	"context"
	"fmt"

	"orq/internal/config"
	"orq/internal/cuentas"
	"orq/internal/diario"
)

// revalidarRevisor comprueba, en cada inicio de la revisión, que la cuenta del revisor efectivo
// tiene la sesión confirmada: una sesión que no se puede confirmar no cuenta. Si el revisor del
// equipo cayó y su respaldo está confirmado, revisa el respaldo y el diario lo anota; si el respaldo
// ya está en uso, se revalida igual. Si no queda ninguno, la misión se para con el motivo. Sin
// equipo, o con el revisor pedido en la tarjeta, decide la persona y no hay nada que revalidar.
func (s Encargos) revalidarRevisor(ctx context.Context, e *EstadoEncargo) error {
	p := e.Propuesta
	if !p.Equipo {
		return nil
	}
	cfg, err := config.Cargar(s.root)
	if err != nil {
		return err
	}
	if e.RespaldoEnUso != "" {
		if r := cuentaDe(ctx, cfg, e.RespaldoEnUso); !r.Disponible() {
			return fmt.Errorf("el respaldo %s, que revisa porque cayó el revisor del equipo, tampoco está disponible (%s): abre su sesión o vuelve a proponer el equipo", e.RespaldoEnUso, r.PorQueNo())
		}
		return nil
	}
	principal, _ := p.revisor()
	c := cuentaDe(ctx, cfg, principal)
	if c.Disponible() {
		return nil
	}
	if p.RespaldoRevisor == "" {
		return fmt.Errorf("la cuenta de %s, revisor del equipo, no está disponible (%s) y el equipo no tiene respaldo: abre su sesión o vuelve a proponer el equipo", principal, c.PorQueNo())
	}
	if r := cuentaDe(ctx, cfg, p.RespaldoRevisor); !r.Disponible() {
		return fmt.Errorf("ni %s (%s) ni su respaldo %s (%s) están disponibles: abre una de las dos sesiones", principal, c.PorQueNo(), p.RespaldoRevisor, r.PorQueNo())
	}
	return e.anotar(diario.Evento{Paso: "respaldo", A: p.RespaldoRevisor,
		Detalle: fmt.Sprintf("la cuenta de %s no está disponible (%s): revisa su respaldo, %s", principal, c.PorQueNo(), p.RespaldoRevisor)})
}

// cuentaDe detecta una cuenta con el catálogo cerrado. Un proveedor que el catálogo no sabe
// detectar no queda confirmado: no está disponible.
func cuentaDe(ctx context.Context, cfg config.Config, proveedor string) cuentas.Cuenta {
	if cs := cuentas.Detectar(ctx, []string{proveedor}, cfg.ModelosConocidos()); len(cs) == 1 {
		return cs[0]
	}
	return cuentas.Cuenta{Proveedor: proveedor, Instalado: true, EnPath: true, Sesion: cuentas.SesionNoSeSabe, Motivo: "Cthulhu no sabe comprobar esa cuenta"}
}
