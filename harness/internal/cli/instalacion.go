package cli

import (
	"context"
	"crypto/sha256"
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime/debug"
	"slices"
	"strings"
	"time"

	"orq/internal/app"
	"orq/internal/config"
	"orq/internal/identidad"
	"orq/internal/limits"
)

const usoInstalacion = `  orq2 revisar-instalacion         qué falta para trabajar y la orden exacta. No cambia nada
`

// huellasSkill es la skill con la que se compiló este binario, archivo por archivo. La escribe
// scripts/huella-skill.sh, y una prueba falla si se queda atrás.
//
//go:embed huella_skill.txt
var huellasSkill string

type revision struct {
	Nombre, Estado string
	Falta          bool
	Orden          string // para copiar; vacía si no hay una sola orden
}

func runInstalacion(args []string, out, errs io.Writer) int {
	if len(args) > 0 {
		fmt.Fprint(errs, usoInstalacion)
		return 2
	}
	faltan := 0
	for _, r := range []revision{revisarGit(), revisarClaude(), revisarLimites(), revisarSlice(), revisarHook(), revisarSkill()} {
		marca := "bien "
		if r.Falta {
			marca = "FALTA"
			faltan++
		}
		fmt.Fprintf(out, "%s  %-8s %s\n", marca, r.Nombre, r.Estado)
		if r.Orden != "" {
			fmt.Fprintf(out, "       Arréglalo con:\n         %s\n", strings.ReplaceAll(r.Orden, "\n", "\n         "))
		}
	}
	if faltan == 0 {
		fmt.Fprintln(out, "\nNo falta nada de lo que se mira aquí. No se comprueba que Claude tenga la sesión iniciada.")
		return 0
	}
	fmt.Fprintf(out, "\n%s. No se cambió nada.\n", plural(faltan, "cosa por arreglar", "cosas por arreglar"))
	return 1
}

func version1(nombre string) (string, error) {
	path, err := exec.LookPath(nombre)
	if err != nil {
		return "", err
	}
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	raw, err := exec.CommandContext(ctx, path, "--version").Output()
	linea, _, _ := strings.Cut(strings.TrimSpace(string(raw)), "\n")
	return linea, err
}

func revisarGit() revision {
	v, err := version1("git")
	switch {
	case errors.Is(err, exec.ErrNotFound):
		return revision{"git", "no está en el PATH", true, "sudo apt install git"}
	case err != nil:
		return revision{"git", "está, pero no responde: " + err.Error(), true, "git --version"}
	}
	return revision{"git", v, false, ""}
}

func revisarClaude() revision {
	v, err := version1("claude")
	switch {
	case errors.Is(err, exec.ErrNotFound):
		return revision{"claude", "Claude Code no está en el PATH", true, "npm install -g @anthropic-ai/claude-code"}
	case err != nil:
		return revision{"claude", "está, pero no responde: " + err.Error(), true, "claude --version"}
	}
	return revision{"claude", v, false, ""}
}

func revisarLimites() revision {
	path := limits.DefaultPath()
	_, err := limits.Load(path)
	switch {
	case err == nil:
		return revision{"límites", path, false, ""}
	case !errors.Is(err, os.ErrNotExist):
		return revision{"límites", err.Error() + ". Corrige ese archivo", true, ""}
	}
	return revision{"límites", "falta " + path + ", y sin él ningún agente arranca. Ajusta los GB a tu disco", true,
		"mkdir -p " + enComillas(filepath.Dir(path)) + " && printf '%s\\n' '" + `{"min_free_gb":{"/":20},"scratch":{"paths":["~/.local/state/orq2/scratch"],"quota_gb":20,"critical_free_gb":10},"state_max_age_hours":24}` + "' > " + enComillas(path)}
}

// revisarSlice mira el tope de memoria. Systemd inventa un slice sin tope cuando nadie lo define.
func revisarSlice() revision {
	nombre := "cthulhu.slice"
	if raiz, err := os.Getwd(); err == nil {
		if c, err := config.Cargar(raiz); err == nil && c.Encargo.Slice != "" {
			nombre = c.Encargo.Slice
		}
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	raw, err := exec.CommandContext(ctx, "systemctl", "--user", "show", nombre, "-p", "MemoryMax", "-p", "FragmentPath").Output()
	if err != nil {
		return revision{"slice", "systemd de usuario no responde, y sin él ningún agente arranca", true, "systemctl --user status"}
	}
	datos := map[string]string{}
	for l := range strings.Lines(string(raw)) {
		k, v, _ := strings.Cut(strings.TrimSpace(l), "=")
		datos[k] = v
	}
	if m := datos["MemoryMax"]; m != "" && m != "infinity" {
		return revision{"slice", nombre + ", con tope de memoria", false, ""}
	}
	if datos["FragmentPath"] != "" {
		return revision{"slice", nombre + " existe sin tope de memoria. Añade MemoryMax en [Slice]", true, "systemctl --user edit " + nombre}
	}
	return revision{"slice", nombre + " no tiene tope de memoria. Ajusta los GB a tu máquina", true,
		"mkdir -p ~/.config/systemd/user && printf '[Slice]\\nMemoryHigh=8G\\nMemoryMax=10G\\nTasksMax=1500\\n' > ~/.config/systemd/user/" + nombre + " && systemctl --user daemon-reload"}
}

func revisarHook() revision {
	orden := enComillas(binario()) + " hook instalar"
	dir, err := os.Getwd()
	if err != nil {
		return revision{"hook", "no se sabe en qué carpeta estás", true, ""}
	}
	if app.EsEjemplo(dir) {
		return revision{"hook", "esta carpeta es de ejemplo y no lo necesita", false, ""}
	}
	if _, err := os.Stat(filepath.Join(dir, ".git")); err != nil {
		return revision{"hook", "se instala por proyecto, y esta carpeta no es la principal de uno. Entra en la del tuyo y repite", true, "cd CARPETA_DEL_PROYECTO && " + orden}
	}
	orden = "cd " + enComillas(dir) + " && " + orden
	raw, err := os.ReadFile(filepath.Join(dir, ".claude", "settings.local.json"))
	if errors.Is(err, os.ErrNotExist) {
		return revision{"hook", "no está en esta carpeta: el «sí» del chat no aprobará nada", true, orden}
	}
	var a struct {
		Hooks struct {
			UserPromptSubmit []struct {
				Hooks []struct {
					Command string
					Args    []string
				}
			}
		}
	}
	if err == nil {
		err = json.Unmarshal(raw, &a)
	}
	if err != nil {
		return revision{"hook", ".claude/settings.local.json no se puede leer: " + err.Error(), true, ""}
	}
	otro := ""
	for _, g := range a.Hooks.UserPromptSubmit {
		for _, h := range g.Hooks {
			if !slices.Equal(h.Args, []string{"hook", "prompt"}) {
				continue
			}
			if h.Command == binario() {
				return revision{"hook", "instalado en esta carpeta", false, ""}
			}
			otro = h.Command
		}
	}
	if otro != "" {
		return revision{"hook", "llama a otro binario: " + otro, true, orden}
	}
	return revision{"hook", "no está en esta carpeta: el «sí» del chat no aprobará nada", true, orden}
}

func revisarSkill() revision {
	base := os.Getenv("CLAUDE_CONFIG_DIR")
	if base == "" {
		home, err := os.UserHomeDir()
		if err != nil {
			return revision{"skill", "no se sabe cuál es tu carpeta personal", true, ""}
		}
		base = filepath.Join(home, ".claude")
	}
	dir := filepath.Join(base, "skills", identidad.Cthulhu)
	distintos, err := compararSkill(dir)
	if err == nil && len(distintos) == 0 {
		return revision{"skill", "es la de este binario", false, ""}
	}
	estado := "no es la de este binario. Cambian: " + strings.Join(distintos, ", ")
	if err != nil {
		estado = "no está en " + dir
	}
	rev := revisionBinario()
	if rev == "" {
		return revision{"skill", estado + ". Este binario no dice de qué commit salió: enlaza skills/cthulhu de la misma copia con la que lo compilaste", true, ""}
	}
	destino := "~/.local/share/cthulhu-" + rev[:min(12, len(rev))]
	orden := "mkdir -p " + destino + " " + enComillas(filepath.Dir(dir)) + " && git -C REPO archive " + rev + " skills/cthulhu | tar -x -C " + destino + "\n"
	if info, err := os.Lstat(dir); err == nil && info.IsDir() { // un enlace encima de una carpeta caería dentro
		orden += "mv " + enComillas(dir) + " " + enComillas(dir+".anterior") + "\n"
	}
	return revision{"skill", estado + ". REPO es tu copia del código de Cthulhu", true, orden + "ln -sfn " + destino + "/skills/cthulhu " + enComillas(dir)}
}

func revisionBinario() string {
	if bi, ok := debug.ReadBuildInfo(); ok {
		for _, s := range bi.Settings {
			if s.Key == "vcs.revision" {
				return s.Value
			}
		}
	}
	return ""
}

// compararSkill nombra los archivos que faltan, sobran o cambiaron respecto a los de este binario.
func compararSkill(dir string) ([]string, error) {
	ents, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}
	espera := map[string]string{}
	for l := range strings.Lines(huellasSkill) {
		if h, nombre, ok := strings.Cut(strings.TrimSpace(l), "  "); ok {
			espera[nombre] = h
		}
	}
	var out []string
	for _, e := range ents {
		h, conocido := espera[e.Name()]
		delete(espera, e.Name())
		raw, err := os.ReadFile(filepath.Join(dir, e.Name()))
		if err != nil || !conocido || fmt.Sprintf("%x", sha256.Sum256(raw)) != h {
			out = append(out, e.Name())
		}
	}
	for nombre := range espera {
		out = append(out, nombre)
	}
	slices.Sort(out)
	return out, nil
}
