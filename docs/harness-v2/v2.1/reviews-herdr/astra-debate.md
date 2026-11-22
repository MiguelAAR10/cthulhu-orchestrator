## 1. Supervisor en Go · etapa 2

[U] Para el piloto basta Herdr con el adaptador corregido y un observador que viva mientras dure el encargo. [V] Los 79 minutos se perdieron porque el vigilante externo siguió otro espacio. Un proceso permanente con el mismo error habría vigilado el lugar equivocado durante los mismos 79 minutos. El registro distingue ese incidente del mensaje enviado a un panel muerto, que sí costó 9 minutos. (Registro de defectos, E02 y línea 39. rumbo.md:184–198)

[U] El mínimo para que una espera sea visible es registrar el ID del encargo, intento, destinatario y plazo al despachar. Una pregunta emitida por el canal queda pendiente y avisa al dueño en ese momento. Para un bloqueo que solo aparece en pantalla, el observador espera en el servidor, espacio y panel registrados. Si vence el plazo sin una señal reconocible, deja «requiere revisión». El aviso muestra qué decisión falta y quién puede tomarla. Al reabrir la sesión, las preguntas sin respuesta vuelven a aparecer. [V] Herdr ofrece espera por estado y avisos. El canal ya conserva mensajes pendientes. (herdr-skill.md:145–155; hechos-herdr.md:14–20; canal.go:216–238)

[U] Medir desde la emisión de la pregunta o la aparición del diálogo hasta el aviso visible. Probar con dos espacios, un agente ocupado, un panel cerrado y una caída del observador. Una espera perdida cuenta como fallo aunque el promedio sea bueno. [V] Los cinco segundos de Herdr corresponden a detectar actividad después de enviar un prompt desde reposo. La meta de avisar de cada espera en menos de cinco segundos sigue sin medirse. (herdr-skill.md:145–171; roadmap.md:40–43)

[U] Un supervisor persistente se justifica si el dueño pide continuar sin una sesión observadora y el ensayo demuestra que quedan esperas sin avisar entre comandos. Su primera función sería recuperar pendientes tras reiniciar y emitir un solo aviso por intento. Un plazo vencido deja el resultado desconocido. Solo una ausencia confirmada autoriza sustituir al agente. Esto evita que una demora dispare dos ejecutores (F1). (terminal.go:93–124)

## 2. Terminal Go con arte y descarga nueva · etapa 3

[U] Usaría el arte en la entrada de la skill, los paneles de Herdr para ver agentes y la línea de estado para mostrar «qué espera de ti», con el intento y la acción pendiente. La ruta cabe en una línea con motivo y coste. Si una palabra cambia el alcance aprobado, el filtro pregunta antes de abrir trabajo (F2 y F3). [V] La hoja de ruta estima 2 M para la etapa completa, incluido el selector de ruta. La descarga corresponde al binario visual. (roadmap.md:92,118–120; rumbo.md:192–200; grok-x.md:59–67)

[U] Probaría la interfaz con una pregunta pendiente mientras el dueño mira otro espacio. Si recibe el aviso, encuentra el pedido y responde sin buscar entre paneles, la superficie cumple su función. Si falla, medir qué información faltó antes de presupuestar otra pantalla (F5).

## 3. Orden, presupuesto y línea de alto

[V] La propuesta reserva la prueba real para después de las etapas de 3 M y 2 M, y deja la hoja de evidencia para después de decidir si continuar. El total de 9–10 M es una estimación. (roadmap.md:87–97)

[U] Autorizaría por tramos **hasta 3 M de tokens sobrantes**, con 1 M reservado para comprobar el resultado. Estos son techos de gasto propuestos. Medir la primera sesión y recortar alcance si consume la reserva prevista.

| Orden | Tope | Qué compra y cuándo parar |
|---|---:|---|
| 1. Verificación y prueba mínima | 0,6 M | Un agente nuevo ejecuta en la caja el mismo perfil que usará el examen. Un único recibo vincula commit, chequeos y, si hay interfaz, capturas a 1280 y 360. Fallar aquí detiene el piloto (F4). |
| 2. Envío, espera y ruta | 0,4 M | Corregir el destino y el acuse por intento. Probar el aviso con dos espacios. Una pregunta abre cero sesiones. Un cambio de acceso requiere revisión aunque toque una línea. |
| 3. Intentos y papeleo | 1 M | Reproducir el fallo de entorno y el cambio autorizado de examen y zona. Ambos dejan intacto el contador del ejecutor. Un cambio de examen sin aprobar sigue bloqueado. |
| 4. Línea de alto | 1 M | Probar un arreglo real y una funcionalidad real distintos de los casos usados para afinar. Publicar sus recibos y tiempos antes de decidir otra inversión. |

[U] Mantendría los cuatro umbrales propuestos: arreglo ≤10 min con cero intervenciones manuales, funcionalidad con primer ejecutor en ≤15 min, cero intentos perdidos sin defecto de código y cada espera observable avisada en <5 s. Registrar todas las esperas, incluidas las omitidas. Si no ocurre ninguna, la prueba de aviso queda pendiente. Si falla un umbral o se consume el tope, parar con el núcleo y su examen. El barrido documental se limita a contradicciones del piloto. La pantalla nueva, el servicio permanente y el catálogo de expertos quedan para una decisión posterior. (roadmap.md:40–43; grok-x.md:63–71)

## 4. Dónde discrepo de Grok

[V] Grok propone llamar «entregado» al mensaje cuando Herdr ve actividad, aunque su propio informe advierte que la espera puede terminar por el turno anterior. Astra reserva esa palabra para un acuse del destinatario ligado al ID y al intento. (grok-herdr.md:20,51–53; grok-herdr-x.md:58,66; astra-herdr.md:46–47)

[U] **Astra tiene razón sobre la entrega.** Si llega B mientras el agente termina A, la espera puede resolverse y B seguir sin atender. Probar precisamente ese orden. Hasta que el receptor registre B, dejarlo pendiente. Ante una demora, consultar ese mismo ID antes de reenviar. Así el dueño puede distinguir «el agente está activo» de «alguien tomó mi pedido» sin gastar otro turno.

## 5. Veredicto en tres líneas

**Aprobar [U]** el examen sellado, las zonas y un piloto que entregue evidencia del mismo commit en un arreglo y una funcionalidad reales.  
**Cambiar [U]** el orden para demostrar entrega, aviso y contadores correctos con un tope de 3 M, incluida la prueba final.  
**Rechazar [U]** el compromiso de 9–10 M, el supervisor permanente y la descarga de una segunda terminal en esta ronda.
