# Lente B — varios agentes, terminales y suscripciones

Lectura 2026-11-21. [V] visto en archivo local. [U] inferencia. [W] página. [X] post. No corrí Herdr.

## 1. Resumen

Quien corre varios agentes valora un panel por agente, una copia git por escritor y un aviso cuando el agente espera a la persona.
Herdr ya da paneles, estados y espera entre Claude, Codex y Grok. Cada CLI, por su lado, ya da copias de trabajo y subagentes.
El patrón que se repite es un login propio por vendedor, un escritor por copia y pocos vivos a la vez.
Cinco escritores queman cuota y disco. La doc de Claude dice que las sesiones paralelas multiplican el uso.
La cuota no es un cupo fijo: Claude tiene ventana de 5 horas y tope semanal; Codex Plus estima por 5 horas y Pro hoy no tiene ese tope.
Cambiar de modelo no salva el tope de sesión o el semanal de Claude. En Codex, el modo rápido cuenta doble o más.
Nuestro envío usa `agent prompt` sin `--wait`. La skill dice que eso no prueba que el turno empezó.
Eso encaja con el ítem 5 del plan (entrega confirmada y contrato de vida) y con los fallos de texto pegado, panel muerto y corte a mitad.

## 2. Hallazgos

| Quién | Fecha | URL | Afirmación | Peso | Efecto en el plan |
|---|---|---|---|---|---|
| Doc Claude Code | leída 2026-11-21 | https://code.claude.com/docs/en/agents | Cinco modos paralelos (subagentes, `claude agents`, equipos en prueba, flujos, proyectos). Las copias git aíslan archivos. Varias sesiones multiplican tokens. | alto [W] | Confirma el techo de D30. El visor nativo no reemplaza un panel donde también viven Codex y Grok. |
| Doc legal Claude Code | leída 2026-11-21 | https://code.claude.com/docs/en/legal-and-compliance | El binario sin modificar, con el login del propio comprador, está permitido. Un tercero no puede ofrecer login de Claude ni guardar el token ni enrutar pedidos de otros por planes Free, Pro, Max o Ultra. | alto [W] | Confirma lanzar el CLI oficial en el panel. Contradice un proxy de cuentas. |
| Usage Policy | vigente; leída 2026-11-21 | https://www.anthropic.com/legal/aup | Prohíbe revender o hacer de proxy, incluir servicios que enrutan por suscripciones de consumo o mienten el cliente. También varias cuentas para esquivar controles o un bloqueo. | alto [W] | El mismo límite. No dice si una segunda suscripción personal, pagada y usada por el mismo dueño, está bien. |
| Doc de costos Claude | leída 2026-11-21 | https://code.claude.com/docs/en/costs | El asiento tiene ventana de 5 horas y tope semanal, compartidos con el chat. Ese tope no se salva con `/model`. Un tope de una familia de modelos sí. `/usage` muestra la barra. | alto [W] | Hay que leer `/usage` antes de abrir otro Claude. Esperar el reset es una ruta válida. |
| Boris Cherny | 2026-10-28 | https://x.com/bcherny/status/2115592371224346734 | El gasto fuerte vino de esfuerzo alto, metas, flujos, equipos y trabajos largos. Los subagentes heredan el esfuerzo. | alto [X] | Confirma expertos cortos y con esfuerzo bajo. Contradice un equipo permanente. |
| Diego Haz | 2026-10-09 | https://x.com/diegohaz/status/2108662928501035481 | En una sesión, 5–7 subagentes quietos reinyectaron cientos de miles de tokens. Él atribuye caché de 5 min en el hijo frente a 1 h en el padre. | medio [X] | Confirma no dejar expertos esperando. El número de 5 min no está en la doc que leí. |
| Precios Codex | leída 2026-11-21 | https://learn.chatgpt.com/codex/pricing.md | Work y Codex comparten bolsa. Plus: estimados de mensajes locales por 5 horas (Astra mucho menos que Luna). Pro: hoy sin tope de 5 horas. Puede haber tope semanal. Nube y local comparten. La clave de API es otra factura y no incluye la nube. Rápido 2×–2,5×; ultrarrápido 6×–8×. `/status` muestra el resto. | alto [W] | Codex es el segundo asiento, no un clon gratis de Claude. La API queda para la integración continua. |
| Worktrees Codex | leída 2026-11-21 | https://learn.chatgpt.com/docs/environments/git-worktrees.md | Una rama solo puede estar en un sitio. Lo ignorado por git no viaja salvo `.worktreeinclude` (`.env`). Guarda 15 copias propias y avisa del disco. | alto [W] | Confirma copia por escritor, lista de archivos locales y borrado. Encaja con clones incompletos. |
| Patch | 2026-11-22 | https://x.com/PatchOnChain/status/2124292216281768368 | Cuatro agentes en copias: `index.lock` rotos, 60 GB de `node_modules` fantasma y ediciones que se colaron al directorio principal. La copia aísla el disco, no la percepción del agente. | medio [X] | Contradice abrir varios escritores sobre el mismo checkout. Pide zona y borrado. |
| Ryan Lanciaux | 2026-11-21 | https://x.com/ryanlanciaux/status/2124282740183040205 | Herdr: un agente abre panel o pestaña y arranca otro. | medio [X] | Confirma el valor del arranque entre agentes. Ya está en la skill. |
| J.L. W | 2026-11-22 | https://x.com/JarlinnWu/status/2124296711787123098 | Herdr en un Linux remoto, por Tailscale, con Claude Code, Codex, Pi y DeepSeek. | medio [X] | Confirma Herdr como lugar común de varios CLI. Nuevo frente a un visor de un solo vendedor. |
| カワリミ人形 | 2026-11-22 | https://x.com/kawarimidoll/status/2124294339685654919 | workmux (copia + ventana tmux) le parece útil. | bajo [X] | El gusto está; el detalle está en la fila de workmux. |
| workmux | guía, búsqueda 2026-11-21 | https://github.com/raine/workmux y https://workmux.dev/guide/ | Une copia git y ventana (tmux, kitty, WezTerm, Zellij). Estado del agente en el nombre. Copia `.env`. Agentes nombrados incluyen `grok`. | medio [W] | Repite lo que Herdr más git ya pueden hacer. No suma un producto. |
| Claude Squad | README, búsqueda 2026-11-21 | https://github.com/smtg-ai/claude-squad | TUI sobre tmux: cada tarea, sesión y espacio git propios, para Claude Code, Codex y otros. | medio [W] | Igual: el valor es la copia, no el nombre del TUI. |
| Grok Build, nota | 2026-05-25 | https://x.ai/news/grok-build-cli | Subagentes en paralelo y copias de trabajo. Modo `-p`. Nació en SuperGrok y X Premium Plus. | alto [W] | Solapa el visor y las copias dentro de Grok. Herdr sigue haciendo falta para mezclar vendedores. |
| Índice Grok | leído 2026-11-21 | https://docs.x.ai/llms.txt | Nombra tablero, subagentes, worktrees, tareas de fondo y límites de la suscripción X. | alto el índice [W] | Los cuerpos devolvieron 404. Ver sección 6. |
| Skill Herdr | archivo local | herdr-skill.md:139-147 y :171 | `agent prompt` con `--wait` exige actividad (`working` o `blocked`) en unos segundos o devuelve `agent_prompt_stalled`. Un tiempo agotado no prueba que el texto no entró: no se reenvía a ciegas. | alto [V] | Confirma el ítem 5. Nuestro envío no usa esa espera. |
| Adaptador | herdr.go:156-159 | `harness/internal/terminal/herdr/herdr.go` | `Avisar` llama `agent prompt` sin `--wait`. `Estado` usa `agent get` y trata «no existe» como ausente (162-174). | alto [V] | El contrato de vida tiene la mitad hecha. Falta la entrega confirmada. |
| Skill, estado | herdr-skill.md:59 | mismo archivo | Grok y Antigravity pueden verse `idle` con tareas de fondo vivas. `idle` no prueba que el trabajo terminó. | alto [V] | Un contrato que mata al primer `idle` cortaría a Grok mal. |
| Registro | filas E01, E02, E20 y nota del vigilante | registro de defectos | Texto en la caja sin enviar; paneles cerrados seguían vivos; corte de flujo y un «continúa»; el vigilante emparejó otro espacio y despertó 79 min tarde. | alto [V] | Los posts y la skill describen el mismo fallo. |

## 3. Patrón de ruteo que sí se ve

Nombre: un dueño, un login por vendedor, un escritor por copia, dos vivos como techo.

1. Cada CLI oficial, sin parche, entra con el login de quien paga. Así lo permite la página legal de Claude. El panel solo lo hospeda.
2. Quien construye es el asiento que ya hace el trabajo largo. Codex entra si el fallo es de otro tipo o si la ventana de Claude está llena, y entra a una tarea acotada. Grok entra a leer y a revisar, como ya dice D35, porque el costo de usarlo como segundo escritor no está medido.
3. Como máximo dos escritores, cada uno en su copia y su rama. El experto de D30 es una llamada corta con lista de chequeo, no un panel que espera el siguiente mensaje. Cherny: el esfuerzo se hereda. Haz: el hijo quieto vuelve a pagar el contexto.
4. Antes de abrir el segundo Claude, mirar `/usage`. Antes de abrir Codex, mirar `/status`. Si la ventana de 5 horas está alta, esperar el reset o pasar el juicio al otro vendedor. El umbral concreto de «alta» no está medido aquí [U].
5. La clave de API solo para el trabajo de integración continua: otra factura, sin las funciones de nube de Codex.
6. Al cerrar, borrar panel y copia. Codex guarda 15 y aun así avisa del disco. Patch, con cuatro, llenó el disco y rompió el índice de git.

Costo: un asiento no se estira por abrir más paneles. Se parte. Claude comparte la bolsa con el chat. Codex Plus puede gastarse en decenas de mensajes del modelo caro por cada 5 horas, y el modo rápido lo multiplica. Pro quita el tope de 5 horas hoy, no la factura del modelo caro ni el posible tope semanal.

## 4. Riesgos

Términos. Enrutar pedidos de otra persona por un plan de consumo, o guardar el token de Claude, cae en la Usage Policy y en la página legal. Lanzar el binario oficial en un panel, con el login del dueño, es el camino que esa página deja abierto. Varias cuentas para esquivar un tope o un bloqueo están prohibidas. Una segunda suscripción personal, usada por el mismo dueño, no está escrita ni a favor ni en contra en lo que leí.

Cuota. El reset de Claude es ventana móvil de 5 horas más un semanal, no un reloj que el arnés pueda calcular sin preguntar a `/usage`. Codex puede dejar terminar el turno en curso al llegar al tope, con un límite de uso justo, y luego ofrece créditos. Eso no revive un panel que nosotros dimos por muerto. Grok puede figurar `idle` con trabajo de fondo: un contrato de vida atado solo a `idle` mata o da por hecho demasiado pronto [V]. Reenviar tras `agent_prompt_stalled` puede duplicar el pedido [V skill:171].

Disco y memoria. No hay una fila de RAM en el registro que leí. Sí hay paneles muertos (E02) y el caso de Patch: copias que dejan `node_modules` enormes y tocan el checkout principal. La copia no aísla puertos, ni el índice de git si dos procesos lo pisan, ni lo que el agente cree que es «el» directorio.

Identidad. Un solo usuario de la máquina, con las herramientas ya autenticadas, es el que heredan todos los paneles. Eso no lo arregla el ruteo de suscripciones.

## 5. Qué sumar al plan

1. En el ítem 5, la entrega confirmada es `agent prompt --wait` (o el equivalente que exija actividad) y tratar `agent_prompt_stalled` como no entregado, sin segundo envío a ciegas. Prueba: el texto pegado de E01 no se queda en la caja, y un fallo de espera no duplica el pedido.
2. En el mismo ítem, el contrato de vida pregunta `agent get`. Si Herdr dice que no existe, el envío falla en voz alta (E02). `idle` en Grok no cuenta como fin si la skill avisa de tareas de fondo. El vigilante filtra por el id de espacio: los id públicos se repiten entre máquinas [V skill:91] y el vigilante ya emparejó otro espacio.
3. Política de copias, de una página: una por escritor, archivos locales listados (el `.worktreeinclude` de Codex es el modelo), tope, y borrado al cerrar el panel. Prueba del ítem 5 más esta: matar el panel lo muestra muerto, y no quedan copias con dependencias duplicadas.
4. Hoja de ruteo: rol, CLI, comando de cuota, cuándo no se abre. Medir una historia real antes de pagar otro asiento. D35 ya dice que ese costo no está medido.
5. Dejar fuera otro multiplexor (Claude Squad, workmux, cmux, Conductor). El valor que la gente repite ya está en Herdr más git, o dentro de cada CLI. Sumar una app es ceremonia de más (miedo a la sobreingeniería).

## 6. Sin verificar

Los cuerpos `docs.x.ai` de worktrees, tablero, subagentes y límites de la suscripción X: el índice los nombra y, al pedirlos, respondieron 404. No uso flags de `grok worktree` ni cifras de la bolsa de Grok.
Si esa bolsa semanal se comparte con Cursor. @grok (2026-11-21, https://x.com/grok/status/2124289963285979548) dijo que los planes de pago usan una bolsa semanal. No nombró Cursor.
Términos de OpenAI sobre compartir cuenta o un segundo asiento personal. No abrí esa página.
El TTL de 5 minutos de Haz. La doc de costos muestra un ejemplo de 1 h en la conversación principal y dice que esa línea no incluye subagentes.
Quota Boss y un «29 % menos de Claude». No abrí el repositorio.
Listas de «alternativas» en sitios de ranking. Las dejé fuera: mezclan productos y no muestran el fallo.
El help guardado en los hechos de Herdr repite la ayuda general en varios subcomandos. No lo uso como prueba de flags.
No medí aquí cuánto dura la ventana real de nuestras cuentas ni cuántos GB dejan nuestras copias.
