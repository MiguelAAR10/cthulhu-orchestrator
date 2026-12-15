# Leer el mapa de un producto

En la raíz de un proyecto con al menos un commit, ejecuta `orq2 producto`. La salida `inventory` identifica el proyecto local y la revisión. Muestra hasta veinte rutas por categoría y diez commits recientes. La línea 1 es un punto de entrada. Se omiten archivos ocultos, enlaces, dependencias en vendor y node_modules y extensiones no reconocidas. Los nombres de archivo orientan la búsqueda. Los cambios sin confirmar están fuera del análisis.

Para pedir la interpretación, usa `/cthulhu Retomo este producto. Reconstruye el mapa de una solicitud de atención. Contrasta las promesas posibles y dime qué comprobar primero.` El lector examina el contenido pertinente. Go comprueba las referencias de su respuesta. El modo Learning trabaja en memoria. Si ya conservas una interpretación privada, usa `orq2 producto --modelo /ruta/privada/mapa.json`. Para leerla desde la entrada estándar usa `--modelo -`.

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

- Describe un recorrido con `actor`, `process`, `capability`, `rule`, `decision`, `conflict` y `recommendation` según proceda. Relaciona cada paso con otros por su ID local, de hasta 48 caracteres alfanuméricos en minúsculas, guion o guion bajo. El primer carácter debe ser alfanumérico.
- `documented` exige una fuente `doc`. `implemented` requiere `code` y `test`. Reserva `unknown` para lo que falta comprobar, `hypothesis` para hipótesis y `conflicting` para un conflicto con dos citas distintas. Una recomendación siempre es hipótesis vinculada con al menos otra afirmación. Incluye el resultado que cambiaría tu recomendación.
- Cita rutas relativas y líneas desde 1 del commit indicado. Para `history` usa como ruta uno de los SHA completos del inventario y línea 1. Las citas se leen desde Git. Se aceptan de 1 a 64 afirmaciones, hasta 8 fuentes y 12 relaciones por afirmación, 64 archivos distintos, 1024 bytes por texto y 256 KiB de JSON. El listado de Git y cada archivo tienen un máximo de 4 MiB por lectura.
- Con una vinculación previa y permiso explícito, `--topic TAG` añade hasta tres referencias vigentes de Brain. Solo se comparten rutas relativas. Si la selección falla, vuelve a consultar localmente sin ese parámetro y explica el límite.

**Alcance de reviewed.** El lector aportó la interpretación y Go comprobó que las referencias existen en la revisión indicada. La fidelidad del texto requiere revisión independiente. Ni el código ni una prueba escrita acreditan por sí mismos ejecución, aceptación, despliegue o autorización. Si cambia la revisión, vuelve a contrastar las fuentes antes de crear otro mapa.
