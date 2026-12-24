// Package sincolor evita que una orden con argumentos pregunte el color a la terminal.
//
// Bubble Tea lo pregunta al cargarse, antes de main. Si la terminal no contesta, espera 5 s y se
// pierde lo tecleado. Con TERM=dumb no pregunta. Este paquete solo importa «os» a propósito: Go
// inicializa por orden de ruta lo que ya tiene listas sus dependencias, y así va antes que
// «os/signal», que Bubble Tea necesita. TestOrdenNoConsultaLaTerminal vigila que siga siendo así.
package sincolor

import "os"

var term, habia = os.LookupEnv("TERM")

func init() {
	if len(os.Args) > 1 {
		os.Setenv("TERM", "dumb")
	}
}

// Restaurar devuelve TERM a su valor, para la orden y los procesos que lance.
func Restaurar() {
	if habia {
		os.Setenv("TERM", term)
	} else {
		os.Unsetenv("TERM")
	}
}
