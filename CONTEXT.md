# Lenguaje de Cthulhu

Cthulhu ayuda a una persona a dirigir la ingeniería de un producto sin perseguir agentes. Estas palabras valen en conversaciones, tarjetas, tickets, código y revisiones. Es solo un glosario. Entre paréntesis va el nombre que usan los archivos en inglés.

## Dirección

**Responsable** (Owner).
Persona que conserva la autoridad sobre producto, arquitectura, presupuesto y riesgo. Solo su sí autoriza a construir.
_También_: fundador, en los textos de producto.

**Atena**.
Interlocutora del responsable. Cuestiona premisas, recuerda decisiones y propone. No construye.

**Orquestador** (Orchestrator).
Sesión que lleva una misión aprobada: elige los pasos y su orden, y se cierra al terminar. No amplía lo aprobado. Eleva las dudas que exceden su autoridad.

**Constructor** (Builder).
Quien escribe el cambio, en su propia rama y carpeta. Nunca revisa lo suyo.

**Revisor** (Reviewer).
Otro modelo, en una sesión nueva. Recibe el pedido, las reglas y el commit exacto, sin las conclusiones del constructor.

**Atención operativa**.
Tiempo humano dedicado a perseguir estados, recuperar contexto, coordinar recursos o repetir instrucciones. Se mide aparte del tiempo elegido para diseñar, decidir y aprender.

## Negocio

**Capacidad de negocio**.
Resultado que una persona u organización puede conseguir. Una misma capacidad puede involucrar varias especialidades técnicas.

**Hecho de negocio**.
Algo que ocurrió y que alguien con autoridad en ese ámbito puede acreditar. Solicitar un aviso, entregarlo y obtener respuesta son hechos distintos.

**Invariante**.
Regla que se mantiene en todos los recorridos a los que aplica, incluso al cambiar de canal o al reintentar. Su alcance lo determina el negocio. En la tarjeta va como «no se puede romper».

**Obligación de entrega**.
Condición concreta que hay que demostrar sobre la versión evaluada. Sin evidencia sigue pendiente. Cambiar de especialista no la quita.

**Intervención**.
Cambio delimitado para mejorar una capacidad de negocio. Puede atravesar componentes y reunir varios casos de fallo.

**Decisión vigente**.
Criterio adoptado por quien tiene autoridad, aplicable al caso y sin sustitución acreditada. Una idea reciente puede cuestionarlo, no reemplazarlo.

## Trabajo

**Tarjeta**.
Propuesta que el responsable lee antes de decir sí: qué, para qué, qué toca, qué no, qué regla no se rompe y cuándo termina. Su huella ata el sí a ese texto exacto.

**Plan**.
De una a cinco tarjetas que salen de una misma necesidad, con orden y dependencias. Se guardan juntas y se aprueban una por una.
_Evitar_: lote. Un sí nunca vale para varias.

**Entregada** e **integrada**.
Entregada: el cambio está comprobado en su propia rama. Integrada: su commit ya está en la rama principal, local o de origin, o está allí exactamente el mismo cambio tras un squash o un rebase. Una tarjeta que depende de ella puede empezar cuando ese trabajo está en la rama actual, de la que parte. Para borrar carpetas y ramas, `limpiar` exige los commits.

**Encargo**.
Una tarjeta con su estado, su rama y su registro. Puede ser un arreglo pequeño o una misión.

**Proyecto**.
Repositorio que el responsable dio de alta, con nombre y propósito. Cada tarjeta queda atada al suyo y no se ejecuta en otro.

**Cola**.
Orden en que los encargos aprobados de un proyecto consiguen sitio: por prioridad, y sin que dos que tocan lo mismo construyan a la vez. No decide sobre dependencias: una tarjeta que espera a otra todavía no admite el sí.

**Misión**.
Encargo aprobado cuyos pasos elige un orquestador.

**Ticket**.
Acuerdo de cambio versionado en `tickets/NN.md`, con alcance y condiciones de aceptación. Su aprobación fija una revisión. Una capacidad puede requerir varios.

**Tarea**.
Parte del trabajo asignable a un responsable. Un **intento** es una ejecución concreta de esa tarea.

**Frente** (Front).
Una rama, un PR y un constructor. Una entrega puede reunir varios.

**Relevo**.
Traspaso que permite recuperar objetivo, restricciones, decisiones, trabajo conservado, evidencia y próximo paso.

## Resultado

**Evidencia**.
Observación con fuente y alcance identificables que respalda o contradice una afirmación sobre una versión.

**Recibo** (Receipt).
Resultado de verificar un SHA exacto.
_Evitar_: informe o prueba, a secas.

**Aceptación**.
Dictamen de que el resultado satisface las obligaciones aplicables. Una obligación crítica pendiente impide el cierre.

**Despliegue**.
Disponibilidad comprobada de una versión en un entorno.

**Impacto**.
Cambio observado en el resultado que obtiene la persona usuaria.

**Original** (Discovery).
Lo que llegó tal cual (reunión, daily, idea, investigación, entrevista o señal), guardado de solo lectura con su huella. Es la verdad: el resto se reconstruye desde él.

**Afirmación**.
Frase sacada de un original con su cita a líneas, su clase (observado, dicho, inferido, hipótesis o desconocido) y su horizonte (ahora, próximo, futuro o señal). Si el original deja de coincidir con su huella, queda pendiente.

**Vínculo**.
Relación con tipo (implementa, depende_de, contradice, sustituye, verifica, deriva_de) entre una afirmación o una misión y un ID estable del mapa. Propuesto hasta que el responsable lo adopta.

## Estado de lo que sabemos

Cada hecho tiene un solo estado, el que le da su evidencia más reciente. Una memoria, un plan o un resumen más viejo nunca lo sube.

**Propuesto** (Proposed).
Idea aún sin aprobar. Es una pregunta, no una instrucción.

**Aprobado** (Approved).
Decisión que el responsable aceptó y quedó registrada: una tarjeta con su sí, un ticket con su revisión o un ADR aceptado.
_Evitar_: acordado o decidido, sin registro.

**Implementado** (Implemented).
Existe en código, en alguna rama. No dice si es correcto ni si está integrado.

**Verificado** (Verified).
Tiene evidencia de funcionar en un SHA concreto.
_Evitar_: hecho o funciona, sin SHA.

**Integrado** (Integrated).
Incorporado, y comprobado, en la rama autorizada, en un commit concreto.

**Sustituido** (Superseded).
Reemplazado por una decisión aprobada más nueva. Se conserva como historia y no se actúa sobre ello.

**En disputa** (Disputed).
Las fuentes no coinciden. Se registra el conflicto (`criteria/brownfield-recovery.md`) hasta que lo resuelva quien tiene autoridad.

**Desconocido** (Unknown).
Sin evidencia suficiente en ningún sentido. Se muestra como `unknown (fuente)`, nunca como éxito.
