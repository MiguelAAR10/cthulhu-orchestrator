package tienda

// Guardar crea un literal que llama a Auditar, pero nunca lo invoca.
func Guardar() {
	g := func() { Auditar() }
	_ = g
}

// Devolver devuelve un callback sin invocarlo.
func Devolver() func() { return func() { Auditar() } }

// Auditar solo aparece dentro de literales que no se ven invocar.
func Auditar() {}

var tabla = map[string]func(){}

// Registrar guarda Notificar en una tabla sin llamarla.
func Registrar() { tabla["n"] = Notificar }

// Notificar solo se guarda como valor.
func Notificar() {}

// Reasignar: f nace como literal, pero se reasigna antes de llamarla.
func Reasignar(otra func()) {
	f := func() {}
	f = otra
	f()
}

// CerrarDos cobra dos veces por interfaz, en dos sitios.
func CerrarDos(p Pedido, pago Pago) error {
	_ = pago.Cobrar(p.Total)
	return pago.Cobrar(p.Total)
}

// Caja es genérica: atiende Getter solo cuando se instancia con int.
type Caja[T any] struct{ v T }

// Get devuelve lo guardado.
func (c Caja[T]) Get() T { return c.v }

// Getter da un entero.
type Getter interface{ Get() int }

// Leer llama por interfaz.
func Leer(g Getter) int { return g.Get() }

// UsarCaja instancia Caja[int].
func UsarCaja() int { return Leer(Caja[int]{v: 1}) }
