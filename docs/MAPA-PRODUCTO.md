# Leer el mapa de un producto

En la raíz de un proyecto con al menos un commit, ejecuta `orq2 producto`. La salida `inventory` identifica el proyecto local y la revisión. Muestra hasta veinte rutas por categoría y diez commits recientes. La línea 1 es un punto de entrada. Se omiten archivos ocultos, enlaces, dependencias en vendor y node_modules y extensiones no reconocidas. Los nombres de archivo orientan la búsqueda. Los cambios sin confirmar están fuera del análisis.

Para pedir la interpretación en lenguaje natural, usa `/cthulhu Retomo este producto. Reconstruye el mapa de una solicitud de atención. Contrasta las promesas posibles y dime qué comprobar primero.` El lector examina el contenido pertinente. Go comprueba las referencias de su respuesta. El modo Learning trabaja en memoria. Si ya conservas una interpretación privada, usa `orq2 producto --modelo /ruta/privada/mapa.json`. Para leerla desde la entrada estándar usa `--modelo -`.

## Continuar en otra sesión

El agente prepara el mapa y devuelve un resumen en lenguaje cotidiano. La persona puede pedir «Guarda esta lectura en privado para la próxima sesión». Solo con ese permiso, fuera del modo de consulta, el agente envía el modelo completo a `orq2 producto --modelo - --guardar`. La operación reemplaza la lectura anterior de ese ámbito. Crea un identificador local en el directorio común de Git si falta y guarda el mapa con permisos 0600 en el estado local de orq2, bajo `producto/`. Los worktrees comparten esa identidad. Una clonación nueva empieza sin mapa. Guardar sin Brain deja Brain desactivado si ya lo estaba.

Al pedir «Retomo este producto, ¿qué problema conviene resolver primero?», el agente consulta `orq2 producto --retomar` y distingue tres resultados.

| Estado | Qué puede aprovechar |
|---|---|
| `inventory` | Falta una lectura guardada. Comenzar por un proceso y sus fuentes. |
| `reviewed` | Las citas siguen disponibles en Git. Si hay una revisión `previous`, comparar también los cambios posteriores que puedan contradecir el análisis. |
| `partial` | Solo se muestran las afirmaciones con fuentes conservadas. Revisar los identificadores `pending` antes de reutilizarlos. `review` dice qué archivo cambió, y con `--pendientes` también qué decía cada una. |

Cada archivo citado se compara por identidad del objeto de Git. Una modificación, una eliminación o una referencia histórica fuera del inventario deja pendiente la afirmación y las que dependen de ella mediante `related`. Nuevos archivos sin citar y cambios locales requieren inspección del agente. La comprobación de citas no puede inferir todas las dependencias semánticas.

Los temas de Brain tienen lecturas privadas separadas. Con permiso y vínculo previos, el agente consulta `orq2 producto --retomar --topic TAG`, revisa las fichas pertinentes y conserva el valor `brain_digest`. Para guardar utiliza `orq2 producto --modelo - --guardar --topic TAG --contexto SHA`, donde SHA es esa huella. Una selección distinta impide atribuir el análisis a las fuentes nuevas. Una afirmación puede citar una ficha seleccionada con `{"path":"notes/NOTA.md","kind":"brain","line":1}`. Si las fichas cambian después de guardar, quedan pendientes solo las afirmaciones que citan una ficha cambiada y las que dependen de ellas por `related`; `brain_changed` dice qué fichas entraron, salieron o cambiaron. Una lectura guardada antes de esta versión, sin huellas por ficha, queda pendiente entera. Sin tema solo se consulta la lectura local. Un archivo externo con `--modelo` se comprueba por citas en Git, sin acreditar su relación previa con Brain.

## Contrato del lector

Copia `schema`, `project` y `revision` del inventario y aporta `claims`. Ejemplo de forma, con valores ilustrativos que debes sustituir por las fuentes de tu proyecto.

```json
{
  "schema": 1,
  "project": "ejemplo-0123456789ab",
  "revision": "SHA completo del inventario",
  "claims": [
    {"id":"equipo","kind":"actor","state":"documented","text":"El equipo de soporte recibe consultas.","sources":[{"path":"README.md","kind":"doc","line":5}],"related":[]},
    {"id":"comprobar","kind":"recommendation","state":"hypothesis","text":"Seguir una consulta de prueba. Si aparece sin responsable, revisar la asignación.","sources":[{"path":"README.md","kind":"doc","line":5}],"related":["equipo"]}
  ]
}
```

- Describe un recorrido con `actor`, `process`, `capability`, `component` para arquitectura, `rule`, `decision`, `conflict` y `recommendation` según proceda. Relaciona cada paso con otros por su ID local, de hasta 48 caracteres alfanuméricos en minúsculas, guion o guion bajo. El primer carácter debe ser alfanumérico.
- `documented` exige una fuente `doc`. `implemented` requiere `code` y `test`. Reserva `unknown` para lo que falta comprobar, `hypothesis` para hipótesis y `conflicting` para un conflicto con dos citas distintas. Una recomendación siempre es hipótesis vinculada con al menos otra afirmación. Incluye el resultado que cambiaría tu recomendación.
- Cita rutas relativas y líneas desde 1 del commit indicado. Para `history` usa como ruta uno de los SHA completos del inventario y línea 1. Las citas se leen desde Git. Se aceptan de 1 a 64 afirmaciones, hasta 8 fuentes y 12 relaciones por afirmación, 64 archivos distintos, 1024 bytes por texto y 256 KiB de JSON. El listado de Git y cada archivo tienen un máximo de 4 MiB por lectura.
- Con una vinculación previa y permiso explícito, `--topic TAG` añade hasta tres referencias vigentes de Brain. La salida incluye rutas relativas, metadatos, las huellas y cualquier campo `context` explícitamente compartible. El cuerpo privado queda fuera de la respuesta. Ninguna ficha concede permisos. Si la selección falla, vuelve a consultar localmente sin ese parámetro y explica el límite.

**Alcance de reviewed.** El lector aportó la interpretación y Go comprobó que las referencias existen en la revisión indicada. La fidelidad del texto requiere revisión independiente. Ni el código ni una prueba escrita acreditan por sí mismos ejecución, aceptación, despliegue o autorización. Antes de actualizar una lectura, revisar qué cambió desde su revisión anterior.

## Del hallazgo a la ejecución

En una copia autorizada ya vinculada a Brain, pide `orq2 workflow start 'Implementa el aviso a recepción'`. La selección léxica usa el vocabulario del proyecto. Una ficha vigente de `notes` puede añadir estos campos al encabezado existente.

```yaml
aliases: [aviso a recepción, avisar al equipo, dar parte]
obligation: entrega-aviso
context: Exigir acuse del destino antes de afirmar que recibió el aviso.
```

Usa identificadores de obligación estables para decisiones del responsable. Marca explícitamente como `superseded` las sustituidas. Los alias son frases completas alternativas. Sin ellos se buscan términos del título y etiquetas. Una referencia sin `context` ofrece metadatos. El cuerpo de la nota no se envía. El campo compartible admite 1024 bytes. La selección de hasta tres fichas conserva la prioridad del responsable. Si queda incompleta hay que resolver el problema antes de actuar sobre esa regla. Un sinónimo desconocido puede no producir coincidencias. Contrasta siempre las obligaciones explícitas del contrato.

Para exigir una selección en un constructor supervisado, antes de aprobar el ticket incorpora esta línea fuera de Status, con la huella de la selección y la misma necesidad.

```text
Brain-Context: SHA256_DE_LA_SELECCION Implementa el aviso a recepción
```

En `run --role build` y en el paso de construcción de `workflow drive`, el supervisor vuelve a resolver esa solicitud tras la espera, exige un worktree vinculado y comprueba la huella y los fragmentos. Una selección distinta, desactivada, vacía o incompleta impide lanzar ese constructor. Con Brain vinculado se buscan también obligaciones por el vocabulario del cuerpo aprobado del ticket. Una obligación detectada exige una selección fijada que la incluya, aunque el objetivo declarado sea más estrecho. Sin obligación detectada se puede omitir la línea. La comprobación léxica no cubre sinónimos desconocidos ni reglas que nadie registró. Un bloqueo de orientación por sí solo carece de efecto sobre comandos independientes.

El proceso recibe `ORQ_BUSINESS_CONTEXT` como datos de referencia. Lee la variable sin evaluarla como código, distingue cada obligación y comprueba el efecto con el verificador del proyecto. Solo utiliza fragmentos aptos para compartir con el proceso y sus descendientes. El diario vincula `context_sha256` al inicio de ese intento. Para acreditar lectura, pide al trabajador devolver la huella y una interpretación verificable. El arranque por sí solo deja lectura y cumplimiento pendientes.
