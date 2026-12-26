package app

import (
	"context"
	"errors"
	"fmt"
	"path/filepath"
	"strings"
	"unicode/utf8"

	"orq/internal/diario"
	"orq/internal/terminal/herdr"
)

// PrefijoStudio marca lo que llega a Atena desde el Studio.
const PrefijoStudio = "[Studio] "

// MaxMensajeAtena es lo más largo que acepta el Studio, en caracteres.
const MaxMensajeAtena = 2000

// Errores de un envío a Atena. Ninguno envía nada.
var (
	ErrMensajeAtena = errors.New("mensaje no válido")
	ErrSinAtena     = errors.New("no hay una única sesión de Atena")
)

// ValidarMensajeAtena exige texto con algo escrito, de 2.000 caracteres como mucho y sin
// caracteres de control salvo el salto de línea.
func ValidarMensajeAtena(texto string) error {
	switch {
	case !utf8.ValidString(texto):
		return fmt.Errorf("%w: no es texto UTF-8", ErrMensajeAtena)
	case strings.TrimSpace(texto) == "":
		return fmt.Errorf("%w: está vacío", ErrMensajeAtena)
	case utf8.RuneCountInString(texto) > MaxMensajeAtena:
		return fmt.Errorf("%w: pasa de %d caracteres", ErrMensajeAtena, MaxMensajeAtena)
	}
	for _, r := range texto {
		if r != '\n' && (r < 0x20 || r == 0x7f || r >= 0x80 && r < 0xa0 || r == 0x2028 || r == 0x2029) {
			return fmt.Errorf("%w: lleva un carácter de control (U+%04X)", ErrMensajeAtena, r)
		}
	}
	return nil
}

// EnviarAAtena escribe el texto, con el prefijo del Studio, en la sesión de Herdr de Atena del
// proyecto: la única cuyo nombre empieza por «atena» y cuya carpeta está dentro de raiz. Si no hay
// exactamente una, o su nombre se repite en otra parte de Herdr, no envía. Devuelve la sesión.
func EnviarAAtena(ctx context.Context, raiz, texto string) (string, error) {
	return enviarAAtena(ctx, herdr.Nuevo(), raiz, texto)
}

func enviarAAtena(ctx context.Context, d *herdr.Driver, raiz, texto string) (string, error) {
	if err := ValidarMensajeAtena(texto); err != nil {
		return "", err
	}
	as, err := d.Agentes(ctx)
	if err != nil {
		_, motivo := motivoHerdr(err)
		return "", fmt.Errorf("%w: %s", ErrSinAtena, motivo)
	}
	ps := raicesReales([]ProyectoConexion{{Nombre: filepath.Base(raiz), Ruta: raiz}})
	var suyas []herdr.Agente
	mismoNombre := map[string]int{}
	for _, a := range as {
		mismoNombre[a.Nombre]++
		if _, _, ok := deProyecto(ps, a.Carpeta); ok && strings.HasPrefix(strings.ToLower(a.Nombre), "atena") {
			suyas = append(suyas, a)
		}
	}
	switch {
	case len(suyas) == 0:
		return "", fmt.Errorf("%w: no hay ninguna sesión de Atena abierta en este proyecto", ErrSinAtena)
	case len(suyas) > 1:
		return "", fmt.Errorf("%w: hay %d sesiones de Atena en este proyecto y no sé a cuál escribir", ErrSinAtena, len(suyas))
	case mismoNombre[suyas[0].Nombre] > 1:
		return "", fmt.Errorf("%w: el nombre %q se repite en Herdr y el mensaje podría llegar a otra sesión", ErrSinAtena, suyas[0].Nombre)
	}
	nombre := suyas[0].Nombre
	if err := d.Avisar(ctx, nombre, PrefijoStudio+texto); err != nil {
		return "", err
	}
	resumen := texto
	if utf8.RuneCountInString(resumen) > 80 { // en el diario, solo el principio de lo largo
		resumen = string([]rune(resumen)[:80]) + "…"
	}
	if err := diario.Anotar(diario.Ruta(filepath.Join(raiz, ".orq")), diario.Evento{Tipo: "studio", Paso: "atena", Actor: "owner", Resultado: "ok",
		Detalle: "mensaje a " + nombre + ": " + resumen, Datos: map[string]any{"caracteres": utf8.RuneCountInString(texto)}}); err != nil {
		return nombre, fmt.Errorf("enviado a %s, pero no se pudo anotar en el diario: %w", nombre, err)
	}
	return nombre, nil
}
