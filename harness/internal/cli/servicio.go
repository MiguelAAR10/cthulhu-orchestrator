package cli

import (
	"bufio"
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"os/exec"
	"os/user"
	"path/filepath"
	"strings"
	"time"

	"orq/internal/config"
	"orq/internal/identidad"
	"orq/internal/orqdir"
	"orq/internal/proyectos"
)

const usoServicio = `  orq2 servicio ver [--studio [--puerto N]]        qué haría al encender la máquina y qué hay instalado. No cambia nada
  orq2 servicio instalar [--studio [--puerto N]] | quitar   solo desde la terminal del responsable
`

const (
	marcaServicio  = "# Creado por «cthulhu servicio instalar». Se quita con «cthulhu servicio quitar».\n"
	unidadReanudar = "cthulhu-reanudar.service"
	unidadStudio   = "cthulhu-studio-arranque.service"
)

type unidadServicio struct{ nombre, texto string }

func runServicio(args []string, in io.Reader, out, errs io.Writer) int {
	if err := servicio(args, in, out); err != nil {
		fmt.Fprintln(errs, identidad.Comando()+" servicio:", err)
		return 1
	}
	return 0
}

func servicio(args []string, in io.Reader, out io.Writer) error {
	uso := errors.New(strings.ReplaceAll(strings.TrimSpace(usoServicio), "orq2", identidad.Comando()))
	if len(args) == 0 {
		return uso
	}
	cmd := args[0]
	fs := flag.NewFlagSet("servicio", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	studio := fs.Bool("studio", false, "")
	puerto := fs.Int("puerto", 13150, "")
	if fs.Parse(args[1:]) != nil || fs.NArg() > 0 || *puerto < 1 || *puerto > 65535 {
		return uso
	}
	if (cmd == "quitar" || cmd == "reanudar") && len(args) > 1 {
		return uso
	}
	switch cmd {
	case "reanudar": // interno: lo llama la unidad
		return servicioReanudar(out)
	case "ver", "instalar", "quitar":
	default:
		return uso
	}
	if cmd != "ver" {
		if err := soloOwner(in); err != nil {
			return err
		}
	}
	dir, err := carpetaUnidades()
	if err != nil {
		return err
	}
	if cmd == "quitar" {
		return servicioQuitar(dir, in, out)
	}
	unidades, err := unidadesServicio(*studio, *puerto)
	if err != nil {
		return err
	}
	if err = mostrarServicio(dir, unidades, out); err != nil || cmd == "ver" {
		return err
	}
	return servicioInstalar(dir, unidades, in, out)
}

func carpetaUnidades() (string, error) {
	base, err := os.UserConfigDir()
	return filepath.Join(base, "systemd", "user"), err
}

// citarUnidad protege un valor de las reglas de systemd: comillas, barras, % y $.
func citarUnidad(v string, orden bool) (string, error) {
	if strings.ContainsFunc(v, func(r rune) bool { return r < ' ' || r == 0x7f }) {
		return "", fmt.Errorf("%q tiene caracteres de control y no puede ir en una unidad", v)
	}
	v = strings.NewReplacer(`\`, `\\`, `"`, `\"`, "%", "%%").Replace(v)
	if orden {
		v = strings.ReplaceAll(v, "$", "$$")
	}
	return `"` + v + `"`, nil
}

// unidadesServicio describe los archivos. La lista de proyectos no va dentro: se lee al arrancar, así
// que dar de alta o de baja uno no obliga a reinstalar.
func unidadesServicio(studio bool, puerto int) ([]unidadServicio, error) {
	bin, err := os.Executable()
	if err != nil {
		return nil, err
	}
	cfg, err := config.Cargar("")
	if err != nil {
		return nil, err
	}
	if strings.ContainsAny(cfg.Encargo.Slice, " \t\r\n%") || !strings.HasSuffix(cfg.Encargo.Slice, ".slice") {
		return nil, errors.New("encargo.slice inválido")
	}
	if bin, err = citarUnidad(bin, true); err != nil {
		return nil, err
	}
	entorno := ""
	// El arranque no lee tu perfil de terminal: sin este PATH no encontraría git, claude ni tus herramientas.
	for _, v := range []string{"PATH", "XDG_CONFIG_HOME", "XDG_STATE_HOME", "ORQ_CONFIG", "ORQ_LIMITS", "ORQ_STATE", "CTHULHU_ESTADO"} {
		if val := os.Getenv(v); val != "" {
			q, err := citarUnidad(v+"="+val, false)
			if err != nil {
				return nil, err
			}
			entorno += "Environment=" + q + "\n"
		}
	}
	entorno += "Environment=ORQ_NOMBRE=orq2\n"
	comun := "Slice=" + cfg.Encargo.Slice + "\nWorkingDirectory=%h\n" + entorno
	us := []unidadServicio{{unidadReanudar, marcaServicio + `[Unit]
Description=Cthulhu retoma lo aprobado que se quedó sin motor

[Service]
Type=oneshot
TimeoutStartSec=15min
` + comun + "ExecStart=" + bin + ` servicio reanudar

[Install]
WantedBy=default.target
`}}
	if studio {
		us = append(us, unidadServicio{unidadStudio, marcaServicio + fmt.Sprintf(`[Unit]
Description=Cthulhu Studio, solo lectura, en 127.0.0.1:%d
StartLimitIntervalSec=300
StartLimitBurst=5

[Service]
Restart=on-failure
RestartSec=10
`, puerto) + comun + fmt.Sprintf("ExecStart=%s studio --puerto %d\n", bin, puerto) + `
[Install]
WantedBy=default.target
`})
	}
	return us, nil
}

// estadoUnidad distingue un archivo nuestro de uno ajeno, que nunca se pisa ni se borra.
func estadoUnidad(ruta string) (texto string, existe, nuestra bool, err error) {
	fi, err := os.Lstat(ruta)
	if os.IsNotExist(err) {
		return "", false, false, nil
	}
	if err != nil {
		return "", true, false, err
	}
	if !fi.Mode().IsRegular() {
		return "", true, false, nil
	}
	raw, err := os.ReadFile(ruta)
	return string(raw), true, strings.HasPrefix(string(raw), marcaServicio), err
}

func mostrarServicio(dir string, us []unidadServicio, out io.Writer) error {
	for _, u := range us {
		ruta := filepath.Join(dir, u.nombre)
		actual, existe, nuestra, err := estadoUnidad(ruta)
		if err != nil {
			return err
		}
		estado := "sin instalar"
		switch {
		case existe && !nuestra:
			estado = "hay otro archivo con ese nombre que no es de Cthulhu"
		case existe && actual == u.texto:
			estado = "instalada, igual que esta"
		case existe:
			estado = "instalada, distinta de esta"
		}
		fmt.Fprintf(out, "== %s · %s\n%s\n", ruta, estado, u.texto)
	}
	if len(us) == 1 {
		if _, existe, nuestra, _ := estadoUnidad(filepath.Join(dir, unidadStudio)); existe && nuestra {
			fmt.Fprintf(out, "Studio también está instalado: %s. Míralo con --studio.\n", unidadStudio)
		}
	}
	ps, err := proyectos.Listar()
	fmt.Fprintf(out, "Al encender la máquina retomaría lo aprobado en %d proyectos dados de alta", len(ps))
	for i, p := range ps {
		sep := ", "
		if i == 0 {
			sep = ": "
		}
		fmt.Fprint(out, sep, p.Nombre)
	}
	fmt.Fprintln(out, ". La lista se lee en cada arranque.")
	if err != nil {
		fmt.Fprintln(out, "Aviso:", err)
	}
	fmt.Fprintln(out, permanencia())
	return nil
}

// permanencia dice si systemd arranca las unidades del usuario sin que nadie entre.
func permanencia() string {
	u, err := user.Current()
	if err != nil {
		return "No se pudo comprobar si arranca sin que entres a la máquina."
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	raw, err := exec.CommandContext(ctx, "loginctl", "show-user", u.Uid, "--property=Linger", "--value").Output()
	switch v := strings.TrimSpace(string(raw)); {
	case err == nil && v == "yes":
		return "Arranca aunque nadie entre a la máquina (linger activo)."
	case err == nil && v == "no":
		return "Ojo: sin linger solo arranca cuando entras a la máquina. Para cambiarlo: loginctl enable-linger"
	}
	return "Desconocido si arranca sin que entres. Compruébalo con: loginctl show-user " + u.Username + " --property=Linger"
}

func systemdUsuario(args ...string) error {
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	out, err := exec.CommandContext(ctx, "systemctl", append([]string{"--user"}, args...)...).CombinedOutput()
	if err != nil {
		return fmt.Errorf("systemctl --user %s: %w %s", strings.Join(args, " "), err, strings.TrimSpace(string(out)))
	}
	return nil
}

func diceSi(in io.Reader) bool {
	linea, err := bufio.NewReader(in).ReadString('\n')
	return err == nil && strings.EqualFold(strings.TrimSpace(linea), "sí")
}

func servicioInstalar(dir string, us []unidadServicio, in io.Reader, out io.Writer) error {
	for _, u := range us {
		if _, existe, nuestra, err := estadoUnidad(filepath.Join(dir, u.nombre)); err != nil {
			return err
		} else if existe && !nuestra {
			return fmt.Errorf("%s ya existe y no es de Cthulhu: no se toca", filepath.Join(dir, u.nombre))
		}
	}
	fmt.Fprint(out, "👉 Escribe «sí» para crear esos archivos y activarlos en cada arranque: ")
	if !diceSi(in) {
		return errors.New("sin tu sí, no se instaló nada")
	}
	if err := os.MkdirAll(dir, 0755); err != nil {
		return err
	}
	nombres := []string{}
	for _, u := range us {
		if err := orqdir.WriteAtomic(filepath.Join(dir, u.nombre), []byte(u.texto)); err != nil {
			return err
		}
		nombres = append(nombres, u.nombre)
	}
	if err := errors.Join(systemdUsuario("daemon-reload"), systemdUsuario(append([]string{"enable"}, nombres...)...)); err != nil {
		return fmt.Errorf("los archivos están escritos pero no activados: %w", err)
	}
	fmt.Fprintf(out, "Instalado. Actuará en el próximo arranque. Para probarlo ahora: systemctl --user start %s\n", strings.Join(nombres, " "))
	return nil
}

func servicioQuitar(dir string, in io.Reader, out io.Writer) error {
	var hay []string
	for _, n := range []string{unidadReanudar, unidadStudio} {
		_, existe, nuestra, err := estadoUnidad(filepath.Join(dir, n))
		if err != nil {
			return err
		}
		if existe && !nuestra {
			fmt.Fprintf(out, "Se conserva %s: no es de Cthulhu\n", filepath.Join(dir, n))
		} else if existe {
			hay = append(hay, n)
			fmt.Fprintln(out, "Se quita", filepath.Join(dir, n))
		}
	}
	if len(hay) == 0 {
		fmt.Fprintln(out, "No hay nada instalado")
		return nil
	}
	fmt.Fprint(out, "Las misiones en marcha siguen. 👉 Escribe «sí» para quitarlo: ")
	if !diceSi(in) {
		return errors.New("sin tu sí, no se quitó nada")
	}
	for _, n := range hay {
		if err := systemdUsuario("disable", "--now", n); err != nil {
			return err
		}
		if err := os.Remove(filepath.Join(dir, n)); err != nil {
			return err
		}
	}
	if err := systemdUsuario("daemon-reload"); err != nil {
		return err
	}
	fmt.Fprintln(out, "Quitado")
	return nil
}

// servicioReanudar corre «encargo reanudar» en cada proyecto, por separado: uno roto no frena a otro.
func servicioReanudar(out io.Writer) error {
	if err := noEsResponsable(); err != nil {
		return err
	}
	bin, err := os.Executable()
	if err != nil {
		return err
	}
	ps, fallos := proyectos.Listar()
	for _, p := range ps {
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
		cmd := exec.CommandContext(ctx, bin, "encargo", "reanudar")
		cmd.Dir, cmd.Env = p.Ruta, append(os.Environ(), "PWD="+p.Ruta)
		raw, err := cmd.CombinedOutput()
		cancel()
		fmt.Fprintf(out, "%s: %s\n", p.Nombre, strings.TrimSpace(string(raw)))
		if err != nil {
			fallos = errors.Join(fallos, fmt.Errorf("%s: %w", p.Nombre, err))
		}
	}
	if len(ps) == 0 && fallos == nil {
		fmt.Fprintln(out, "No hay proyectos dados de alta")
	}
	return fallos
}
