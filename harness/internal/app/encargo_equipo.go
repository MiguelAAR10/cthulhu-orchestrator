package app

import (
	"context"
	"fmt"

	"orq/internal/config"
	"orq/internal/cuentas"
	"orq/internal/diario"
	"orq/internal/equipo"
)

// revalidarRevisor comprueba, al empezar la revisión, que la cuenta del revisor del equipo sigue
// disponible. Si cayó y el equipo aprobó un respaldo, revisa el respaldo y el diario lo anota; si
// tampoco está, la misión se para con el motivo. Sin equipo, o con el revisor pedido en la tarjeta,
// no hay nada que revalidar: decide la persona.
func (s Encargos) revalidarRevisor(ctx context.Context, e *EstadoEncargo) error {
	p := e.Propuesta
	if !p.Equipo || e.RespaldoEnUso != "" {
		return nil
	}
	cfg, err := config.Cargar(s.root)
	if err != nil {
		return err
	}
	principal, _ := p.revisor()
	c, conocida := cuentaDe(ctx, cfg.Equipo, principal)
	if !conocida || c.Disponible() {
		return nil
	}
	if p.RespaldoRevisor == "" {
		return fmt.Errorf("la cuenta de %s, revisor del equipo, no está disponible (%s) y el equipo no tiene respaldo: abre su sesión o vuelve a proponer el equipo", principal, c.PorQueNo())
	}
	r, conocidaR := cuentaDe(ctx, cfg.Equipo, p.RespaldoRevisor)
	if conocidaR && !r.Disponible() {
		return fmt.Errorf("ni %s (%s) ni su respaldo %s (%s) están disponibles: abre una de las dos sesiones", principal, c.PorQueNo(), p.RespaldoRevisor, r.PorQueNo())
	}
	return e.anotar(diario.Evento{Paso: "respaldo", A: p.RespaldoRevisor,
		Detalle: fmt.Sprintf("la cuenta de %s no está disponible (%s): revisa su respaldo, %s", principal, c.PorQueNo(), p.RespaldoRevisor)})
}

// cuentaDe detecta una cuenta de la tabla; conocida es false si la tabla no la nombra.
func cuentaDe(ctx context.Context, t config.Equipo, proveedor string) (cuentas.Cuenta, bool) {
	for _, s := range equipo.Sondas(t) {
		if s.Nombre == proveedor {
			return cuentas.Detectar(ctx, []cuentas.Sonda{s})[0], true
		}
	}
	return cuentas.Cuenta{}, false
}
