// Package cuentas detecta qué agentes hay en la máquina: si están instalados, si tienen sesión,
// qué modelos dicen tener y su plan. Solo corre consultas de estado que no cambian nada; de su
// salida lee los patrones pedidos y la descarta. Nunca guarda ni enseña lo que no sea eso.
package cuentas

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"sync"
	"time"
)

// Desconocido es lo que se dice cuando no se puede saber.
const Desconocido = "desconocido"

// Estados de la sesión.
const (
	SesionAbierta  = "abierta"
	SesionCerrada  = "cerrada"
	SesionNoSeSabe = Desconocido
)

// Sonda es cómo se detecta un proveedor.
type Sonda struct {
	Nombre        string
	CLI           string
	Rutas         []string // ~/ es la carpeta personal
	Sesion        []string
	SesionAbierta string
	SesionCerrada string
	Plan          string
	Modelos       []string
	ModeloLinea   string
}

// Cuenta es lo que se sabe de un proveedor en esta máquina.
type Cuenta struct {
	Proveedor  string    `json:"proveedor"`
	Instalado  bool      `json:"instalado"`
	Ruta       string    `json:"ruta,omitempty"`    // el binario encontrado
	EnPath     bool      `json:"en_path"`           // el motor lo lanza por su nombre: fuera del PATH no puede
	Sesion     string    `json:"sesion"`            // abierta, cerrada o desconocido
	Motivo     string    `json:"motivo,omitempty"`  // por qué no está disponible o no se sabe
	Plan       string    `json:"plan"`              // o desconocido
	Modelos    []string  `json:"modelos,omitempty"` // vacío: desconocido
	Cuota      string    `json:"cuota"`             // desconocido: ninguna CLI la da sin abrir una sesión
	Comprobado time.Time `json:"comprobado"`
}

// Disponible: instalado, lanzable por su nombre y sin sesión cerrada. Una sesión que no se puede
// saber no descarta la cuenta; la tarjeta lo dice.
func (c Cuenta) Disponible() bool { return c.Instalado && c.EnPath && c.Sesion != SesionCerrada }

// PorQueNo explica, en una frase, por qué no está disponible ("" si lo está).
func (c Cuenta) PorQueNo() string {
	switch {
	case !c.Instalado:
		return "no está instalado"
	case !c.EnPath:
		return "está en " + c.Ruta + " pero fuera del PATH: el motor no lo puede lanzar"
	case c.Sesion == SesionCerrada:
		return "sin sesión abierta"
	}
	return ""
}

// Plazo de cada consulta.
var Plazo = 20 * time.Second

// Detectar consulta todas las sondas a la vez y las devuelve por nombre.
func Detectar(ctx context.Context, sondas []Sonda) []Cuenta {
	out := make([]Cuenta, len(sondas))
	var wg sync.WaitGroup
	for i, s := range sondas {
		wg.Add(1)
		go func() {
			defer wg.Done()
			out[i] = detectar(ctx, s)
		}()
	}
	wg.Wait()
	sort.Slice(out, func(i, j int) bool { return out[i].Proveedor < out[j].Proveedor })
	return out
}

func detectar(ctx context.Context, s Sonda) Cuenta {
	c := Cuenta{Proveedor: s.Nombre, Sesion: SesionNoSeSabe, Plan: Desconocido, Cuota: Desconocido, Comprobado: time.Now().UTC().Truncate(time.Second)}
	if ruta, err := exec.LookPath(s.CLI); err == nil {
		c.Instalado, c.EnPath, c.Ruta = true, true, ruta
	} else {
		casa, _ := os.UserHomeDir()
		for _, r := range s.Rutas {
			if strings.HasPrefix(r, "~/") {
				if casa == "" {
					continue
				}
				r = filepath.Join(casa, r[2:])
			}
			if st, err := os.Stat(r); err == nil && !st.IsDir() && st.Mode()&0o111 != 0 {
				c.Instalado, c.Ruta = true, r
				break
			}
		}
	}
	if !c.Instalado {
		c.Motivo = "no está instalado"
		return c
	}
	if len(s.Sesion) == 0 {
		c.Motivo = "sin consulta de sesión configurada"
	} else {
		salida, err := consultar(ctx, c.Ruta, s.Sesion)
		switch {
		case coincide(s.SesionCerrada, salida):
			c.Sesion = SesionCerrada
		case coincide(s.SesionAbierta, salida):
			c.Sesion = SesionAbierta
		case err != nil:
			c.Motivo = "la consulta de sesión falló (" + err.Error() + ")"
		default:
			c.Motivo = "la consulta de sesión no dice si hay sesión"
		}
		if s.Plan != "" {
			if m := regexp.MustCompile(s.Plan).FindSubmatch(salida); len(m) > 1 {
				c.Plan = string(m[1])
			}
		}
	}
	if len(s.Modelos) > 0 && s.ModeloLinea != "" && c.Sesion != SesionCerrada {
		if salida, err := consultar(ctx, c.Ruta, s.Modelos); err == nil {
			for _, m := range regexp.MustCompile(s.ModeloLinea).FindAllSubmatch(salida, -1) {
				c.Modelos = append(c.Modelos, string(m[1]))
			}
		}
	}
	return c
}

func coincide(patron string, salida []byte) bool {
	return patron != "" && regexp.MustCompile(patron).Match(salida)
}

// consultar corre una consulta de estado sin entrada, fuera de cualquier proyecto y con plazo.
func consultar(ctx context.Context, bin string, args []string) ([]byte, error) {
	ctx, cancel := context.WithTimeout(ctx, Plazo)
	defer cancel()
	cmd := exec.CommandContext(ctx, bin, args...)
	cmd.Dir = os.TempDir()
	var out bytes.Buffer
	cmd.Stdout, cmd.Stderr = &out, &out
	err := cmd.Run()
	if ctx.Err() != nil {
		return out.Bytes(), errors.New("sin respuesta en " + Plazo.String())
	}
	var ee *exec.ExitError
	if errors.As(err, &ee) {
		return out.Bytes(), fmt.Errorf("exit %d", ee.ExitCode())
	}
	return out.Bytes(), err
}

// Cache es la última detección de esta máquina, para quien no debe lanzar procesos (el Studio).
type Cache struct {
	Comprobado time.Time `json:"comprobado"`
	Cuentas    []Cuenta  `json:"cuentas"`
}

// RutaCache vive en el estado de la máquina, nunca en un proyecto.
func RutaCache(dir string) string { return filepath.Join(dir, "cuentas.json") }

// Guardar deja la detección en dir.
func Guardar(dir string, cs []Cuenta) error {
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return err
	}
	raw, err := json.MarshalIndent(Cache{Comprobado: time.Now().UTC().Truncate(time.Second), Cuentas: cs}, "", "  ")
	if err != nil {
		return err
	}
	tmp := RutaCache(dir) + ".tmp"
	if err = os.WriteFile(tmp, append(raw, '\n'), 0o600); err != nil {
		return err
	}
	return os.Rename(tmp, RutaCache(dir))
}

// Leer devuelve la última detección guardada.
func Leer(dir string) (Cache, error) {
	var c Cache
	raw, err := os.ReadFile(RutaCache(dir))
	if err != nil {
		return c, err
	}
	return c, json.Unmarshal(raw, &c)
}
