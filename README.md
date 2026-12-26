<div align="center">

<img src="assets/cthulhu-the-dreamer.gif" alt="The Dreamer — a pixel-art octopus that wakes, thinks and smiles" width="400">

# CTHULHU

[Guía rápida de la versión 2.0 y recuperación](docs/USO-2.md) · [Límites conocidos](docs/LIMITES-2.md)

</div>

Cthulhu is a local software factory: the Owner states intent, Atena writes a card or a ticket, coding agents implement that contract on their own branch, and `orq2` checks approval, runs the checks and records the delivery.
It is not a model, not a hosted service, and not a sandbox for every builder CLI. A model's "done" is not treated as proof. The Owner keeps the final say.

`orq2 version` prints `2.0.0 revision=<40-char sha> modified=false`. Tag `v2.0.0` peels to `41545a2`; `main` is at `e411a3c`. This README describes the integration branch built on `main`: the encargo motor and missions, Brain 0.1, context renewal, the F01–F05 fixes and the audit fixes. Until it is merged, `main` does not have them.

By **[AI EDGE RUNNERS](https://ai-edgerunners-landing.vercel.app)** — *Understand. Design. Deliver. Evolve.*

## What it is not

- Not a coding agent. Claude Code, Codex, Gemini (`agy`) and Grok still write and review the code; this repo supplies the skill, the criteria and the `orq2` / `cthulhu` binaries.
- Not authenticated approval. An approval proves the contract was not changed afterwards, not who approved it (`docs/architecture/ARCHITECTURE.md` §4.1).
- Not isolation for every builder. See [Known limits](#known-limits).

## Quickstart

`harness/go.mod` keeps the `go 1.25` language line and asks for `toolchain go1.26.12`: with the default `GOTOOLCHAIN=auto`, an older Go downloads that toolchain. Go 1.25 no longer gets security fixes, and its last patch still has 18 standard-library vulnerabilities this code reaches (govulncheck). Build from `harness/`: from the repository root `go build ./...` fails (`directory prefix . does not contain main module`).

```bash
git clone https://github.com/MiguelAAR10/cthulhu-orchestrator && cd cthulhu-orchestrator
mkdir -p "$HOME/bin"
(cd harness && go build -trimpath -o "$HOME/bin/orq2" ./cmd/orq)
(cd harness && go build -trimpath -o "$HOME/bin/cthulhu" ./cmd/cthulhu)
export PATH="$HOME/bin:$PATH"
orq2 version                # 2.0.0 revision=<40-char sha> modified=false
cthulhu --version           # cthulhu 2.0.0 revision=<40-char sha> modified=false
orq2 revisar-instalacion    # what is missing to work, and the exact command; changes nothing
```

In a fresh Git repository (its main checkout, not a linked worktree), these commands exited 0 on this branch:

```bash
orq2 modelos
orq2 config ver
orq2 proyecto lista
orq2 hoy
orq2 encargo cola
orq2 encargo ver
orq2 mision ver
orq2 tablero
orq2 mapa
orq2 producto
orq2 brain crear demo
orq2 brain ver
orq2 workflow start 'Quiero permitir cambios de cita sin perder el turno anterior'
orq2 workflow next
```

`/cthulhu` is a skill inside the agent CLI, not a shell command (`skills/cthulhu/SKILL.md`). `orq2 --help` lists every command.

### Installer (`make cthulhu`)

`make cthulhu` builds `orq2` and `cthulhu` into `$(BIN)` (default `$HOME/bin`), links the `/cthulhu` skill and reports gaps (`scripts/install-cthulhu.sh`). It requires `go`, `git`, `gh`, at least one of `claude`, `codex` or `agy`, `bwrap` unless `CTHULHU_ARGS=--fix-only`, and ten skills under `$HOME/.agents/skills` that it does not fetch (listed in the script).

## How a delivery works

```mermaid
flowchart LR
  I[Your intent] --> A[Atena<br/>challenges the premise<br/>writes the card]
  A --> O{Owner<br/>yes to the exact card}
  O --> B[Builder: claude<br/>own branch and worktree<br/>file tools only]
  B --> E[Project checks and the card's command<br/>on a clean copy of the commit]
  E --> R[Review by another vendor<br/>codex or grok, read-only]
  R --> D[Delivered branch<br/>or a draft PR, with a yes]
  E -. fails .-> B
  R -. rejects .-> B
```

### Encargos and missions

- `orq2 encargo proponer ARCHIVO.json` turns a card into a proposal and `orq2 encargo aprobar ID` is the Owner's yes. The motor then builds, checks, reviews and delivers in the background. `orq2 encargo cola` shows who runs, who waits and why; `orq2 encargo ver ID` shows the card and its state.
- The card's `ruta` sets the effort: `arreglo` (builder and check, no reviewer), the default (builder, check and reviewer) or `mision`, where an AI orchestrator picks the steps with `orq2 mision lanzar` and Go keeps the limits and the per-mission caps `tope_usd` and `tope_min`.
- **Builder ≠ reviewer.** The builder is Claude. A card whose reviewer is also Claude is refused when it is proposed, reviewed or delivered, and the message gives the exact block to add to the configuration: `{"encargo":{"revisor_por_defecto":"codex"}}` or `{"encargo":{"revisor_por_defecto":"grok"}}`, or `"revisor":"codex"` / `"revisor":"grok"` in the card. `{"encargo":{"revisor_mismo_proveedor":true}}` accepts a same-vendor review knowingly, and the card then says so. Codex reviews with `codex exec --sandbox read-only` and a strict schema; Grok with `--sandbox read-only` and read-only tools.
- Every obligation of a card has a stable id. The reviewer reports, per id, what it checked (`observaciones`), and a delivery with rules that lack evidence says how many remain unchecked.

### Brain 0.1

`orq2 brain crear ID` creates and binds a project Brain. `orq2 brain subir ARCHIVO --tipo reunion|daily|idea|research|entrevista|senal` adds a source; `brain extraer`, `brain resumen` and `brain impacto` read it with a model; `brain adoptar` and `brain vincular` are the Owner's decisions, from their own terminal. The Brain proposes; it never approves.

### Studio

`orq2 studio [--puerto N]` serves live missions, read-only, on `127.0.0.1` only (default port 13150). `orq2 studio datos` prints the same data as JSON without opening a port. The v4 interface under `/estudio/` is built on a separate branch; on this branch `/estudio/` answers 404.

### Context renewal

The Claude sessions the motor starts are renewed before their window fills: by default at 50 % of 200 000 tokens (`contexto.porcentaje` and `contexto.tokens`, see `orq2 config ver`). An orchestrator that lost its motor is renewed too.

### F01–F05 motor fixes

A resumed step does not repeat a commit it already made; a reverted dependency no longer counts as integrated; measurement attributes each run to one accepted change and totals its minutes; the queue reads each proposal once per round; a skill counts as used only if its agent started; each obligation has a stable id linked to its checks.

## Status

Knowledge states are those in [`CONTEXT.md`](CONTEXT.md). **Verified** means a command exited 0 or a test passed on this branch. **Implemented** means the code exists and is tested with fake agents, but was not run live with real agents. **evidence-not-public** means it lives only on the Owner's machine.

| Item | State | Evidence |
|---|---|---|
| Commands in the Quickstart | Verified | exit 0 in a fresh repository |
| Encargo motor: build, check, review, deliver, resume | Implemented | `harness/internal/app/encargo*_test.go` with fake `claude`, `codex`, `grok` |
| Builder ≠ reviewer; Codex and Grok reviewers | Implemented | `TestEncargoRechazaRevisorDelMismoProveedor`, `TestEncargoRevisorDeOtroProveedor` |
| Brain 0.1 | Implemented | `orq2 brain crear` and `brain ver` exit 0; extraction needs a model |
| Studio (`orq2 studio`) | Implemented | 127.0.0.1 only; the v4 `/estudio/` is not on this branch |
| Deliveries and reviews cited in `docs/PRODUCT.md` | evidence-not-public | they cite `~/cthulhu-evidence/…`, not in this repository |
| Owner minutes and savings | Unknown | not measured automatically, so not claimed |

## Known limits

Read [`docs/LIMITES-2.md`](docs/LIMITES-2.md). Also, on this branch:

- **Partial isolation.** Only the `agy` builder has a bwrap profile (`harness/internal/sandbox/builder.go`). The encargo builder runs `claude --restricted` with file tools and no terminal, and reviewers run read-only. Without `--box`, `orq2 run` starts the command directly and the child inherits the caller's environment.
- **No cgroup cap without systemd.** Where there is no systemd user manager (a container, a CI runner), an agent runs in its own session and process group, without the `cthulhu.slice` memory and CPU cap, and the launch records `containment_note`. Where systemd exists but cannot create the scope, nothing is launched.
- **Local evidence.** Run journals, receipts and reviews live in the local state directory (`ORQ_STATE`); older delivery evidence lives in `~/cthulhu-evidence`. Neither is public, so outside the Owner's machine those claims are Unknown.
- An approval proves the contract was not changed, not who approved it.
- `docs/PRODUCT.md`, `docs/BACKLOG.md` and `docs/architecture/ARCHITECTURE.md` are V1 snapshots and predate encargos, Brain 0.1 and Studio.
- A clean machine needs ten external skills that the installer does not fetch.

## Learn more

| Read | For |
|---|---|
| [`docs/USO-2.md`](docs/USO-2.md) | Cthulhu 2.0 in five minutes, Studio, recovery (Spanish) |
| [`docs/LIMITES-2.md`](docs/LIMITES-2.md) | Known limits of 2.0 (Spanish) |
| [`docs/MAPA-PRODUCTO.md`](docs/MAPA-PRODUCTO.md) | Product map and optional Brain topics (Spanish) |
| [`CTHULHU.md`](CTHULHU.md) | Operating manual: roles, ceremonies, artefacts |
| [`CONTEXT.md`](CONTEXT.md) | Knowledge-state vocabulary |
| [`skills/cthulhu/`](skills/cthulhu/) | The `/cthulhu` skill: cards, tickets, ceremonies |
| [`docs/adr/`](docs/adr/) | Decisions |
| [`criteria/`](criteria/) | Engineering criteria reviews cite |

## Guía detallada (español)

### Un encargo de principio a fin

Para un cambio acotado, `orq2 encargo proponer ARCHIVO.json` muestra la tarjeta y `orq2 encargo aprobar ID` la ejecuta en segundo plano tras tu «sí»: construye, comprueba, revisa, repara una vez si hace falta y deja `informe.md`. No hace push ni merge. Si la máquina está cargada, espera turno. Puedes aprobar varios: esperan en una cola por `prioridad` (alta, normal o baja), van `a_la_vez` como mucho (2) y dos que tocan lo mismo nunca construyen juntos. `orq2 encargo cola` dice quién espera y por qué; `orq2 encargo prioridad ID alta` lo adelanta, y tras `espera_s` pasa delante por antigüedad. Si muere un agente o su motor, se retoma solo hasta dos veces seguidas. Tras reiniciar la máquina sigue al escribir a Claude en el proyecto, o con `orq2 encargo reanudar`. Tras un fallo, `orq2 encargo continuar ID`. Modelos, plazos, slice y el proveedor del revisor (`revisor_por_defecto`: `codex` o `grok`, nunca el del constructor salvo `revisor_mismo_proveedor`) están en la clave `encargo` de `config.json`.

`cthulhu` acepta las mismas órdenes y es la entrada recomendada. Sin argumentos enseña lo mismo que `cthulhu hoy`; el panel antiguo, que solo lee slices y tickets, se abre con `cthulhu mission-control`. Donde hay systemd de usuario, ningún agente se lanza fuera del límite de memoria y CPU (`cthulhu.slice`): si systemd no puede crearlo, el paso no arranca y dice por qué. Sin systemd de usuario (un contenedor, una CI), el agente corre en su propia sesión y grupo de procesos, sin ese tope, y el lanzamiento lo anota en `containment_note`. La clave `ruta` de la tarjeta ajusta el esfuerzo: `"arreglo"` construye y comprueba, sin revisor. `"mision"` abre una sesión de Claude que elige los pasos con `cthulhu mision …`, siempre dentro de lo aprobado: Go comprueba en cada paso el sí, el alcance, la copia limpia y el commit exacto. `cthulhu retomar` devuelve objetivo, decisiones, lo hecho y el siguiente paso.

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

## Layout

```text
harness/      orq2 and the cthulhu TUI, in Go
skills/       the /cthulhu entry skill and its ceremonies
criteria/     engineering criteria by domain, with blocking conditions
templates/    ticket, product and delivery templates
tickets/      contracts 01–08 and 14
scripts/      installer and verification scripts
validacion/   end-to-end and adversarial checks
docs/         product, architecture, ADRs, deliveries, 2.0 usage and limits
```

---

<div align="center">

<sub>The octopuses are original AI EDGE RUNNERS characters, drawn as pixel art. The Dreamer is our take on Cthulhu (H. P. Lovecraft, 1928).</sub>

</div>
