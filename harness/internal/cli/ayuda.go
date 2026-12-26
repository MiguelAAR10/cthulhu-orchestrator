package cli

// UsoCthulhu is what the Owner sees: the few commands of the 0.1 journey, not the whole engine.
const UsoCthulhu = `cthulhu · una necesidad, un sí, un cambio terminado

  cthulhu                               lo mismo que «cthulhu hoy»: qué te espera en todos tus proyectos
  cthulhu encargo proponer ARCHIVO.json | aprobar ID [--chat] | ver [ID] [--json] | esperar ID | continuar ID
  cthulhu encargo cola [--json] | prioridad ID alta|normal|baja | reanudar   quién va, quién espera y por qué
  cthulhu encargo plan [ID] [--json]    las tarjetas de una necesidad, en orden, y qué espera cada una
  cthulhu encargo renovar ID [ARCHIVO.json]   la misma tarjeta sobre el commit actual, otra vez sin aprobar

  cthulhu producto [--retomar]          mapa del producto con citas comprobadas; --modelo F|- [--guardar] lo revisa o conserva
  cthulhu entrada github [N]            issues abiertos del repositorio, o uno entero. Solo lee
  cthulhu entrada linear [ID]           lo mismo con tus tareas de Linear. La clave, en LINEAR_API_KEY
  cthulhu integraciones [--json]        con qué habla Cthulhu, qué lee, qué escribe y qué falta. No cambia nada
  cthulhu cuentas [--json]              qué agentes hay en esta máquina: instalado, sesión, plan, modelos y cuota. Sin claves
  cthulhu equipo proponer | aprobar HUELLA | ver [--json]   quién hace cada papel en este proyecto, según sus cuentas y .orq/perfil.json
  cthulhu avisos [--todos] [--json]     lo que te necesita en todos tus proyectos | visto ID en tu terminal

  cthulhu publicar preparar ID | aprobar HUELLA | ver ID   lo entregado, a un PR en borrador con tu sí

  cthulhu proyecto alta [CARPETA] --nombre N --proposito P | lista | ver [ID] | baja ID   tus proyectos
  cthulhu cola [--todos] [--json]       quién va y quién espera, aquí o en todos tus proyectos

  cthulhu hoy [--json]                  qué te espera, qué corre, qué se paró y qué decisiones vencen, en todos tus proyectos
  cthulhu tablero [--json]              tarjetas por estado y prioridad P0-P2, función, componentes, dependencias y versiones
  cthulhu diagnostico [--json]          qué hace este producto, qué está en riesgo, qué no se sabe y tres mejoras con citas

  cthulhu retomar [ID]                  objetivo, decisiones, hecho y siguiente paso, en JSON
  cthulhu retomar --guardar [SESION] < relevo.json   lo que la próxima sesión de esta carpeta leerá con «retomar»
  cthulhu mision ver [ID] | esperar ID | cancelar ID [--motivo M]
  cthulhu mision lanzar ID construir|comprobar|revisar|entregar --revision N --motivo M [--indicaciones I]
  cthulhu hook instalar                 en la carpeta donde conversas: deja que tu «sí» del chat apruebe

  cthulhu studio [--puerto 13150]       tus proyectos, misiones y agentes en el navegador, solo en 127.0.0.1
  cthulhu mapa [--json] | c4            qué es el producto, sus componentes, reglas y funciones, con avance real
  cthulhu mapa proponer ARCHIVO.json | ver HUELLA | adoptar HUELLA
  cthulhu codigo quien-llama FUNC | pruebas FUNC [--json]   quién llama a una función y qué pruebas la alcanzan
  cthulhu demo [CARPETA]                proyecto con datos de ejemplo para enseñar Studio, sin gastar tokens
  cthulhu revisar-instalacion           qué falta para trabajar y la orden exacta. No cambia nada
  cthulhu brain crear ID [DIR]          memoria de decisiones de este proyecto, fuera del repositorio
  cthulhu brain anotar < nota.json | ver [NOTA] | buscar 'NECESIDAD' | adoptar NOTA [--reemplaza OTRA] | retirar NOTA

  cthulhu skills lista | comprobar [--json]   skills del proyecto, personales y aprendidas, y qué les falla
  cthulhu skills uso [--json]           qué skills y herramientas tuvo cada agente, por misión
  cthulhu skills proponer ARCHIVO.json | ver HUELLA | adoptar HUELLA | retirar NOMBRE
  cthulhu calidad detectar | ver [--json]   controles que propone el proyecto, y los declarados. No ejecuta nada
  cthulhu calidad guardar [ARCHIVO.json]    en tu terminal: declara los detectados, o los del archivo
  cthulhu ficha ID [--json]             una misión en seis vistas: negocio, arquitectura, ejecución, entrega, validar e historia
  cthulhu respuestas [--json]           preguntas de los agentes y decisiones, con su respuesta o sin ella
  cthulhu arquitectura [--json]         componentes, relaciones y funciones del último commit
  cthulhu ejecucion [ID | --todos] [--json]   quién trabaja, cuánto lleva, qué marcó la revisión y cómo van las pruebas
  cthulhu medir [ID] [--json]           tiempo, esperas, intentos y tus minutos; ID --minutos N los corrige
  cthulhu medir ID --a-mano N [--tarea T] | --aceptar
  cthulhu limpiar                       qué carpetas y ramas de Cthulhu sobran y por qué. No borra
  cthulhu limpiar aplicar HUELLA        en tu terminal: borra esa lista exacta
  cthulhu servicio ver | instalar [--studio [--puerto N]] | quitar   retomar lo aprobado al encender la máquina, y abrir Studio

  cthulhu mission-control [--once]      el panel antiguo, de slices y tickets con PR. No ve tus misiones
  cthulhu ayuda                         este texto
  Los demás comandos de orq2 también funcionan aquí. Su lista completa sale con «orq2».
`
