// Package inventario reserva existencias de la tienda de ejemplo.
package inventario

import "tienda"

// Reservar confirma el pedido en otro paquete del módulo.
func Reservar(p tienda.Pedido) error { return tienda.Confirmar(p) }

// Confirmar se llama igual que tienda.Confirmar: buscar «Confirmar» es ambiguo.
func Confirmar(p tienda.Pedido) error { return tienda.Confirmar(p) }
