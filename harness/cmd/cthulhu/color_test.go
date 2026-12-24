package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
	"time"
	"unsafe"
)

// Una orden no debe preguntar nada a la terminal: tardaría 5 s y se comería lo tecleado, incluso un «sí».
func TestOrdenNoConsultaLaTerminal(t *testing.T) {
	bin := filepath.Join(t.TempDir(), "cthulhu")
	if b, err := exec.Command("go", "build", "-o", bin, ".").CombinedOutput(); err != nil {
		t.Fatal(string(b))
	}
	for _, args := range [][]string{{"version"}, {"--version"}} {
		m, err := os.OpenFile("/dev/ptmx", os.O_RDWR, 0)
		if err != nil {
			t.Skip("sin pseudoterminal:", err)
		}
		defer m.Close()
		var n, abrir uint32
		for _, c := range []struct {
			op uintptr
			v  *uint32
		}{{syscall.TIOCGPTN, &n}, {syscall.TIOCSPTLCK, &abrir}} {
			if _, _, e := syscall.Syscall(syscall.SYS_IOCTL, m.Fd(), c.op, uintptr(unsafe.Pointer(c.v))); e != 0 {
				t.Fatal(e)
			}
		}
		tty, err := os.OpenFile(fmt.Sprintf("/dev/pts/%d", n), os.O_RDWR|syscall.O_NOCTTY, 0)
		if err != nil {
			t.Fatal(err)
		}
		cmd := exec.Command(bin, args...)
		cmd.Env = append(os.Environ(), "TERM=xterm-256color", "ORQ_STATE="+t.TempDir())
		cmd.Stdin, cmd.Stdout, cmd.Stderr = tty, tty, tty
		cmd.SysProcAttr = &syscall.SysProcAttr{Setsid: true, Setctty: true}
		inicio := time.Now()
		if err := cmd.Run(); err != nil {
			t.Fatal(err)
		}
		tardo := time.Since(inicio)
		buf := make([]byte, 4096)
		k, _ := m.Read(buf)
		tty.Close()
		if out := string(buf[:k]); strings.Contains(out, "\x1b") || !strings.Contains(out, "revision=") || tardo > 4*time.Second {
			t.Errorf("%v tardó %s y escribió %q", args, tardo, out)
		}
	}
}
