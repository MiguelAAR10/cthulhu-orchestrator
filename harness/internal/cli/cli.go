// Package cli enruta los subcomandos de orq.
package cli

import (
	"encoding/json"
	"fmt"
	"io"
	"orq/internal/slice"
	"os"
	"os/exec"
	"path/filepath"
	"runtime/debug"
	"slices"
	"strconv"
	"strings"
	"time"

	"orq/internal/app"
	"orq/internal/config"
	"orq/internal/gate"
	"orq/internal/identidad"
	"orq/internal/limits"
	"orq/internal/orqdir"
	"orq/internal/state"
	"orq/internal/sysinfo"
	"orq/internal/watch"
)

const Version = "1.0.0"

// VersionOrq2 is what `orq2 version` and orq2's usage header say. slice.Version (receipts) is not it.
const VersionOrq2 = "2.0.0"

// version is the release this binary names: VersionOrq2 under orq2, Version under orq.
func version() string {
	if identidad.EsOrq2() {
		return VersionOrq2
	}
	return Version
}

// uso is the usage text; under orq2 its header names orq2 and VersionOrq2.
func uso() string {
	if identidad.Comando() == identidad.Cthulhu {
		return UsoCthulhu
	}
	if identidad.EsOrq2() {
		u := strings.Replace(usage, "orq "+Version+" ·", "orq2 "+VersionOrq2+" ·", 1)
		u = strings.Replace(u, usoAlias, usoAlias+usoAliasOrq2, 1)
		u = strings.Replace(u, "  orq contexto ", "  orq2 contexto --route meeting|learning|research|fix|feature  guía por riesgo y Brain opcional\n  orq contexto ", 1)
		u = strings.Replace(u, "  orq check ", "  orq2 check --business CASOS RESULTADOS [--record SHA REV] [--simulation]   compara acciones y evidencia por proyecto, emite JSON por ID\n  orq check ", 1)
		return strings.Replace(u, "  orq version\n", usoDespachoOrq2+usoUpdateOrq2+usoBuilderOrq2+usoPanel+productUsage+workflowUsage+usoEncargo+usoCola+usoProyecto+usoEntrada+usoMision+usoHook+usoBrain+usoHabilidades+usoStudio+usoDemo+usoInstalacion+usoMedir+usoLimpiar+usoArquitectura+usoServicio+usoHoy+usoTablero+usoDiagnostico+usoEjecucion+usoMapa+usoCodigo+"  orq version\n", 1)
	}
	return usage
}

// usoBuilderOrq2 is the usage of `orq2 builder run`, shown only under orq2.
const usoBuilderOrq2 = `  orq2 builder run --clone DIR (--tickets-ro DIR | --sin-tickets) -- CMD ARGS...
                                 a builder (agy) in bubblewrap: writes only DIR and its own config, network on,
                                 $HOME read-only; --tickets-ro mounts the Owner's tickets read-only on DIR/tickets
                                 and is required (--sin-tickets only for a repo with none). orq ticket check
                                 --ready reads the Owner's copy, never DIR/tickets; the delivery leaves DIR only
                                 through scripts/verificar-entrega.sh, run from the Orchestrator's checkout.
                                 agy runs on its own profile, never the Owner's ~/.gemini
  orq2 builder perfil agy         makes or refreshes that profile (~/.local/share/cthulhu/agy-builder): copies only
                                 agy's token file, never prints it, keeps the builders' own agy state
`

// usoUpdateOrq2 is the usage of `orq2 update`, shown only under orq2: orq's usage is 1.0.0's.
const usoUpdateOrq2 = `  orq2 update [--ver | --volver]   el Owner, en su terminal: instala la punta main de Cthulhu solo si
                                 ese SHA tiene registro de puerta (revisión sin High y make ci exit 0) y
                                 ningún slice se verifica ni se cierra; muestra el registro y pide escribir
                                 el SHA corto; guarda la anterior para --volver (que se deshace con otro
                                 --volver); --ver solo informa
  orq2 update --registrar SHA --revisor QUIEN --veredicto sin-high --ci-exit 0 --ci-log ARCHIVO
                                 el integrador: ARCHIVO es el log de make ci de ese SHA y debe nombrarlo
`

const usage = `orq ` + Version + ` · harness de orquestador-2

  orq gate            hook PreToolUse: lee el JSON por stdin; exit 2 = bloquea
  orq watch           mide scratch y disco; escribe HALT si corresponde
  orq status          muestra límites, disco, medición, HALT, RAM, CPU, la capacidad que sale de ellos y los workers
  orq halt            muestra HALT
  orq halt --clear    quita HALT (solo tras liberar espacio)
  orq halt --set MSG  pone HALT a mano

  orq config ver      configuración efectiva (terminal herdr|orca, agente/modelo/esfuerzo y cuenta por rol y
                      por dificultad de worker, recursos) y de dónde salió cada valor: defecto,
                      ~/.config/orq/config.json o <raíz>/.orq/config.json
  orq init [--modo=mejora|nuevo] detecta modo y stack, escribe los checks, instala hooks y lista skills
  orq check                     corre lint, tipos, pruebas y guardias del proyecto aquí (el worker, antes de pedir verificación)
  orq check --caja              corre en la caja real de orq slice verificar una sonda de cada herramienta de cada check (command -v y --version) y dice qué vio y qué monta
  orq skills [instalar [NOMBRE...]|fijar|verificar]   skills del proyecto por rol, solo en su .claude/skills;
                                 fijar guarda su huella; verificar avisa FALTA/DEP/CAMBIO/NUNCA
  orq skill ROL                  guía del rol (atena|orquestador|scout|worker|verificador) y sus skills
  orq skill eval DIR --max-usd N [--tipo T]   nota de una skill con claude plugin eval (gasta dinero real)
  orq skill notas [--tipo T]     notas por skill y tipo, el hash más nuevo primero
  orq skill comparar VIEJO NUEVO [--margen 0.1] [--tipo T]   conservar o descartar una edición por su nota
  orq fase                       T·Traducción, C·Contexto, A·Análisis, D1·Desarrollo, D2·Documentación
  orq contexto                   hook SessionStart: rol, fase, relevo y memoria
  orq doc                        ficha viva del proyecto (.orq/PROYECTO.md) con un modelo barato
  orq doctor                     worktrees, ramas, sesiones y memoria sobrantes
  orq up                         desde el panel del Atena (en el terminal configurado): crea la sesión del Orquestador
  orq msg send --para ROL --tipo T "texto"   historia|pregunta|respuesta|estado|cierre
  orq msg send ... [--intento S-NN/aK] [--ref ID] [--clave K]   un cierre exige el intento vigente
  orq msg reconciliar [--reenviar ID]   mensajes sin entrega confirmada
  orq msg leer [-n 10]
  orq mem add --imp I --cat C [--fuente F] [--slice S-NN] "texto ≤200"
  orq mem ver [--cat C]          la memoria etiquetada, lo crítico primero
  orq mem compactar              el escriba resume lo no crítico; se valida antes de guardar
  orq relevo [--solo-archivo] ROL   escribe .orq/relevo-ROL.md y abre una sesión fresca
  orq slice abrir NN --titulo T --test RUTA --cmd "CMD" [--bundle a,b] [--sano "CMD"] [--alcance rutas] [--sin-scouts "motivo"]
         (--reporte F --formato tap|junit|gotest-json | --sin-conteo "motivo") [--permite-omitir]
         [--ruta fix|slice] [--timeout S] [--historia H]
                                 descubre, exige base sana y rojo por aserción; crea el clon del worker.
                                 Cuenta pruebas por defecto; el examen corre siempre en la caja, sobre una copia
                                 limpia del commit; --ruta fix = un worker, sin equipo ni plan
                                 (--aislado se acepta y no hace nada)
  orq historia abrir H --titulo T   una historia grande; sus hijos: orq slice abrir NN --historia H
  orq historia pausar H | reanudar H   en pausa no se lanzan workers de sus hijos; nada se destruye
  orq pausar ["motivo"] | orq reanudar   lo mismo para todo el proyecto
  orq slice tarjeta [NN] [--archivo tarjeta.md]   pone o muestra la tarjeta de entendimiento: ## Historia (≤3 líneas),
                                 Fuera, Examen, Zonas, Preguntas (≤5 líneas cada una, ≤400 palabras); aprobada, se congela
  orq slice aprobar [NN]         el Owner, en su terminal, aprueba la tarjeta; sin ella no se lanza un worker (un fix no la pide)
  orq slice ruta slice "motivo"  sube un fix abierto a slice completo (no baja)
  orq slice tomar QUIEN [--relevo]   un solo escritor por slice
  orq slice reabrir "motivo"   un slice verificado vuelve a construirse para una reparación, con su trabajo
  orq slice rehuella "motivo"   BLOQUEADO por huella mal tomada: si el examen es idéntico al del rojo, la toma del commit
  orq slice alcance RUTA[,RUTA] --aprobado "req…"   amplía el alcance con aprobación de Atena
  orq slice verificar [--acepto-runner "motivo"]   corre el examen intacto, cuenta pruebas y deja un recibo
                                 (2 reparaciones o sin progreso → BLOQUEADO). Si cambió package.json, Makefile
                                 u otro archivo del runner desde el rojo: exit 3 sin correr, salvo --acepto-runner
  orq slice lanzar [--slice NN] --agente claude|codex [--tarea ID|siguiente] [--dificultad baja|media|alta]
                                 [--zona front --rutas web,ui] [--alcance "..."]
                                 abre el worker en su panel de herdr con su contrato. Con --zona se suma
                                 al EQUIPO del slice (front, back, test… a la vez, hasta 4), cada uno en su
                                 rama y worktree; se hablan con orq msg send --para worker-<zona>-sNN
  orq slice juntar [--slice NN]  integra lo commiteado de cada worker del equipo; rechaza lo que salga
                                 de su zona o toque el examen; luego orq slice verificar
  orq slice recibo               el recibo vigente
  orq slice decidir [NN] [--html RUTA]   una página para aceptar o rechazar un slice verificado
  orq slice contrato [--worker N] [--alcance "..."] [--suite "cmd"] [--presupuesto "..."]
                                 el contrato del worker con los datos reales del slice
  orq sesion ver | abrir planificador|astra | cerrar NOMBRE | reenviar NOMBRE
                                 paneles con nombre: "orq · P", "plan · P" (planificador | astra),
                                 "S-NN · P" (workers). Al cerrar un slice se cierran sus paneles
                                 cerrar worker-…-sNN junta y verifica antes (una fila integracion en el diario);
                                 si falla, el panel sigue abierto y se dice por qué
  orq plan [--slice NN] cargar ARCHIVO.json | ver | hecha ID | debatido   (cargar no va en un fix)
                                 grafo de tareas del slice: {id, zona, rutas, depende_de, dificultad, que}.
                                 Valida ids, dependencias, ciclos y alcance; una tarea está lista cuando
                                 sus dependencias están hechas y nadie en curso toca sus rutas
  orq aprender [--global] ver|add "lección"|confirmar ID|refutar ID|promover ID
                                 lecciones con confianza; se aprenden solas (reintentos, rechazos,
                                 desvíos) y las ≥0.7 entran al arrancar cada sesión (máx. 6)
  orq alinear [--slice NN]       ¿lo cambiado sigue sirviendo a la historia? exit 3 = pregunta al Atena
  orq slice reintentar "qué cambia" --causa worker|examen [--decision-owner]   intento nuevo desde BLOQUEADO (máx. 3)
  orq slice cerrar --aceptado [--acepto-checks] | --rechazado "motivo"   integra aparte, revalida, publica y limpia;
                                 si se interrumpe, repetirlo continúa donde quedó; --acepto-checks
                                 cuando el slice cambió lo que corre un check (lo marca orq slice decidir)
  orq slice estado               fase, intento, escritor, recibo y sobrantes
                                 Con varios slices abiertos (hasta 4), cada comando lleva --slice NN
  orq sandbox selftest | exec [--rw DIR]... [--ro DIR]... [--red] [--cwd DIR] -- CMD ARGS...   caja bubblewrap
  orq ticket check TICKET.md     ¿el ticket trae cada sección del formato del Owner? exit 0 completo, 1 nombra
                                 cada sección que su ceremonia pide y falta, o que está vacía; 2 entrada ilegible
                                 (plantilla: templates/ticket.md)
  orq ticket check --capabilities ARCHIVO.json  skills externas que usa /cthulhu: avisa si su SKILL.md cambió
                                 desde que se registró (exit 0; 2 si el archivo es ilegible)
  orq modelos [--json]           suscripciones y modelos disponibles y el modelo sugerido por rol (plan, build,
                                 scout, review) con su motivo; sugerencia configurable, nada se bloquea; lo lee /cthulhu
  orq metricas [--desde AAAA-MM-DD] [--json]   aceptados, intentos, sin progreso, cuarentena, por ruta (fix|slice)
  orq vida registrar NOMBRE --panel ID --proposito "..." --para-owner "..." [--cwd DIR] [--transcripts DIR]
                                 señal de vida: anota una sesión que debe seguir viva (al lanzarla); el panel
                                 debe existir en herdr; cwd sale del panel y el transcript de cwd y CLAUDE_CONFIG_DIR
  orq vida cerrar NOMBRE         la sesión se cerró a propósito: deja de revisarse
  orq vida ver                   cada registro con su panel, el estado de su agente y la edad de su transcript
  orq vida arranque [--forzar]   una vez por arranque: las sesiones anotadas que no volvieron (sin panel, sin agente
                                 o sin escribir desde el registro y el arranque) → aviso de Windows y reporte;
                                 exit 3 si falta alguna. Estado en ~/.local/state/cthulhu (CTHULHU_ESTADO)
  orq vida vigilar [--cada 5m]   atascos: agente working en herdr y transcript quieto > 10 min → un aviso por atasco;
                                 --cada repite (uno por máquina). Solo lee herdr y fechas de archivos; nunca relanza
` + usoAlias + `  orq version
`

// Run devuelve el código de salida. En `gate`, cualquier pánico termina en 2 (bloquear).
func (commandRouter) Run(args []string, stdin io.Reader, stdout, stderr io.Writer) (code int) {
	slice.Version = identidad.Nombre() + " " + Version
	crudo := stdout // panel --json prints data, not text to rewrite
	stdout, stderr = identidad.Escritor(stdout), identidad.Escritor(stderr)
	if len(args) == 0 {
		fmt.Fprint(stderr, uso())
		return 1
	}
	args = enEspanol(args)
	defer func() {
		if r := recover(); r != nil {
			fmt.Fprintf(stderr, "orq: fallo interno (%v); por seguridad se bloquea.\n", r)
			code = 2
		}
	}()
	if identidad.EsOrq2() && !permitidoAWorker(args) {
		if quien := comoWorker(); quien != "" {
			fmt.Fprintf(stderr, "orq: `orq %s` changes project state and does not run %s. A worker only sends and reads messages (orq msg send|leer|reconciliar) and reads state; ask the orchestrator.\n", strings.Join(cabezaCmd(args), " "), quien)
			return 1
		}
	}
	switch args[0] {
	case "gate":
		return runGate(stdin, stderr)
	case "watch":
		return runWatch(stdout, stderr)
	case "status":
		return runStatus(stdout, stderr)
	case "producto":
		if identidad.EsOrq2() {
			return runProduct(args[1:], stdin, crudo, stderr)
		}
		fmt.Fprint(stderr, uso())
		return 1
	case "proyecto", "cola":
		if identidad.EsOrq2() {
			if args[0] == "cola" {
				return runCola(args[1:], crudo, stderr)
			}
			return runProyecto(args[1:], stdin, crudo, stderr)
		}
		fmt.Fprint(stderr, uso())
		return 1
	case "encargo":
		if identidad.EsOrq2() {
			return runEncargo(args[1:], stdin, crudo, stderr)
		}
		fmt.Fprint(stderr, uso())
		return 1
	case "tablero":
		if identidad.EsOrq2() {
			return runTablero(args[1:], crudo, stderr)
		}
		fmt.Fprint(stderr, uso())
		return 1
	case "hoy":
		if identidad.EsOrq2() {
			return runHoy(args[1:], crudo, stderr)
		}
		fmt.Fprint(stderr, uso())
		return 1
	case "diagnostico":
		if identidad.EsOrq2() {
			return runDiagnostico(args[1:], crudo, stderr)
		}
		fmt.Fprint(stderr, uso())
		return 1
	case "publicar":
		if identidad.EsOrq2() {
			return runPublicar(args[1:], stdin, crudo, stderr)
		}
		fmt.Fprint(stderr, uso())
		return 1
	case "calidad":
		if identidad.EsOrq2() {
			return runCalidad(args[1:], stdin, crudo, stderr)
		}
		fmt.Fprint(stderr, uso())
		return 1
	case "ficha", "respuestas":
		if identidad.EsOrq2() {
			return runFicha(args, crudo, stderr)
		}
		fmt.Fprint(stderr, uso())
		return 1
	case "arquitectura":
		if identidad.EsOrq2() {
			return runArquitectura(args[1:], crudo, stderr)
		}
		fmt.Fprint(stderr, uso())
		return 1
	case "entrada":
		if identidad.EsOrq2() {
			return runEntrada(args[1:], crudo, stderr)
		}
		fmt.Fprint(stderr, uso())
		return 1
	case "cuentas", "equipo":
		if identidad.EsOrq2() {
			if args[0] == "cuentas" {
				return runCuentas(args[1:], crudo, stderr)
			}
			return runEquipo(args[1:], stdin, crudo, stderr)
		}
		fmt.Fprint(stderr, uso())
		return 1
	case "integraciones":
		if identidad.EsOrq2() {
			return runIntegraciones(args[1:], crudo, stderr)
		}
		fmt.Fprint(stderr, uso())
		return 1
	case "avisos":
		if identidad.EsOrq2() {
			return runAvisos(args[1:], stdin, crudo, stderr)
		}
		fmt.Fprint(stderr, uso())
		return 1
	case "medir":
		if identidad.EsOrq2() {
			return runMedir(args[1:], stdin, crudo, stderr)
		}
		fmt.Fprint(stderr, uso())
		return 1
	case "ejecucion":
		if identidad.EsOrq2() {
			return runEjecucion(args[1:], crudo, stderr)
		}
		fmt.Fprint(stderr, uso())
		return 1
	case "servicio":
		if identidad.EsOrq2() {
			return runServicio(args[1:], stdin, crudo, stderr)
		}
		fmt.Fprint(stderr, uso())
		return 1
	case "limpiar":
		if identidad.EsOrq2() {
			return runLimpiar(args[1:], stdin, crudo, stderr)
		}
		fmt.Fprint(stderr, uso())
		return 1
	case "studio":
		if identidad.EsOrq2() {
			return runStudioVivo(args[1:], crudo, stderr)
		}
		fmt.Fprint(stderr, uso())
		return 1
	case "mapa":
		if identidad.EsOrq2() {
			return runMapa(args[1:], stdin, crudo, stderr)
		}
		fmt.Fprint(stderr, uso())
		return 1
	case "codigo":
		if identidad.EsOrq2() {
			return runCodigo(args[1:], crudo, stderr)
		}
		fmt.Fprint(stderr, uso())
		return 1
	case "demo":
		if identidad.EsOrq2() {
			return runDemo(args[1:], crudo, stderr)
		}
		fmt.Fprint(stderr, uso())
		return 1
	case "revisar-instalacion":
		if identidad.EsOrq2() {
			return runInstalacion(args[1:], crudo, stderr)
		}
		fmt.Fprint(stderr, uso())
		return 1
	case "brain":
		if identidad.EsOrq2() {
			return runBrain(args[1:], stdin, crudo, stderr)
		}
		fmt.Fprint(stderr, uso())
		return 1
	case "hook":
		if identidad.EsOrq2() {
			return runHook(args[1:], stdin, crudo, stderr)
		}
		fmt.Fprint(stderr, uso())
		return 1
	case "mision", "retomar":
		if identidad.EsOrq2() {
			if args[0] == "retomar" {
				return runRetomar(args[1:], stdin, crudo)
			}
			return runMision(args[1:], crudo)
		}
		fmt.Fprint(stderr, uso())
		return 1
	case "workflow":
		if identidad.EsOrq2() {
			return runWorkflow(args[1:], stdin, crudo, stderr)
		}
		fmt.Fprint(stderr, uso())
		return 1
	case "historia":
		return runHistoria(args[1:], stdout, stderr)
	case "pausar", "reanudar":
		return runPausa(args[0] == "pausar", args[1:], stdout, stderr)
	case "halt":
		return runHalt(args[1:], stdout, stderr)
	case "config":
		return runConfig(args[1:], stdout, stderr)
	case "init":
		return runInit(args[1:], stdout, stderr)
	case "skills":
		if identidad.EsOrq2() && esHabilidades(args[1:]) {
			return runHabilidades(args[1:], stdin, crudo, stderr)
		}
		return runSkills(args[1:], stdout, stderr)
	case "check":
		if identidad.EsOrq2() && slices.ContainsFunc(args[1:], func(s string) bool { return strings.HasPrefix(s, "--business") }) {
			return runBusiness(args[1:], crudo, stderr)
		}
		if len(args) == 2 && args[1] == "--caja" {
			return runCheckCaja(stdout, stderr)
		}
		return runCheck(stdout, stderr)
	case "fase":
		return runFase(stdout, stderr)
	case "contexto":
		if identidad.EsOrq2() && len(args) > 1 {
			return runContextoRoute(args[1:], stdout, stderr)
		}
		return runContexto(stdout, stderr)
	case "doc":
		return runDoc(stdout, stderr)
	case "doctor":
		if identidad.EsOrq2() && len(args) == 2 && args[1] == "--ram" {
			return runDoctorRAM(stdout)
		}
		return runDoctor(stdout, stderr)
	case "up":
		return runUp(args[1:], stdout, stderr)
	case "msg":
		return runMsg(args[1:], stdin, stdout, stderr)
	case "mem":
		return runMem(args[1:], stdin, stdout, stderr)
	case "relevo":
		return runRelevo(args[1:], stdout, stderr)
	case "slice":
		return runSlice(args[1:], stdout, stderr)
	case "sesion":
		return runSesion(args[1:], stdout, stderr)
	case "plan":
		return runPlan(args[1:], stdout, stderr)
	case "aprender":
		return runAprender(args[1:], stdout, stderr)
	case "alinear":
		return runAlinear(args[1:], stdout, stderr)
	case "metricas":
		return runMetricas(args[1:], stdout, stderr)
	case "sandbox":
		return runSandbox(args[1:], stdin, stdout, stderr)
	case "skill", "--skill":
		return runSkill(args[1:], stdout, stderr)
	case "ticket":
		return runTicket(args[1:], stdout, stderr)
	case "vida":
		return runVida(args[1:], stdout, stderr)
	case "modelos":
		return runModelos(args[1:], stdout, stderr)
	case "panel":
		if identidad.EsOrq2() { // orq 1.0.0 has no panel: same usage error as any unknown command
			return runPanel(args[1:], stdout, crudo, stderr)
		}
		fmt.Fprint(stderr, uso())
		return 1
	case "version":
		fmt.Fprintln(stdout, versionLine(debug.ReadBuildInfo()))
		return 0
	case "pendientes", "despachar":
		// orq2 only: under orq they stay unknown commands, exactly as in 1.0.0.
		if !identidad.EsOrq2() {
			fmt.Fprint(stderr, uso())
			return 1
		}
		if args[0] == "pendientes" {
			return runPendientes(args[1:], stdout, stderr)
		}
		return runDespachar(args[1:], stdout, stderr)
	case "builder":
		// orq2 only: under orq it stays an unknown command, exactly as in 1.0.0.
		if identidad.EsOrq2() {
			return runBuilder(args[1:], stdin, stdout, stderr)
		}
		fmt.Fprint(stderr, uso())
		return 1
	case "update":
		// orq2 only: under orq, `update` stays an unknown command, exactly as in 1.0.0.
		if identidad.EsOrq2() {
			return runUpdate(args[1:], stdin, stdout, stderr)
		}
		fmt.Fprint(stderr, uso())
		return 1
	default:
		return deliverCommands{}.Run(args, stdout, stderr)
	}
}

func realEnv() gate.Env {
	return gate.Env{
		DiskFreeGB: sysinfo.FreeGB,
		Now:        time.Now,
		StateDir:   state.Dir(),
		IsWorktree: gate.IsWorker,
		Bundle:     bundleAbierto,
		LimitsPath: limits.DefaultPath(),
		MainRoot:   checkoutPrincipal,
		RepoPropio: gate.RepoPropio,
	}
}

// checkoutPrincipal is the main checkout whose .orq a worker must not touch. A clone has its
// own .git, so the main checkout comes from the clone marker.
func checkoutPrincipal(cwd string) string {
	if m, ok := slice.LeerMarca(cwd); ok && m.Root != "" {
		return m.Root
	}
	return gate.CheckoutPrincipal(cwd)
}

// bundleAbierto lee el paquete del examen del slice abierto del repo de cwd.
func bundleAbierto(cwd string) []string {
	if m, ok := slice.LeerMarca(cwd); ok { // a clone has no .orq: its marker carries the bundle
		return m.Bundle
	}
	out, err := exec.Command("git", "-C", cwd, "rev-parse", "--path-format=absolute", "--git-common-dir").Output()
	if err != nil {
		return nil
	}
	root := filepath.Dir(strings.TrimSpace(string(out)))
	ab, _ := slice.Repo{Root: root, OrqDir: filepath.Join(root, ".orq")}.Abiertos()
	var bundle []string
	for _, e := range ab {
		if cwd == e.Worktree || strings.HasPrefix(cwd, e.Worktree+"/") || len(ab) == 1 {
			bundle = append(bundle, e.Bundle...)
		}
	}
	return bundle
}

func runGate(stdin io.Reader, stderr io.Writer) int {
	var p gate.Payload
	if err := json.NewDecoder(stdin).Decode(&p); err != nil {
		fmt.Fprintf(stderr, "orq: payload ilegible (%v); por seguridad se bloquea.\n", err)
		return 2
	}
	l, err := limits.Load(limits.DefaultPath())
	if err != nil {
		// Sin límites válidos solo se bloquean lanzamientos; el resto de herramientas sigue.
		if p.ToolName == "Agent" || p.ToolName == "Task" || p.ToolName == "Bash" {
			plantilla := "templates/limits.json"
			if identidad.EsOrq2() {
				plantilla = "templates/limits-orq2.json"
			}
			fmt.Fprintf(stderr, "orq: %v. Crea el archivo (ver %s) para poder lanzar workers.\n", err, plantilla)
			return 2
		}
		// Aun sin límites, el examen y el paquete del slice siguen protegidos.
		if d := gate.Evaluate(p, limits.Limits{Protected: []string{"tests/aceptacion/"}}, realEnv()); !d.Allow {
			fmt.Fprintln(stderr, d.Reason)
			return 2
		}
		return 0
	}
	env := realEnv()
	medir := app.MedirReal()
	env.Workers = func() (int, error) {
		ws, err := medir.Vivos(l)
		return len(ws), err
	}
	// La máquina también decide: sin RAM o CPU para un agente más, el lanzamiento se niega y dice por qué.
	env.Capacidad = func(cwd string, vivos int) (string, error) {
		return app.CapacidadPara(gate.CheckoutPrincipal(cwd), l, vivos, medir)
	}
	// orq2: an allowed launch with little RAM left carries one warning line; it never refuses.
	if identidad.EsOrq2() {
		env.AvisoRAM = func() string {
			m, err := medir.Maquina()
			if err != nil {
				return ""
			}
			return app.AvisoRAM(l, m)
		}
	}
	d := gate.Evaluate(p, l, env)
	if d.Allow {
		if d.Aviso != "" {
			fmt.Fprintln(stderr, d.Aviso)
		}
		return 0
	}
	fmt.Fprintln(stderr, d.Reason)
	return 2
}

func runWatch(stdout, stderr io.Writer) int {
	l, err := limits.Load(limits.DefaultPath())
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 1
	}
	r, err := watch.Run(l, state.Dir(), time.Now())
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 1
	}
	fmt.Fprintf(stdout, "scratch %.1f GB (cuota %.0f GB)\n", r.Snapshot.ScratchGB, *l.Scratch.QuotaGB)
	for p, gb := range r.Snapshot.PerPathGB {
		fmt.Fprintf(stdout, "  %-50s %.1f GB\n", p, gb)
	}
	for p, gb := range r.Snapshot.DiskFreeGB {
		fmt.Fprintf(stdout, "libre %-6s %.0f GB (mínimo %.0f, crítico %.0f)\n", p, gb, l.MinFreeGB[p], *l.Scratch.CriticalFreeGB)
	}
	if m, err := sysinfo.LeerMaquina(); err == nil {
		if a := app.AvisoRAM(l, m); a != "" {
			fmt.Fprintln(stdout, a)
		}
	}
	if r.Halt != "" {
		fmt.Fprintf(stdout, "HALT escrito: %s\n", r.Halt)
		return 3
	}
	return 0
}

func runStatus(stdout, stderr io.Writer) int {
	l, err := limits.Load(limits.DefaultPath())
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 1
	}
	p, errP := abrirProyecto()
	if errP == nil {
		alertasArriba(p, stdout)
		if motivo, ok := p.Slices().PausaGlobal(); ok {
			fmt.Fprintf(stdout, "PAUSA: %s · no se lanzan workers · orq reanudar\n", motivo)
		}
	}
	fmt.Fprintf(stdout, "límites: %s\n", limits.DefaultPath())
	tope := "sin tope (deciden RAM, CPU y carga)"
	if l.MaxWorkers != nil {
		tope = strconv.Itoa(*l.MaxWorkers)
	}
	fmt.Fprintf(stdout, "  max_workers=%s  quota_scratch=%.0f GB  protegidos=%s\n", tope, *l.Scratch.QuotaGB, strings.Join(l.Protected, ", "))
	for p, min := range l.MinFreeGB {
		free, _ := sysinfo.FreeGB(p)
		fmt.Fprintf(stdout, "  disco %-6s libre %.0f GB (mínimo %.0f)\n", p, free, min)
	}
	if snap, err := state.LoadSnapshot(state.Dir()); err == nil {
		fmt.Fprintf(stdout, "medición: hace %.1f h, scratch %.1f GB\n", time.Since(snap.TS).Hours(), snap.ScratchGB)
	} else {
		fmt.Fprintln(stdout, "medición: ninguna (ejecuta `orq watch`)")
	}
	if reason, ok := state.ReadHalt(state.Dir()); ok {
		fmt.Fprintf(stdout, "HALT: %s\n", reason)
	} else {
		fmt.Fprintln(stdout, "HALT: no")
	}
	if errP == nil {
		slicesPorHistoria(p, stdout)
		tarjetasPorAprobar(p, time.Now(), stdout)
		if identidad.EsOrq2() {
			faltaLanzar(p, "", stdout, true)
		}
		esperanOwner(p, time.Now(), stdout)
	}
	// Máquina y capacidad: cuántos agentes caben ahora y qué número lo decide.
	root, _ := orqdir.Root()
	cfg, err := config.Cargar(root)
	if err != nil {
		fmt.Fprintf(stdout, "configuración: %v\n", err)
		return 1
	}
	c, ws, err := app.Capacidad(cfg, l, app.MedirReal())
	if err != nil {
		fmt.Fprintf(stdout, "máquina: sin medición (%v); sin dato no se lanza\n", err)
		return 0
	}
	m := c.Maquina
	fmt.Fprintf(stdout, "máquina: RAM %.1f GB disponibles de %.1f · CPU %d núcleos, carga %.1f\n", m.MemDisponibleGB, m.MemTotalGB, m.CPUs, m.Carga1)
	if a := app.AvisoRAM(l, m); a != "" {
		fmt.Fprintln(stdout, a)
	}
	fmt.Fprintf(stdout, "  presupuesto por agente: %.1f GB y %.1f núcleos · reserva: %.1f GB y %.1f núcleos · carga máxima %.1f por núcleo\n",
		cfg.Recursos.RAMPorAgenteGB, cfg.Recursos.CPUPorAgente, cfg.Recursos.ReservaRAMGB, cfg.Recursos.ReservaCPUs, cfg.Recursos.CargaMax)
	fmt.Fprintf(stdout, "capacidad: %s\n", c.Resumen())
	fmt.Fprintf(stdout, "workers (agentes en worktrees): %d de %d\n", len(ws), c.Tope)
	for _, w := range ws {
		fmt.Fprintf(stdout, "  %-7d %-7s %s\n", w.PID, w.Comm, w.Cwd)
	}
	if !c.Cabe() {
		fmt.Fprintf(stdout, "  %s\n", c.Motivo())
	}
	return 0
}

// esperanOwner lista los slices verificados sin decisión, con su edad desde el recibo.
func esperanOwner(p proyecto, now time.Time, stdout io.Writer) {
	es, err := p.Slices().Esperando()
	if err != nil {
		fmt.Fprintf(stdout, "esperan al Owner: no se pudo leer (%v)\n", err)
		return
	}
	if len(es) == 0 {
		fmt.Fprintln(stdout, "esperan al Owner: ninguno")
		return
	}
	fmt.Fprintln(stdout, "esperan al Owner (verificados, el más antiguo primero):")
	for _, e := range es {
		fmt.Fprintf(stdout, "  %s «%s» hace %s · orq slice decidir %s\n", e.Attempt(), e.Titulo, edad(now.Sub(e.Recibo.TS)), e.NN)
	}
}

func runHalt(args []string, stdout, stderr io.Writer) int {
	dir := state.Dir()
	switch {
	case len(args) == 0:
		if reason, ok := state.ReadHalt(dir); ok {
			fmt.Fprintf(stdout, "HALT: %s\n", reason)
			return 3
		}
		fmt.Fprintln(stdout, "HALT: no")
		return 0
	case args[0] == "--clear":
		reason, ok := state.ReadHalt(dir)
		if err := state.ClearHalt(dir); err != nil {
			fmt.Fprintln(stderr, err)
			return 1
		}
		if ok {
			fmt.Fprintf(stdout, "HALT quitado (era: %s)\n", reason)
		}
		return 0
	case args[0] == "--set" && len(args) > 1:
		if err := state.WriteHalt(dir, strings.Join(args[1:], " "), time.Now()); err != nil {
			fmt.Fprintln(stderr, err)
			return 1
		}
		return 0
	}
	fmt.Fprint(stderr, uso())
	return 1
}

// comoWorker says why this process is a worker under orq2: its role or its cwd inside a worker
// clone. Inside a clone the project root comes from the clone marker, so only the commands in
// permitidoAWorker may run there; "" means it is not a worker.
func comoWorker() string {
	if r := os.Getenv("ORQ_ROL"); strings.HasPrefix(r, "worker") {
		return "as a worker (ORQ_ROL=" + r + ")"
	}
	if wd, err := os.Getwd(); err != nil || orqdir.EnClon(wd) {
		return "from a worker clone"
	}
	return ""
}

// permitidoAWorker lists what a worker may run: messages, its checks and hooks, and reads.
// Everything else changes project state (memory, plan, sessions, HALT, slices) and is refused.
func permitidoAWorker(args []string) bool {
	sub := ""
	if len(args) > 1 {
		sub = args[1]
	}
	en := func(xs ...string) bool { return slices.Contains(xs, sub) }
	switch args[0] {
	case "gate", "watch", "status", "check", "fase", "contexto", "doctor", "version", "metricas", "sandbox", "alinear", "pendientes",
		"modelos", "codigo":
		return true
	case "ticket":
		// ticket check only reads; ticket canvas only on stdout, where the gate sees a redirect's target.
		// With -o it would write a path the gate does not see as a write (the exam, settings, state).
		return sub != "canvas" || !slices.Contains(args[2:], "-o")
	case "skill", "--skill":
		// Only a role's guide (skill <rol>): eval, notas and comparar spend money or touch shared notes.
		return len(args) == 2 && !strings.HasPrefix(sub, "-") && !slices.Contains([]string{"eval", "notas", "comparar"}, sub)
	case "msg":
		return en("", "send", "leer", "reconciliar")
	case "mem", "sesion", "config":
		return en("", "ver")
	case "equipo":
		return sub == "ver"
	case "vida":
		// registrar, cerrar, arranque and vigilar write the liveness state; a worker only reads it.
		return en("", "ver")
	case "plan":
		return en("ver", "revisar")
	case "aprender":
		return en("", "ver") // confirmar/refutar would move project lessons over the injection threshold
	case "halt":
		return sub == ""
	case "encargo", "mision":
		return en("ver", "esperar", "cola")
	case "retomar":
		return en("", "--guardar") // solo su propio relevo, ver runRetomar
	case "brain":
		return en("ver", "buscar", "impacto")
	case "slice":
		return slices.Contains([]string{"", "estado", "recibo", "contrato"}, subcomando(args[1:]))
	case "skills":
		return en("", "ver", "lista", "comprobar")
	}
	return false
}

// cabezaCmd is the command and subcommand for the refusal message.
func cabezaCmd(args []string) []string {
	if len(args) > 1 && !strings.HasPrefix(args[1], "-") || len(args) > 1 && args[0] == "halt" {
		return args[:2]
	}
	return args[:1]
}
