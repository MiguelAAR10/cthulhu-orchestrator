package cli

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"io"
	"strings"

	"orq/internal/app"
	"orq/internal/identidad"
)

func runPublicar(args []string, in io.Reader, out, errs io.Writer) int {
	if err := publicar(args, in, out); err != nil {
		fmt.Fprintln(errs, identidad.Comando()+" publicar:", err)
		return 1
	}
	return 0
}

func publicar(args []string, in io.Reader, out io.Writer) error {
	c := identidad.Comando()
	if len(args) != 2 {
		return fmt.Errorf("usa %s publicar preparar ID | aprobar HUELLA | ver ID", c)
	}
	ctx, id := context.Background(), args[1]
	var tarjeta app.Publicacion
	switch args[0] {
	case "preparar", "ver":
	case "aprobar":
		// Quién aprueba se decide desde donde está, antes de pasar a la carpeta del proyecto.
		err := soloOwner(in)
		if err != nil {
			return err
		}
		if tarjeta, err = app.LeerPublicacion(id); err != nil {
			return err
		}
		id = tarjeta.Encargo
	default:
		return fmt.Errorf("usa %s publicar preparar ID | aprobar HUELLA | ver ID", c)
	}
	s, err := app.AbrirEncargosDe(id)
	if err != nil {
		return err
	}
	switch args[0] {
	case "preparar":
		p, err := s.PrepararPublicacion(ctx, id)
		if err != nil {
			return err
		}
		fmt.Fprint(out, p.Tarjeta(), "No se ha subido nada. Si estás de acuerdo, en tu terminal: ", c, " publicar aprobar ", p.Huella(), "\n")
	case "ver":
		texto, err := s.VerPublicacion(ctx, id)
		if err != nil {
			return err
		}
		fmt.Fprint(out, texto)
	case "aprobar":
		pr, err := s.AprobarPublicacion(ctx, tarjeta, func(p app.Publicacion) error {
			fmt.Fprint(out, p.Tarjeta(), "👉 Escribe «sí» para subir la rama y abrir el PR en borrador: ")
			linea, err := bufio.NewReader(in).ReadString('\n')
			if err != nil || !strings.EqualFold(strings.TrimSpace(linea), "sí") {
				return errors.New("sin aprobación, no se subió nada")
			}
			return nil
		})
		if err != nil {
			return err
		}
		if pr.Existia {
			fmt.Fprintln(out, "Ya había un PR y no se creó otro:", pr.URL)
		} else {
			fmt.Fprintln(out, "PR en borrador abierto:", pr.URL)
		}
		fmt.Fprintln(out, "Míralo con", c, "publicar ver", id)
	}
	return nil
}
