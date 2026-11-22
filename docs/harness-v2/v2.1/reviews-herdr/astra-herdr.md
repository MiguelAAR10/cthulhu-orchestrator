# Herdr y la fábrica de software · Dictamen de Astra · 21 de noviembre de 2026

## 1. Veredicto en ocho líneas

1. [U] Sí para planificar capacidad. La unidad de trabajo sigue siendo un pedido con alcance, presupuesto y prueba de aceptación.
2. [V] En el ensayo, preguntar antes de editar y entregar un recibo dieron dos victorias claras. También hubo cambios fuera de alcance. (test-day-score.md:39–47)
3. [U] La medida de valor es cuánto tarda el dueño en aceptar una entrega que puede comprobar por sí mismo.
4. [U] Una pregunta merece una respuesta en la sesión abierta. Un arreglo reversible merece un ejemplo, una prueba roja, un ejecutor y un recibo.
5. [U] Un cambio de acceso, datos o dinero merece revisión independiente, incluso si toca una sola línea.
6. [U] Una palabra ambigua que cambie el alcance exige una pregunta. Lo descubierto al margen queda anotado para otra decisión.
7. [U] Cada encargo tiene responsable, plazo y condición de parada. Una suscripción con saldo libre puede quedarse sin trabajo.
8. [U] Corregiría primero el falso «entregado». Comprar más capacidad dejaría intactos los 41 minutos que se perdieron mirando un agente inactivo. (Registro E01, l. 11)

## 2. Quién hace qué

[U] El flujo propuesto conserva una sola decisión de alcance y una sola prueba de aceptación.

```text
Pedido + alcance aprobado ----> Ruta por riesgo y dificultad <---- Capacidad
                                         |                       cuenta, ventana, RAM
                                         v
                                Ejecutor o especialista
                                         |
                              Herdr: panel, envio, espera
                                         |
                                         v
                           Motor Go: zona, examen, recibo
                                         |
                       entrega al dueno + registro de fallos
                                                  |
                                aprendizaje aprobado -> regla o prueba
```

- **Capacidad y ruta.** [U] Consultar primero qué cuenta y máquina pueden ejecutar el rol. El filtro conserva el pedido y sus exclusiones. El coordinador asigna el modelo y puede elevar la ruta mostrando el coste. Un cambio de proveedor conserva alcance, riesgo y examen. (rumbo.md:10–20)
- **Personas y agentes.** [U] El dueño decide producto y pasos irreversibles. El ejecutor trabaja en su zona. Un experto contesta una pregunta concreta y devuelve evidencia. La aprobación queda ligada a la revisión exacta y registra quién decidió y quién transmitió la decisión. (lean-plan.md:25–31)
- **Coordinación.** [V] El adaptador ya abre paneles, arranca agentes por nombre, avisa, pregunta por su existencia y cierra. Al crear una pestaña lista luego todos los paneles y filtra por pestaña, aunque la respuesta inicial ya trae el panel raíz. [U] Leer ese ID elimina una consulta y una carrera. (herdr.go:82–148,156–192; herdr-skill.md:79–91)
- **Prueba.** [U] El motor conserva el diario, impide cambios fuera de zona, corre el perfil declarado en la caja del examen y emite el recibo del commit probado. Una entrega visual adjunta capturas de ese commit. Un agente en reposo solo permite inspeccionar el resultado. (lean-plan.md:10–22; herdr-skill.md:55–59)
- **Aprendizaje.** [U] Registrar fallo, revisión y minutos perdidos. Si se repite, proponer al dueño una prueba automática que falle en el caso antiguo. Conservarla si previene el error. El texto de una sesión y el código recién escrito pueden equivocarse ambos. (rumbo.md:31–35,123–135,145–156)

## 3. Errores que explican el coste de coordinar

Las referencias «Registro» apuntan al registro de defectos de la versión 2.1, con ID y línea para ubicar cada caso. [V] indica evidencia local, [W] documentación pública y [U] una inferencia, propuesta o estimación.

| Caso y coste observado [V] | Causa y corrección mínima |
|---|---|
| **E01.** Texto pegado sin enviar, unos 41 min y después 1,5 min. (Registro:11) | [V] El adaptador actual usa `agent prompt` sin esperar y el diario registra el resultado de esa llamada. Herdr escribe texto y Enter juntos. Falta acreditar que arrancó el encargo. [U] Para el contrato inicial de un agente libre, usar `agent prompt … --wait --timeout …` con plazo propio, fuera del candado global. Si pasan 5 s sin actividad puede devolver `agent_prompt_stalled`. Inspeccionar antes de repetir. Un agente ya ocupado puede terminar el turno anterior y satisfacer la espera. (herdr.go:18–22,156–159; sesiones.go:145–152,177–193; herdr-skill.md:142–147,164–171) |
| **Mensaje guardado sin recepción.** Una pregunta terminó en una sesión muerta. (Registro:12; test-day-score.md:32–35) | [V] El canal ya guarda ID, intento y clave de duplicado. Tras avisar, el envío marca «entregado» e ignora el error de guardar esa marca. [U] Mantener el aviso asíncrono. El receptor acusa el ID e intento al tomarlo y descarta duplicados. Dar por entregado solo al persistir ese acuse. Si cae el proceso entre ambos pasos, reconciliar el mismo ID. (canal.go:61–81,96–110,216–238; cli/proyecto.go:197–219,226–243) |
| **E02 y E03.** Sesiones cerradas figuraban vivas. Dos intervenciones, 9 min y unos 2 min de edición manual. (Registro:12–13) | [V] El registro guarda generación y panel. Un `agent get` exitoso se reduce a «vivo». [U] Verificar nombre, panel y generación antes del envío. Renovar la vigencia solo tras una lectura válida. Un vencimiento suspende envíos hasta verificar, un ausente confirmado permite retirar esa generación bajo candado, y una caída del servidor deja estado desconocido. Registrar el reemplazo sin editar archivos a mano. (canal.go:284–313; herdr.go:162–173; terminal.go:93–98) |
| **Vigilante externo.** Coincidió con otro espacio y despertó 79 min tarde. El registro lo atribuye a la herramienta del operador. (Registro:39) | [U] Fijar servidor, espacio y panel de la ejecución. [V] `pane list --workspace "$HERDR_WORKSPACE_ID"` acota el inventario. Para un proceso ordinario, `pane wait-output` también encuentra texto antiguo. [U] Esperar una marca exclusiva emitida al terminar ese intento, con plazo. Al vencer, consultar ese panel y el diario. (herdr-skill.md:63–91,181–189) |
| **E05 y E20.** Cuatro diálogos de confianza y dos interrupciones de respuesta exigieron vigilancia. (Registro:15,30) | [V] Un bloqueo reconocido al arrancar devuelve `agent_not_ready`. Un diálogo desconocido puede parecer reposo. [U] Leer el panel y preparar la confianza solo para clones de origen verificado por el dueño. Ante una interrupción confirmada, consultar el último avance y permitir una sola continuación del mismo intento. Si vuelve a cortarse, dejarlo pendiente. (herdr-skill.md:55–59,135–147,164–171; lean-plan.md:39–41) |
| **E10, E11 y E12.** La aprobación no despertó al coordinador, el filtro bloqueó dos mensajes por su texto y un plan se declaró debatido sin revisión. (Registro:20–22) | [U] Guardar la aprobación por revisión y emitir un aviso recuperable con la misma clave. Comprobar el comando y sus argumentos fuera del cuerpo del mensaje. Exigir el recibo de revisión solo cuando la ruta la pide. Una notificación de pantalla puede avisar al dueño, pero el coordinador recupera el trabajo del diario. [V] La ayuda ofrece `notification show`. (hechos-herdr.md:14–20; lean-plan.md:10–14,40–44) |
| **E27 y cierre de paneles.** Servidores de demo junto al ejecutor impidieron cerrar el árbol de trabajo. Unos 15 min y dos avisos. Tras cerrar paneles en otro ensayo, siguieron apareciendo en el registro. (Registro:37; test-day-score.md:49) | [U] Anotar los identificadores de los recursos creados por el intento. Al cerrar, parar el servidor propio, verificar el puerto, cerrar su panel y solo después liberar el árbol. Si falla, conservar el registro para repetir el cierre. Un panel ajeno o sin dueño conocido queda intacto. [V] El adaptador ya tolera el cierre repetido de un panel ausente. (herdr.go:186–192; herdr-skill.md:204–209) |
| **RAM.** Una medición anterior encontró 7,3 GiB disponibles, 2,1 GiB de intercambio y dos servidores con unos 4,4 GiB de memoria residente en conjunto. Ya había habido una pausa. (codex-pilot-context-2026-11-19.md:38) | [U] No hay cifra que atribuya esa memoria a Herdr. Reutilizar el diagnóstico local de RAM, procesos y puertos antes de abrir otro ejecutor. Poner en cola cuando falte capacidad y volver a medir tras cerrar los recursos propios. Contar paneles no mide memoria. (pilot-fixes-report.md:92–108) |

[U] Para diagnosticar, empezar por el ID del intento y una lectura breve. Reservar el estado completo del servidor para discrepancias. [V] La ayuda incluye `api snapshot`, `api schema`, estado de integraciones y auxiliares de árboles de trabajo. La captura de configuración no encontró el archivo buscado. Eso deja la configuración efectiva sin verificar. (hechos-herdr.md:3–10,24–45,429–433)

## 4. Capacidad de cada suscripción

| Cuenta | Lectura disponible y límite de la medición |
|---|---|
| Claude | [W] La línea de estado de Claude Code puede entregar `rate_limits` con porcentaje usado y reinicio para 5 horas y 7 días. Cada ventana puede faltar, incluso al abrir la sesión. [U] Registrar por separado el saldo de cada ventana disponible, calculado como 100 menos el porcentaje usado. [@AnthropicAI, consulta 2026-11-21](https://code.claude.com/docs/en/statusline) |
| Codex / Astra | [W] En una sesión de Codex, `/status` muestra los límites disponibles junto con el uso de contexto. [U] Anotar únicamente la ventana de cuota que figure para esa cuenta. Astra es un rol y comparte el saldo de la cuenta que lo ejecuta. [@OpenAI, consulta 2026-11-21](https://developers.openai.com/blog/mastering-codex-remote-for-engineering) |
| Grok | [W] En SuperGrok, Ajustes → Uso muestra porcentaje semanal consumido, desglose y reinicio. Varias actividades comparten la bolsa. [U] Para el piloto basta la lectura manual con hora. La capacidad automática de leer esa cuenta queda sin verificar. [@xai, consulta 2026-11-21](https://docs.x.ai/grok/faq) |

[U] Por cuenta, guardar fuente, hora de lectura, ventanas, reinicio y reservas de trabajo ya asignadas. Una lectura ausente o vencida vale «desconocido». La RAM, el tamaño del contexto y la duración de una sesión no dan los tokens restantes de una suscripción. El saldo real de las tres cuentas y el coste exacto de la próxima historia quedaron sin medir.

[V] El motor valida Claude como ejecutor, rechaza Codex expresamente y no incluye Grok entre los tipos aceptados. Para dificultad baja, media y alta ya configura Haiku, Sonnet y Opus. La documentación registra sesiones externas de Astra autorizadas para una ocasión. (config.go:193–200,231–256; rumbo.md:157–165; opinion-grok.md:46–54)

[U] Resolver primero rol y dificultad. Usar el modelo más barato que haya pasado la prueba de ese rol. Guardar el modelo efectivo y hacer que una excepción caduque con el intento (E17). Reservar capacidad para verificar antes de lanzar. Si se agota, transferir el último avance confirmado una sola vez a una cuenta ya autorizada y apta para el mismo rol. Si falta sustituto, encolar hasta el reinicio y releer el saldo. Consultar al dueño solo si urge, exige gasto adicional, cambia permisos o sacrifica independencia. Una cuota agotada no consume una reparación del producto.

## 5. Tres especialistas que pondría a prueba

| Especialista propuesto [U] | Cuándo gana su lugar | Resultado exigible |
|---|---|---|
| Seguridad de acceso · Claude Sonnet | Una ruta nueva o un cambio de permisos. En el ensayo, el control de sesión ausente se descubrió por casualidad. (rumbo.md:71–82) | Indica ruta y condición que falta. El examen comprueba el rechazo de una petición sin sesión. |
| Revisor de planes de alto riesgo · Astra en Codex, solo en revisión externa autorizada | Una decisión cara de revertir o un examen disputado. E12 dejó pasar una revisión ficticia y E13–E14 cargaron al ejecutor un error del examen. (Registro:22–24) | Un contraejemplo o un visto bueno razonado, firmado para la revisión exacta. Una pasada en una copia de solo lectura por permisos (E16). |
| Segundo lector de afirmaciones · Grok 4.7 en SuperGrok, externo | Cuando una afirmación discutida cambiaría el plan o quién decide. E18 confundió al mensajero con el dueño. (Registro:28; rumbo.md:161–165,181–182) | Recibe la afirmación sin la conclusión previa. Devuelve archivo, línea y veredicto. El coordinador registra la autoría y el dueño resuelve conflictos de producto. |

[U] El ejecutor habitual mantiene la responsabilidad de pasar todos los chequeos. Un fallo determinista de entorno se detecta con el mismo perfil dentro de la caja. Tras los primeros casos pertinentes, comparar fallos reales detectados, minutos de revisión y retrabajo evitado antes de conservar cada especialista.

## 6. Adopción en seis pasos, de menor a mayor coste

[U] Estimaciones incrementales por paso, en tiempo de trabajo y tokens de agente si se implementa. Son presupuestos de ensayo. Recalibrar con consumo observado tras la primera sesión pagada. Si solo hay porcentajes, conservar porcentaje y duración. (rumbo.md:38–44)

| Paso | Tiempo / tokens | Qué debe demostrar para continuar |
|---|---|---|
| 1. Ensayar la ruta en papel con una pregunta, un arreglo, un cambio de acceso y una decisión ambigua. | 15–20 min / 0 | Cero sesiones nuevas para la pregunta. Revisión para acceso. Una aclaración si cambia el alcance. |
| 2. Anotar cuota, RAM y modelo efectivo al despachar una tarea real. Simular una cuenta agotada. | 20–40 min / 0 adicionales si se usan las lecturas existentes | Una excepción cara caduca. La siguiente tarea usa el modelo previsto. La simulación termina en sustituto autorizado o cola sin abrir otro panel. |
| 3. Acotar el vigilante y usar el panel raíz devuelto. | 1–2 h / 0,1–0,2 M | Dos espacios con tareas de nombre parecido y una marca antigua. Solo despierta el intento correcto. |
| 4. Corregir la entrega inicial y el acuse del canal en sus puntos de envío actuales. | 2–4 h / 0,2–0,4 M | Un pegado sin turno queda pendiente. Un acuse tardío, un reinicio o un fallo al guardar la marca no duplican el trabajo ni producen un «entregado» falso. |
| 5. Probar una entrega supervisada con un especialista y la salida por Orca. | ½–1 día / 0,3–0,6 M | Mismo encargo y criterio en ambos adaptadores. El recibo identifica commit y pruebas. Una caída del transporte conserva el pendiente. Un fallo de entorno deja quieto el contador. |
| 6. Al autorizar trabajo sin vigilancia, activar vigencias, una continuación y limpieza por intento. Repetir una historia con varios paneles. | ¾–1 día / 0,5–1 M | Panel muerto rechaza envío, demora queda desconocida, panel ajeno sobrevive y el servidor propio libera su puerto. Medir RAM y comparar con el ensayo. |

[V] La referencia es unos 25 min hasta el primer ejecutor, tres intentos gastados sin defecto de código y unos diez tipos de intervención. Las metas son ≤15 min, cero intentos así y ≤2 tipos, con hoja de prueba. [U] Detener la ampliación si el piloto no mejora estas cifras. Un arreglo corto por sí solo deja sin probar los fallos de re-sellado y cierre E23–E25. (lean-plan.md:47–50; definicion-siguiente-version.md:122–135; opinion-grok.md:23–27)

## 7. Desacuerdos y salida si cambia Herdr

- **Grok.** [V] Con 2 M de tokens concentraría el gasto en el mismo perfil de pruebas dentro de la caja, clasificar el fallo de entorno y guardar dos capturas del commit. [U] Si el próximo pedido es supervisado y vuelve a fallar su entorno, le daría prioridad. Adelantaría la entrega confirmada cuando otro agente dependa de recibir el encargo. (opinion-grok.md:33–44)
- **Fable.** [V] Propone cinco elecciones iniciales y dos expertos, seguridad y gusto visual. Deja la vigencia de sesiones para corridas sin vigilancia. [U] Coincido con ese último umbral. Antes de automatizar la bienvenida o pedir una segunda opinión visual, mediría si el cambio de modelo ahorra trabajo y si ya hay capturas comparables con el diseño aprobado. (definicion-siguiente-version.md:71–75,110–120,131–142)
- **Dependencia.** [V] La versión examinada es Herdr TUI 0.9.5. Cliente y servidor pueden diferir. (hechos-herdr.md:1; herdr-skill.md:209–211) [W] Can se describió en agosto como único responsable y anunció su intención de formar equipo. El número actual de mantenedores sigue sin confirmar. En 0.9.5 incluso cambió cómo se detecta el estado de Codex. [@herdrdev, 2026-08-06](https://herdr.dev/blog/herdr-is-joining-y-combinator/) · [@herdrdev, versión 0.9.5, consulta 2026-11-21](https://github.com/herdrdev/herdr/releases/tag/v0.9.5)
- **Salida practicable.** [V] El puerto común ya distingue vivo, ausente y desconocido. Orca envía texto con Enter y reconoce una terminal por título. Esa señal es más débil que identificar al agente. (terminal.go:47–79,93–98; orca.go:4–14) [U] Mantener el ID del encargo, el acuse, los permisos, el examen y el recibo fuera del multiplexor. Fijar la versión validada y repetir el caso del paso 5 antes de actualizar o cambiar de adaptador. Si el nuevo transporte solo acredita un título, dejar pendiente el trabajo hasta recibir el acuse de su destinatario.
