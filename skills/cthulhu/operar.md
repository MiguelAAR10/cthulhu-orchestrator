# Operar lo aprobado

## Cola

Varias tarjetas aprobadas esperan en una cola, y dos que tocan lo mismo no construyen a la vez. `cthulhu encargo cola` dice quién va, quién espera y por qué. Si el responsable pide adelantar una: `cthulhu encargo prioridad ID alta`. Tras reiniciar la máquina, `cthulhu encargo reanudar` sigue con lo que quedó a medias. Para que ocurra solo, él puede correr `cthulhu servicio instalar` en su terminal; `cthulhu servicio ver` enseña antes qué crearía.

Si una misión se para por «tope de gasto» o «tope de tiempo», díselo con la cifra. Subir el tope es decisión suya: no cambies la configuración por tu cuenta.

## Descartar lo entregado

Si el responsable dice que ya no quiere algo entregado: `cthulhu encargo descartar ID 'su motivo'`, con sus palabras. Solo cuando él lo pida. Deja de esperarle y queda en la historia; la rama y la carpeta no se borran. Si quiere lo mismo sobre el código de hoy, no la descartes: `cthulhu encargo renovar ID` hace otra tarjeta que sustituye a la vieja y necesita su propio sí.

## Sesiones llenas

Una sesión se renueva al 50 % de su ventana o a los 200.000 tokens, lo que ocurra primero. Con el orquestador lo hace Cthulhu solo, entre dos pasos, y no es un fallo. En tu conversación sale un aviso, una vez: atiende el mensaje, guarda el relevo con la orden que trae y di al responsable que siga en una sesión nueva, en la misma carpeta. Escribe lo que la próxima sesión no puede deducir del código. Él decide cuándo cambiar; la conversación no se cierra ni se borra.

En la sesión nueva, `cthulhu retomar` trae `relevos_de_sesion`, el más reciente primero. Mira `relevada` y comprueba contra Git antes de darlo por vigente: es lo que dijo otra sesión, no una aprobación.

El límite es del responsable: `contexto` en `.orq/config.json`, con `porcentaje`, `tokens` y `ventanas` para un modelo que Cthulhu no conozca.

## Medir

`cthulhu medir [ID]` dice cuántos minutos le cuesta al responsable cada cambio aceptado. Si él te da otra cifra, `cthulhu medir ID --minutos N`. Lo que salga «desconocido» dilo así, nunca como cero.

## Limpiar

`cthulhu limpiar` lista qué sobra y por qué se conserva lo demás. Solo lee. Borrar lo hace él, en su terminal, con la orden que muestra la lista.

## Varios proyectos

`cthulhu cola --todos` enseña la cola de cada proyecto dado de alta, por separado. El alta (`cthulhu proyecto alta`) y la baja las hace el responsable en su terminal. Nunca mezcles tarjetas, decisiones ni archivos de un proyecto en otro.

## Publicar en GitHub

Solo si el responsable lo pide y el encargo está entregado: `cthulhu publicar preparar ID` enseña la tarjeta exacta (repositorio, si es público, rama, commits, archivos y texto) y no sube nada. Copia su salida completa. El sí lo da él en su terminal, con la orden que muestra. Nunca la ejecutes por él ni subas la rama por otro camino. `cthulhu publicar ver ID` dice cómo va el PR.

## Avisos

`cthulhu avisos` dice qué espera al responsable en todos sus proyectos. Solo él los marca como vistos.
