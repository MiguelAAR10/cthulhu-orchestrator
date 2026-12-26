// Package rota no compila: el índice queda parcial.
package rota

// Usa llama a algo que no existe.
func Usa() { noExiste() }

// Sola no tiene llamadores.
func Sola() {}
