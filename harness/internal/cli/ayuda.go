package cli

// UsoCthulhu is what the Owner sees: the few commands of the 0.1 journey, not the whole engine.
const UsoCthulhu = `cthulhu · una necesidad, un sí, un cambio terminado

  cthulhu                               abre Mission Control
  cthulhu encargo proponer ARCHIVO.json | aprobar ID [--chat] | ver [ID] [--json] | esperar ID | continuar ID
  cthulhu encargo cola [--json] | prioridad ID alta|normal|baja | reanudar   quién va, quién espera y por qué

  cthulhu proyecto alta [CARPETA] --nombre N --proposito P | lista | ver [ID] | baja ID   tus proyectos
  cthulhu cola [--todos] [--json]       quién va y quién espera, aquí o en todos tus proyectos

  cthulhu retomar [ID]                  objetivo, decisiones, hecho y siguiente paso, en JSON
  cthulhu mision ver [ID] | esperar ID | cancelar ID [--motivo M]
  cthulhu mision lanzar ID construir|comprobar|revisar|entregar --revision N --motivo M [--indicaciones I]
  cthulhu hook instalar                 en la carpeta donde conversas: deja que tu «sí» del chat apruebe

  cthulhu studio [--puerto 13150]       las misiones de este proyecto en el navegador, solo en 127.0.0.1
  cthulhu brain crear ID [DIR]          memoria de decisiones de este proyecto, fuera del repositorio
  cthulhu brain anotar < nota.json | ver [NOTA] | buscar 'NECESIDAD' | adoptar NOTA [--reemplaza OTRA] | retirar NOTA

  cthulhu ayuda                         este texto
  Los demás comandos de orq2 también funcionan aquí. Su lista completa sale con «orq2».
`
