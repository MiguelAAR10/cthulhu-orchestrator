package config

import "strings"

// Talla da el tamaño con que se dibuja a un agente según su modelo: s, m, l o xl. Uno que no se
// conoce queda en m. Vive aquí porque ningún otro paquete nombra modelos.
func Talla(modelo string) string {
	modelo = strings.ToLower(modelo)
	talla := "m"
	for _, t := range [][2]string{{"sin modelo", "s"}, {"haiku", "s"}, {"sonnet", "m"}, {"opus", "l"}, {"fable", "xl"}} {
		if strings.Contains(modelo, t[0]) {
			talla = t[1]
		}
	}
	return talla
}
