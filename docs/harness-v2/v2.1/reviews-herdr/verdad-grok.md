# Grok — una sola verdad del backlog

## 1. Qué archivo
La verdad de qué, estado y orden es `docs/harness-v2/v2.1/roadmap.md`, recortado a una tabla. Ya se presenta como la entrada de "qué sigue" [V `v2.1/roadmap.md` líneas 5-7]. Un archivo nuevo suma un sitio. `plan.md` no: el checkpoint cierra en "siguiente = 10 historias" y "D5 espera un proveedor" [V `plan.md` línea 236], la ruta de build ya cerrada.

## 2. Lo que falla (y el arreglo chico)
El roadmap ya tiene dos órdenes: §5 y §8 [V `roadmap.md`] (supervisor largo o vigilante corto; pantalla Go ahora o tras la línea de alto; ~9-10 M o tope 3 M). Arreglo: una tabla; §5 y §8 quedan de fuente el día en que el dueño elige.
La cabecera manda D14–D34 a `owner-vision-gaps.md` [V línea 6]; D30–D36 están en `rumbo.md` [V sus títulos]. La columna fuente apunta al archivo real.
Un banner no apaga el cuerpo: `definicion-siguiente-version.md` sigue en Ahora / Siguiente / Después y "primer paso = E1" [V §2 y §6]. D34 mide que la nota vieja gana ~9 de 10 [V `rumbo.md` D34]. Al congelar, el veredicto lleva fecha y "histórico".
El checkpoint de `plan.md` guarda otro siguiente [V línea 236]. Solo fase, commit, versiones, y "siguiente = primera fila activa".
E1–E6 no caen sobre las etapas 0–5 (E3 parte la etapa 2; E5 y E6 comparten la 5; §8 saca la pantalla de la 3) [V `definicion` §3]. Alias en la fila; el id no se borra.
D32 trae cinco plazos [V `rumbo.md` D32]. El estado va en `D32.2`; el padre queda sin estado. Igual D33. D35 y D36 son dictámenes [V `rumbo.md`]: fuera del registro.
N1–N8 y los F de `backlog-next.md` no tienen mapa de fusión. Sin alias se pierden (N4, N7 y los dos últimos de Fable no caben en un D ya escrito). Fila propia o alias escrito.
"El id existe una vez en los docs" impide citarlo y no caza un veredicto fuera de la tabla. El chequeo mira filas, alias y la lista de estados.

## 3. Estados y columnas
Lista fija [U]: `idea`, `activa`, `sobra`, `hecha`, `descartada`.
`activa` entra en la cola. `sobra` queda fuera, solo con tokens de más. "Ahora" no se guarda: es la primera `activa` por orden.
Columnas: `id`, `titulo` (una línea), `estado`, `orden` (entero único entre activas; vacío si no), `etapa` (0–5 o vacío; una etapa entera va antes que la siguiente), `alias`, `fuente` (un path y un título).

## 4. Regla de identificadores
`D1`–`D36` son decisiones. Si hay partes, el estado va en la parte (`D32.1` …), no en el padre.
Defecto siempre `E01`–`E27`. E1–E6 dejan de imprimirse; alias [U] `entregable-1` … `entregable-6`.
`F1`–`F5` son miedos [V `v2.1/owner-decisions.md`]. Los tres ítems de `backlog-next.md` pasan a alias [U] `fable-1` … `fable-3`.
Los pasos cerrados (`d1-plan.md` … `d4-report.md`, más `d2a`, `d2b`, `d3b` [V `docs/harness-v2/`]) se citan `paso-1` [U]. El `D5` de `plan.md` línea 236 es un paso, no la decisión D5.
`lean-1` … `lean-8` [U] y `N1`–`N8` solo como alias, uno por fila. D35 y D36 no ganan id de trabajo.

## 5. Cómo sigue vivo
Escribe la tabla una persona: el filtro, cuando el dueño acepta, descarta o cambia el orden.
Una idea nueva es una fila `idea` ese día, antes de abrir una sección. Si hace falta evidencia, la fuente nace congelada y sin veredicto.
El orquestador toca el checkpoint solo con fase, commit y versiones, más "siguiente = primera fila activa".
Al terminar, el filtro marca `hecha` y agrega una línea al cambio. La fuente no se vuelve a editar.
Así no nace otra verdad: una tabla, un escritor, fuentes sin estado, checkpoint sin otro siguiente.
El chequeo en CI queda para después: id y alias únicos, estado de la lista, orden que no cruce la etapa.

## 6. Qué no haría ahora
Archivar los planes viejos antes de la tabla: sin registro, el archivo esconde la prueba. El barrido ya es la etapa 0 [V `roadmap.md` §5].
Armar el chequeo en CI o un gancho que impida leer.
Renombrar D1–D36 o E01–E27 dentro de los archivos congelados.
Fundir N1–N8 o los ítems de Fable antes de llenar `alias`.
Copiar al registro los libros, las capas o las opciones de §8.
