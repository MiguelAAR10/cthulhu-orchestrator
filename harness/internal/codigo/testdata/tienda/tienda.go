// Package tienda es la «Tienda de ejemplo»: un módulo mínimo para probar el índice de código.
package tienda

import "errors"

// Pedido es lo que compra un cliente.
type Pedido struct{ Total int }

// Pago cobra un importe.
type Pago interface{ Cobrar(int) error }

// Tarjeta es un Pago.
type Tarjeta struct{}

// Cobrar valida el importe antes de cobrarlo.
func (Tarjeta) Cobrar(n int) error { return validar(n) }

var errNegativo = errors.New("importe negativo")

func validar(n int) error {
	positivo := func() bool { return n >= 0 } // cierre local: no es una llamada sin resolver
	if !positivo() {
		return errNegativo
	}
	return nil
}

// Cerrar cobra por interfaz: el índice no sabe qué Pago atiende la llamada.
func Cerrar(p Pedido, pago Pago) error { return pago.Cobrar(p.Total) }

// Confirmar valida y cobra con tarjeta.
func Confirmar(p Pedido) error {
	if err := validar(p.Total); err != nil {
		return err
	}
	return Tarjeta{}.Cobrar(p.Total)
}

// acciones guarda validar como valor.
var acciones = map[string]func(int) error{"validar": validar}

// Ejecutar llama a una función guardada como valor: sin resolver.
func Ejecutar(nombre string, n int) error { return acciones[nombre](n) }
