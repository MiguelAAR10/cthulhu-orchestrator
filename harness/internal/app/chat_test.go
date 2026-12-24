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

func citada(e EstadoEncargo) string { // como la pinta un chat
	return "Esto propongo:\n> " + strings.ReplaceAll(e.Tarjeta(), "\n", "\n> ") + "\n**¿Lo ejecuto?**"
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
	nada("tarjeta de antes", c, "sí", true)

	c.asistente(citada(otro))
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
