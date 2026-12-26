<div align="center">

<img src="assets/cthulhu-the-dreamer.gif" alt="The Dreamer — a pixel-art octopus that wakes, thinks and smiles" width="400">

# CTHULHU

[Guía rápida de la versión 2.0 y recuperación](docs/USO-2.md) · [Límites conocidos](docs/LIMITES-2.md)

### The engineering organization you own.

**Agents write the code. A program decides when it's done.**

You bring the intent and keep the final say. Cthulhu turns it into a contract, runs coding agents on it, and lets only verified, independently reviewed work into your main branch.

`v1.0.0-field` · **field release, not yet validated** · Go 1.25 · local-first · works with Claude Code, Codex, Gemini and Grok CLIs

By **[AI EDGE RUNNERS](https://ai-edgerunners-landing.vercel.app)** — *Understand. Design. Deliver. Evolve.*

</div>

---

## Why it exists

Models made writing code cheap. They did not make **developing software** cheap: understanding the problem, choosing the architecture, verifying behaviour and keeping a product coherent for years.

Most agent tools trust the agent when it says "done". Cthulhu does not. It is a control layer that **operates** existing agent harnesses, **injects** engineering criteria into them, and **verifies** what they deliver with code, not with another prompt.

## Why it is different, with evidence

| Claim | What happened in real deliveries |
|---|---|
| **"Done" is decided by a program, not by the model** | A notetaker build: the reviewer rejected 5 versions with real defects and accepted the 6th. Ticket 07: rejected 3 times before it was accepted. |
| **Only the exact reviewed commit is merged** | `orq2 deliver --merge` refuses unless the ticket is approved, the sealed exam passed, the review accepts that SHA and CI is green. Tickets 03, 04, 07 and 08 were merged by it. |
| **Approval voids itself when the contract changes** | A ticket carries the hash of its approved text. Editing it after «aprobado» blocks the build until the Owner approves again; it happened 4 times on 2026-12-10. |
| **The reviewer is another vendor than the builder** | Codex and Grok rejections are on file for deliveries built by other models. |
| **It tells you what it has not proven** | 4 of 15 release gates pass, 10 are partial, 1 has not run. See [Status](#status). |

## How a delivery works

```mermaid
flowchart LR
  I[Your intent] --> A[Atena<br/>challenges the premise<br/>writes the ticket]
  A --> O{Owner<br/>«aprobado»}
  O --> B[Builder agent<br/>own branch, red test first]
  B --> E[Sealed exam<br/>on the exact commit]
  E --> R[Review by<br/>another vendor]
  R --> C[CI green]
  C --> D[orq2 deliver --merge<br/>exact SHA only]
  D --> L[Recap + metrics]
  E -. fails .-> B
  R -. rejects .-> B
```

For a sealed exam, use absolute checkout paths in [step 10](skills/cthulhu/ceremonies.md). The recorded command must be exactly `bash .exam.sh <absolute clone>`, with `--exam <absolute clone>/.exam.sh` naming a regular file. The sandbox uses system Bash. Delivery checks the recorded clone and command, the exact authorized base, candidate, exit code and sealed digest. Rerun exams whose old records lack the clone. These checks establish consistency of a local receipt. They cannot authenticate an edited receipt or guarantee unchanged checkout bytes between hashing and execution.

The size of the ceremony follows the request: a question gets an answer, a fix gets one builder and one review, a slice gets a plan, an exam and a full review.

## Three ways to work

Type `/cthulhu` in a product repo, followed by what you want.

| Mode | You ask | You get |
|---|---|---|
| **Learning** | "How does this module decide X?" | An explanation tied to the code, with file paths |
| **Architect** | "Should we vendor or document these skills?" | Options, trade-offs and a proposed ADR, no code changes |
| **Factory** | "Build this" | A ticket to approve, then the delivery chain above |

## Status

Three different states, never mixed:

| State | Meaning | Today |
|---|---|---|
| **Published** | Official `main`, current docs, identifiable version | ✅ `v1.0.0-field` |
| **Usable in the field** | Installs and runs a controlled real delivery | 🟡 next: first deliveries on [AIRIFLOW](https://airiflow.com) |
| **V1 validated** | All release gates pass with evidence | ❌ NO-GO today (4 pass, 10 partial, 1 not run) |

**Works today, verified:** the delivery guards and exact-SHA merge (ticket 02) · cross-vendor review · stable CI (7 of 7 green after ticket 08) · contract integrity on approval.

**Works today, partly verified:** Mission Control TUI, read-only (01) · panel with sourced values (03) · `orq2 metrics` from recaps (04) · installer `make cthulhu` (05) · headless supervised runs `orq2 run` (06) · Learning, Architect and Factory journeys (07) · criteria pack in [`criteria/`](criteria/).

**Next, not built:** Decision Studio (interactive decisions) · project knowledge Brain · Owner minutes measured automatically · OS sandbox for every builder.

**Known limits:**
- A clean machine needs 10 external skills that the installer does not fetch yet.
- `orq2 update` assumes one folder layout on the maintainer's machine.
- An approval proves the contract was not changed, not who approved it.
- Only the `agy` builder runs in a sandbox; the others run trusted-local in their own worktree.
- An LLM judge's verdict on free text is noisy: the same answer was counted 17/19 and 18/19.
- No time, cost or productivity saving is measured yet, so none is claimed.

The full, sourced account is in [`docs/PRODUCT.md`](docs/PRODUCT.md) §1.1.

## Quickstart

Requires Go 1.25+, `git`, `gh`, `bwrap` and at least one coding-agent CLI (`claude`, `codex` or `agy`).

```bash
git clone https://github.com/MiguelAAR10/cthulhu-orchestrator && cd cthulhu-orchestrator
make cthulhu          # checks tools, installs orq2 + cthulhu into ~/bin, links the /cthulhu skill, reports gaps
orq2 version          # revision=<sha> modified=false
```

Then, in your product repo:

```bash
/cthulhu <your idea, change, complaint or question>   # in Claude Code
orq2 ticket check --ready tickets/NN.md               # the contract is approved at its current revision
orq2 run list                                         # headless runs and their state
orq2 metrics                                          # hours, size, risk and repair rounds per delivery
cthulhu                                               # what waits for you in every project, same as `cthulhu hoy`
cthulhu mission-control                               # the earlier read-only TUI, over slices and tickets
```

## Learn more

| Read | For |
|---|---|
| **[Manual](docs/manual/index.html)** (download and open locally, in Spanish) | What it is, how to use it, the delivery chain with a real ticket, architecture, real status |
| [`CTHULHU.md`](CTHULHU.md) | The operating manual: roles, ceremonies, artefacts |
| [`docs/PRODUCT.md`](docs/PRODUCT.md) | Mission, value, evidence and what is not claimed |
| [`docs/architecture/ARCHITECTURE.md`](docs/architecture/ARCHITECTURE.md) · [`docs/adr/`](docs/adr/) | Architecture and decisions |
| [`docs/deliveries/`](docs/deliveries/) | Recap of every delivery, 01–08 |
| [`criteria/`](criteria/) | The engineering criteria reviews cite |
| [`docs/HISTORY.md`](docs/HISTORY.md) | `orq` 1.0 and `orq2` v2.0, the harness underneath |

## Layout

```text
harness/      orq2 and the cthulhu TUI, in Go
skills/       the /cthulhu entry skill and its ceremonies
criteria/     engineering criteria by domain, with blocking conditions
templates/    ticket, product and delivery templates
tickets/      the contracts of the V1 deliveries
scripts/      installer and verification scripts
validacion/   end-to-end and adversarial checks
docs/         product, architecture, ADRs, deliveries, manual, history
```

---

<div align="center">

<sub>The octopuses are original AI EDGE RUNNERS characters, drawn as pixel art. The Dreamer is our take on Cthulhu (H. P. Lovecraft, 1928).</sub>

**Stop building the factory. Start building with it.**

</div>

### Un encargo de principio a fin

Para un cambio acotado, `orq2 encargo proponer ARCHIVO.json` muestra la tarjeta y `orq2 encargo aprobar ID` la ejecuta en segundo plano tras tu «sí»: construye, comprueba, revisa, repara una vez si hace falta y deja `informe.md`. No hace push ni merge. Si la máquina está cargada, espera turno. Puedes aprobar varios: esperan en una cola por `prioridad` (alta, normal o baja), van `a_la_vez` como mucho (2) y dos que tocan lo mismo nunca construyen juntos. `orq2 encargo cola` dice quién espera y por qué; `orq2 encargo prioridad ID alta` lo adelanta, y tras `espera_s` pasa delante por antigüedad. Si muere un agente o su motor, se retoma solo hasta dos veces seguidas. Tras reiniciar la máquina sigue al escribir a Claude en el proyecto, o con `orq2 encargo reanudar`. Tras un fallo, `orq2 encargo continuar ID`. Modelos, plazos y slice están en la clave `encargo` de `config.json`.

`cthulhu` acepta las mismas órdenes y es la entrada recomendada. Sin argumentos enseña lo mismo que `cthulhu hoy`; el panel antiguo, que solo lee slices y tickets, se abre con `cthulhu mission-control`. Ningún agente se lanza fuera del límite de memoria y CPU (`cthulhu.slice`): si systemd no puede crearlo, el paso no arranca y dice por qué. La clave `ruta` de la tarjeta ajusta el esfuerzo: `"arreglo"` construye y comprueba, sin revisor. `"mision"` abre una sesión de Claude que elige los pasos con `cthulhu mision …`, siempre dentro de lo aprobado: Go comprueba en cada paso el sí, el alcance, la copia limpia y el commit exacto. `cthulhu retomar` devuelve objetivo, decisiones, lo hecho y el siguiente paso.

Una necesidad puede dar un plan de una a cinco tarjetas: `cthulhu encargo proponer` acepta también `{"necesidad":"…","tarjetas":[…]}`. Se guardan juntas o ninguna, `cthulhu encargo plan` dice qué espera cada una, y cada una lleva su propio sí. La que depende de otra no se puede aprobar hasta que el commit de la primera está en la rama actual; entonces `cthulhu encargo renovar ID` la pone sobre ese commit, con otro ID y sin aprobar. Si se integra con squash o rebase, Cthulhu lo reconoce cuando el cambio es exactamente el mismo; si se retocó al integrarlo, no. `limpiar` sigue exigiendo los commits originales.

Lo entregado que ya no quieres se cierra con `cthulhu encargo descartar ID MOTIVO`, o diciéndolo en el chat. Queda en la historia y no borra la rama ni la carpeta. Si lo vuelves a proponer, la tarjeta nueva sustituye a la vieja.

`cthulhu entrada github [N]` lee issues con el `gh` ya instalado y no escribe nada en GitHub. La tarjeta guarda el enlace y la huella de lo leído, nunca el texto. Avisa si ese issue ya tiene tarjeta o si cambió después; con un cambio, el sí del chat no vale hasta renovarla.

`cthulhu entrada linear [ID]` hace lo mismo con las tareas de Linear que ve tu clave. La clave sale solo de `LINEAR_API_KEY`: no se guarda, no se imprime y no pasa a los agentes de un encargo. Si la clave caduca, no se sabe si la tarea cambió y se avisa.

`cthulhu avisos` reúne lo que te necesita en todos tus proyectos: un sí pendiente, un trabajo detenido, un tope o algo entregado. Sale de los diarios, así que sobrevive a un reinicio. `cthulhu avisos visto ID`, en tu terminal, lo quita de la lista sin resolverlo. No envía nada fuera.

Con `cthulhu hook instalar`, en la carpeta donde conversas con Claude Code, un «sí» tecleado como respuesta directa a la tarjeta la aprueba. La tarjeta tiene que verse exacta, carácter por carácter, y cualquier otro mensaje posterior anula el sí mientras la tarjeta no esté aprobada. Después, para pararla: `cthulhu mision cancelar ID`. El aviso de Claude Code no dice quién escribió, así que se confirma en la transcripción de la sesión, con una marca que Anthropic no documenta: si falta, no se aprueba y queda `cthulhu encargo aprobar ID` en la terminal. No distingue a otro programa que teclee en esa misma terminal, ni a un proceso de tu mismo usuario que falsifique los archivos de la sesión o de una nota: esa protección no existe en la 0.1.

`cthulhu brain crear ID` da a cada proyecto su propia memoria de decisiones, fuera del repositorio. Una nota lleva decisión, motivo, fuente, estado y vigencia. `brain anotar` solo guarda propuestas: cuentan cuando el responsable ejecuta `brain adoptar NOTA` en su terminal.

`cthulhu studio` abre `http://127.0.0.1:13150`: qué es el producto, sus componentes, sus reglas y sus funciones, con el estado y el avance que constan. Un mapa propuesto se ve como propuesto hasta que lo adoptas. Las demás vistas siguen en `/sala`: primero lo que espera al responsable, siempre a la vista, y al lado una sala por proyecto. En cada sala, cada agente ocupa su puesto y el trabajo es un cuadradito que pasa de uno a otro cuando el diario registra una entrega. Si nadie trabaja, la sala descansa y enseña lo último que se hizo. Al final, lo terminado. Tiene modo claro y oscuro. Cada misión abre su detalle: qué ha pasado y cuánto tardó, por qué falló, la evidencia y los cambios. «Agentes» enseña quién trabaja con quién y lo que se han pasado; «Historia», lo ocurrido con filtro; «Producto», las decisiones del Brain y el mapa del negocio; «Arquitectura», los componentes y sus funciones; «Skills», las activas, las propuestas y las que tienen problemas. Con varios proyectos dados de alta se ven todos o uno. Se actualiza sola y avisa si pierde la conexión. Solo lee: las decisiones se copian desde ahí y se toman en el chat o en la terminal. Solo atiende en esa máquina. Desde otra, usa un túnel: `ssh -L 13150:127.0.0.1:13150 SERVIDOR`.

`cthulhu medir [ID]` cuenta, por misión, el tiempo total, el de los agentes, las esperas, los intentos y los minutos activos del responsable. Esos minutos son una estimación a partir de la hora de sus mensajes, nunca de su texto, y necesitan `cthulhu hook instalar`. `--minutos N` los corrige y conserva las dos cifras. El resumen divide entre cambios aceptados: integrados en la rama principal, o aceptados con `cthulhu medir ID --aceptar`. Lo que no consta sale como «desconocido». También suma tokens y coste por modelo completo, de constructor, orquestador y revisor, cuando su CLI los da; de un agente cortado a medias no se saben.

Un tope por misión es opcional, en `.orq/config.json` o en la configuración del usuario: `{"encargo":{"tope_usd":5,"tope_min":60}}`. Al llegar, la misión se para antes del siguiente paso y dice cuánto lleva; no corta a quien construye o revisa, así que puede pasarse en un paso. El gasto del orquestador no se conoce hasta que cierra su sesión, y suele ser la mayor parte: deja margen. Cuenta solo el gasto que consta y los minutos de agentes y comprobaciones. Súbelo y usa `cthulhu encargo continuar ID` para seguir.

`cthulhu proyecto alta --nombre N --proposito P`, en la carpeta de cada proyecto y desde la terminal del responsable, lo registra. Nunca se explora el disco. Cada tarjeta queda atada a su proyecto y cada agente recibe su nombre, propósito y reglas. `cthulhu cola --todos` enseña todas las colas por separado; entre proyectos registrados entra antes el que tiene menos trabajo en marcha.

Para empezar, [docs/GUIA.md](docs/GUIA.md). `cthulhu revisar-instalacion` dice qué falta y cómo arreglarlo, sin cambiar nada. `cthulhu demo CARPETA` crea un proyecto con datos de ejemplo para enseñar Studio.

`cthulhu arquitectura` lee del último commit los componentes, sus relaciones y sus funciones, sin ejecutar nada del proyecto. `cthulhu skills comprobar` busca problemas en las skills. `cthulhu skills proponer` guarda una aprendida de al menos dos casos; solo cuenta cuando el responsable la adopta en su terminal, y nunca da permisos.

`cthulhu servicio instalar` crea, desde la terminal del responsable, una unidad de systemd de usuario que retoma lo aprobado en cada proyecto dado de alta al encender la máquina. Con `--studio` abre además Studio en 127.0.0.1. `servicio ver` enseña los archivos exactos sin crear nada y `servicio quitar` los borra. Si cambias de sitio el binario o tu PATH, vuelve a instalarlo.

`cthulhu calidad detectar` propone controles (tipos, lint, pruebas, compilación, secretos) leyendo `Makefile`, `package.json`, `go.mod` y `pyproject.toml`, sin ejecutar nada. `cthulhu calidad guardar`, en la terminal del responsable, los declara en `.orq/calidad.json`, fuera de Git. La tarjeta los muestra y el sí los cubre: si cambian, hace falta otra tarjeta. Todos corren sobre el commit exacto en una copia limpia y comparten el plazo `comprobar_s`. Un obligatorio que falla o falta, o un cambio que debilita un control, bloquea la entrega. Las claves en el cambio se buscan siempre, con o sin controles, y nunca se imprimen. Las pruebas saltadas o borradas y los controles tocados también se buscan siempre. Sin controles declarados, la tarjeta puede aprobar un cambio en `Makefile` u otra configuración nombrando esa ruta en `toca`, y el borrado de una prueba si además dice «Borra RUTA». Con controles declarados no hay excepción. Saltar una prueba no se admite nunca. El informe une cada criterio con lo que lo respalda, o dice «sin comprobar».

`cthulhu limpiar` lista carpetas, copias y ramas que creó Cthulhu, con su tamaño y el motivo para borrarlas o conservarlas. No borra nada. Solo son candidatas las de misiones terminadas, sin archivos sin guardar (tampoco ignorados), sin procesos y ya integradas. `cthulhu limpiar aplicar HUELLA` borra esa lista exacta desde la terminal del responsable, vuelve a comprobar cada una y anota su commit. Si se corta, repite la misma orden.

### Ejecución local de un lote autorizado

Desde el checkout principal, consulta `orq2 workflow next`. Entrega las órdenes de confianza por entrada estándar con `orq2 workflow drive < "$lote"`. Guarda el lote fuera del repositorio. Los comandos tienen los permisos de tu terminal. Revisa sus argumentos y evita incluir secretos, ya que el supervisor registra la orden. El ejemplo muestra la forma de una entrada.

```json
[{"ticket":"03","revision":"<revisión aprobada de 64 caracteres>","base":"<commit inicial de 40 caracteres>","attempt":1,"branch":"feat/tarea","worktree":"/ruta/absoluta/worker","provider":"codex","log":"/ruta/externa/worker.log","build":["/ruta/constructor","03"],"check":["make","ci"],"heavy":"test","critical":true}]
```

- Usa un worktree vinculado, limpio y con el contrato aprobado idéntico. Si existe un plan, incluye `task` con la tarea elegible. Pasa las instrucciones de la tarea y cualquier respuesta en la propia orden del constructor. El proveedor identifica el comando elegido. La autenticación sigue en la terminal. `box` activa el aislamiento adicional del constructor cuando corresponde.
- Se admiten hasta 32 entradas. El selector comprueba cada ticket bajo el bloqueo del supervisor. El constructor debe dejar un nuevo commit limpio descendiente de la base. Las verificaciones usan el intento siguiente y el turno compartido de `test`, `build` o `browser`. Se ejecutan después de las construcciones, primero las críticas. Para verificar solamente un commit conocido omite `build`, `revision`, `task` y `box`. Esta operación consume el intento indicado.
- Observa con `orq2 run list` o `orq2 workflow studio > /tmp/entrega.html`. Una señal de interrupción o cancelar el proceso activo detiene el lote. Repite el lote idéntico para recuperar pasos completados. Un intento fallido, una pregunta o un estado desconocido requieren diagnóstico. No se reintentan automáticamente. Los trabajos bloqueados producen salida distinta de cero aunque otros terminen.
- `orq2 run cancel OP` registra la petición para esa operación. El supervisor comprueba el diario y las señales SIGINT y SIGTERM justo antes de escribir `run` en la tubería del proceso retenido. Si observa la interrupción en ese control, el comando queda sin ejecutar (`released: false`). Si llega después de la última lectura, puede competir con la liberación y dejar efectos. Una interrupción procesada tras liberar el comando marca fallo aunque el hijo salga en cero. El diario distingue el resultado del supervisor de `exit_code` o `signal` del hijo. Si el cierre gana la carrera, una petición tardía para esa operación no interrumpe la siguiente.
- El resultado acredita el comando ejecutado sobre el commit indicado. Siguen pendientes la revisión independiente, las obligaciones de entrega y la decisión de merge del Owner.
