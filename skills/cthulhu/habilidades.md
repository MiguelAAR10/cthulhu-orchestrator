# Skills según el proyecto y la tarea

`cthulhu skills lista` enseña las del proyecto, las personales y las **aprendidas** en este proyecto, con su estado. Elige por la descripción, para esta tarea; lo normal es ninguna o una.

- **Para ti:** carga la skill instalada cuya descripción encaje con lo que vas a hacer. Con `con problemas`, lee el motivo antes de fiarte.
- **Para los agentes:** una aprendida y `activa` viaja en la tarjeta con `"habilidades":["nombre"]`, hasta tres. Go fija la versión, la tarjeta la muestra y el constructor la recibe entera. Inclúyela solo si cambia el resultado.

Una skill es una guía. Los permisos, el alcance y el sí salen de la tarjeta; si chocan, manda la tarjeta.

## Proponer una aprendida

Cuando la misma corrección o el mismo modo de trabajar aparezca en **dos casos distintos**, ofrece convertirlo en habilidad y di la frase que la resume. Con su acuerdo, escribe fuera del repositorio:

```json
{"nombre":"probar-con-archivo-viejo","descripcion":"Usar cuando un cambio toca el formato guardado.",
 "contenido":"Pasos concretos y cómo saber que se cumplieron.",
 "origen":["encargo:ID","nota:NOMBRE"]}
```

`cthulhu skills proponer ARCHIVO.json` la deja en `propuesta`: ningún agente la recibe. Enséñale el texto con `cthulhu skills ver HUELLA` y dale la orden para su terminal: `cthulhu skills adoptar HUELLA`. Proponer el mismo nombre crea otra versión; la activa sigue hasta que adopte la nueva. `cthulhu skills retirar NOMBRE`, también suya, la desactiva y conserva el texto.

`cthulhu skills comprobar` lista solo las que tienen algo que arreglar.
