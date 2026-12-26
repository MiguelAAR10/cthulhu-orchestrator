package cli

import (
	"context"
	"fmt"
	"io"
	"strings"
	"time"

	"orq/internal/config"
	"orq/internal/cuentas"
	"orq/internal/equipo"
	"orq/internal/orqdir"
	"orq/internal/state"
)

// detectarCuentas consulta la máquina y deja la detección en su estado, para el Studio.
func detectarCuentas(root string) ([]cuentas.Cuenta, config.Config, error) {
	cfg, err := config.Cargar(root)
	if err != nil {
		return nil, cfg, err
	}
	cs := cuentas.Detectar(context.Background(), equipo.Sondas(cfg.Equipo))
	return cs, cfg, cuentas.Guardar(state.Dir(), cs)
}

func runCuentas(args []string, stdout, stderr io.Writer) int {
	comoJSON := len(args) == 1 && args[0] == "--json"
	if len(args) > 1 || len(args) == 1 && !comoJSON {
		fmt.Fprintln(stderr, "uso: cthulhu cuentas [--json]")
		return 1
	}
	root, _ := orqdir.Root()
	cs, _, err := detectarCuentas(root)
	if err != nil {
		fmt.Fprintln(stderr, "cthulhu:", err)
		return 1
	}
	if comoJSON {
		return salidaJSON(stdout, cuentas.Cache{Comprobado: time.Now().UTC().Truncate(time.Second), Cuentas: cs})
	}
	fmt.Fprintln(stdout, "🔑 Cuentas en esta máquina (solo consultas de estado; nada de login, logout ni claves)")
	for _, c := range cs {
		fmt.Fprint(stdout, lineaCuenta(c))
	}
	return 0
}

func lineaCuenta(c cuentas.Cuenta) string {
	marca := "🟢"
	switch {
	case !c.Disponible():
		marca = "🔴"
	case c.Sesion != cuentas.SesionAbierta:
		marca = "🟡"
	}
	ruta := "no instalado"
	if c.Instalado {
		ruta = c.Ruta
		if !c.EnPath {
			ruta += " (fuera del PATH)"
		}
	}
	modelos := cuentas.Desconocido
	if len(c.Modelos) > 0 {
		modelos = strings.Join(c.Modelos, ", ")
	}
	s := fmt.Sprintf("%s %-7s %s\n    sesión %s · plan %s · cuota %s · modelos %s\n", marca, c.Proveedor, ruta, c.Sesion, c.Plan, c.Cuota, modelos)
	if por := c.PorQueNo(); por != "" {
		s += "    no disponible: " + por + "\n"
	} else if c.Motivo != "" {
		s += "    " + c.Motivo + "\n"
	}
	return s
}

func salidaJSON(w io.Writer, v any) int {
	if escribirJSON(w, v) != nil {
		return 1
	}
	return 0
}

const usoEquipo = "uso: cthulhu equipo proponer [--json] | aprobar | ver [--json]"

func runEquipo(args []string, stdin io.Reader, stdout, stderr io.Writer) int {
	if len(args) == 0 || len(args) > 2 || len(args) == 2 && args[1] != "--json" || args[0] == "aprobar" && len(args) != 1 {
		fmt.Fprintln(stderr, usoEquipo)
		return 1
	}
	comoJSON := len(args) == 2
	root, err := orqdir.Root()
	if err != nil {
		fmt.Fprintln(stderr, "cthulhu: equipo es de un proyecto: entra en su carpeta:", err)
		return 1
	}
	switch args[0] {
	case "proponer":
		perfil, err := equipo.LeerPerfil(root)
		if err != nil {
			fmt.Fprintln(stderr, "cthulhu:", err)
			return 1
		}
		cs, cfg, err := detectarCuentas(root)
		if err != nil {
			fmt.Fprintln(stderr, "cthulhu:", err)
			return 1
		}
		pr := equipo.Proponer(cs, cfg.Equipo, perfil)
		if err = equipo.GuardarPropuesta(root, pr); err != nil {
			fmt.Fprintln(stderr, "cthulhu:", err)
			return 1
		}
		if comoJSON {
			return salidaJSON(stdout, pr)
		}
		fmt.Fprint(stdout, pr.Tarjeta())
		fmt.Fprintln(stdout, "👉 ¿Lo apruebas? En tu terminal: cthulhu equipo aprobar")
		return 0
	case "aprobar":
		// El sí es del Owner, en su terminal: un agente no aprueba su propio equipo.
		if err := soloOwner(stdin); err != nil {
			fmt.Fprintln(stderr, "cthulhu:", err)
			return 1
		}
		pr, err := equipo.Aprobar(root, time.Now())
		if err != nil {
			fmt.Fprintln(stderr, "cthulhu:", err)
			return 1
		}
		fmt.Fprintf(stdout, "✅ Equipo aprobado y guardado en %s\n", equipo.RutaEquipo(root))
		fmt.Fprint(stdout, pr.Tarjeta())
		return 0
	case "ver":
		pr, ok, err := equipo.Leer(root)
		if err != nil {
			fmt.Fprintln(stderr, "cthulhu:", err)
			return 1
		}
		if comoJSON {
			if !ok {
				return salidaJSON(stdout, nil)
			}
			return salidaJSON(stdout, pr)
		}
		if !ok {
			fmt.Fprintln(stdout, "Este proyecto no tiene equipo: corre `cthulhu equipo proponer` y apruébalo.")
			return 0
		}
		fmt.Fprintf(stdout, "Aprobado el %s\n%s", pr.Aprobado.Local().Format("2006-01-02 15:04"), pr.Tarjeta())
		return 0
	}
	fmt.Fprintln(stderr, usoEquipo)
	return 1
}
