# Guía de Cthulhu

Tú cuentas qué necesitas y decides. Cthulhu hace el resto y te lo enseña. La misma ayuda está en Studio, en `/ayuda`.

## En cinco pasos

1. **Cuéntalo.** Abre Claude Code en la carpeta de tu proyecto y escribe `/cthulhu` seguido de lo que necesitas, con tus palabras.
2. **Lee la tarjeta.** Atena mira el código, pregunta solo lo que falte y te enseña una tarjeta: qué cambia, qué no se toca y cómo se sabrá que está bien.
3. **Di «sí».** Responde solo «sí» y empieza. «Sí, pero…» es un cambio: verás otra tarjeta. Sin tu sí no se construye nada.
4. **Sigue con lo tuyo.** Un agente construye en una copia aparte, se comprueba y, en las misiones, otro agente revisa. Si algo se corta, se retoma. Se ve en la Sala de `cthulhu studio`.
5. **Decide qué hacer con el resultado.** Cuando salga «Terminada», mira el cambio y di si se integra o se descarta. Nada llega solo a tu rama principal.

## Quién hace qué

| Papel | Qué hace |
|---|---|
| **Tú** | Decides qué se hace, dices sí y aceptas el resultado |
| **Atena** | Conversa contigo, entiende el problema y propone. No escribe el código |
| **Orquestador** | Elige el siguiente paso, dentro de lo que aprobaste |
| **Constructor** | Escribe el cambio en una copia aparte |
| **Revisor** | Examina el cambio en otra sesión, sin haberlo construido |
| **Cthulhu** | El programa: vigila permisos, alcance y versión exacta, y guarda lo ocurrido |

Un arreglo pequeño lleva solo constructor y comprobación, sin orquestador ni revisor.

## Cómo leer la Sala

La Sala es la portada de Studio. Cada proyecto es una sala y cada misión en marcha, una cinta con sus puestos.

- **«Te toca»** es lo primero: lo que espera tu decisión. La barra repite cuántas son.
- **Cada pulpo es un agente.** Su gesto dice qué hace, su tamaño depende del modelo y, apagado, no está trabajando.
- **El cuadradito es el trabajo.** Está en el puesto de quien lo recibió el último. Púlsalo para ver su recorrido.
- **«Repetir el recorrido»** vuelve a mover el cuadradito por los pasos ya registrados. No ejecuta nada. Con el movimiento reducido del sistema no se mueve.
- **«En tu mesa»** junta lo propuesto y lo entregado de ese proyecto.
- **«La sala descansa»** significa que nadie trabaja, y enseña lo último que se terminó.

## Qué escribir en cada caso

| Caso | Dónde | Qué escribes |
|---|---|---|
| Quieres entender o elegir | Chat | `/cthulhu ¿qué hace este proyecto y qué convendría mejorar?` |
| Tienes una necesidad | Chat | `/cthulhu los clientes no encuentran sus pedidos` |
| Quieres saber cómo va | Chat | `/cthulhu ¿cómo va lo que está en marcha?` |
| Ya no quieres algo terminado | Chat | `/cthulhu descarta la última entrega, ya no la quiero` |
| Se reinició la máquina y hay trabajo parado | Terminal | `cthulhu encargo reanudar` |
| Algo no arranca | Terminal | `cthulhu revisar-instalacion` |
| Quieres enseñarlo sin gastar tokens | Terminal | `cthulhu demo` |

## La primera vez en un proyecto

En tu terminal, dentro de la carpeta del proyecto:

```bash
cthulhu revisar-instalacion      # qué falta y la orden exacta. No cambia nada
cthulhu hook instalar            # para que tu «sí» del chat apruebe
cthulhu proyecto alta --nombre N --proposito P   # para verlo en Studio junto a los demás
```

## Enseñarlo con datos de ejemplo

`cthulhu demo CARPETA` crea un proyecto pequeño en una carpeta nueva o vacía. Sus cuatro misiones son una muestra: no ocurrieron, no se pueden aprobar ni ejecutar y no cuentan en las medidas. Studio lo dice arriba en todas sus vistas, y solo las enseña con ese proyecto elegido. No necesita red ni créditos. Para quitarlo, borra la carpeta.

## Qué no hace todavía

- No despliega ni integra por su cuenta. Publicar deja un PR en borrador, y también necesita tu sí.
- Studio solo enseña: las decisiones se toman en el chat o en la terminal.
- Que un cambio pase la comprobación y la revisión no garantiza que no tenga fallos.
- Los minutos que salen son estimados, salvo que los corrijas tú.
- Studio solo se ve desde la misma máquina. Desde otra hace falta un túnel: `ssh -L 13150:127.0.0.1:13150 SERVIDOR`.
