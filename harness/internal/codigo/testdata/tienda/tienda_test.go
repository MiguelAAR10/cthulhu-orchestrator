package tienda

import "testing"

func TestConfirmar(t *testing.T) {
	if err := Confirmar(Pedido{Total: 3}); err != nil {
		t.Fatal(err)
	}
}

func TestNada(t *testing.T) {}

// TestRegistrar solo llega a Notificar a través de la tabla: cobertura posible, no directa.
func TestRegistrar(t *testing.T) { Registrar() }

// TestSub llama a Notificar dentro de una subprueba: t.Run invoca el literal.
func TestSub(t *testing.T) {
	t.Run("notificar", func(t *testing.T) { Notificar() })
}

// pagoFalso solo existe en las pruebas y también atiende Pago.
type pagoFalso struct{}

func (pagoFalso) Cobrar(int) error { return nil }

func TestCerrar(t *testing.T) {
	if err := Cerrar(Pedido{}, pagoFalso{}); err != nil {
		t.Fatal(err)
	}
}
