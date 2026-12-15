# Cthulhu 2.0 en cinco minutos

En una terminal nueva del producto, comprueba `orq2 version` y `cthulhu --version`. Ambos deben mostrar 2.0.0, la misma revisión y `modified=false`. El segundo abre la consola de terminal al omitir `--version`. La autenticación pertenece a tu cliente habitual.

1. Abre Codex o el perfil personal de Claude instalado con Cthulhu. Escribe `/cthulhu Quiero que recepción pueda cambiar una cita sin perder el turno anterior si el nuevo está ocupado`. Confirma quién puede cambiarla y qué ocurre en caso de conflicto. Para inspeccionar la clasificación desde terminal usa `orq2 workflow start 'Quiero permitir cambios de cita sin perder el turno anterior'`. Usa una frase sin datos privados.
2. Brain es opcional. Para vincular el directorio de conocimiento del proyecto ejecuta `orq2 workflow brain /ruta/absoluta/al/proyecto-en-brain id-del-proyecto` antes de la solicitud. El directorio necesita una carpeta `notes` y un `README.md` con metadatos `type: project` e `id` igual al identificador indicado. Contrasta las referencias con el contrato vigente. Desvincula con `orq2 workflow brain off`.
3. Pide a Atena el ticket y revisa alcance, exclusiones y ejemplos. Aprueba únicamente la revisión que has leído. Verifica con `orq2 ticket check --ready tickets/01.md` sustituyendo 01 por tu número. Pide `/cthulhu Ejecuta el siguiente trabajo aprobado`. Consulta `orq2 workflow next` para ver la propuesta y los bloqueos.
4. Consulta `orq2 run list` y genera la vista privada con `vista=$(mktemp --suffix=.html) && orq2 workflow studio > "$vista" && echo "$vista"` después de ejecutar `umask 077` y abre el archivo generado. En el equipo de Miguel el Studio local muestra el proyecto seleccionado en `/entrega`. Para cambiar de proyecto, cierra el servidor anterior tras identificarlo y ejecuta `CTHULHU_STUDIO_BIN="$(command -v orq2)" cthulhu-studio "$PWD" 8749` desde el nuevo repositorio.
5. Tras un corte, vuelve al mismo proyecto, consulta `orq2 run list`, el log indicado y `git status` en el árbol del trabajador. Si sigue activo o su estado es incierto, evita un segundo lanzamiento. Para una pregunta pendiente usa `orq2 run answer OP --by owner --file RUTA` con tu respuesta. Si operabas por lote, vuelve a pasar exactamente el lote de confianza con `orq2 workflow drive < lote.json`. Una comprobación ya registrada es histórica. Ante fallo, conserva los cambios y diagnostica antes de autorizar un intento nuevo.

Comprueba cada obligación y su evidencia sobre el candidato antes de integrar. En el ejemplo, provoca el conflicto y consulta ambas citas después. El merge es del responsable del proyecto.

## Mapa de producto en Studio

Desde la raíz del repositorio, `orq2 workflow studio` presenta una selección de fuentes del commit y el historial registrado. Para explorar un análisis usa `orq2 workflow studio --modelo /ruta/privada/modelo.json` al generar la captura del paso 4. El modelo es el mismo que recibe `orq2 producto --modelo`. Añade `--topic etiqueta` para incluir solo las rutas de las notas de Brain seleccionadas. El mapa presenta las conclusiones del analista y comprueba que las citas existen. Para demostrar el comportamiento consulta las pruebas y sus resultados.

Para la vista local `/entrega`, antepón `CTHULHU_STUDIO_MODEL=/ruta/privada/modelo.json` al comando de inicio de Studio del paso 4. Si el modelo heredado es inválido o cambia la revisión, verás un aviso y el inventario. El parámetro explícito `--modelo` falla en ese caso. Conserva el modelo y la captura fuera del repositorio porque contienen texto del proyecto.

## Volver a la versión anterior

Espera a que no haya trabajos en curso. Conserva el repositorio, los registros y la configuración. Desde una copia limpia de la revisión anterior, ejecuta `CLAUDE_SKILLS_DIR="$HOME/.claude-alt/skills" make cthulhu BIN="$HOME/bin" CTHULHU_ARGS=--relink`. Reorienta únicamente el enlace de Codex gestionado por Cthulhu en `~/.agents/skills/cthulhu` a `skills/cthulhu` de esa misma copia. Reinicia Studio con el binario restaurado y verifica ambas revisiones y el proyecto antes de retomar. Este cambio no revierte código de producto ni modifica sus datos.

Consulta los [límites de la entrega](LIMITES-2.md).
