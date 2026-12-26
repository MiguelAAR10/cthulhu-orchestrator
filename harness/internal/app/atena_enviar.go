package app

import (
	"context"
	"errors"
	"fmt"
	"path/filepath"
	"strings"
	"unicode"
	"unicode/utf8"

	"orq/internal/diario"
	"orq/internal/gitx"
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
	// ErrQuizasAtena: Herdr falló o venció después de empezar a escribir. Pudo llegar o no.
	ErrQuizasAtena = errors.New("no sé si llegó: mira la sesión de Atena antes de repetirlo")
)

// ValidarMensajeAtena exige texto con algo escrito, de 2.000 caracteres como mucho y sin
// caracteres de control salvo el salto de línea, ni de formato invisibles (U+202E, U+200B, U+FEFF,
// etiquetas U+E00xx…), que esconderían texto al modelo. Solo se permite U+200D, el de los emojis.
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
		if r != 0x200d && unicode.Is(unicode.Cf, r) {
			return fmt.Errorf("%w: lleva un carácter invisible de formato (U+%04X)", ErrMensajeAtena, r)
		}
	}
	return nil
}

// EnviarAAtena escribe el texto, con el prefijo del Studio, en la sesión de Herdr de Atena del
// proyecto: la única cuyo nombre empieza por «atena» y cuya carpeta es del repositorio de raiz (no de
// uno anidado dentro). Si no hay exactamente una, o su nombre se repite en otra parte de Herdr, no
// envía. Las líneas se unen en una sola, para que ninguna llegue sin el prefijo. Devuelve la sesión.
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
		if _, _, ok := deProyecto(ps, a.Carpeta); ok && strings.HasPrefix(strings.ToLower(a.Nombre), "atena") && mismoRepo(ctx, a.Carpeta, ps[0].Ruta) {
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
	linea := UnaLinea(texto)
	resumen := linea
	if utf8.RuneCountInString(resumen) > 80 { // en el diario, solo el principio de lo largo
		resumen = string([]rune(resumen)[:80]) + "…"
	}
	anotar := func(resultado string) error {
		return diario.Anotar(diario.Ruta(filepath.Join(raiz, ".orq")), diario.Evento{Tipo: "studio", Paso: "atena", Actor: "owner", Resultado: resultado,
			Detalle: "mensaje a " + nombre + ": " + resumen, Datos: map[string]any{"caracteres": utf8.RuneCountInString(texto)}})
	}
	// Herdr pudo escribir parte o todo antes de fallar o vencer: no se sabe si llegó.
	if err := d.Avisar(ctx, nombre, PrefijoStudio+linea); err != nil {
		if e := anotar("desconocido"); e != nil {
			return nombre, fmt.Errorf("%w (%v); tampoco se pudo anotar en el diario: %v", ErrQuizasAtena, err, e)
		}
		return nombre, fmt.Errorf("%w (%v)", ErrQuizasAtena, err)
	}
	if err := anotar("ok"); err != nil {
		return nombre, fmt.Errorf("enviado a %s, pero no se pudo anotar en el diario: %w", nombre, err)
	}
	return nombre, nil
}

// UnaLinea junta las líneas con « · » y quita las vacías: un panel sin pegado entre corchetes
// tomaría cada línea como un envío y la segunda llegaría sin «[Studio] ».
func UnaLinea(texto string) string {
	var partes []string
	for _, l := range strings.Split(texto, "\n") {
		if l = strings.TrimSpace(l); l != "" {
			partes = append(partes, l)
		}
	}
	return strings.Join(partes, " · ")
}

// mismoRepo dice si carpeta es del repositorio cuya raíz es raiz, y no de uno anidado dentro.
func mismoRepo(ctx context.Context, carpeta, raiz string) bool {
	comun, err := gitx.Salida(ctx, carpeta, "rev-parse", "--path-format=absolute", "--git-common-dir")
	if err != nil {
		return false
	}
	suya := filepath.Dir(comun)
	if r, err := filepath.EvalSymlinks(suya); err == nil {
		suya = r
	}
	return suya == raiz
}
