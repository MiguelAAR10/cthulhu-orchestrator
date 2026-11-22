# Debate de una pasada sobre el mapa propuesto

Marcas: [V] el mapa, D36 o un informe de esta carpeta. [U] inferencia mía. [W] página que ese informe ya cita. No corrí nada. Miedos de fondo: bucles, trabajo no pedido, una palabra que voltea el rumbo, un texto que se vuelve verdad, y obra de más.

## 1. Supervisor en Go

El mapa pide un proceso residente: lee el diario, los paneles y git, y él reenvía el prompt, acepta la confianza, marca muertos, despacha al aprobar, avisa y frena por memoria (mapa, arquitectura y etapa 2). [V]

Herdr ya tiene el ciclo y la espera. Con `--wait`, un prompt que no estaba en curso exige `working` o `blocked` en 5 s, o devuelve `agent_prompt_stalled`. Sin `--wait` el éxito solo confirma la escritura. El adaptador llama sin `--wait` y marca entregado si el proceso sale 0. [V D36; el filtro lo confirmó en el adaptador]

Lo mínimo para que ninguna espera pase inadvertida:

- Al enviar: `agent prompt --wait` con plazo propio. `stalled` queda pendiente. No se reenvía a ciegas: un tiempo agotado no prueba que el texto no entró. [V ayuda citada en D36 y en el informe de features]
- Entre un comando y el siguiente: un proceso sin modelo, de un solo espacio, que deja `agent wait` hasta `blocked` o `done` y, al volver, llama `notification show` y escribe una línea en el diario. [V esos tres comandos existen; U el intervalo menor de 5 s lo pondríamos nosotros]

Eso cubre el texto quieto en la caja (E01) y la clase de los 79 min: el vigilante emparejó otro espacio. [V registro, nota final] No faltaba un motor de reglas.

El intento que no cobra el entorno, el re-sello en un comando y «aprobar enciende el despacho» siguen siendo comandos de una vez. El núcleo ya es Go. [V mapa: el tiempo medido se fue en esperas y en papeleo; U el papeleo se cierra dentro del comando]

Un proceso largo se justifica cuando la línea de alto exige ver la espera en menos de 5 s y la persona no está mirando: un agente que espera gasta suscripción. [V mapa, línea de alto; W Anthropic, 2025-06-13, sistema multiagente ~15 veces un chat, informe de comunidad] Se justifica solo el bucle de arriba. No se justifica darle el examen, el re-sello, el «acepto» del diálogo ni el despacho. Automatizar el «acepto» sería trabajo que nadie pidió en ese momento. El filtro no pudo atar ese diálogo al cierre del panel: el camino ambiguo deja el panel abierto. [V D36]

## 2. Terminal con arte y descarga nueva

Aplazar. En su lugar: Herdr, una skill corta y la línea de estado.

«Espera por ti» ya es `blocked` o `done` más `notification show`. [V D36, punto 3] Una terminal nueva repite los paneles que Herdr ya muestra. Los visores que la gente nombra unen una copia git y una ventana; eso Herdr y git ya pueden. [V informe de suscripciones, cierre; W workmux y el visor de tareas, guías leídas 2026-11-21]

La ruta, el motivo y el coste caben en una línea de la skill. La bienvenida de cinco preguntas puede esperar: las fuentes apoyan la regla de ruta, y una frase nueva en un archivo de instrucciones voltea el rumbo. [V informe de comunidad, cambio de E2; W Xu y Wu, 2026-10-22] La descarga recomendada para la pantalla saca el dibujo de un binario aparte y pide una librería que el núcleo, a propósito, no usa. [V mapa, decisiones]

## 3. Orden y presupuesto

El salto a 9–10 M sale de sumar el supervisor y la pantalla a un tope anterior de unos 5–6 M. [V mapa, sección 6] Hasta medir la etapa 1, el tope que yo dejaría es ese. [U]

Orden que yo firmaría:

1. Barrido de papeles, solo informe (0,1–0,2 M). Un archivo de instrucciones viejo gana al código cerca del 90 % de las veces. [V mapa, etapa 0; W Xu y Wu]
2. Ojos: un script que arranca el producto y deja dos capturas (0,6 M). [V mapa, etapa 1]
3. Adaptador: espera al enviar, leer el estado antes de enviar, listar solo el espacio, quitar el segundo listado de paneles, cortar nombres a 32 caracteres (0,2–0,4 M). [U cifra de Astra, recogida en D36]
4. Comandos de una vez: intento honesto, un re-sello, aprobar que despacha. Sin proceso residente.
5. Línea de alto: un arreglo real y una función real. La hoja de prueba nace aquí, delgada. La etapa de prueba de 1 M, puesta después de la pantalla, llega tarde para saber si parar.
6. Si los cuatro números pasan: un subagente de solo lectura, de seguridad, solo cuando el diff toca una ruta. Gusto, datos, hoja de producto y cinco lecciones esperan. Esos expertos ya caben como subagentes del producto, con escritura negada. [V informe de comunidad, E6]

Corto los 2 M de la pantalla y la parte residente de los 3 M. La tabla de libros no cambia este orden: no mide minutos.

## 4. Donde discrepo de la otra revisión

Astra aplaza un contrato de vida propio hasta trabajar sin persona, pide un vigilante acotado al espacio, y pide que el destinatario acuse el id y el intento. [V informe de Astra, casos de entrega y pasos 3, 4 y 6]

El informe de features borra el latido: mirar `agent get` al enviar basta, y el aviso a la persona queda para después. [V informe de features, tabla y sección de qué quitar]

Astra tiene razón en el hueco. Mirar al enviar no ve la pregunta que nace después; eso fueron los 79 min. [V registro] El informe de features tiene razón en el mecanismo: Herdr ya dice `blocked` y `done`, y un latido nuestro sería otra verdad al lado del diario. El acuse con id hace falta cuando el agente ya trabajaba: `--wait` puede cerrarse con el turno anterior. [V ayuda de `agent prompt`, recogida en D36] Para el fallo medido, texto quieto con el agente libre, basta `--wait`. El mapa suma las dos cautelas y las convierte en un motor. Ninguno de los dos informes pidió ese motor.

## 5. Veredicto

Aprobar la intención (hacerlo bien, ceremonia según el riesgo, prueba, aprender), la línea de alto con sus cuatro números, el barrido, los ojos y los comandos del núcleo que ya existen.

Cambiar la etapa 2 por el adaptador más un vigilante sin modelo encima de Herdr, y correr la línea de alto antes de cualquier pantalla.

Rechazar la terminal nueva y su descarga, el salto a 9–10 M, y un proceso que acepte diálogos, reanude solo o deje expertos quietos en un panel.
