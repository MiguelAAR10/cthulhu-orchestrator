package inventario_test

import (
	"testing"

	"tienda"
	"tienda/inventario"
)

func TestReservar(t *testing.T) {
	if err := inventario.Reservar(tienda.Pedido{Total: 1}); err != nil {
		t.Fatal(err)
	}
}
