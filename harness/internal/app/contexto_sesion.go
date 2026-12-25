package app

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"orq/internal/gitx"
	"orq/internal/identidad"
	"orq/internal/orqdir"
	"orq/internal/terminal/herdr"
)

// SesionContexto es lo que se guarda de una sesión interactiva: cuánto lleva, si ya se le avisó y el
// relevo que dejó. Nunca el texto de la conversación.
type SesionContexto struct {
	Sesion   string    `json:"sesion"`
	Carpeta  string    `json:"carpeta"`
	Panel    string    `json:"panel,omitempty"`
	Contexto Contexto  `json:"contexto"`
	Medido   time.Time `json:"medido,omitzero"`
	Avisada  time.Time `json:"avisada,omitzero"`
	Relevada time.Time `json:"relevada,omitzero"`
	Relevo   *Relevo   `json:"relevo,omitempty"`
}

const maxRelevo = 64 << 10

func dirContexto(raiz string) string { return filepath.Join(raiz, ".orq", "contexto") }

func arriba(dir string) string {
	top, err := gitx.Principal(context.Background(), dir, "rev-parse", "--show-toplevel")
	if err != nil {
		return dir
	}
	return top
}

// cambiarSesion lee y reescribe la ficha de una sesión sin que dos procesos se pisen.
func cambiarSesion(raiz, sesion string, cambio func(*SesionContexto)) error {
	if !sesionID.MatchString(sesion) {
		return errors.New("falta el identificador de la sesión de Claude, o no es válido")
	}
	if EsEjemplo(raiz) {
		return errEjemplo
	}
	if err := (Proyecto{Root: raiz}).Excluir(); err != nil {
		return err
	}
	dir := dirContexto(raiz)
	if err := os.MkdirAll(dir, 0700); err != nil {
		return err
	}
	soltar, err := orqdir.Candado(dir)
	if err != nil {
		return err
	}
	defer soltar()
	path, v := filepath.Join(dir, sesion+".json"), SesionContexto{}
	raw, err := os.ReadFile(path)
	if err == nil {
		err = json.Unmarshal(raw, &v)
	}
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return fmt.Errorf("%s: %w", path, err) // puede llevar un relevo: no se pisa
	}
	v.Sesion = sesion
	cambio(&v)
	if raw, err = json.MarshalIndent(v, "", "  "); err != nil {
		return err
	}
	return orqdir.WriteAtomic(path, raw)
}

// AvisoContexto mide la sesión que manda el mensaje y devuelve el aviso, una sola vez por sesión.
// Con avisar en falso solo mide: el aviso queda para otro mensaje. Un fallo nunca estorba.
func AvisoContexto(p PromptChat, panel string, avisar bool) string {
	if p.Evento != "UserPromptSubmit" || p.AgentID != "" || p.Transcripcion == "" {
		return ""
	}
	raiz, err := orqdir.Root()
	if err != nil {
		return ""
	}
	c, toca := medirContexto(reglaContexto(raiz), p.Transcripcion), false
	err = cambiarSesion(raiz, p.Sesion, func(v *SesionContexto) {
		v.Carpeta, v.Panel, v.Contexto, v.Medido = arriba(p.Carpeta), panel, c, time.Now().UTC()
		if toca = avisar && c.Pasado && v.Avisada.IsZero(); toca {
			v.Avisada = v.Medido
		}
	})
	if err != nil || !toca {
		return ""
	}
	return fmt.Sprintf("Cthulhu: esta sesión lleva %s. Pasó el límite de %d para renovarla. Atiende este mensaje. "+
		"Después guarda el relevo con `%s retomar --guardar %s`, que lee de la entrada este JSON: "+
		`{"objetivo":"…","restricciones":["…"],"decisiones":["…"],"hecho":["…"],"comprobado":"la evidencia","siguiente":"…"}`+
		". Luego di a la persona que siga en una sesión nueva en esta misma carpeta, que empieza con `%s retomar`. "+
		"Ella decide cuándo: no cierres nada, esta conversación se conserva. Si además muestras una tarjeta, guarda antes el relevo: "+
		"la tarjeta va al final y su sí funciona igual que siempre.",
		c.Texto(), *c.Limite, identidad.Comando(), p.Sesion, identidad.Comando())
}

// Texto lo dice en una frase corta, sin inventar un porcentaje.
func (c Contexto) Texto() string {
	switch {
	case c.Tokens == nil:
		return "contexto " + Desconocido
	case c.Ventana == nil:
		return fmt.Sprintf("%d tokens de contexto", *c.Tokens)
	}
	return fmt.Sprintf("%d tokens de contexto, el %d%% de su ventana", *c.Tokens, *c.Tokens*100 / *c.Ventana)
}

// GuardarRelevo conserva lo que escribió una sesión. La carpeta y el commit los pone Go.
func GuardarRelevo(sesion string, raw []byte) (SesionContexto, error) {
	var out SesionContexto
	if len(raw) > maxRelevo {
		return out, errors.New("el relevo es demasiado largo, resume")
	}
	var t struct {
		Objetivo      string   `json:"objetivo"`
		Restricciones []string `json:"restricciones"`
		Decisiones    []string `json:"decisiones"`
		Hecho         []string `json:"hecho"`
		Comprobado    string   `json:"comprobado"`
		Siguiente     string   `json:"siguiente"`
	}
	if err := objetoEncargo(raw, &t); err != nil {
		return out, err
	}
	var faltan []string
	for _, c := range []struct {
		nombre string
		vacio  bool
	}{{"objetivo", strings.TrimSpace(t.Objetivo) == ""}, {"restricciones", t.Restricciones == nil}, {"decisiones", t.Decisiones == nil},
		{"hecho", t.Hecho == nil}, {"comprobado", strings.TrimSpace(t.Comprobado) == ""}, {"siguiente", strings.TrimSpace(t.Siguiente) == ""}} {
		if c.vacio {
			faltan = append(faltan, c.nombre)
		}
	}
	if len(faltan) > 0 {
		return out, errors.New("al relevo le falta " + strings.Join(faltan, ", ") + ". Si no hay nada que contar, una lista vacía o «nada»")
	}
	raiz, err := orqdir.Root()
	if err != nil {
		return out, err
	}
	aqui, err := os.Getwd()
	if err != nil {
		return out, err
	}
	rv := Relevo{Rol: "sesion", Objetivo: t.Objetivo, Restriccion: t.Restricciones, Decisiones: t.Decisiones, Hecho: t.Hecho, Comprobado: t.Comprobado,
		Siguiente: t.Siguiente, Worktree: arriba(aqui), Referencias: []string{"claude --resume " + sesion}}
	rv.Head, _ = gitx.Principal(context.Background(), aqui, "rev-parse", "HEAD")
	err = cambiarSesion(raiz, sesion, func(v *SesionContexto) {
		v.Carpeta, v.Relevo, v.Relevada = rv.Worktree, &rv, time.Now().UTC()
		out = *v
	})
	return out, err
}

func sesionesContexto(raiz string) []SesionContexto {
	var out []SesionContexto
	paths, _ := filepath.Glob(filepath.Join(dirContexto(raiz), "*.json"))
	for _, path := range paths {
		var v SesionContexto
		if raw, err := os.ReadFile(path); err == nil && json.Unmarshal(raw, &v) == nil {
			out = append(out, v)
		}
	}
	return out
}

// RelevosDeSesion son los de esta carpeta, el más nuevo primero y tres como mucho: en ella pudo
// trabajar más de una sesión.
func RelevosDeSesion() ([]SesionContexto, error) {
	raiz, err := orqdir.Root()
	if err != nil {
		return nil, err
	}
	aqui, err := os.Getwd()
	if err != nil {
		return nil, err
	}
	aqui = arriba(aqui)
	lista := slices.DeleteFunc(sesionesContexto(raiz), func(v SesionContexto) bool { return v.Relevo == nil || v.Carpeta != aqui })
	slices.SortFunc(lista, func(a, b SesionContexto) int { return b.Relevada.Compare(a.Relevada) })
	return lista[:min(3, len(lista))], nil
}

// enPanel es la última que midió el aviso en el panel de esa sesión de Herdr. Vacía si ninguna.
func enPanel(medidas []SesionContexto, a herdr.Agente) SesionContexto {
	var ultima SesionContexto
	for _, v := range medidas {
		if a.Panel != "" && v.Panel == a.Panel && v.Medido.After(ultima.Medido) {
			ultima = v
		}
	}
	return ultima
}

func (s Encargos) sesionesMedidas(abiertas []herdr.Agente) []SesionEjecucion {
	out, medidas := []SesionEjecucion{}, sesionesContexto(s.root)
	for _, a := range abiertas {
		if v := enPanel(medidas, a); v.Sesion != "" {
			out = append(out, SesionEjecucion{a.Nombre, a.Estado, &v.Contexto, v.Medido, v.Relevo != nil})
		}
	}
	return out
}
