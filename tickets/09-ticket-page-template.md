# Ticket 09 · Every ticket reaches the Owner as a page he understands

## Owner summary
Título: Cada ticket te llega como una página que entiendes
Qué cambia: Todo ticket que pide tu «aprobado» se convierte en una página con el estilo del Studio, generada por Cthulhu desde una sola plantilla. Nadie escribe HTML a mano y la página siempre está en el mismo lugar.
Para quién: Para ti, que diriges sin programar. Decides en menos de 2 minutos y sabes siempre cuál es la página buena.
Cómo lo pruebas: Cthulhu genera la página de un arreglo pequeño y la de una entrega grande, y las comparas con la página del ticket 02 de AIRI, que es el estilo que te gusta. El arreglo trae menos secciones; la entrega grande trae arquitectura, conceptos, trade-offs, referencias y skills. Si un agente escribe el resumen con código o sin nombre, Cthulhu lo rechaza solo.
Qué queda fuera: El tablero con todos los tickets (ticket 10) y el estudio interactivo completo.
Qué decides: «aprobado 09».
Respuesta: aprobado 09
Cómo funciona:
1. Atena escribe el ticket en Markdown, con este resumen para ti.
2. El revisor automático rechaza el resumen si trae código, rutas o le falta el nombre.
3. Cthulhu llena la plantilla del Studio, siempre igual y sin IA, con las secciones que tocan según el tamaño.
4. La página queda guardada junto al ticket y te llega un aviso de Windows.
5. Respondes «aprobado» o qué cambiar; cada cambio queda en su historia.
Cómo lo desarrollamos:
1. Pruebas rojas primero: un arreglo sin página y un resumen con código.
2. Opus construye la plantilla con el estilo del Studio del ticket 02 de AIRI.
3. Examen: todas las pruebas de Cthulhu en verde; los tickets 01 a 08 siguen pasando.
4. Codex Astra revisa contra este ticket.
5. Tú comparas la página generada con la maqueta y haces el merge.
Datos: Tamaño M · Tiempo estimado 2 días · Construye Opus · Revisa Codex Astra

## Type and value
Class: complaint
Type: feature
Language: es
Value: Miguel entiende cada ticket sin saber programar y decide en menos de 2 minutos. Todo ticket que pide su «aprobado», también un arreglo, le llega como una página en español generada desde una sola plantilla, guardada junto al ticket y con su historia. Hoy las páginas se hacen a mano, quedan en carpetas temporales, cada agente las arma distinto y no sabe cuál es la buena.

## Functional requirements
- FR1: Todo ticket que pide «aprobado» (arreglo, entrega o proyecto) genera su página. Una respuesta a una pregunta no la genera.
- FR2: Cada ticket en borrador trae un «Owner summary» en el idioma del Owner: título en palabras de negocio, «Qué cambia», «Para quién», «Cómo lo pruebas», «Qué queda fuera», «Qué decides» (con opciones si las hay y la respuesta a copiar), «Cómo funciona» y «Cómo lo desarrollamos» en 3 a 5 pasos cada uno, y una línea de datos (tamaño, tiempo estimado, quién construye, quién revisa).
- FR3: El resumen no tiene código, rutas ni nombres de archivos. Si los tiene, o le falta un campo, la revisión del ticket falla y dice en qué línea.
- FR4: Cada ticket tiene un nombre que dice de qué trata: el archivo es `NN-nombre-corto.md` (2 a 5 palabras) y la página lo muestra con el producto delante, por ejemplo «AIRI · nombre del asistente». Un borrador llamado solo con número falla la revisión.
- FR5: La página usa el estilo del Studio del ticket 02 de AIRI (`~/airiflow-evidence/2026-12-12/ticket-02/studio/`): su CSS, tipografía, mascotas, menú lateral de secciones, figuras con pregunta y referencias, bloques plegables y «Lo que NO está verificado». Se copia el estilo, no el contenido escrito a mano: el contenido sale del ticket.
- FR6: Cada producto se distingue a primera vista por su color y su mascota.
- FR7: La página tiene «Historia»: cada versión del ticket con su fecha y lo que cambió (tu feedback), los mockups guardados en la carpeta del ticket y las decisiones de arquitectura que lo citan.
- FR8: La página se guarda siempre en el mismo lugar del repo del producto, nunca en una carpeta temporal, y se vuelve a generar cuando el ticket cambia.
- FR9: Al generarse para pedir tu «aprobado», llega un aviso de Windows: «🎫 <nombre> listo para tu decisión».
- FR10: /cthulhu siempre abre la página al leerte un ticket y te lo cuenta con las mismas líneas del resumen.
- FR11: «Cómo lo desarrollamos» dice, en palabras humanas, qué skills usa el builder en cada área (sacadas del `AGENTS.md` del producto), qué criterios de Cthulhu aplica y cómo se prueba: qué se verifica y qué falta verificar.
- FR12: El recibo de entrega muestra qué skills cargó de verdad el builder. Si cargó 0 de las que pide su área, la fila sale «FALTA» y no se pide el «MERGE OK».

- FR13: Las secciones se adaptan al tipo de ticket, de una tabla fija:
  - arreglo (fix): Negocio, Cómo funciona (antes y después), Cómo lo probamos, Lo que no resuelve, Contrato;
  - entrega (slice): lo del arreglo más Arquitectura (piezas C4), Trade-offs, Conceptos y patrones, Skills por área y avance en %;
  - proyecto: lo de la entrega más Modelo de dominio, Decisiones (ADR) y Plan por fases.
- FR14: Cada sección de ingeniería sale de una sección del ticket (conceptos, patrones como DDD o deep modules, referencias, skills, porcentaje de avance). Si el ticket no la trae, la página dice «no aplica» o «falta», nunca la inventa.

## Non-functional requirements
- NFR1 (comprehension): the Owner summary is 160 words or fewer; the page above the fold has 0 `<code>` elements.
- NFR2 (determinism, cost): one Go template fills the page from the ticket; no model is called, so a page costs 0 tokens. Same ticket, same git history and same `SOURCE_DATE_EPOCH` give the same bytes.
- NFR3 (compatibility): tickets 01–08 of this repo, already approved, still pass `orq2 ticket check` unchanged; the summary and the name rule apply only to `Status: draft`.
- NFR4 (local): the page is one self-contained HTML file (fonts, mascots, animations inlined) with no network request; the notification reuses `harness/internal/aviso` and failing to show it never fails the command.
- NFR5 (motion): animations respect `prefers-reduced-motion`; the page reads the same with them off.
- NFR6 (durability): the source of truth is the ticket Markdown and its git history; the page is a generated output and can always be rebuilt.

## Implementation criteria
- Red tests first, in `harness/internal/ticket`: a `fix` renders with exit 0 (today `Canvas` refuses it at `canvas.go:107-113`); a draft without `## Owner summary`, with a backtick or a path in it, with a missing field, or named `NN.md` fails `check` naming the line; approved tickets 01–08 still pass.
- `## Owner summary` with fixed labels (`Título:`, `Qué cambia:`, `Para quién:`, `Cómo lo pruebas:`, `Qué queda fuera:`, `Qué decides:`, optional `Opción X:` lines, `Respuesta:`, `Cómo funciona:` list, `Cómo lo desarrollamos:` list, `Datos:`); add it to `templates/ticket.md` and `skills/cthulhu/ceremonies.md` for every ceremony except answer. This ticket uses it.
- Replace `canvasHTML` (`harness/internal/ticket/canvas.go:21`) with the Studio layout of AIRI ticket 02: port `src/shared.css`, `src/studio.css`, `src/studio.js`, `src/fonts.css` and the section structure of `src/studio.py` and `src/skit.py` (`sec`, `fig`, `concept`, `more`, `gap`, `mx`) into Go templates; never the hand-written content of `src/t02.py`. Embed fonts and mascots with `go:embed`.
- One fixed table maps ticket type to sections (FR13). Each section reads one ticket section; a missing optional section renders «no aplica» or «falta» (FR14).
- Diagrams: the «Cómo funciona» boxes come from `## Flow`; the C4 pieces come from an optional `## Architecture` list (`name · kind · what it does`). Free-form SVG per ticket is out of scope.
- Reuse `src/verify.mjs` as the visual check: it already asserts the nav, jumps, plegables and steps on the t02 page.
- Product look: optional keys `producto`, `color` and `mascota` (a path inside the product repo) in `.orq/config.json`; default Cthulhu clay and the octopus.
- Output path: `docs/tickets/NN-name.html` next to `docs/tickets/NN-name/mockups/` in the product repo, written by `orq2 ticket canvas` when `-o` is omitted.
- The step on «Dónde va» comes from records that already exist, no new state file: `Status: draft` → 4 · apruebas; `approved` without `docs/deliveries/NN/exam.sha256` → 5; with it → 5–6; a `review-*.md` there → 7; `recap-slice.md` → 8 and done.
- «Historia» comes from `git log --follow` on the ticket file (the `docs(NN): …` commit subjects are the feedback lines), the files in `docs/tickets/NN-name/mockups/` and the ADRs in `docs/adr/` whose text names the ticket file.
- `orq2 ticket canvas --avisar` calls `aviso.Windows` after writing; `/cthulhu` passes it when it asks for «aprobado». `skills/cthulhu/SKILL.md:107-108`: open the page for every ceremony except answer and read back using the summary lines.
- Visual check: screenshots at 1440×900 and 390×844 of the AIRI ticket rendered, compared by the Owner with the AIRI ticket 02 Studio.
- An optional `Created: YYYY-MM-DD HH:MM ±ZZ` line under the title is a known field (the Owner asked for a timestamp on every ticket, AIRI 12/12): the check accepts it, the page shows it in the header and «Historia», and the canvas no longer reports it as unplaced text.
- Reuse only: no new package outside `ticket`, `cli` and `aviso`; no new binary.

## Flow
1. /cthulhu drafts `tickets/NN-name.md` with its `## Owner summary`.
2. `orq2 ticket check` fails on a missing or bad summary or a bad name and names the line.
3. /cthulhu runs `orq2 ticket canvas tickets/NN-name.md --avisar`; the page lands in `docs/tickets/NN-name.html`, opens, and Windows shows the notification.
4. The Owner reads it and answers «aprobado» or what to change; each change is a `docs(NN): …` commit and shows in «Historia».

## Trade-offs
| Option | For | Against | Decision |
|---|---|---|---|
| Fixed Owner summary in the ticket, checked by code, one Go template | Deterministic, 0 tokens per page, the check enforces the format | One more section per ticket | chosen |
| Agents write each HTML page by hand | Free style per ticket | Lost pages in temp folders, a different format each time, tokens burned; rejected by the Owner 12/12 | rejected |
| Tighten the wording rule in `SKILL.md` only | No code | That rule exists (`SKILL.md:10`) and was not followed: a rule without a check is a wish | rejected |
| A model writes the page | Nicest prose | Not deterministic; can say what the ticket does not | rejected |
| Commit the generated HTML | Visible on GitHub | Noise in every diff; it can be rebuilt from git | not now; the page is regenerated locally |
| Port the Studio style (CSS, JS, structure) and fill it from the ticket | The style the Owner chose (13/12), 0 tokens per page | More template code than the lean page | chosen |
| Lean Courier New page (v4 mockup) | Smallest | Replaced by the Owner's choice of the Studio style, 13/12 | rejected |
| Hand-write each Studio page (`t02.py`, 342 lines) | Richest diagrams | Tokens and hours per ticket, a different page each time | rejected |

## Out of scope
No se hace el tablero (ticket 10), no se portan los diagramas dibujados a mano ni el panel de preguntas interactivo, no se traducen ni renombran los tickets viejos de Cthulhu, no cambia la parte técnica que usan los constructores, no hay otros avisos.

## Acceptance criterion
Dado el ticket de AIRI renombrado `tickets/01-nombre-del-asistente.md` con su resumen escrito y `.orq/config.json` con producto AIRI, color azul y la mascota del diente,
cuando se corre `orq2 ticket canvas tickets/01-nombre-del-asistente.md --avisar`,
entonces sale con código `0`, se escribe `docs/tickets/01-nombre-del-asistente.html`, llega el aviso «🎫 AIRI · nombre del asistente listo para tu decisión», y la página con el estilo del Studio muestra el título, «Qué decides» con las opciones A y B, los 8 pasos con «4 · apruebas» resaltado, las 5 secciones de un arreglo con `0` elementos de código en «Negocio», «Cómo lo desarrollamos», la «Historia» con sus versiones y el detalle técnico plegado.
Y un ticket de tipo entrega genera además Arquitectura, Trade-offs, Conceptos y patrones, Skills por área y avance en %, y una sección que el ticket no trae dice «falta».
Y un borrador sin resumen, con una ruta en el resumen o llamado `01.md` hace fallar `orq2 ticket check` nombrando la línea, mientras los tickets `01` a `08` de Cthulhu siguen pasando.

## Ceremony
slice: one behaviour the Owner sees, touching the ticket format, the check, the canvas, the CLI and the skill text. Raised by a real complaint during the first AIRI use (12/12), the reason Cthulhu leaves its freeze.
Risk: none

## Greenfield or brownfield
brownfield: `~/airiflow-evidence/2026-12-12/ticket-02/studio/` (`src/*.css`, `src/studio.js`, `src/studio.py`, `src/skit.py`, `src/verify.mjs`, `assets/`), `docs/manual/assets/`, `harness/internal/ticket/canvas.go`, `harness/internal/cli/canvas.go`, `harness/internal/aviso/aviso.go`, `templates/ticket.md`, `skills/cthulhu/SKILL.md` and `skills/cthulhu/ceremonies.md` exist and were read.

## Models per role
- plan: codex/gpt-6.3-astra · section table and template split, read-only
- build: claude/opus · Go and template, red test first
- scout: none · the code was read for this ticket
- review: codex/gpt-6.3-astra · another vendor, read-only, against this ticket

## Status
draft
