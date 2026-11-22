# Auditoría: Herdr como base de la fábrica (lente repo y docs)

Marcas: **[V]** visto en `herdr -h`, en la skill copiada o en código (cita). **[U]** inferencia. **[X]** página pública. Herdr de esta máquina: ayuda de `herdr --help` (2026-11-21). La hoja de hechos dice 0.9.5. No invento comandos.

## 1. Resumen

Herdr ya da espacios, pestañas, paneles y el ciclo del agente: idle, working, blocked, done, unknown.
El adaptador solo abre, arranca, escribe el prompt, pregunta si el nombre existe y cierra el panel.
E01 (texto en la caja) y E02/E03 (registro que lista paneles muertos) bajan con `agent prompt --wait` y con leer `agent_status`, sin bus nuevo ni latido propio.
El canal de mensajes y el recibo se quedan: Herdr no prueba el trabajo ni reparte la cuota de las suscripciones.
Cada especialista es un kind que esta sesión ya corre (claude, codex, grok), un panel con nombre; la cuota es la de ese kind.
Hoy hay 11 agentes en 5 espacios y 11 pestañas: cada idle sigue ocupando RAM.
Convención: un espacio por repo, una pestaña por slice, la cierra el despachador en el mismo turno del cierre.
Máquinas remotas, sesiones extra, rótulos y los worktrees de Herdr esperan: no quitan los minutos ya medidos.

## 2. Qué usar

| Función | Qué hace | Dolor que baja | Esfuerzo | Veredicto |
|---|---|---|---|---|
| `agent wait` y `agent prompt --wait` | Espera un estado (idle, working, blocked, done, unknown). Sin `--until`, encajan idle, done o blocked. Con `--wait`, si el agente no estaba trabajando, exige ver working o blocked en 5 s; si no, `agent_prompt_stalled`. Si ya trabaja, puede bastar el fin del turno en curso. Sin `--wait` el éxito solo confirma que se escribió el texto. [V] `herdr agent wait -h`, `herdr agent prompt -h` | E01 (caja con texto sin turno). E20 solo como señal (blocked o stalled): Herdr no reanuda la suscripción. Parte de E02 si «ver» lee el mismo estado | Bajo: un cambio en el envío | Adoptar ahora |
| `pane wait-output` | Busca ya en la foto del panel (`--match` o `--regex`) y sigue sondeando. Sin `--timeout` espera para siempre. [V] `herdr pane wait-output -h` | Sirve a un comando de shell, no a un agente. El examen no corre en un panel | Bajo el día que haya un comando de panel | Siguiente |
| `notification show` | Toast con título, cuerpo, esquina y sonido none/done/request. [V] `herdr notification show -h` | El dueño deja de mirar paneles (aviso al humano, dejado para la versión siguiente). No toca E01–E03 | Bajo | Siguiente |
| Integración y `pane report-agent` | `integration` instala, quita o muestra estado. `report-agent` publica idle/working/blocked/unknown, más un comando de reanudar. [V] `herdr integration -h`, `herdr pane report-agent -h`. Hoy `agent list` ya trae `agent_status` (5 idle, 4 working, 2 done; 7 claude, 3 grok, 1 codex) [V] `herdr agent list` | El ciclo real quita el latido casero (E02). `report-agent` es para un agente que Herdr no reconoce; estos tres kinds ya tienen estado | Revisar `integration status` (no lo corrí) | Adoptar ahora la integración de esos kinds. Saltar escribir `report-agent` propio |
| `worktree` | Lista, crea, abre o quita un checkout y lo abre como espacio. [V] `herdr worktree -h`. `--trust-repository` es confianza de git para ese pedido [V] skill de Herdr, regla de seguridad | No baja E01–E03. El diálogo «¿confías en esta carpeta?» (E05) es del agente, no de git | Alto: choca con la copia y el examen del slice | Saltar |
| Layout, zoom, input | `pane layout` dice la geometría. `pane zoom` agranda. `pane input --right-click herdr\|pane` elige quién recibe el clic. [V] `herdr pane layout -h`, `zoom -h`, `input -h`. La skill parte a la derecha si el panel es ancho y abajo si es alto [V] skill, «Start and coordinate» | Columnas imposibles de leer. El zoom y el clic no quitan errores medidos | Bajo la dirección del split | Adoptar ahora la dirección. Saltar zoom y clic |
| `report-metadata` | Rótulo, etiqueta de estado y tokens de adorno en panel o espacio, con `--ttl-ms`. [V] `herdr pane report-metadata -h`, `herdr workspace report-metadata -h` | Ningún E medido. Un TTL de rótulo no es un vencimiento de proceso | Bajo y fácil de convertir en ceremonia | Saltar |
| `session` | Lista, ata, para y borra sesiones con nombre. [V] `herdr session -h`. La skill manda el experimento a una sesión con nombre cuando hace falta un servidor aislado [V] skill, reglas de seguridad | Otro servidor suma RAM. El vigilante del día de prueba ya emparejó otro espacio (nota del registro, 79 min) | Nulo si no se crean | Saltar. Una sesión persistente |
| `machine` y `--remote` | Perfiles SSH: listar, estado, alta, baja. [V] `herdr machine -h`. Sin `--machine` el comando sigue en la sesión local; el mismo id existe en dos máquinas [V] skill, «Use IDs» | No hay una segunda máquina en los dolores medidos. Mezcla la identidad (queda para después) | Alto | Saltar |
| `api` | `snapshot` del estado vivo y `schema` del protocolo. [V] `herdr api -h` | Una lectura para reconciliar el registro (E02, E03) en el doctor | Medio, y solo por la CLI | Siguiente, como lectura. No hablar el socket a mano |

## 3. Qué hace mal el adaptador

No hay bucle de sondeo en el adaptador. El fallo es salir antes de saber el ciclo. Herdr, en `pane wait-output`, sondea él [V] su `-h`.

**Prompt sin confirmar.** `Avisar` corre `agent prompt DESTINO TEXTO` y vuelve cuando el proceso sale, con tope de 15 s (`harness/internal/terminal/herdr/herdr.go:20`, `:156-159`). La prueba fija ese comando sin `--wait` (`herdr_test.go:92`). La ayuda dice que ese éxito solo confirma la escritura. El tope mata el proceso (`herdr.go:36-41`) y el puerto lo llama desconocido (`harness/internal/terminal/terminal.go:17`). Un envío desconocido no se repite solo (`harness/internal/app/sesiones.go:177-183`). El mensaje, si el proceso sale 0, se marca entregado (`harness/internal/cli/proyecto.go:209-218`). E01 (texto quieto en la caja, y otra vez como texto pegado) encaja con una escritura cortada a medias. No lo reproduje: esta pasada no envía prompts.

**Estado binario.** `Estado` toma cualquier `agent get` con salida 0 como vivo y no lee `agent_status` (`herdr.go:162-173`). La lista viva sí trae ese campo. `sesion ver` imprime el archivo, no pregunta a Herdr (`harness/internal/cli/sesion.go:35-46`). El doctor sí pregunta, y solo si el comando corre dentro de Herdr (`harness/internal/cli/v03.go:531-536`). Si Herdr no contesta claro, la sesión cuenta como viva (`harness/internal/app/roles.go:156-160`). El envío no mira eso antes de escribir (`proyecto.go:204-209`). Ahí está E02: el registro miente y la pregunta cae en un panel muerto. E03: cerrar un panel cuyo error no dice «no existe» deja la fila (`herdr.go:186-192` solo perdona el texto de no existe).

**Arranque bloqueado.** Si el agente nace en blocked, Herdr devuelve `agent_not_ready` y deja el nombre para leer y para teclas [V] skill, «Start and coordinate». El adaptador no distingue ese error. Un fallo claro cierra el panel (`sesiones.go:115-118`). [U] Si el diálogo de confianza (E05) es blocked, ese cierre mata el panel que había que confirmar.

**Panel de la pestaña nueva.** Tras `tab create` lista todos los paneles y se queda con el primero de esa pestaña (`herdr.go:122-143`). La skill dice que `tab create` ya devuelve el panel raíz (skill, «Use IDs», `root_pane`). La lista sin espacio es el mismo tipo de empareje que el vigilante de otro espacio. [U] No ejecuté `tab create`; no vi el JSON de este binario.

**Siempre a la derecha.** El split usa `--direction right` (`herdr.go:85`). La skill pide derecha o abajo según la forma del panel. No hay `pane layout`, ni `agent read`, ni `agent wait`, ni `notification`, ni `report-agent` en el adaptador.

**Nombres al límite.** El nombre es rol, guion y slug; el slug se corta a 18 (`Slug`, líneas 87-105 del paquete del directorio). `planificador-` más 18 da 32, el máximo de Herdr `[a-z][a-z0-9_-]{0,31}` [V] skill. La generación 2 añade `-<n>` (`roles.go:77-81`) y se pasa. El worker es `worker-<zona>-s<NN>` (`despacho.go:29-35`): una zona larga también se pasa. [U] aritmética, no un arranque fallido visto hoy.

## 4. Qué se puede quitar

El segundo `pane list` después de crear la pestaña. Herdr ya devuelve el panel raíz. Esa lista es la que puede enganchar el panel de otro sitio.

La idea de un latido nuevo (plan corto, cambio 5, la parte del vencimiento). `agent get` ya dice si el nombre existe y cuál es `agent_status`. El candado de escritor del slice se queda: es otro candado, no un panel.

La frase «entregado» cuando `agent prompt` sale 0. Pasa a significar que Herdr vio working o blocked. El canal se queda: guarda el texto, el intento y el duplicado (`harness/internal/canal/canal.go`, evento entregado). Herdr no tiene ese libro.

No se quita el resto. Herdr no corre el examen, no cuenta intentos, no pone el tope de workers ni el aviso de RAM, y no escribe la prueba. El doctor de RAM solo sugiere y no mata (`doctor_ram.go:23-25`). El aviso a 5 GB no niega el arranque (`limits.go:61-68`, `aviso_ram.go:12-19`).

## 5. Pestañas, nombres y RAM

Un espacio por repo, el de `HERDR_WORKSPACE_ID`. Crear un espacio por slice multiplica lo que hoy ya son 5 espacios y 11 pestañas para 11 agentes [V] `herdr agent list`.

Una pestaña por slice, workers uno al lado del otro. El planificador y el crítico comparten la pestaña del plan. El oráculo se queda en la pestaña de la persona. El despachador se queda en la suya. Eso ya es la regla (`sesiones.go:19-25`).

Quién cierra: el despachador, en el mismo turno del cierre del slice. Cierra los paneles de los workers y, si la pestaña sigue en `tab list`, la cierra. El worker no cierra su panel. El crítico se cierra al quedar el plan. El planificador se cierra si no hay slice siguiente. El oráculo y el despachador no entran en el cierre masivo (`sesiones.go:252-254`).

Nombres: minúsculas, único entre los vivos, 32 caracteres. Armar el nombre y cortarlo antes de `agent start`. La segunda generación no puede colgar otro sufijo sin recortar el slug.

RAM: idle y done siguen siendo un proceso. Done es idle que nadie ha mirado; leer por CLI no lo marca visto [V] skill. En grok (y en Antigravity) idle no prueba que los subagentes hayan parado [V] skill. No cerrar un panel de grok al primer idle. Claude: no verifiqué si idle incluye subagentes. Regla práctica: al entregar, cerrar la pestaña del slice; no abrir sesión con nombre; no dejar paneles «por si acaso». El tope de workers y el aviso de 5 GB siguen siendo nuestros. Herdr no mide RAM.

Cuotas: el kind elige la suscripción (claude, codex, grok). Herdr solo lo hospeda. Un experto de solo lectura (seguridad, segundo lector) es otro panel con nombre, llamado cuando el diff toca una ruta sensible, no en cada pedido. Su salida es un veredicto corto. La prueba de la fábrica sigue en el recibo, no en un token de Herdr.

## 6. Qué no verifiqué

No envié texto, teclas ni prompts, y no leí el contenido de paneles ajenos. No reproduje E01 ni un corte de 15 s a mitad de un pegado.

No corrí `integration status`. No sé si los hooks están instalados. El `agent_status` de la lista igual existe, así que la detección de pantalla alcanza para esos 11.

No abrí `config.toml` (el binario apunta a `~/.config/herdr/config.toml`). La hoja de hechos no encontró el archivo en `~/.herdr`. No leí notas de versión: no están.

No ejecuté `tab create`, así que no vi `root_pane` en el JSON de este binario; lo dice la skill.

No medí la RAM de estos 11 procesos. No comprobé si cerrar el último panel cierra la pestaña.

No comparé toda la página de CLI (v0.9.5, https://herdr.dev/llms.txt , 2026-11-21) con el binario. Donde cité `-h`, manda el binario.

El vigilante que emparejó otro espacio no está en este repo. `agent_session` aparece en la lista; no leí ids nativos.
