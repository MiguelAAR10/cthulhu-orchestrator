# Operar lo aprobado

## Cola

Varias tarjetas aprobadas esperan en una cola, y dos que tocan lo mismo no construyen a la vez. `cthulhu encargo cola` dice quién va, quién espera y por qué. Si el responsable pide adelantar una: `cthulhu encargo prioridad ID alta`. Tras reiniciar la máquina, `cthulhu encargo reanudar` sigue con lo que quedó a medias.

## Medir

`cthulhu medir [ID]` dice cuántos minutos le cuesta al responsable cada cambio aceptado. Si él te da otra cifra, `cthulhu medir ID --minutos N`. Lo que salga «desconocido» dilo así, nunca como cero.

## Limpiar

`cthulhu limpiar` lista qué sobra y por qué se conserva lo demás. Solo lee. Borrar lo hace él, en su terminal, con la orden que muestra la lista.

## Varios proyectos

`cthulhu cola --todos` enseña la cola de cada proyecto dado de alta, por separado. El alta (`cthulhu proyecto alta`) y la baja las hace el responsable en su terminal. Nunca mezcles tarjetas, decisiones ni archivos de un proyecto en otro.
