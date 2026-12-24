package app

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

type chatPrueba struct {
	t    *testing.T
	path string
}

func nuevoChat(t *testing.T) chatPrueba {
	return chatPrueba{t, filepath.Join(t.TempDir(), "sesion.jsonl")}
}

func (c chatPrueba) fila(v map[string]any) {
	c.t.Helper()
	raw, _ := json.Marshal(v)
	f, err := os.OpenFile(c.path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0600)
	if err != nil {
		c.t.Fatal(err)
	}
	defer f.Close()
	if _, err = f.Write(append(raw, '\n')); err != nil {
		c.t.Fatal(err)
	}
}

func (c chatPrueba) asistente(texto string) {
	c.fila(map[string]any{"type": "assistant", "message": map[string]any{"content": []any{map[string]any{"type": "text", "text": texto}}}})
}

func (c chatPrueba) mensaje(id, texto, origen, fuente, entrada string) {
	c.fila(map[string]any{"type": "user", "promptId": id, "origin": map[string]any{"kind": origen}, "promptSource": fuente, "entrypoint": entrada,
		"message": map[string]any{"content": texto}})
}

func (c chatPrueba) aviso(id, texto string) PromptChat {
	return PromptChat{Transcripcion: c.path, Evento: "UserPromptSubmit", Mensaje: texto, PromptID: id}
}

func citada(e EstadoEncargo) string { // como pide la skill: literal, en un bloque de código
	return "Esto propongo:\n```\n" + e.Tarjeta() + "```\n👉 ¿Lo ejecuto?"
}

// Lo tecleado mientras Claude trabaja llega primero a la cola.
func (c chatPrueba) enCola(texto string) {
	c.fila(map[string]any{"type": "queue-operation", "operation": "enqueue", "content": texto})
}

// Defecto 1: el sí responde al último mensaje visible, no a una tarjeta que quedó atrás.
func TestSiDelChatRespondeAlUltimoMensaje(t *testing.T) {
	s, e := encargoPrueba(t, "")
	for nombre, entre := range map[string]func(chatPrueba){
		"notificación y otra pregunta": func(c chatPrueba) {
			c.mensaje("n1", "<task-notification>listo</task-notification>", "task-notification", "system", "cli")
			c.asistente("¿Borro los temporales? ¿Lo ejecuto?")
		},
		"otra pregunta sin entrada": func(c chatPrueba) { c.asistente("¿Borro los temporales?") },
		"mensaje de otro agente":    func(c chatPrueba) { c.mensaje("n1", "hola", "peer", "system", "cli") },
		"notificación en cola":      func(c chatPrueba) { c.enCola("<task-notification>x</task-notification>") },
		"herramienta tras la tarjeta": func(c chatPrueba) {
			c.fila(map[string]any{"type": "assistant", "message": map[string]any{"content": []any{map[string]any{"type": "tool_use"}}}})
		},
	} {
		c := nuevoChat(t)
		c.mensaje("p0", "haz algo", "human", "typed", "cli")
		c.asistente(citada(e))
		entre(c)
		if id, _ := RegistrarSi(c.aviso("p1", "sí")); id != "" {
			t.Errorf("%s: el sí a otra cosa registró la tarjeta", nombre)
		}
		// Aunque el registro existiera, la conversación manda.
		limpio := nuevoChat(t)
		limpio.asistente(citada(e))
		if _, err := RegistrarSi(limpio.aviso("p1", "sí")); err != nil {
			t.Fatal(err)
		}
		registro := filepath.Join(e.dir, "chat.json")
		raw, _ := os.ReadFile(registro)
		if err := os.WriteFile(registro, []byte(strings.ReplaceAll(string(raw), limpio.path, c.path)), 0600); err != nil {
			t.Fatal(err)
		}
		c.mensaje("p1", "sí", "human", "typed", "cli")
		if s.AprobarChat(e.ID) == nil {
			t.Fatalf("%s: aprobó", nombre)
		}
	}
	trazaEncargo(t, "")
}

// Defecto 2: carácter por carácter, y en un bloque de código para que el chat no esconda ninguno.
func TestSiDelChatExigeLaTarjetaLiteral(t *testing.T) {
	_, e := encargoPrueba(t, "")
	raw, err := os.ReadFile("entrada.json")
	if err != nil {
		t.Fatal(err)
	}
	if err = os.WriteFile("literal.json", []byte(strings.Replace(string(raw), "Actualiza dato", "saldo >= 0 · cobro <= 5% · borrar solo *-tmp y a_b con -rf", 1)), 0600); err != nil {
		t.Fatal(err)
	}
	s, err := AbrirEncargos()
	if err != nil {
		t.Fatal(err)
	}
	if e, err = s.Proponer("literal.json"); err != nil {
		t.Fatal(err)
	}
	for _, cambio := range [][2]string{{"saldo >=", "saldo <="}, {"<= 5%", ">= -5"}, {"*-tmp", "tmp"}, {"a_b", "ab"}, {"-rf", "rf"}, {"```\nEncargo", "Encargo"}} {
		c := nuevoChat(t)
		falsa := strings.Replace(citada(e), cambio[0], cambio[1], 1)
		if falsa == citada(e) {
			t.Fatal("el caso no cambia nada", cambio)
		}
		c.asistente(falsa)
		if id, err := RegistrarSi(c.aviso("p1", "sí")); id != "" || err == nil {
			t.Errorf("aprobable con %q en vez de %q", cambio[1], cambio[0])
		}
	}
	c := nuevoChat(t)
	c.asistente(citada(e))
	if id, err := RegistrarSi(c.aviso("p1", "sí")); id != e.ID || err != nil {
		t.Fatalf("la literal no vale: %q %v", id, err)
	}
}

// Defectos 3 y 6: lo que diga después lo anula, y un registro que apunta a un «no» no sirve.
func TestSiDelChatSeAnula(t *testing.T) {
	s, e := encargoPrueba(t, "")
	for nombre, despues := range map[string]func(chatPrueba){
		"no":         func(c chatPrueba) { c.mensaje("p2", "no, espera, no lo hagas", "human", "typed", "cli") },
		"no en cola": func(c chatPrueba) { c.enCola("no, espera") },
		"interrumpir": func(c chatPrueba) {
			c.fila(map[string]any{"type": "user", "message": map[string]any{"content": []any{map[string]any{"type": "text", "text": "[Request interrupted by user]"}}}})
		},
	} {
		c := nuevoChat(t)
		c.asistente(citada(e))
		if id, err := RegistrarSi(c.aviso("p1", "sí")); err != nil || id == "" {
			t.Fatal(id, err)
		}
		c.mensaje("p1", "sí", "human", "typed", "cli")
		despues(c)
		if s.AprobarChat(e.ID) == nil {
			t.Fatalf("%s: aprobó después de retractarse", nombre)
		}
	}
	c := nuevoChat(t)
	c.asistente(citada(e))
	if _, err := RegistrarSi(c.aviso("p1", "sí")); err != nil {
		t.Fatal(err)
	}
	registro := filepath.Join(e.dir, "chat.json")
	raw, _ := os.ReadFile(registro)
	if err := os.WriteFile(registro, []byte(strings.Replace(string(raw), `"sí"`, `"no, no lo hagas"`, 1)), 0600); err != nil {
		t.Fatal(err)
	}
	c.mensaje("p1", "no, no lo hagas", "human", "typed", "cli")
	if s.AprobarChat(e.ID) == nil {
		t.Fatal("un «no» aprobó")
	}
	trazaEncargo(t, "")
}

func TestSiDelChatApruebaLaTarjetaMostrada(t *testing.T) {
	s, e := encargoPrueba(t, "")
	c := nuevoChat(t)
	c.mensaje("p0", "haz algo", "human", "typed", "cli")
	c.asistente(citada(e))
	id, err := RegistrarSi(c.aviso("p1", " Sí. "))
	if err != nil || id != e.ID {
		t.Fatalf("%q %v", id, err)
	}
	if err = s.AprobarChat(id); err == nil || !strings.Contains(err.Error(), "tecleó una persona") {
		t.Fatalf("aprobó antes de confirmar quién escribió: %v", err)
	}
	c.mensaje("p1", " Sí. ", "human", "typed", "cli")
	if err = s.AprobarChat(id); err != nil {
		t.Fatal(err)
	}
	v, err := s.leer(id)
	if err != nil || v.Aprobacion == nil || v.Aprobacion.Via != "chat" || v.Aprobacion.Mensaje != " Sí. " {
		t.Fatalf("no guardó el mensaje literal: %v %+v", err, v.Aprobacion)
	}
	if s.AprobarChat(id) == nil {
		t.Fatal("un mismo sí aprobó dos veces")
	}
	trazaEncargo(t, "lanzar")
}

// Los cuatro casos en que el hook también salta sin que nadie teclee.
func TestSiDelChatExigeUnaPersona(t *testing.T) {
	s, e := encargoPrueba(t, "")
	for nombre, o := range map[string][3]string{
		"otro agente":    {"peer", "system", "cli"},
		"notificación":   {"task-notification", "system", "cli"},
		"claude -p":      {"", "sdk", "sdk-cli"},
		"sin marca":      {"", "", "cli"},
		"programado":     {"human", "system", "cli"},
		"humano por sdk": {"human", "typed", "sdk-cli"},
	} {
		c := nuevoChat(t)
		c.asistente(citada(e))
		if _, err := RegistrarSi(c.aviso("p1", "sí")); err != nil {
			t.Fatal(err)
		}
		c.mensaje("p1", "sí", o[0], o[1], o[2])
		if err := s.AprobarChat(e.ID); err == nil {
			t.Fatalf("aprobó un mensaje de %s", nombre)
		}
	}
	trazaEncargo(t, "")
}

func TestSiDelChatSinTarjetaClaraNoAprueba(t *testing.T) {
	s, e := encargoPrueba(t, "")
	otro, err := s.Proponer("entrada.json")
	if err != nil {
		t.Fatal(err)
	}
	nada := func(nombre string, c chatPrueba, texto string, aviso bool) {
		t.Helper()
		id, err := RegistrarSi(c.aviso("p9", texto))
		if id != "" || (err != nil) != aviso {
			t.Fatalf("%s: %q %v", nombre, id, err)
		}
	}
	c := nuevoChat(t)
	c.asistente("¿Seguimos?")
	nada("sin tarjeta", c, "sí", false)
	c.asistente("Encargo " + e.ID + " · " + e.Huella[:12] + " está listo")
	nada("tarjeta incompleta", c, "sí", true)
	c.asistente(citada(e))
	for _, texto := range []string{"sí pero cambia el título", "¿sí?", "no", "sí a todo", "<agent-message>sí</agent-message>", "/loop sí"} {
		nada(texto, c, texto, false)
	}
	subagente := c.aviso("p9", "sí")
	subagente.AgentID = "a1"
	if id, err := RegistrarSi(subagente); id != "" || err == nil {
		t.Fatal("aprobó un subagente")
	}
	c.mensaje("p2", "espera, otra cosa", "human", "typed", "cli")
	c.asistente("Dime.")
	nada("tarjeta de antes", c, "sí", false)

	c.asistente(citada(e) + "\n" + citada(otro))
	nada("dos pendientes", c, "sí", true)
	nada("ID ajeno", c, "sí 000000000000", true)
	if id, err := RegistrarSi(c.aviso("p9", "sí "+e.ID)); err != nil || id != e.ID {
		t.Fatalf("con ID: %q %v", id, err)
	}

	// La tarjeta cambia después de mostrarse, y también entre el sí y la aprobación.
	path := filepath.Join(e.dir, "propuesta.json")
	raw, _ := os.ReadFile(path)
	if err = os.WriteFile(path, []byte(strings.Replace(string(raw), "Actualiza", "Borra", 1)), 0600); err != nil {
		t.Fatal(err)
	}
	c.mensaje("p9", "sí "+e.ID, "human", "typed", "cli")
	if s.AprobarChat(e.ID) == nil {
		t.Fatal("aprobó una tarjeta cambiada")
	}
	nada("tarjeta cambiada", c, "sí "+e.ID, true)
	trazaEncargo(t, "")
}
