// Package aviso muestra una notificación de escritorio de Windows desde WSL (powershell.exe).
// Es lo único que funciona para avisar al Owner cuando no mira ningún panel.
package aviso

import (
	"context"
	"encoding/base64"
	"fmt"
	"os"
	"os/exec"
	"strings"
	"time"
	"unicode/utf16"
)

// LimiteGlobo es lo que cabe en el texto de un globo de Windows (NotifyIcon.BalloonTipText).
const LimiteGlobo = 255

// rutaPowershell se usa cuando powershell.exe no está en el PATH (un proceso sin el PATH de Windows).
const rutaPowershell = "/mnt/c/Windows/System32/WindowsPowerShell/v1.0/powershell.exe"

// Argumentos arma la llamada a powershell.exe. El script viaja en -EncodedCommand (UTF-16LE en
// base64): comillas, $() y acentos del texto no pueden salirse de la cadena de PowerShell.
func Argumentos(titulo, texto string) []string {
	if r := []rune(texto); len(r) > LimiteGlobo {
		texto = string(r[:LimiteGlobo-1]) + "…"
	}
	q := func(s string) string { return "'" + strings.ReplaceAll(s, "'", "''") + "'" }
	script := "[reflection.assembly]::loadwithpartialname('System.Windows.Forms')|out-null; " +
		"$n=New-Object System.Windows.Forms.NotifyIcon; $n.Icon=[System.Drawing.SystemIcons]::Information; $n.Visible=$true; " +
		"$n.ShowBalloonTip(10000," + q(titulo) + "," + q(texto) + ",[System.Windows.Forms.ToolTipIcon]::Info); Start-Sleep 11; $n.Dispose()"
	u := utf16.Encode([]rune(script))
	b := make([]byte, 2*len(u))
	for i, c := range u {
		b[2*i], b[2*i+1] = byte(c), byte(c>>8)
	}
	return []string{"-NoProfile", "-EncodedCommand", base64.StdEncoding.EncodeToString(b)}
}

// Windows muestra la notificación y espera a que el globo se cierre (unos 11 s, como mucho 40).
func Windows(titulo, texto string) error {
	ps, err := exec.LookPath("powershell.exe")
	if err != nil {
		if _, errS := os.Stat(rutaPowershell); errS != nil {
			return fmt.Errorf("no se encontró powershell.exe: %w", err)
		}
		ps = rutaPowershell
	}
	ctx, cancel := context.WithTimeout(context.Background(), 40*time.Second)
	defer cancel()
	out, err := exec.CommandContext(ctx, ps, Argumentos(titulo, texto)...).CombinedOutput()
	if err != nil {
		return fmt.Errorf("powershell.exe: %v: %s", err, strings.TrimSpace(string(out)))
	}
	return nil
}
