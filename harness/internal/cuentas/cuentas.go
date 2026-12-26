// Package cuentas detecta qué agentes hay en la máquina: si están instalados, si tienen sesión, su
// plan y qué modelos dicen tener. El catálogo de sondas es cerrado y vive aquí: ejecutable, rutas
// candidatas, argumentos exactos y un analizador fijo por proveedor. Ninguna configuración lo cambia.
// Cada sonda es una consulta de estado que no modifica nada, corre con solo PATH y HOME, y de su
// salida se quedan únicamente campos permitidos: la salida cruda nunca se guarda ni se muestra.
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
	"slices"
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

// lectura es lo único que un analizador puede sacar de una salida.
type lectura struct {
	sesion  string
	plan    string
	modelos []string
}

// sonda es cerrada: no se exporta ni se construye desde fuera.
type sonda struct {
	cli      string
	rutas    []string // candidatas fijas si no está en el PATH; ~/ es la carpeta personal
	sesion   []string // argumentos exactos de la consulta de estado
	analizar func(salida []byte, exit int) lectura
}

var catalogo = map[string]sonda{
	"claude": {cli: "claude", rutas: []string{"~/.local/bin/claude"}, sesion: []string{"auth", "status", "--json"}, analizar: analizarClaude},
	"codex":  {cli: "codex", rutas: []string{"~/.local/bin/codex"}, sesion: []string{"login", "status"}, analizar: analizarCodex},
	"grok":   {cli: "grok", rutas: []string{"~/.grok/bin/grok"}, sesion: []string{"models"}, analizar: analizarGrok},
}

// Proveedores son los que el catálogo sabe detectar, en orden alfabético.
func Proveedores() []string {
	ns := make([]string, 0, len(catalogo))
	for n := range catalogo {
		ns = append(ns, n)
	}
	sort.Strings(ns)
	return ns
}

// Conocido dice si el catálogo sabe detectar ese proveedor.
func Conocido(n string) bool { _, ok := catalogo[n]; return ok }

// Planes que se pueden enseñar; cualquier otro valor es «desconocido».
var planes = []string{"free", "pro", "max", "team", "enterprise"}

func analizarClaude(salida []byte, _ int) lectura {
	l := lectura{sesion: SesionNoSeSabe, plan: Desconocido}
	var v struct {
		LoggedIn         *bool  `json:"loggedIn"`
		SubscriptionType string `json:"subscriptionType"`
	}
	if json.Unmarshal(bytes.TrimSpace(salida), &v) != nil || v.LoggedIn == nil {
		return l
	}
	l.sesion = map[bool]string{true: SesionAbierta, false: SesionCerrada}[*v.LoggedIn]
	if slices.Contains(planes, v.SubscriptionType) {
		l.plan = v.SubscriptionType
	}
	return l
}

func analizarCodex(salida []byte, exit int) lectura {
	l := lectura{sesion: SesionNoSeSabe, plan: Desconocido}
	for _, linea := range strings.Split(string(salida), "\n") {
		switch t := strings.ToLower(strings.TrimSpace(linea)); {
		case strings.HasPrefix(t, "not logged in"):
			l.sesion = SesionCerrada
			return l
		case exit == 0 && strings.HasPrefix(t, "logged in using"):
			l.sesion = SesionAbierta
		}
	}
	return l
}

var lineaModelo = regexp.MustCompile(`^\s*[*-]\s+([a-z0-9][a-z0-9.-]{0,63})(\s|$)`)

func analizarGrok(salida []byte, exit int) lectura {
	l := lectura{sesion: SesionNoSeSabe, plan: Desconocido}
	cerrada := false
	for _, linea := range strings.Split(string(salida), "\n") {
		t := strings.ToLower(strings.TrimSpace(linea))
		switch {
		case strings.Contains(t, "not authenticated"):
			cerrada = true
		case exit == 0 && strings.HasPrefix(t, "you are logged in"):
			l.sesion = SesionAbierta
		}
		if m := lineaModelo.FindStringSubmatch(linea); len(m) > 1 {
			l.modelos = append(l.modelos, m[1])
		}
	}
	if cerrada {
		l.sesion = SesionCerrada
	}
	if l.sesion != SesionAbierta {
		l.modelos = nil
	}
	return l
}

// Cuenta es lo que se sabe de un proveedor en esta máquina.
type Cuenta struct {
	Proveedor     string    `json:"proveedor"`
	Instalado     bool      `json:"instalado"`
	Ruta          string    `json:"ruta,omitempty"` // el binario encontrado
	EnPath        bool      `json:"en_path"`        // el motor lo lanza por su nombre: fuera del PATH no puede
	Sesion        string    `json:"sesion"`         // abierta, cerrada o desconocido
	Motivo        string    `json:"motivo,omitempty"`
	Plan          string    `json:"plan"`                                 // de una lista cerrada, o desconocido
	Modelos       []string  `json:"modelos,omitempty"`                    // solo los del catálogo de la configuración
	FueraCatalogo int       `json:"modelos_fuera_del_catalogo,omitempty"` // dichos por la CLI, no enseñados
	Cuota         string    `json:"cuota"`                                // desconocido: ninguna CLI la da sin abrir una sesión
	Comprobado    time.Time `json:"comprobado"`
}

// Disponible: instalado, lanzable por su nombre y con la sesión confirmada. Una sesión que no se
// pudo confirmar no cuenta como disponible.
func (c Cuenta) Disponible() bool { return c.Instalado && c.EnPath && c.Sesion == SesionAbierta }

// PorQueNo explica, en una frase, por qué no está disponible ("" si lo está).
func (c Cuenta) PorQueNo() string {
	switch {
	case !c.Instalado:
		return "no está instalado"
	case !c.EnPath:
		return "está en " + c.Ruta + " pero fuera del PATH: el motor no lo puede lanzar"
	case c.Sesion == SesionCerrada:
		return "sin sesión abierta"
	case c.Sesion != SesionAbierta:
		if c.Motivo != "" {
			return "no se pudo confirmar la sesión: " + c.Motivo
		}
		return "no se pudo confirmar la sesión"
	}
	return ""
}

// Plazo de cada consulta.
var Plazo = 20 * time.Second

// Detectar consulta a la vez los proveedores pedidos que el catálogo conoce. conocidos son, por
// proveedor, los modelos del catálogo de la configuración: solo esos se enseñan.
func Detectar(ctx context.Context, proveedores []string, conocidos map[string][]string) []Cuenta {
	var nombres []string
	for _, n := range proveedores {
		if Conocido(n) && !slices.Contains(nombres, n) {
			nombres = append(nombres, n)
		}
	}
	out := make([]Cuenta, len(nombres))
	var wg sync.WaitGroup
	for i, n := range nombres {
		wg.Add(1)
		go func() {
			defer wg.Done()
			out[i] = detectar(ctx, n, catalogo[n], conocidos[n])
		}()
	}
	wg.Wait()
	sort.Slice(out, func(i, j int) bool { return out[i].Proveedor < out[j].Proveedor })
	return out
}

func detectar(ctx context.Context, nombre string, s sonda, conocidos []string) Cuenta {
	c := Cuenta{Proveedor: nombre, Sesion: SesionNoSeSabe, Plan: Desconocido, Cuota: Desconocido, Comprobado: time.Now().UTC().Truncate(time.Second)}
	if ruta, err := exec.LookPath(s.cli); err == nil {
		c.Instalado, c.EnPath, c.Ruta = true, true, ruta
	} else if casa, err := os.UserHomeDir(); err == nil {
		for _, r := range s.rutas {
			r = filepath.Join(casa, strings.TrimPrefix(r, "~/"))
			if st, err := os.Stat(r); err == nil && st.Mode().IsRegular() && st.Mode()&0o111 != 0 {
				c.Instalado, c.Ruta = true, r
				break
			}
		}
	}
	if !c.Instalado {
		c.Motivo = "no está instalado"
		return c
	}
	salida, exit, err := consultar(ctx, c.Ruta, s.sesion)
	l := s.analizar(salida, exit)
	c.Sesion, c.Plan = l.sesion, l.plan
	if c.Sesion == SesionNoSeSabe {
		if err != nil {
			c.Motivo = "la consulta de estado falló (" + err.Error() + ")"
		} else {
			c.Motivo = "la consulta de estado no dice si hay sesión"
		}
	}
	for _, m := range l.modelos {
		if slices.Contains(conocidos, m) {
			c.Modelos = append(c.Modelos, m)
		} else {
			c.FueraCatalogo++
		}
	}
	return c
}

// consultar corre una consulta de estado sin entrada, fuera de cualquier proyecto, con plazo y con
// solo PATH y HOME en el entorno: nada de claves de otras herramientas.
func consultar(ctx context.Context, bin string, args []string) ([]byte, int, error) {
	ctx, cancel := context.WithTimeout(ctx, Plazo)
	defer cancel()
	cmd := exec.CommandContext(ctx, bin, args...)
	cmd.Dir = os.TempDir()
	cmd.Env = []string{"PATH=" + os.Getenv("PATH"), "HOME=" + os.Getenv("HOME")}
	var out bytes.Buffer
	cmd.Stdout, cmd.Stderr = &out, &out
	err := cmd.Run()
	if ctx.Err() != nil {
		return nil, -1, errors.New("sin respuesta en " + Plazo.String())
	}
	var ee *exec.ExitError
	if errors.As(err, &ee) {
		return out.Bytes(), ee.ExitCode(), fmt.Errorf("exit %d", ee.ExitCode())
	}
	if err != nil {
		return nil, -1, err
	}
	return out.Bytes(), 0, nil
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
	return EscribirPrivado(RutaCache(dir), append(raw, '\n'))
}

// EscribirPrivado escribe en un temporal exclusivo del mismo directorio (0600), lo cierra y lo
// renombra. Un enlace simbólico en el destino se sustituye, nunca se sigue.
func EscribirPrivado(ruta string, data []byte) error {
	f, err := os.CreateTemp(filepath.Dir(ruta), "."+filepath.Base(ruta)+".*.tmp")
	if err != nil {
		return err
	}
	tmp := f.Name()
	_, err = f.Write(data)
	if err == nil {
		err = f.Chmod(0o600)
	}
	if err == nil {
		err = f.Sync()
	}
	if cerr := f.Close(); err == nil {
		err = cerr
	}
	if err == nil {
		err = os.Rename(tmp, ruta)
	}
	if err != nil {
		os.Remove(tmp)
	}
	return err
}

// LeerPrivado lee un archivo regular; un enlace simbólico se rechaza.
func LeerPrivado(ruta string) ([]byte, error) {
	st, err := os.Lstat(ruta)
	if err != nil {
		return nil, err
	}
	if !st.Mode().IsRegular() {
		return nil, fmt.Errorf("%s no es un archivo normal (¿un enlace?): no se lee", filepath.Base(ruta))
	}
	return os.ReadFile(ruta)
}

// Leer devuelve la última detección guardada.
func Leer(dir string) (Cache, error) {
	var c Cache
	raw, err := LeerPrivado(RutaCache(dir))
	if err != nil {
		return c, err
	}
	return c, json.Unmarshal(raw, &c)
}
