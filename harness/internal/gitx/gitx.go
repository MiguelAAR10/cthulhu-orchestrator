// Package gitx corre git con tiempo máximo. Es el único lugar que ejecuta el binario git por orq.
package gitx

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os/exec"
	"slices"
	"strings"
	"syscall"
	"time"
)

// Limite corta un git colgado (credenciales, red, un hook que no vuelve).
const Limite = 60 * time.Second

// comando stops child processes too, including a credential helper holding an output pipe.
func comando(ctx context.Context, dir string, args ...string) *exec.Cmd {
	// Git puede avisar sobre injertos incluso al leer /dev/null.
	cmd := exec.CommandContext(ctx, "git", append([]string{"-c", "advice.graftFileDeprecated=false", "-c", "core.commitGraph=false", "-c", "maintenance.autoDetach=false", "-c", "gc.autoDetach=false"}, args...)...)
	cmd.Dir = dir
	// The caller selects the repository. Keep user and system configuration for credentials.
	env := slices.DeleteFunc(cmd.Environ(), func(entry string) bool {
		key, _, _ := strings.Cut(entry, "=")
		switch key {
		case "GIT_DIR", "GIT_COMMON_DIR", "GIT_WORK_TREE", "GIT_IMPLICIT_WORK_TREE", "GIT_PREFIX",
			"GIT_OBJECT_DIRECTORY", "GIT_ALTERNATE_OBJECT_DIRECTORIES", "GIT_INDEX_FILE", "GIT_NAMESPACE",
			"GIT_SHALLOW_FILE", "GIT_REPLACE_REF_BASE", "GIT_GRAFT_FILE", "GIT_NO_REPLACE_OBJECTS",
			"GIT_CONFIG", "GIT_CONFIG_PARAMETERS", "GIT_CONFIG_COUNT":
			return true
		}
		return false
	})
	cmd.Env = append(env, "GIT_NO_REPLACE_OBJECTS=1", "GIT_GRAFT_FILE=/dev/null")
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	cmd.Cancel = func() error { return syscall.Kill(-cmd.Process.Pid, syscall.SIGKILL) }
	// En un slice con la CPU frenada, 100 ms no siempre alcanzan para leer lo que Git ya escribió.
	cmd.WaitDelay = 2 * time.Second
	return cmd
}

func plazo(ctx context.Context) (context.Context, context.CancelFunc) {
	if _, ok := ctx.Deadline(); ok {
		return context.WithCancel(ctx)
	}
	return context.WithTimeout(ctx, Limite)
}

func sinRespuesta(args []string) error {
	return fmt.Errorf("git %s: sin respuesta antes del plazo (resultado desconocido)", strings.Join(args, " "))
}

// Salida corre `git args...` con dir como directorio de trabajo y devuelve la salida sin espacios finales.
func Salida(ctx context.Context, dir string, args ...string) (string, error) {
	ctx, cancel := plazo(ctx)
	defer cancel()
	cmd := comando(ctx, dir, args...)
	out, err := cmd.CombinedOutput()
	s := strings.TrimSpace(string(out))
	if ctx.Err() != nil {
		return s, sinRespuesta(args)
	}
	if err != nil {
		if s == "" {
			return s, fmt.Errorf("git %s: %w", strings.Join(args, " "), err)
		}
		return s, fmt.Errorf("git %s: %s", strings.Join(args, " "), s)
	}
	return s, nil
}

// seguro son los ajustes con que orq corre git en el repo principal: sin monitor de archivos ni
// ganchos (un worker de una versión anterior pudo dejarlos en .git/config) y sin pedir credenciales.
var seguro = []string{"-c", "core.fsmonitor=false", "-c", "core.hooksPath=/dev/null", "-c", "protocol.ext.allow=never"}

// Principal corre git en el repo principal (de confianza) con los ajustes seguros.
func Principal(ctx context.Context, root string, args ...string) (string, error) {
	return Salida(ctx, root, append(append([]string{}, seguro...), args...)...)
}

// Dueno corre git en el checkout del dueño dejando activos sus ganchos: es la única orden que
// cambia sus archivos (el avance rápido al publicar).
func Dueno(ctx context.Context, root string, args ...string) (string, error) {
	return Salida(ctx, root, append([]string{"-c", "core.fsmonitor=false"}, args...)...)
}

// ConEntrada corre git en el repo principal dándole stdin (hash-object --stdin).
func ConEntrada(ctx context.Context, root string, stdin []byte, args ...string) (string, error) {
	ctx, cancel := plazo(ctx)
	defer cancel()
	cmd := comando(ctx, root, append(append([]string{}, seguro...), args...)...)
	cmd.Stdin = bytes.NewReader(stdin)
	var errb bytes.Buffer
	cmd.Stderr = &errb
	out, err := cmd.Output()
	if ctx.Err() != nil {
		return "", sinRespuesta(args)
	}
	if err != nil {
		return "", fmt.Errorf("git %s: %s", strings.Join(args, " "), strings.TrimSpace(errb.String()))
	}
	return strings.TrimSpace(string(out)), nil
}

// Archivo devuelve el comando `git archive <sha>` del repo principal, para conectar su salida a una caja.
func Archivo(ctx context.Context, root, sha string) *exec.Cmd {
	cmd := comando(ctx, root, append(append([]string{}, seguro...), "archive", "--format=tar", sha)...)
	cmd.WaitDelay = 2 * time.Second
	return cmd
}

// Codigo corre git en el repo principal y distingue «salió con 1» (respuesta: no) de un fallo.
func Codigo(ctx context.Context, root string, args ...string) (salida string, codigo int, err error) {
	ctx, cancel := plazo(ctx)
	defer cancel()
	cmd := comando(ctx, root, append(append([]string{}, seguro...), args...)...)
	out, errRun := cmd.CombinedOutput()
	s := strings.TrimSpace(string(out))
	if ctx.Err() != nil {
		return s, -1, sinRespuesta(args)
	}
	var ee *exec.ExitError
	if errors.As(errRun, &ee) {
		return s, ee.ExitCode(), nil
	}
	if errRun != nil {
		return s, -1, fmt.Errorf("git %s: %v", strings.Join(args, " "), errRun)
	}
	return s, 0, nil
}

// EsAncestro reports whether a is contained in b.
func EsAncestro(ctx context.Context, root, a, b string) (bool, error) {
	if err := RechazarSuperficial(ctx, root); err != nil {
		return false, err
	}
	_, code, err := Codigo(ctx, root, "merge-base", "--is-ancestor", a, b)
	if err != nil {
		return false, err
	}
	switch code {
	case 0:
		return true, nil
	case 1:
		return false, nil
	default:
		return false, fmt.Errorf("git merge-base --is-ancestor %s %s: código %d", a, b, code)
	}
}

// RechazarSuperficial requires a repository with complete parent history.
func RechazarSuperficial(ctx context.Context, root string) error {
	out, err := Principal(ctx, root, "rev-parse", "--is-shallow-repository")
	if err != nil {
		return err
	}
	if out != "false" {
		return errors.New("se requiere un repositorio no superficial")
	}
	return nil
}

// Bytes devuelve la salida exacta de git en el repo principal (el contenido de un archivo en un commit).
func Bytes(ctx context.Context, root string, args ...string) ([]byte, error) {
	ctx, cancel := plazo(ctx)
	defer cancel()
	cmd := comando(ctx, root, append(append([]string{}, seguro...), args...)...)
	var errb bytes.Buffer
	cmd.Stderr = &errb
	out, err := cmd.Output()
	if ctx.Err() != nil {
		return nil, sinRespuesta(args)
	}
	if err != nil {
		return nil, fmt.Errorf("git %s: %s", strings.Join(args, " "), strings.TrimSpace(errb.String()))
	}
	return out, nil
}
