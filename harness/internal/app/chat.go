package app

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"time"

	"orq/internal/identidad"
	"orq/internal/orqdir"
)

// El sí desde el chat va en dos tiempos, porque el aviso UserPromptSubmit también salta con tareas
// programadas, agentes en segundo plano y mensajes de otras sesiones, y no dice quién escribió.
//
//  1. RegistrarSi, desde el hook: un sí literal que responde a un mensaje con la tarjeta.
//  2. AprobarChat: la transcripción de Claude confirma que ese mensaje lo tecleó una persona y
//     que después no dijo otra cosa.
//
// Una sola regla para los dos: lo último que se vio antes del sí es un mensaje con la tarjeta tal
// como la imprime Go. Ante la duda no se aprueba, y basta con volver a mostrarla.
//
// La marca de origen de la transcripción no está documentada. Si falta o cambia, no se aprueba y
// queda la terminal. Nada de esto detiene a un proceso del mismo usuario que falsifique archivos.
type PromptChat struct {
	Sesion        string `json:"session_id"`
	Transcripcion string `json:"transcript_path"`
	Carpeta       string `json:"cwd"`
	Evento        string `json:"hook_event_name"`
	Mensaje       string `json:"prompt"`
	PromptID      string `json:"prompt_id"`
	AgentID       string `json:"agent_id"`
}

type siChat struct {
	PromptChat
	Huella string    `json:"huella"`
	Cuando time.Time `json:"cuando"`
}

const vigenciaSi = 10 * time.Minute

var (
	siLiteral = regexp.MustCompile(`(?i)^s[ií](?:[,.]?\s+(?:apruebo|aprobado|adelante|dale|hazlo|ejec[uú]talo))?(?:[,.:]?\s+(?:al?\s+)?([0-9a-f]{12}))?\s*[.!]*$`)
	enTarjeta = regexp.MustCompile(`Encargo\s+([0-9a-f]{12})\s+·\s+([0-9a-f]{12})`)
)

type filaChat struct {
	Tipo      string          `json:"type"`
	Lateral   bool            `json:"isSidechain"`
	Interna   bool            `json:"isMeta"`
	Operacion string          `json:"operation"` // de queue-operation
	EnCola    json.RawMessage `json:"content"`
	PromptID  string          `json:"promptId"`
	Fuente    string          `json:"promptSource"`
	Entrada   string          `json:"entrypoint"`
	RawOrigen any             `json:"origin"`
	Cuando    any             `json:"timestamp"`
	Mensaje   struct {
		Contenido json.RawMessage `json:"content"`
	} `json:"message"`
	Adjunto struct {
		Tipo    string          `json:"type"`
		Mensaje json.RawMessage `json:"prompt"`
	} `json:"attachment"`
}

func (f filaChat) humana() bool {
	o, _ := f.RawOrigen.(map[string]any)
	return f.Tipo == "user" && o["kind"] == "human" && f.Fuente == "typed" && f.Entrada == "cli"
}

// entra dice si la fila trae un mensaje a la conversación, también si espera en la cola porque
// Claude trabaja. El resultado de una herramienta no lo es.
func (f filaChat) entra() bool {
	switch f.Tipo {
	case "user":
		var partes []struct{ Type string }
		_ = json.Unmarshal(f.Mensaje.Contenido, &partes)
		return len(partes) == 0 || partes[0].Type != "tool_result"
	case "attachment":
		return f.Adjunto.Tipo == "queued_command"
	case "queue-operation":
		return f.Operacion == "enqueue"
	}
	return false
}

func (f filaChat) texto() string {
	raw := f.Mensaje.Contenido
	switch f.Tipo {
	case "attachment":
		raw = f.Adjunto.Mensaje
	case "queue-operation":
		raw = f.EnCola
	}
	var s string
	if json.Unmarshal(raw, &s) == nil {
		return s
	}
	var partes []struct{ Type, Text string }
	_ = json.Unmarshal(raw, &partes)
	var b strings.Builder
	for _, p := range partes {
		if p.Type == "text" {
			b.WriteString(p.Text + "\n")
		}
	}
	return b.String()
}

// leerChat devuelve, en orden, solo lo que cuenta como conversación.
func leerChat(path string) ([]filaChat, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var filas []filaChat
	for _, linea := range bytes.Split(raw, []byte("\n")) {
		var f filaChat
		if json.Unmarshal(linea, &f) == nil && !f.Lateral && (f.Tipo == "user" || f.Tipo == "assistant" || f.entra()) {
			filas = append(filas, f)
		}
	}
	return filas, nil
}

// tarjetaRespondida da la tarjeta que aprueba ese mensaje, dicho justo después de esas filas.
// Sin error y sin ID, el mensaje no hablaba de ninguna.
func tarjetaRespondida(antes []filaChat, mensaje string) (EstadoEncargo, error) {
	var nada EstadoEncargo
	m := siLiteral.FindStringSubmatch(strings.TrimSpace(mensaje))
	if m == nil || len(antes) == 0 || antes[len(antes)-1].Tipo != "assistant" {
		return nada, nil
	}
	texto := antes[len(antes)-1].texto()
	var ids []string
	for _, v := range enTarjeta.FindAllStringSubmatch(texto, -1) {
		if !slices.Contains(ids, v[1]) {
			ids = append(ids, v[1])
		}
	}
	id := strings.ToLower(m[1])
	switch {
	case len(ids) == 0:
		return nada, nil
	case id != "" && !slices.Contains(ids, id):
		return nada, fmt.Errorf("el último mensaje no muestra la tarjeta %s", id)
	case id == "" && len(ids) > 1:
		return nada, fmt.Errorf("el último mensaje muestra %d tarjetas, di cuál: «sí ID» (%s)", len(ids), strings.Join(ids, ", "))
	case id == "":
		id = ids[0]
	}
	s, err := AbrirEncargosDe(id)
	if err != nil {
		return nada, err
	}
	e, err := s.leer(id)
	if err != nil {
		return nada, err
	}
	if e.Etapa != "aprobar" || e.definitivo {
		return nada, fmt.Errorf("la tarjeta %s ya no espera un sí", id)
	}
	// En un bloque de código el chat enseña cada carácter. Fuera, un «*» o un «_» desaparece.
	if t := e.Tarjeta(); strings.Contains(t, "```") || !strings.Contains(texto, "```\n"+t+"```") {
		return nada, fmt.Errorf("lo que se mostró no es la tarjeta %s exacta. Cópiala tal cual en un bloque de código, con: %s encargo ver %s", id, identidad.Comando(), id)
	}
	return e, nil
}

// RegistrarSi devuelve el ID aprobable, o vacío si el mensaje no habla de una tarjeta. Un error
// explica por qué un sí que parecía serlo no aprobó nada.
func RegistrarSi(p PromptChat) (string, error) {
	if p.Evento != "UserPromptSubmit" {
		return "", nil
	}
	filas, err := leerChat(p.Transcripcion)
	if err != nil {
		return "", nil // sesión nueva: no pudo mostrar ninguna tarjeta
	}
	if i := slices.IndexFunc(filas, func(f filaChat) bool { return p.PromptID != "" && f.PromptID == p.PromptID }); i >= 0 {
		filas = filas[:i] // el propio sí, si ya se escribió
	}
	e, err := tarjetaRespondida(filas, p.Mensaje)
	if err != nil || e.ID == "" {
		return "", err
	}
	if p.AgentID != "" || p.PromptID == "" {
		return "", errors.New("el mensaje no llega de la conversación principal")
	}
	raw, err := json.Marshal(siChat{p, e.Huella, time.Now().UTC()})
	if err != nil {
		return "", err
	}
	return e.ID, orqdir.WriteAtomic(filepath.Join(e.dir, "chat.json"), raw)
}

// AprobarChat no se fía del registro: vuelve a leer la conversación.
func (s Encargos) AprobarChat(id string) error {
	return s.aprobar(id, "chat", func(e EstadoEncargo) (string, error) {
		terminal := fmt.Errorf("sin aprobación. En una terminal: %s encargo aprobar %s", identidad.Comando(), id)
		raw, err := os.ReadFile(filepath.Join(e.dir, "chat.json"))
		if err != nil {
			return "", fmt.Errorf("no hay un sí del chat para esta tarjeta, %w", terminal)
		}
		var si siChat
		if err = json.Unmarshal(raw, &si); err != nil {
			return "", err
		}
		if si.Huella != e.Huella || time.Since(si.Cuando) > vigenciaSi || time.Since(si.Cuando) < 0 {
			return "", fmt.Errorf("ese sí caducó o era para otra versión de la tarjeta, %w", terminal)
		}
		// La transcripción se escribe con algo de retraso.
		for limite := time.Now().Add(s.esperaChat()); ; time.Sleep(100 * time.Millisecond) {
			filas, err := leerChat(si.Transcripcion)
			if err != nil {
				return "", err
			}
			i := slices.IndexFunc(filas, func(f filaChat) bool { return f.PromptID == si.PromptID && f.humana() && f.entra() })
			if i >= 0 {
				vista, err := tarjetaRespondida(filas[:i], filas[i].texto())
				if err != nil {
					return "", fmt.Errorf("%w. Sin aprobación", err)
				}
				if vista.ID != id || vista.Huella != e.Huella {
					return "", fmt.Errorf("ese mensaje no es un sí a esta tarjeta, %w", terminal)
				}
				for _, f := range filas[i+1:] {
					if f.entra() && !f.Interna && !siLiteral.MatchString(strings.TrimSpace(f.texto())) {
						return "", fmt.Errorf("después del sí llegó otro mensaje. Vuelve a mostrar la tarjeta, %w", terminal)
					}
				}
				return filas[i].texto(), nil
			}
			if time.Now().After(limite) {
				return "", fmt.Errorf("no se pudo confirmar que ese sí lo tecleó una persona, %w", terminal)
			}
		}
	})
}

func (s Encargos) esperaChat() time.Duration { return min(5*time.Second, 300*s.pausa) }
