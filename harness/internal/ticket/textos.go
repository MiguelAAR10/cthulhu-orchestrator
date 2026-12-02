package ticket

import (
	"html/template"
	"strings"
)

// textos are the page's own words in one language. The page takes them from the ticket's Language
// field (Spanish when it names none), never from the config: a ticket renders the same forever. Two
// languages only, es and en, in this one fixed table: no label files, no framework.
type textos struct {
	Lang string
	// etiquetas name each section for the Owner: what it means for him, never the format's jargon
	// (FR, NFR, C4, ADR, trade-offs).
	etiquetas map[string]string
	// palabras are the format's fixed words shown in the Owner's language. Only a cell or value that is
	// exactly one of them is translated: the ticket's own sentences are shown as written.
	palabras map[string]string

	chipTamano, chipTipo, chipClase, chipProducto, ChipIdioma string
	nuevo, existente, sinTitulo                               string
	adr                                                       [4]string // status, context, decision, consequences
	servicios, tecnologia                                     string
	gwt                                                       [3]string // given, when, then

	tocaAprobar, tocaAprobarTexto, tocaListo, tocaListoTexto, tocaStale, tocaStaleTexto, tocaAviso, tocaAvisoTexto string

	AriaToca, Aprobo, Fecha, Revision, RevisionMin, Ahora, Paso, Fallo, Eyebrow, ParaQue, Decision, Detalle, Generado string
	Suelto, SinIdioma, Preguntas, CheckPasa, Proyeccion                                                               template.HTML
}

var textosDe = map[string]textos{
	"es": {
		Lang: "es",
		etiquetas: map[string]string{
			"Type and value":              "Para qué sirve",
			"Functional requirements":     "Qué vas a poder hacer",
			"Non-functional requirements": "Qué tan bien debe funcionar",
			"Implementation criteria":     "Indicaciones para construirlo",
			"Flow":                        "Paso a paso",
			"C4":                          "Piezas y tecnología",
			"Trade-offs":                  "Opciones que se pesaron",
			"ADR":                         "Decisión registrada",
			"Out of scope":                "Qué queda fuera",
			"Acceptance criterion":        "Cómo lo pruebas",
			"Ceremony":                    "Tamaño del trabajo",
			"Greenfield or brownfield":    "Producto nuevo o existente",
			"Models per role":             "Qué modelo hace qué",
			"Status":                      "Estado",
			"Grounding":                   "Archivos citados",
			"Ticket":                      "Fuera de las secciones",
		},
		palabras: map[string]string{
			// trade-off tables
			"option": "Opción", "options": "Opción", "for": "A favor", "pros": "A favor", "against": "En contra", "cons": "En contra",
			"decision": "Decisión", "chosen": "elegida", "rejected": "descartada",
			// ADR status
			"proposed": "propuesta", "accepted": "aceptada", "deprecated": "obsoleta", "superseded": "reemplazada",
			// type, class and ceremony
			"feature": "función nueva", "fix": "arreglo", "idea": "idea", "change": "cambio", "complaint": "queja", "demo": "demo",
			"question": "pregunta", "status": "estado", "slice": "una entrega", "project": "proyecto nuevo",
		},
		chipTamano: "tamaño", chipTipo: "tipo", chipClase: "lo pediste como", chipProducto: "producto", ChipIdioma: "idioma",
		nuevo: "nuevo, sin código", existente: "existente, con código", sinTitulo: "Ticket sin título",
		adr:       [4]string{"Estado", "Contexto", "Decisión", "Consecuencias"},
		servicios: "Servicios", tecnologia: "Tecnología",
		gwt:              [3]string{"Dado", "Cuando", "Entonces"},
		tocaAprobar:      "Te toca: aprobar o pedir cambios",
		tocaAprobarTexto: "Lee esta página. Si está bien, responde «aprobado» en /cthulhu; si no, di qué cambio.",
		tocaListo:        "Aprobado: nada te toca",
		tocaListoTexto:   "Listo para el plan. Si cambias de idea, dilo en /cthulhu: el ticket vuelve a borrador.",
		tocaStale:        "Te toca: volver a aprobar",
		tocaStaleTexto:   "La aprobación ya no vale para este ticket; no se entrega hasta un nuevo «aprobado».",
		tocaAviso:        "Te toca: leer el texto que esta página no supo ubicar",
		tocaAvisoTexto:   "El ticket está aprobado y --ready pasa. Si no quieres el texto de abajo, dilo en /cthulhu: el ticket vuelve a borrador.",
		AriaToca:         "Lo que te toca",
		Suelto:           "<strong>Este ticket tiene texto que esta página no supo ubicar.</strong> Tu aprobación también lo cubre; aquí está tal como está escrito, con su número de línea:",
		SinIdioma:        "Este ticket no dice en qué idioma está escrito (le falta la línea <code>Language: es</code> o <code>Language: en</code>): la página usa etiquetas en español.",
		Preguntas:        "<strong>Preguntas abiertas</strong> (el ticket aún no está completo; /cthulhu te las hará una por una):",
		CheckPasa:        "Al ticket no le falta nada: <code>orq ticket check</code> pasa.",
		Aprobo:           "Aprobó", Fecha: "Fecha", Revision: "Revisión", RevisionMin: "revisión", Ahora: "ahora", Paso: "pasó", Fallo: "falló",
		Eyebrow: "Canvas del ticket", ParaQue: "Para qué sirve", Decision: "Decisión registrada",
		Detalle:    "Detalle técnico (también entra en tu aprobación)",
		Generado:   "Generado de",
		Proyeccion: "Esta página es una proyección del ticket, no la fuente: si el ticket cambia, vuelve a generarla con <code>orq ticket canvas</code>.",
	},
	"en": {
		Lang: "en",
		etiquetas: map[string]string{
			"Type and value":              "What it is for",
			"Functional requirements":     "What you will be able to do",
			"Non-functional requirements": "How well it must work",
			"Implementation criteria":     "Notes for building it",
			"Flow":                        "Step by step",
			"C4":                          "Pieces and technology",
			"Trade-offs":                  "Options weighed",
			"ADR":                         "Recorded decision",
			"Out of scope":                "What stays out",
			"Acceptance criterion":        "How you try it",
			"Ceremony":                    "Size of the work",
			"Greenfield or brownfield":    "New or existing product",
			"Models per role":             "Which model does what",
			"Status":                      "Status",
			"Grounding":                   "Cited files",
			"Ticket":                      "Outside the sections",
		},
		palabras: map[string]string{
			"feature": "new feature", "slice": "one delivery", "project": "new project",
		},
		chipTamano: "size", chipTipo: "type", chipClase: "you asked it as", chipProducto: "product", ChipIdioma: "language",
		nuevo: "new, no code", existente: "existing, with code", sinTitulo: "Untitled ticket",
		adr:       [4]string{"Status", "Context", "Decision", "Consequences"},
		servicios: "Services", tecnologia: "Technology",
		gwt:              [3]string{"Given", "When", "Then"},
		tocaAprobar:      "Your turn: approve or ask for changes",
		tocaAprobarTexto: "Read this page. If it is right, answer «aprobado» in /cthulhu; if not, say what to change.",
		tocaListo:        "Approved: nothing waits on you",
		tocaListoTexto:   "Ready for the plan. If you change your mind, say so in /cthulhu: the ticket goes back to draft.",
		tocaStale:        "Your turn: approve again",
		tocaStaleTexto:   "The approval no longer holds for this ticket; it is not handed off until a new «aprobado».",
		tocaAviso:        "Your turn: read the text this page could not place",
		tocaAvisoTexto:   "The ticket is approved and --ready passes. If you do not want the text below, say so in /cthulhu: the ticket goes back to draft.",
		AriaToca:         "What waits on you",
		Suelto:           "<strong>This ticket has text this page could not place.</strong> Your approval covers it too; here it is as written, with its line number:",
		SinIdioma:        "This ticket does not say which language it is written in (it has no <code>Language: es</code> or <code>Language: en</code> line): the page uses Spanish labels.",
		Preguntas:        "<strong>Open questions</strong> (the ticket is not complete yet; /cthulhu will ask them one at a time):",
		CheckPasa:        "The ticket lacks nothing: <code>orq ticket check</code> passes.",
		Aprobo:           "Approved by", Fecha: "Date", Revision: "Revision", RevisionMin: "revision", Ahora: "now", Paso: "passed", Fallo: "failed",
		Eyebrow: "Ticket canvas", ParaQue: "What it is for", Decision: "Recorded decision",
		Detalle:    "Technical detail (your approval covers it too)",
		Generado:   "Generated from",
		Proyeccion: "This page is a projection of the ticket, not the source: if the ticket changes, generate it again with <code>orq ticket canvas</code>.",
	},
}

// textosPara are the page's words for a ticket in idioma; Spanish when the ticket names no language.
func textosPara(idioma string) textos {
	if tx, ok := textosDe[idioma]; ok {
		return tx
	}
	return textosDe["es"]
}

// etiqueta is the name of a section in this language; an unknown one keeps its name.
func (tx textos) etiqueta(seccion string) string {
	if e, ok := tx.etiquetas[seccion]; ok {
		return e
	}
	return seccion
}

// palabra is w in this language when it is one of the format's words, else w as written.
func (tx textos) palabra(w string) string {
	if p, ok := tx.palabras[strings.ToLower(strings.Trim(w, "*_` "))]; ok {
		return p
	}
	return w
}
