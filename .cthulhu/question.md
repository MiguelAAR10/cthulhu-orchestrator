Kind: contract

# Ticket 06

## Vigencia de una pregunta

[tickets/06-headless-runs.md:26](../tickets/06-headless-runs.md#L26)

> - FR13: Pregunta que bloquea: si el builder escribe `.cthulhu/question.md` durante la corrida, con una línea `Kind: technical|contract` y una cita textual de la línea ambigua del ticket, y sale con el código 75, la corrida termina con resultado `question`, la ruta del archivo y su tipo, y Mission Control puede mostrarla (ticket 03). Sin esa cita, o con un archivo anterior a la corrida, no es una pregunta: es un fallo. Se comprueba con E16.

[tickets/06-headless-runs.md:159–166](../tickets/06-headless-runs.md#L159-L166)

```sh
# E16 · pregunta que bloquea: cita la línea del ticket y sale con 75; sin cita no es una pregunta   esperado: 75 question contract 1  /  75 fallo
q() { mkdir -p "$F/wt-b/.cthulhu"; printf 'Kind: %s\n\n> %s\n\n¿80 o 100 columnas por defecto?\n' "$1" "$2" > "$F/wt-b/.cthulhu/question.md"; }
q contract "$(grep -m1 '^- FR2:' tickets/01-mission-control-tui.md)"; K=10 r q b sh -c 'exit 75'; cat "$F/q.rc"; last fin '[.resultado,.datos.kind] | join(" ")'; last fin .datos.question | grep -c "^$F/wt-b/.cthulhu/question.md$"
q contract 'una línea que el ticket no tiene'; K=11 r q b sh -c 'exit 75'; cat "$F/q.rc"; last fin .resultado
# E17 · una pregunta técnica la responde el Planner y queda registrada; una de contrato solo el Owner   esperado: 0 planner  /  1 1
q technical "$(grep -m1 '^- FR2:' tickets/01-mission-control-tui.md)"; K=12 r q b sh -c 'exit 75'; OP=$(last inicio .op); echo 'usa --width' > "$F/ans.md"
orq2 run answer "$OP" --by planner --file "$F/ans.md" >/dev/null 2>&1; echo $?; j "select(.paso==\"respuesta\" and .op==\"$OP\") | .actor"
q contract "$(grep -m1 '^- FR2:' tickets/01-mission-control-tui.md)"; K=13 r q b sh -c 'exit 75'; orq2 run answer "$(last inicio .op)" --by planner --file "$F/ans.md" > "$F/ans.out" 2>&1; echo $?; n '^refused not-delegated' "$F/ans.out"
```

En E16 y E17, `q` escribe el archivo antes de llamar a `r`. La orden del builder solo ejecuta `exit 75`. Con la regla de FR13, las tres preguntas con cita válida se registrarían como `fallo` y E17 no llegaría a verificar quién puede responder.

¿Debe mantenerse FR13 y corregirse E16 y E17 para que la orden del builder escriba la pregunta dentro de la corrida, o se debe modificar FR13 para aceptar un archivo anterior?

## Carpetas escribibles con `--box`

[tickets/06-headless-runs.md:28](../tickets/06-headless-runs.md#L28)

> - FR15: Con `--box`, la orden corre en la caja de builder que ya existe, con el worktree como única carpeta escribible. Se comprueba con E19.

[tickets/06-headless-runs.md:51](../tickets/06-headless-runs.md#L51) exige reutilizar `sandbox.Builder` y `sandbox.Command`. El perfil de `agy` se monta fuera del worktree como parte de la caja existente.

[harness/internal/sandbox/builder.go:65–71](../harness/internal/sandbox/builder.go#L65-L71)

```go
	s := Spec{RW: []string{clon}, RO: ro, Cwd: clon, Net: true, HomeRO: true}
	for _, d := range agentes[agente] {
		p := filepath.Join(PerfilAgy(home), d.Rel)
		if fi, err := os.Stat(p); err != nil || !fi.IsDir() {
			return Spec{}, fmt.Errorf("sandbox: builder: no builder profile for %s (%s is missing); make it with `orq2 builder perfil %s`. The Owner's own state is never mounted", agente, p, agente)
		}
		s.EnHome = append(s.EnHome, Vinculo{p, filepath.Join(home, d.Destino)})
```

[harness/internal/sandbox/sandbox.go:41–43](../harness/internal/sandbox/sandbox.go#L41-L43)

```go
	// EnHome mounts Origen read-write at Destino, a path under $HOME (the box's tmpfs): an agent's own
	// profile where the agent expects its state (agy: ~/.gemini/...), never the Owner's.
	EnHome []Vinculo
```

¿El perfil persistente de `agy` está permitido como excepción a FR15, o se debe ajustar la caja para que solo pueda escribir en el worktree?

## Alcance del guardia de arquitectura

[tickets/06-headless-runs.md:43](../tickets/06-headless-runs.md#L43)

> - Dependencies and flow control: no other ticket has to be merged first, so this ticket can be built beside ticket 02; ticket 03 reads the records it writes. It edits the CLI registry, `harness/internal/arch_test.go`, `skills/cthulhu/ceremonies.md` and `CTHULHU.md`, which tickets 02, 04, 05 and 07 also edit. Flow control is provisional: at most 3 builders and 2 reviewers at once, and at most 2 deliveries waiting for review or integration. Conflicting edits to shared files (the CLI registry, `harness/internal/arch_test.go`, `skills/cthulhu/*`, `CTHULHU.md`) are serialized, not parallel. FR3 enforces the first two numbers for runs started through `orq2 run`; the limit of 2 waiting deliveries is the Orchestrator's rule, not code (see Out of scope).

[tickets/06-headless-runs.md:57](../tickets/06-headless-runs.md#L57)

> - Builder zone: `harness/internal/cli/run*.go`, `harness/internal/app/run*.go`, `harness/internal/vida/**`, `harness/internal/sysinfo/**`, one line each in `harness/internal/cli/cli.go`, `harness/internal/cli/comandos.go` and `harness/internal/cli/alias.go`, and the doc diff: `skills/cthulhu/ceremonies.md` step 8 (`:64`, builders, reviewers and examiners are started through `orq2 run`; the question protocol goes in the builder brief), `criteria/herdr-sessions.md:19` and `CTHULHU.md`. Nothing in `harness/internal/slice/**`, `harness/internal/gate/**`, `harness/internal/recursos/**`, `harness/internal/sandbox/**` or `harness/internal/panel/**`.

La línea 43 pide editar `harness/internal/arch_test.go`, y la lista de archivos permitidos de la línea 57 omite ese archivo. [.cthulhu/brief.md:22](brief.md#L22) limita los cambios a esa lista.

¿Se puede editar `harness/internal/arch_test.go` para verificar NFR8, o debe quedar fuera del cambio?
