package app

import (
	"bufio"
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
	"unicode"

	"orq/internal/identidad"
	"orq/internal/orqdir"
)

// El sí desde el chat va en dos tiempos, porque el aviso UserPromptSubmit también salta con tareas
// programadas, agentes en segundo plano y mensajes de otras sesiones, y no dice quién escribió.
//
//  1. RegistrarSi, desde el hook: un sí literal, una tarjeta mostrada completa en esa sesión.
//  2. AprobarChat: la transcripción de Claude confirma que ese mensaje lo tecleó una persona.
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
	Tipo      string `json:"type"`
	Lateral   bool   `json:"isSidechain"`
	PromptID  string `json:"promptId"`
	Fuente    string `json:"promptSource"`
	Entrada   string `json:"entrypoint"`
	RawOrigen any    `json:"origin"`
	Mensaje   struct {
		Contenido json.RawMessage `json:"content"`
	} `json:"message"`
}

func (f filaChat) humana() bool {
	o, _ := f.RawOrigen.(map[string]any)
	return f.Tipo == "user" && !f.Lateral && o["kind"] == "human" && f.Fuente == "typed" && f.Entrada == "cli"
}

func (f filaChat) texto() string {
	var s string
	if json.Unmarshal(f.Mensaje.Contenido, &s) == nil {
		return s
	}
	var partes []struct{ Type, Text string }
	_ = json.Unmarshal(f.Mensaje.Contenido, &partes)
	var b strings.Builder
	for _, p := range partes {
		if p.Type == "text" {
			b.WriteString(p.Text + "\n")
		}
	}
	return b.String()
}

func leerChat(path string) ([]filaChat, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var filas []filaChat
	r := bufio.NewReader(bytes.NewReader(raw))
	for {
		linea, err := r.ReadBytes('\n')
		var f filaChat
		if json.Unmarshal(linea, &f) == nil && (f.Tipo == "user" || f.Tipo == "assistant") {
			filas = append(filas, f)
		}
		if err != nil {
			return filas, nil
		}
	}
}

// soloLetras permite comparar la tarjeta aunque el chat le ponga citas, negritas o saltos de línea.
func soloLetras(s string) string {
	return strings.Map(func(r rune) rune {
		if unicode.IsLetter(r) || unicode.IsDigit(r) || strings.ContainsRune("/.", r) {
			return r
		}
		return -1
	}, s)
}

type tarjetaVista struct {
	id     string
	estado EstadoEncargo
	ultima bool  // se mostró en la última respuesta, la que contesta el sí
	err    error // ya no es la que se mostró
}

// tarjetasVistas son las que esa sesión mostró completas y siguen esperando el sí.
func tarjetasVistas(filas []filaChat, promptID string) []tarjetaVista {
	vistas := map[string]*tarjetaVista{}
	var orden []string
	for _, f := range filas {
		if f.Lateral {
			continue
		}
		if f.humana() {
			if f.PromptID == promptID {
				break // el propio sí
			}
			for _, v := range vistas {
				v.ultima = false
			}
			continue
		}
		if f.Tipo != "assistant" {
			continue
		}
		texto := f.texto()
		for _, m := range enTarjeta.FindAllStringSubmatch(texto, -1) {
			s, err := AbrirEncargosDe(m[1])
			if err != nil {
				continue
			}
			e, err := s.leer(m[1])
			if err == nil && (e.Etapa != "aprobar" || e.definitivo) {
				continue
			}
			if err == nil && (e.Huella[:12] != m[2] || !strings.Contains(soloLetras(texto), soloLetras(e.Tarjeta()))) {
				err = errors.New("lo que se mostró no es la tarjeta completa y vigente")
			}
			if vistas[m[1]] == nil {
				orden = append(orden, m[1])
			}
			vistas[m[1]] = &tarjetaVista{m[1], e, true, err}
		}
	}
	var out []tarjetaVista
	for _, id := range orden {
		out = append(out, *vistas[id])
	}
	return out
}

// RegistrarSi devuelve el ID aprobable, o vacío si el mensaje no habla de una tarjeta. Un error
// explica por qué un sí que parecía serlo no aprobó nada.
func RegistrarSi(p PromptChat) (string, error) {
	m := siLiteral.FindStringSubmatch(strings.TrimSpace(p.Mensaje))
	if m == nil || p.Evento != "UserPromptSubmit" {
		return "", nil
	}
	filas, err := leerChat(p.Transcripcion)
	if err != nil {
		return "", nil // sesión nueva: no pudo mostrar ninguna tarjeta
	}
	vistas := tarjetasVistas(filas, p.PromptID)
	if len(vistas) == 0 {
		return "", nil
	}
	if p.AgentID != "" || p.PromptID == "" {
		return "", errors.New("el mensaje no llega de la conversación principal")
	}
	i := 0
	if id := strings.ToLower(m[1]); id != "" {
		if i = slices.IndexFunc(vistas, func(v tarjetaVista) bool { return v.id == id }); i < 0 {
			return "", fmt.Errorf("la tarjeta %s no se mostró aquí o ya no espera un sí", id)
		}
	} else if len(vistas) > 1 {
		var ids []string
		for _, v := range vistas {
			ids = append(ids, v.id)
		}
		return "", fmt.Errorf("hay %d tarjetas pendientes, di cuál: «sí ID» (%s)", len(vistas), strings.Join(ids, ", "))
	} else if !vistas[0].ultima {
		return "", errors.New("la tarjeta no estaba en la última respuesta, muéstrala de nuevo")
	}
	v := vistas[i]
	if v.err != nil {
		return "", fmt.Errorf("la tarjeta %s cambió: %w", v.id, v.err)
	}
	raw, err := json.Marshal(siChat{p, v.estado.Huella, time.Now().UTC()})
	if err != nil {
		return "", err
	}
	return v.id, orqdir.WriteAtomic(filepath.Join(v.estado.dir, "chat.json"), raw)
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
			for _, f := range filas {
				if f.PromptID != si.PromptID || !f.humana() || strings.TrimSpace(f.texto()) != strings.TrimSpace(si.Mensaje) {
					continue
				}
				if !slices.ContainsFunc(tarjetasVistas(filas, si.PromptID), func(v tarjetaVista) bool { return v.id == id && v.err == nil }) {
					return "", fmt.Errorf("la conversación no muestra esa tarjeta, %w", terminal)
				}
				return si.Mensaje, nil
			}
			if time.Now().After(limite) {
				return "", fmt.Errorf("no se pudo confirmar que ese sí lo tecleó una persona, %w", terminal)
			}
		}
	})
}

func (s Encargos) esperaChat() time.Duration { return min(5*time.Second, 300*s.pausa) }
