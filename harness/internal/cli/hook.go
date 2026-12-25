package cli

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	"orq/internal/app"
	"orq/internal/gate"
	"orq/internal/identidad"
	"orq/internal/orqdir"
)

const usoHook = `  orq2 hook instalar              en esta carpeta, .claude/settings.local.json: el «sí» del chat aprueba
  orq2 hook prompt                interno: lo llama Claude Code al enviar un mensaje
`

func runHook(args []string, stdin io.Reader, stdout, stderr io.Writer) int {
	switch {
	case len(args) == 1 && args[0] == "prompt":
		hookPrompt(stdin, stdout)
		return 0 // nunca bloquea la conversación
	case len(args) == 1 && args[0] == "instalar":
		path, err := instalarHook()
		if err != nil {
			fmt.Fprintln(stderr, "hook:", err)
			return 1
		}
		fmt.Fprintln(stdout, "Hook instalado en", path)
		return 0
	}
	fmt.Fprint(stderr, usoHook)
	return 1
}

func hookPrompt(stdin io.Reader, stdout io.Writer) {
	var p app.PromptChat
	if json.NewDecoder(stdin).Decode(&p) != nil {
		return
	}
	// Antes de leer nada: las comprobaciones cambian de carpeta.
	quien := noEsResponsable()
	if quien == nil && gate.IsWorker(p.Carpeta) {
		quien = errors.New("esta carpeta es de un worker")
	}
	interactiva := sesionInteractiva(os.Getppid())
	if quien == nil {
		quien = interactiva
	}
	if quien != nil {
		if len(p.Mensaje) < 60 && pareceSi.MatchString(p.Mensaje) {
			fmt.Fprintln(stdout, "Cthulhu: si este mensaje respondía a una tarjeta, no aprobó nada: "+quien.Error())
		} else if interactiva == nil { // un trabajador en su terminal también se llena
			avisarContexto(p, true, stdout)
		}
		return
	}
	app.AnotarHoras(p) // solo la hora, para «medir»
	reanudarAlHablar(stdout)
	id, err := app.RegistrarSi(p)
	switch {
	case err != nil:
		fmt.Fprintln(stdout, "Cthulhu: el «sí» no aprobó nada: "+err.Error()+". Explícalo y no construyas.")
	case id != "":
		fmt.Fprintf(stdout, "Cthulhu: el responsable aprobó la tarjeta %s. Ejecuta ahora `%s encargo aprobar %s --chat`. Si falla, no está aprobada: di el motivo.\n", id, binario(), id)
	}
	// Un sí va solo: con otra petición al lado, el modelo podría atender esa y no la tarjeta.
	avisarContexto(p, id == "" && err == nil && !pareceSi.MatchString(p.Mensaje), stdout)
}

func avisarContexto(p app.PromptChat, avisar bool, stdout io.Writer) {
	if aviso := app.AvisoContexto(p, os.Getenv("HERDR_PANE_ID"), avisar); aviso != "" {
		fmt.Fprintln(stdout, aviso)
	}
}

var pareceSi = regexp.MustCompile(`(?i)^\s*s[ií]([\s,.!]|$)`)

func binario() string {
	bin, err := os.Executable()
	if err != nil {
		return identidad.Comando()
	}
	return bin
}

// sesionInteractiva mira al proceso que llamó al hook. Claude lo lanza directamente, sin shell:
// si el padre es otro, alguien imita el aviso. Con -p, o sin terminal, no hay nadie tecleando.
var sesionInteractiva = func(pid int) error {
	raw, err := os.ReadFile(fmt.Sprintf("/proc/%d/cmdline", pid))
	if err != nil {
		return errors.New("no se pudo comprobar qué sesión envió el mensaje")
	}
	entrada, _ := os.Readlink(fmt.Sprintf("/proc/%d/fd/0", pid))
	return esInteractiva(strings.Split(strings.TrimSuffix(string(raw), "\x00"), "\x00"), entrada)
}

var flagPrint = regexp.MustCompile(`^(-[a-zA-Z]*p[a-zA-Z]*|--print(=.*)?)$`)

func esInteractiva(argv []string, entrada string) error {
	if filepath.Base(argv[0]) != "claude" {
		return errors.New("el aviso no viene directamente de Claude Code")
	}
	if slices.ContainsFunc(argv[1:], flagPrint.MatchString) || !strings.HasPrefix(entrada, "/dev/pts/") && !strings.HasPrefix(entrada, "/dev/tty") {
		return errors.New("la sesión no es interactiva")
	}
	return nil
}

// instalarHook añade el aviso sin tocar el resto. Va en settings.local.json porque nombra la ruta
// de este binario en esta máquina.
func instalarHook() (string, error) {
	cwd, err := os.Getwd()
	if err != nil {
		return "", err
	}
	if home, err := os.UserHomeDir(); err != nil || cwd == home {
		return "", errors.New("se instala en la carpeta de un proyecto, nunca en la personal")
	}
	path := filepath.Join(cwd, ".claude", "settings.local.json")
	ajustes := map[string]any{}
	raw, err := os.ReadFile(path)
	if err != nil && !os.IsNotExist(err) {
		return "", err
	}
	if err == nil {
		if err = json.Unmarshal(raw, &ajustes); err != nil {
			return "", fmt.Errorf("%s: %w", path, err)
		}
	}
	if ajustes["hooks"] == nil {
		ajustes["hooks"] = map[string]any{}
	}
	hooks, ok := ajustes["hooks"].(map[string]any)
	if !ok {
		return "", fmt.Errorf("%s: hooks no es un objeto", path)
	}
	if hooks["UserPromptSubmit"] == nil {
		hooks["UserPromptSubmit"] = []any{}
	}
	grupos, ok := hooks["UserPromptSubmit"].([]any)
	if !ok {
		return "", fmt.Errorf("%s: UserPromptSubmit no es una lista", path)
	}
	// Una versión anterior del nuestro se sustituye.
	grupos = slices.DeleteFunc(grupos, func(g any) bool {
		texto, _ := json.Marshal(g)
		return strings.Contains(string(texto), `"args":["hook","prompt"]`)
	})
	hooks["UserPromptSubmit"] = append(grupos, map[string]any{"hooks": []any{
		map[string]any{"type": "command", "command": binario(), "args": []any{"hook", "prompt"}, "timeout": 15}}})
	if raw, err = json.MarshalIndent(ajustes, "", "  "); err != nil {
		return "", err
	}
	if err = os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		return "", err
	}
	return path, orqdir.WriteAtomic(path, append(raw, '\n'))
}
