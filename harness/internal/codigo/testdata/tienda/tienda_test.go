package tienda

import "testing"

func TestConfirmar(t *testing.T) {
	if err := Confirmar(Pedido{Total: 3}); err != nil {
		t.Fatal(err)
	}
}

func TestNada(t *testing.T) {}
