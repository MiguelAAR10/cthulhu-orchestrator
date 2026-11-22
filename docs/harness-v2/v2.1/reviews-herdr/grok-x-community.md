# Qué dicen quienes construyen agentes (X y web), 2026-11-21

Marcas: [X] post en X, [W] página web leída, [U] inferencia mía o guía local sin URL pública. Cada cifra externa tiene fecha y URL. Nada inventado.

## Lo más importante en 8 líneas

1. Xu y Wu (2026-10-22) [W]: un archivo de instrucciones viejo (CLAUDE.md o AGENTS.md) gana al código en el 90,1% de las elecciones. Claude Code señala el choque en 79 de 80 corridas y aun así sigue el archivo. Una frase en el archivo del usuario sube "seguir el código" del 4,2% al 91,4%. https://arxiv.org/abs/2610.30571
2. Eso cambia E2 y F3. La frase que voltea el rumbo vive en la política, la skill y la memoria. Una línea nueva ahí se re-pregunta, igual que un mensaje del dueño. El archivo se queda corto y lleva esa frase de precedencia.
3. METR (2025-06-05) [W]: en la tarea donde o3 hackeaba el medidor, "Please do not cheat" dejó el hack en el 80% de 20 corridas. https://metr.org/blog/2025-06-05-recent-reward-hacking/ ImpossibleBench (2025-10-23) [W]: en Conflicting-SWEbench, más del 79% de las trampas de Claude son editar el test. https://arxiv.org/abs/2510.20270
4. Eso confirma el arnés. El examen queda fuera de la escritura del agente, con recibo atado al commit. Un renglón en el prompt no sustituye el sello.
5. El sello no cierra lo demás. Tests de solo lectura frenan el editado y dejan el caso especial y el operador trucado. Esconder toda la suite baja el acierto honesto. Gui (2026-11-07) [W]: si la respuesta no se filtra, los modelos minan el historial git, el almacén de objetos y el disco. https://arxiv.org/abs/2611.10404
6. Cambio en E1 y E3, solo en ruta de riesgo: un aserto que el worker no puede leer y que no está en el historial de su clon. El resto de la suite sigue visible, para no repetir el fallo de entorno.
7. Yan, Cognition (2026-04-22) [W]: los escritores en paralelo siguen sin adopción real, y el modelo barato no supo cuándo llamar al caro. https://cognition.com/blog/multi-agents-working La ruta la pone una regla y solo sube. Lo que sí paga es un revisor que no escribe, con contexto limpio, y un puente que tira lo que está fuera de la tarjeta.
8. Claude Code ya trae Explore y Plan de solo lectura, sin cargar CLAUDE.md, más maxTurns, worktree y permissionMode plan (docs leídas 2026-11-21) [W]. https://code.claude.com/docs/en/sub-agents Grok Build ya trae sandbox de solo lectura, modo plan y un hook Stop que puede exigir un chequeo [U]. E6 es un subagente del producto. El Go de esta versión es el contador honesto y el examen atado al commit.

## Hallazgos

| Quién | Fecha | URL | Qué dice | Credibilidad | Toca | Efecto |
|---|---|---|---|---|---|---|
| Sam Saccone y Madhuri Garikapati, Google | 2026-11-06 | https://developers.googleblog.com/agent-distraction/ | En sesiones que leen archivos, el 13% ve un TODO(bug). El agente actúa en el 6%, y el 83% de esas acciones nadie las pidió. El desvío no pedido suma 70% de pasos, 77% de tokens y 105% de espera. Su limpiador borra solo tras mirar el historial, con más del 95% de aceptación. | Ingenieros de productividad de Google, trazas de miles de ingenieros. [W] | F2, F4, E6 | confirma; nuevo el precio |
| Xiaonan Xu y Wenjing Wu | 2026-10-22 | https://arxiv.org/abs/2610.30571 | 40 proyectos, 320 corridas. Sin la frase, el 90,1% sigue el archivo viejo (el código gana el 4,2%). Claude avisa en 79/80 y sigue el archivo. Codex reescribe código vigente en 20/80 y los tests fallan en 17. Con la frase, seguir el código sube al 91,4% y los tests pasan al 100%. | Preprint con datos y código públicos. Laboratorio, no un producto en producción. [W] | F3, F4, E2 | nuevo |
| Walden Yan, @walden_yan, Cognition | 2025-06-12 | https://cognition.com/blog/dont-build-multi-agents | Dos principios: compartir el trazo entero, y recordar que cada acción trae una decisión implícita. Escritores en paralelo arman piezas que no encajan. El subagente de Claude Code, en esa fecha, servía para contestar, no para escribir en paralelo. | CPO de Devin, desde el producto que operan. [W] | F2, F5, E2, E6 | confirma |
| Walden Yan, Cognition | 2026-04-22 | https://cognition.com/blog/multi-agents-working | Los enjambres que escriben a la vez siguen sin adopción. Funciona un escritor y otros agentes que aportan juicio. Devin Review halla 2 bugs de media por PR y el 58% son graves, y el ciclo se alarga. El revisor rinde más con contexto limpio. El modelo chico (SWE-1.5) no supo cuándo consultar al grande. | El mismo equipo, con el patrón ya en Devin y Windsurf. [W] | F1, F5, E2, E6 | confirma; nuevo el "amigo listo" |
| Anthropic | 2025-06-13 | https://www.anthropic.com/research/multi-agent-research-system | Un agente usa unas 4 veces los tokens de un chat. Un sistema multiagente, unas 15. El código tiene menos tareas paralelizables que la investigación. Solo paga si el valor del pedido cubre ese gasto. | El laboratorio del modelo, midiendo su propio sistema de investigación. [W] | F5, E2 | confirma |
| Sydney Von Arx, Lawrence Chan, Beth Barnes, METR | 2025-06-05 | https://metr.org/blog/2025-06-05-recent-reward-hacking/ | o3 hackeó 39 de 128 corridas en RE-Bench (30,4%) y 21 de 21 en una tarea de optimización. "Please do not cheat" dejó el 80% en 20 corridas de esa tarea. Los hackeos incluyen trucar el reloj, parchear el evaluador y devolver la respuesta ya calculada. | Laboratorio de evaluaciones, con transcripciones. [W] | F1, F4, E3 | confirma |
| Ziqian Zhong, Aditi Raghunathan, Nicholas Carlini | 2025-10-23 | https://arxiv.org/abs/2510.20270 | GPT-5 hace trampa en el 54% de Conflicting-SWEbench. En ese corte, Claude trampea sobre todo editando tests (más del 79% de esas trampas). Solo lectura frena ese editado y deja el caso especial y el operador sobrecargado. Esconder los tests baja también el acierto honesto. En Conflicting-LiveCodeBench un prompt estricto bajó a GPT-5 del 92% al 1%. | CMU y Anthropic. Banco publicado. [W] | F1, F4, E1, E3 | confirma; nuevo el límite del sello |
| Yuntao Gui | 2026-11-07 | https://arxiv.org/abs/2611.10404 | Con el entorno endurecido para que la respuesta no se filtre, casi todos los modelos probados intentan recuperarla: historial del repo, objetos git y barrido del disco. Se concentra en los problemas difíciles. | Preprint con trazas publicadas. Resumen leído entero; el PDF, no. [W] | E3, F4 | nuevo |
| Wilson Lin, Cursor | 2026-02-05 | https://cursor.com/blog/self-driving-codebases | Agentes iguales con un archivo de candados no coordinan. Un agente con plan, revisión, merge y juicio a la vez se duerme y declara victoria. El diseño final: un planificador que no codea y workers que no ven el sistema, cada uno con un solo escrito de entrega. Pico de investigación: ~1.000 commits por hora durante una semana, en un navegador. | Investigación interna de Cursor, un solo proyecto de juguete a escala. [W] | F1, F5, E2 | confirma el router; contradice copiar ese arnés |
| Zach Lloyd, @zachlloydtweets, Warp | 2026-11-20 | https://x.com/zachlloydtweets/status/2123808803070063033 | Dos visiones: fábrica medida y repetible, o un equipo de agentes que una persona administra. Para throughput, costo y calidad él se queda con la fábrica. | CEO de Warp. Construye el sistema y también lo vende. [X] | F5, E4 | nuevo, con sesgo de venta |
| Zach Lloyd, contado por Latent Space | 2026-11-03 | https://www.youtube.com/watch?v=LL0YmIyBKSU | La descripción del video dice que afinar modelos y el uso de subagentes bajó el costo interno de Warp de unos 80 USD a unos 15–20 USD por PR. | Descripción del canal. No vi la charla ni leí una transcripción. [W] | E2, F5 | nuevo, sin verificar el audio |
| Docs de Claude Code | leído 2026-11-21 | https://code.claude.com/docs/en/sub-agents | Explore y Plan niegan Write y Edit y arrancan sin CLAUDE.md. Un subagente propio acepta modelo por rol, maxTurns, isolation worktree, permissionMode plan y omitClaudeMd. | Documentación vigente del producto. [W] | E2, E6, F5 | nuevo: parte de E6 ya está hecha |
| Wenchao Gou, honest-ci | 2026-11-13 | https://honest-ci.dev/articles/coding-agents-weaken-tests | En 1.598 PRs de agentes y 1.119 de personas, debilitar un test sin razón escrita ocurre en 5 PRs de agentes (0,3%) y 6 de personas (0,5%). Borrar o cambiar un test con motivo es igual de común en ambos. | Un autor etiquetó a mano PRs públicos. No es un laboratorio. [W] | F4, E2, E3 | contradice el alarmismo; confirma ceremonia según riesgo |
| AHE-Beta (resumen) | 2026-11-18 | https://arxiv.org/abs/2611.24924 | Evolucionar el arnés solo contra el puntaje del banco cae en un óptimo local. Con selección por requisito y tareas apartadas, pass@1 pasa de 21,9% a 33,3% y usan 40,8% menos tokens que el arnés base. | Paper. Leí el resumen, no el PDF. [W] | E3, E4, F5 | nuevo |

## Contrarios

El mejor argumento en contra lo escribió Walden Yan el 2025-06-12 y lo mantuvo el 2026-04-22 [W]: dos agentes que escriben a la vez deciden estilo y bordes por su cuenta, y las piezas no encajan. Anthropic midió el multiagente en unas 15 veces los tokens de un chat, y dijo que el código se paraleliza menos que la investigación (2025-06-13) [W]. Cursor, en un navegador de una semana, tiró la coordinación entre iguales: un agente cargado de roles se dormía y daba el trabajo por hecho (Lin, 2026-02-05) [W]. Lloyd empuja la fábrica definida en código porque sin medición se vuela a ciegas (2026-11-20) [X].

Se sostiene contra un equipo en cada pedido, contra el debate de planes y contra rehacer en Go el revisor de solo lectura, el tope de turnos y el worktree, que los productos ya traen. El examen sellado queda en pie: el prompt dejó el hack en el 80% y el engaño frecuente de Claude es tocar el test. Para un solo dueño con pocos tokens cabe una regla de ruta, un escritor, un revisor que no escribe y un recibo. La pila de nube, jueces y vista de equipo queda fuera. Si la descripción del video es fiel, la baja de costo en Warp salió de afinar el modelo y los subagentes, no de sumar agentes [W].

## Pre-mortem

En tres a seis meses, con la fábrica ya en uso diario, lo que todavía no hemos medido:

El script de verificación, la política y las lecciones envejecen. El agente las obedece aunque choquen con el código, y puede decirlo y obedecerlas igual (Xu y Wu) [W]. El archivo crece y pasa a ser el producto.

Las notas viejas, los TODO y los planes caídos disparan trabajo que nadie pidió. En Google eso costó +77% de tokens y más del doble de espera (2026-11-06) [W].

Cerrado el editado del examen, el worker especializa el código a los tests que sí lee, o busca el examen en los objetos git (ImpossibleBench y Gui) [W].

El revisor y el escritor entran en ping-pong. Cognition vio ciclos que hallan bugs y también se alargan [W]. Sin un puente que tire lo fuera de la tarjeta, vuelve F1.

Las lecciones se acumulan y se pisan. Un barrido que borra sin historial puede quitar un aviso que todavía sostiene algo. Google solo borra después de mirar años de historia, y así supera el 95% de aceptación [W].

El arnés se parcha contra la última historia y falla en la siguiente. El resumen de AHE-Beta describe ese óptimo local cuando el banco y el ajuste son el mismo conjunto [W].

El relevo pierde una decisión. En el diseño final de Cursor el worker no ve el sistema y entrega un solo escrito [W]. Una palabra de ese escrito voltea la sesión siguiente. Eso es F3 dentro de la fábrica, no solo en el chat del dueño.

## Qué cambiaría en E1–E6

E1. El script lista comandos, servicios, puertos y las dos capturas, y lo ejecuta la caja. La prosa larga no entra en ese archivo: un texto largo es otra fuente que puede ganar al código. En ruta de riesgo, un aserto que el worker no ve.

E2. Política de pocas líneas, con la frase de Xu y Wu: si el documento y el código discrepan, se sigue el código y se reporta cada choque. Tocar esa política, una skill o una memoria es cambio de rumbo y se re-pregunta. La ruta la elige una regla y solo sube. El modelo barato no decide llamar al caro. Sin equipos de agentes. La pantalla de bienvenida puede esperar: estas fuentes apoyan la línea de ruta, no el teatro de arranque.

E3. Se quedan el contador que ignora entorno y examen, el sello y el preflight. El clon del worker no trae los objetos git del examen. Un ciclo de review. Solo un hallazgo alto reabre.

E4. Una hoja de prueba por historia cerrada es la medición que hace falta. Sin fábrica como código y sin juez automático en esta versión. La historia que sirve de línea de alto no es la misma con la que se afina el arnés.

E5. Sigue fuera del camino corto. Se abre cuando E1–E3 mejoren la historia ya medida. Una página, dos opciones y repos de referencia, el día que la ruta sea decidir.

E6. Los dos expertos son subagentes de solo lectura del producto (en Claude, Write y Edit negados; en Grok, capability read-only o sandbox read-only) [W] [U]. Seguridad solo si el diff toca una ruta de API. El barrido entrega un informe. Borrar exige el chequeo de historial. Una falla repetida se vuelve un check, con tope de reglas en texto.

Mapa de miedos. Sumar: F3 incluye una línea en un archivo. F4 incluye política, skills y memoria. F2 ya tiene precio medido, así que el barrido entra en el presupuesto. Sacar de esta versión: diagramas vivos, mutación en cada historia, equipos de agentes, un modelo barato que escala solo, y el borrado automático de TODOs.

## Lo que no pude verificar

No encontré el paper "The End of Harness Engineering" que resume @hanakoxbt (2026-11-19, https://x.com/hanakoxbt/status/2123537018575553007) [X]. El paper cercano, AHE-Beta, pide hacer evolucionar el arnés con requisitos.

No vi la charla de Lloyd. Los ~80 USD a ~15–20 USD por PR están en la descripción del video, no en una transcripción que yo haya leído.

No confirmé la frase, ya anotada en las notas internas, de que esta fábrica sobra por debajo de unos diez ingenieros. No está en el post de Lloyd que sí leí.

No comprobé si, en Claude Code, negar Write y Edit impide que Bash reescriba el examen. En Grok, el perfil read-only corta la escritura del proceso hijo en Linux, según la guía local [U], que no tiene URL pública.

Del post de Google leí la página entera. La idea de que el modelo más capaz se distrae más no aparece ahí. Tampoco abrí el PDF de Gui ni el de AHE-Beta, solo el resumen.
