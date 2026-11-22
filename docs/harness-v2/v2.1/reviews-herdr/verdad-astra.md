## 1. ¿Cuál archivo debe ser la única fuente de verdad?

Elijo `docs/harness-v2/v2.1/roadmap.md` para decidir qué entra, en qué estado está y en qué orden va. Ya reúne la intención, las etapas y la prueba que decide si vale la pena seguir. Hoy es una propuesta pendiente de aprobación. [V] `docs/harness-v2/v2.1/roadmap.md`
El dueño debería aprobar el primer registro después de reconocer en él todo lo que le gustó hasta D34. El criterio sigue siendo entregar software de calidad a un solo dueño con suscripciones de tarifa plana, con prueba y con el esfuerzo que justifiquen el tamaño y el riesgo de cada pedido.
Las rutas que siguen son relativas a `docs/harness-v2/`.

## 2. Lo que está mal o falta en la propuesta del filtro

- Un solo archivo ya contiene dos órdenes. La sección 5 pone la pantalla antes de la prueba de continuidad y la 8 propone lo contrario. Que el dueño elija y que solo el registro dé la orden vigente. [V] `v2.1/roadmap.md`
- Una fila por D puede borrar una entrega parcial. D32 separa métricas, jueces y pruebas comparativas en tres momentos. Separaría solo lo que pueda aprobarse o cerrarse por separado, conservando la referencia común. [V] `v2.1/definicion-siguiente-version.md`
- Antes del traspaso, cotejaría D1–D34 con el registro y conservaría el alcance y la prueba de cada entregable E1–E6. D35 y D36 aportarían evidencia. Cualquier cambio que impliquen para lo anterior quedaría visible para decisión del dueño. [V] `v2.1/owner-decisions.md`, `v2.1/owner-vision-gaps.md`, `v2.1/definicion-siguiente-version.md`, `v2.1/rumbo.md`
- «Este archivo ya no se actualiza» contradice la orden de seguir anotando defectos. El aviso debe decir qué sigue vivo en cada fuente. En el historial de defectos se añaden observaciones y en el registro se decide cuándo corregirlas. [V] `v2.1/orq2-defects.md`
- La lista anterior conserva otra condición para continuar. Fecharía esa instrucción como histórica y enlazaría la condición vigente en la hoja de ruta. Haría lo mismo con los órdenes antiguos que aún aparecen en el plan. [V] `backlog-next.md`, `plan.md`, `v2.1/roadmap.md`

## 3. Estados y columnas del registro

Estados cerrados: **idea**, **aprobado**, **aplazado**, **resuelto**, **descartado**. Una idea registra la petición. Aprobado permite programarla. Para resolverla hace falta enlazar la prueba o la decisión que la zanja.
Cuatro columnas bastan: **ID**, **resultado esperado**, **estado**, **referencias**. En referencias caben el origen, los nombres anteriores y la prueba de cierre.
Agruparía las filas aprobadas por etapa y las leería de arriba abajo. Así queda escrito el orden una sola vez. Las ideas sin decisión y lo aplazado quedan fuera de la cola de ejecución.

## 4. Los choques de identificadores

- Conservaría D1–D36 como referencias de producto. Para los trabajos antiguos escribiría «paso de construcción D1», con enlace a su informe. [V] `v2.1/owner-decisions.md`, `v2.1/rumbo.md`, `d1-report.md`, `d4-report.md`
- Mantendría los ceros de defecto E01–E27 y citaría cada «entregable E1–E6» por su nombre y enlace. Una etapa puede cubrir solo parte de un entregable. [V] `v2.1/orq2-defects.md`, `v2.1/definicion-siguiente-version.md`
- Los temores F1–F5 van en el núcleo. Para N1–N8 y las propuestas F1–F3 de Fable, conservaría el ID junto a su fuente. Solo fusionaría dos entradas si piden el mismo resultado. [V] `v2.1/owner-decisions.md`, `backlog-next.md`

## 5. Cómo se mantiene vivo sin ceremonia

El orquestador añade una fila al recibir una idea, cambia la prioridad cuando el dueño la decide y enlaza la prueba al cerrar. Si una palabra admite dos alcances, conserva el último aprobado y pide al dueño que precise el cambio.
Al retomar, el orquestador toma la primera fila aprobada de la etapa vigente. El punto de control guarda su ID, el paso concreto y la versión. Si allí aparece una prioridad distinta, prevalece el registro. [V] `plan.md`, `v2.1/roadmap.md`
En cada cambio basta revisar que solo el registro asigne estado y orden. Si después se automatiza, comprobaría IDs únicos en sus filas, estados válidos y enlaces desde los documentos vivos. Las citas históricas pueden repetirse.

## 6. Lo que NO haría ahora

Omitiría el diario manual de cambios, el tablero paralelo y el repaso de todos los informes en cada pedido. El historial de Git permite recuperar el orden anterior.
Dejaría el archivo físico para el barrido de la etapa 0, con aprobación del dueño y conservando el historial. [V] `v2.1/roadmap.md`
