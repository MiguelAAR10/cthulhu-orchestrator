// Package inventario reserva existencias de la tienda de ejemplo.
package inventario

import "tienda"

// Reservar confirma el pedido en otro paquete del módulo.
func Reservar(p tienda.Pedido) error { return tienda.Confirmar(p) }
