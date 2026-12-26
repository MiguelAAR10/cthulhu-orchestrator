// Package escriba llama a un modelo barato para compactar la memoria y escribir relevos.
// Toda salida se valida en código antes de usarse.
package escriba

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"orq/internal/agente"
	"orq/internal/memoria"
)

// Escriba resume con el modelo que diga la configuración (rol «escriba»).
type Escriba struct {
	Modelo string
	// Ask hace una pregunta sin sesión y devuelve el texto; se reemplaza en pruebas.
	Ask func(modelo, prompt string) (string, error)
}

// Nuevo devuelve el escriba que pregunta al modelo con tiempo máximo.
// entorno son las variables de cuenta del rol «escriba» (CLAUDE_CONFIG_DIR).
func Nuevo(modelo string, entorno map[string]string) Escriba {
	return Escriba{Modelo: modelo, Ask: func(modelo, prompt string) (string, error) {
		out, err := agente.Preguntar(context.Background(), modelo, prompt, entorno)
		if err != nil {
			return "", fmt.Errorf("escriba: %w", err)
		}
		return out, nil
	}}
}

const promptCompactar = `Eres el escriba de un proyecto de software. Recibes hechos en JSONL con etiquetas.
Devuelve como máximo %d líneas JSONL, solo JSON, sin texto alrededor ni bloques de código.
Une hechos repetidos, borra los que ya no aplican (una decisión posterior gana), conserva cifras, nombres y rutas exactas.
Campos por línea: imp (alta|media|baja; nunca critica), cat (requisito|decision|dominio|tecnico|riesgo|aprendizaje), texto (≤200 caracteres), slice (opcional).
Hechos:
%s`

func (e Escriba) Compactar(rest []memoria.Item, max int) ([]memoria.Item, error) {
	var in bytes.Buffer
	for _, it := range rest {
		line, _ := json.Marshal(struct {
			Imp   string `json:"imp"`
			Cat   string `json:"cat"`
			Texto string `json:"texto"`
			Slice string `json:"slice,omitempty"`
		}{it.Imp, it.Cat, it.Texto, it.Slice})
		in.Write(append(line, '\n'))
	}
	out, err := e.Ask(e.Modelo, fmt.Sprintf(promptCompactar, max, in.String()))
	if err != nil {
		return nil, err
	}
	var res []memoria.Item
	sc := bufio.NewScanner(strings.NewReader(out))
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if !strings.HasPrefix(line, "{") {
			continue
		}
		var it memoria.Item
		if err := json.Unmarshal([]byte(line), &it); err != nil {
			return nil, fmt.Errorf("el escriba devolvió una línea ilegible: %s", line)
		}
		it.Fuente = "escriba"
		res = append(res, it)
	}
	if len(res) == 0 {
		return nil, fmt.Errorf("el escriba no devolvió líneas; memoria sin cambios")
	}
	return res, nil
}

const promptRelevo = `Eres el escriba. Una sesión nueva del rol %q va a continuar el trabajo y solo leerá lo que escribas.
Escribe como máximo %d líneas en español, en viñetas "- ", sin títulos ni introducción:
qué se está haciendo ahora, qué falta, qué decisiones ya se tomaron y qué no se debe repetir.
No repitas los requisitos críticos: ya van aparte. No inventes nada que no esté abajo.

Memoria:
%s
Estado del slice:
%s
Últimos mensajes:
%s`

// Relevo devuelve solo viñetas, recortadas al máximo pedido.
func (e Escriba) Relevo(rol, memo, slice, msgs string, max int) (string, error) {
	out, err := e.Ask(e.Modelo, fmt.Sprintf(promptRelevo, rol, max, memo, slice, msgs))
	if err != nil {
		return "", err
	}
	var lines []string
	for _, l := range strings.Split(out, "\n") {
		l = strings.TrimSpace(l)
		if strings.HasPrefix(l, "- ") && len(lines) < max {
			lines = append(lines, l)
		}
	}
	if len(lines) == 0 {
		return "", fmt.Errorf("el escriba no devolvió viñetas")
	}
	return strings.Join(lines, "\n"), nil
}

const promptDoc = `Eres el escriba. Escribe la ficha viva de un proyecto de software en español, en Markdown, máximo %d líneas.
Secciones fijas, en este orden: "## Qué es", "## Cómo se corre y se prueba", "## Componentes", "## Vocabulario del dominio", "## Decisiones vigentes", "## Slices cerrados".
Solo datos presentes abajo; si una sección no tiene datos escribe "- (sin datos)". Frases cortas. Sin introducción.

Perfil: %s
Archivos versionados (muestra): %s
Memoria vigente:
%s
Slices cerrados:
%s`

// Doc escribe la ficha del proyecto; rechaza salidas sin las secciones o demasiado largas.
func (e Escriba) Doc(perfil, archivos, memo, slices string, max int) (string, error) {
	out, err := e.Ask(e.Modelo, fmt.Sprintf(promptDoc, max, perfil, archivos, memo, slices))
	if err != nil {
		return "", err
	}
	out = strings.TrimSpace(strings.TrimPrefix(strings.TrimSuffix(strings.TrimSpace(out), "```"), "```markdown"))
	for _, h := range []string{"## Qué es", "## Decisiones vigentes"} {
		if !strings.Contains(out, h) {
			return "", fmt.Errorf("la ficha no trae la sección %q; se conserva la anterior", h)
		}
	}
	if n := strings.Count(out, "\n") + 1; n > max+5 {
		return "", fmt.Errorf("la ficha tiene %d líneas y el máximo es %d; se conserva la anterior", n, max)
	}
	return out + "\n", nil
}

const promptExtraer = `Eres el escriba de un producto de software. Lee un original de tipo %q y saca sus afirmaciones.
No resumas: etiqueta, separa lo que existe de lo que se desea y cuestiona.
Devuelve solo JSONL, una afirmación por línea, sin texto alrededor ni bloques de código. Máximo 30 líneas.
Campos por línea:
- texto: la afirmación en una frase propia, en español, de hasta 300 caracteres. No conviertas un deseo en un hecho.
- desde, hasta: números de las líneas del original que la respaldan (las líneas empiezan por L1:, L2:…). Como mucho 20 líneas.
- cita: un fragmento copiado literal de esas líneas, sin el prefijo Lnn:, de 8 a 200 caracteres. Debe sostener el texto: si la cita dice «se evalúa», el texto no puede decir «se aprobó».
- tipo: hecho (el texto dice que ya existe u ocurrió), hipotesis (se cree y falta probar), decision (alguien con autoridad lo eligió), requisito (debe cumplirse), propuesta (se sugiere hacer) o pregunta (una duda u objeción crítica).
- clase, de dónde sale: observado (alguien lo vio o se midió), dicho (alguien lo afirma), inferido (se deduce) o desconocido (se reconoce que no se sabe).
- madurez, según el original: conceptual, disenada, implementada, probada o medida. Una promesa en presente sin prueba es conceptual.
- capa: bandeja, evidencias (pruebas y lo que falta saber), negocio (qué es y para quién), procesos (qué hace y qué reglas cumple), ingenieria (componentes y código) o resultados (métricas y avance).
- horizonte: ahora (pide trabajo ya), proximo, futuro o senal (sin compromiso de fecha). Una visión o aspiración no es «ahora».
- relaciones: lista de {"tipo","a"}. tipo es implementa, depende_de, contradice, sustituye, verifica o deriva_de. a es un ID de la lista de abajo, copiado exacto. Si nada encaja, lista vacía. Usa contradice si la afirmación va contra lo que dice ese ID, también si el original declara incompleto o inexistente algo que el ID muestra con código.
Incluye al menos 3 de tipo pregunta: cifras que no cuadran, promesas universales («siempre», «cada»), estados declarados sin prueba, contradicciones internas. Su cita es la línea que cuestionas.
No inventes citas, IDs ni hechos. Lo que no esté en el original no existe.

IDs a los que se puede vincular:
%s
Original:
%s`

// Extraer devuelve la salida cruda: quien llama comprueba cada cita contra el original.
func (e Escriba) Extraer(tipo, nodos, original string) (string, error) {
	return e.Ask(e.Modelo, fmt.Sprintf(promptExtraer, tipo, nodos, original))
}

const promptJuzgar = `Eres un juez de atribución. Para cada afirmación decide si su cita, tomada del original, la sostiene.
Responde solo JSONL, una línea por afirmación, sin texto alrededor: {"id":"...","veredicto":"..."}.
veredicto es respaldado (la cita sostiene la afirmación), contradicho (la cita dice algo incompatible, por ejemplo «se evalúa» frente a «se aprobó»), insuficiente (la cita no basta para concluirla) o ambiguo (admite varias lecturas razonables).
Juzga solo con la cita. No uses lo que sepas fuera de ella.

Afirmaciones:
%s`

// Juzgar devuelve la salida cruda del juez: quien llama valida cada línea.
func (e Escriba) Juzgar(afirmaciones string) (string, error) {
	return e.Ask(e.Modelo, fmt.Sprintf(promptJuzgar, afirmaciones))
}
