# Ticket 02 · `orq2 deliver`: the host steps of a delivery behind guards that refuse

## Type and value
Class: idea
Type: feature
Language: es
Value: Miguel deja de depender de que un agente recuerde los pasos de entrega y de que alguien haya mirado CI: un solo comando, `orq2 deliver`, publica la rama del builder, abre o actualiza el PR con el recibo y solo integra cuando el commit exacto tiene la comprobación `ci` en verde, visto bueno del revisor sobre ese commit y esa base, examen con código de salida 0 y la base actual dentro. Lo que el builder puede tocar lo dice el ticket aprobado tal como está en la base, no la rama que se entrega. Cada condición que falta se niega con su nombre, así que el comando es la lista de comprobación. Pasan de instrucción a código INV-05 e INV-07 para el SHA de la punta, e INV-06 solo junto con la frescura de la base (FR9) y la protección de la rama en GitHub (FR10); INV-01 queda cubierta en su parte de rutas (`docs/architecture/ARCHITECTURE.md:254`, `:258`, `:259`, `:260`). Repetir el comando tras un corte no crea un segundo PR ni pide un segundo merge.

## Functional requirements
- FR1: `orq2 deliver --repo OWNER/NAME --ticket T --branch B --base BASE --sha SHA --receipt FILE --brief FILE --evidence DIR [--from CLONE] [--zone RUTA]... [--merge] [--timeout DUR] [--poll DUR]` se ejecuta en el checkout principal del Orquestador. Sin los argumentos obligatorios termina con código 2 y su línea de uso; desde un worktree enlazado se niega con `refused worktree`. Se comprueba con A1 y con la prueba `TestDeliverRefusesLinkedWorktree`.
- FR2: La última línea de la salida es exactamente una de un conjunto cerrado: `published <SHA> · waiting: <guardias>` (código 0), `ready <SHA>` (0), `integrated <SHA>` o `integrated <SHA> · already integrated` (0), `unknown merge-state: <motivo>` (3) o `refused <guardia>: <motivo>` (1). La palabra `deployed` no aparece nunca: integrar no es publicar a usuarios. Se comprueba con A22.
- FR3: Antes de cualquier efecto externo (publicar la rama, escribir en GitHub, escribir evidencia) comprueba, en este orden: que `origin` es el repositorio `--repo` (`refused repo`); que el recibo nombra en su línea `**Commit:**` el mismo SHA de 40 caracteres que `--sha` y que la punta de la rama es ese SHA (`refused sha`); y que la cuenta activa de `gh` puede publicar en ese repositorio (`refused gh-account`). Con `--from CLONE`, antes trae la rama con `git fetch CLONE B:B` y nunca ejecuta git dentro del clon. Se comprueba con A2, A3, A4 y con la prueba `TestDeliverFetchesFromCloneOnly`.
- FR4: El recibo debe nombrar su comando de verificación y ese comando debe ser `make ci`, la entrada de CI (`refused verify-command`); debe nombrar la huella sha256 del brief del builder y esa huella debe ser la del archivo `--brief` (`refused brief-sha`); y debe decir el modo en que corrió el builder, `trusted-local` o `isolated` (`refused mode`). Se comprueba con A5 y con la prueba `TestDeliverRefusesReceiptWithoutMode`.
- FR5: La autoridad sale de la base, nunca de la rama candidata. El ticket se lee de `origin/BASE`, la referencia de confianza: ahí debe pasar lo mismo que `orq2 ticket check --ready` (`refused ticket-not-ready`, también si el ticket no está en `origin/BASE`), y las zonas autorizadas son las rutas de su línea `Builder zone:` (`refused zone-missing` si no nombra ninguna). Un archivo que la rama cambia, respecto de la base, fuera de esas zonas se niega con `refused scope: <archivo>`. Si cambia algo bajo `tickets/`, `.github/`, `Makefile`, `.agents/skills/verify-*` o `criteria/` se niega con `refused protected-path: <archivo>`, salvo que la zona del ticket nombre esa ruta; `tickets/` nunca se abre. Una `--zone` solo puede estrechar: debe quedar dentro de las zonas del ticket (`refused zone-widens: <ruta>` si no) y entonces solo vale lo que está dentro de ella; nunca añade una ruta. Se comprueba con A6, A11 y con las pruebas `TestDeliverZonesComeFromBaseTicket`, `TestDeliverZoneFlagOnlyNarrows` y `TestDeliverTicketZoneOpensProtectedPath`.
- FR6: Publica la rama en `origin` sin forzar, en ese SHA exacto, y trata el PR según su estado para esa rama y esa base: ninguno, lo crea; exactamente uno abierto, actualiza su cuerpo; cualquier otro caso (cerrado, integrado sin que la base contenga el SHA, o más de uno) se niega con `refused pr-state` y no crea otro. El cuerpo del PR es el recibo, que también se copia a `DIR/receipt-<8 primeros caracteres del SHA>.md`. Repetir el comando no duplica nada. Se comprueba con A7, A8 y A19.
- FR7: Las condiciones de integración se evalúan siempre, en orden fijo. Sin `--merge`, si todas se cumplen dice `ready`; si falta alguna, dice `published` y las nombra. Con `--merge`, la primera que falta se niega y no se pide ningún merge. Se comprueba con A7 y A15.
- FR8: El veredicto del examen sale del registro que escribió la corrida, `DIR/exam-<8 primeros caracteres del SHA>.json`, nunca de un texto: sin registro, `refused exam-missing`; con `sha` distinto, `refused exam-other-sha`; con `exit_code` distinto de 0, `refused exam-failed`; y si su `exam_sha256` no es la huella guardada en la base en `docs/deliveries/<NN>/exam.sha256`, `refused exam-hash`. La ausencia de una línea `FAIL` nunca cuenta como aprobado. Un `fix` no tiene examen. Se comprueba con A9 y A10.
- FR9: La base no pudo moverse después del examen: se niega con `refused base-moved` si el commit no contiene la punta actual de `origin/BASE`. Así el árbol que se integra es el que se examinó. Se comprueba con A18.
- FR10: La rama base debe estar protegida en GitHub: comprobaciones obligatorias sobre la rama al día con la base, también para administradores, y sin empujes forzados. Si no lo está, si su lista de comprobaciones obligatorias está vacía o no incluye `ci`, o si no se puede leer, se niega con `refused branch-unprotected`. Se comprueba con A12.
- FR11: CI y la revisión se comprueban sobre ese SHA. La punta del PR en GitHub debe ser el SHA (`refused ci-other-sha`). Las comprobaciones exigidas tienen nombre: el contexto `ci`, que es el job `ci` de `.github/workflows/ci.yml`, más cada contexto que la protección de la rama exige. Cada una debe constar para ese SHA y estar en éxito; si una falta, está pendiente o falló, se niega con `refused ci-not-green: <contexto>`. Cualquier otra comprobación en verde no basta, y una lista exigida vacía es una negativa (FR10). El PR debe estar listo para integrar (`refused not-mergeable`). Debe existir `DIR/review-<8 primeros caracteres del SHA>.md` con las líneas `Commit: <SHA>`, `Base: <SHA de la punta de origin/BASE>`, `Ticket revision: <revisión del ticket en origin/BASE>` y `Verdict: accept` (`refused review-missing`, `refused review-other-sha`, `refused review-other-base`, `refused review-other-revision`, `refused review-not-accept`): la revisión queda atada al contrato, a la base y al candidato que se integran. Se comprueba con A13 y A14.
- FR12: El merge se pide una sola vez, atado al SHA: `gh pr merge <número> --repo <repo> --merge --match-head-commit <SHA>`, nunca con `--admin` ni `--auto`. Solo dice `integrated <SHA>` después de traer la base y comprobar que contiene el commit, y entonces escribe `DIR/integrated-<8 primeros caracteres del SHA>.txt` con una sola línea, `integrated <SHA> base <SHA de la base> ticket <revisión> review <sha256 del archivo de revisión> pr <número>`, que deja juntos el contrato, la revisión, la base y el candidato. Se comprueba con A16.
- FR13: Un resultado incierto se resuelve leyendo el estado remoto, nunca repitiendo el merge. Si `gh` no responde o la base aún no contiene el commit, lee hasta 3 veces el estado del PR y la base; si sigue sin saberse, termina con código 3 y `unknown merge-state`, nunca con `refused` ni con `integrated`. Al repetir el comando, primero reconcilia: si la base ya contiene el commit dice `integrated <SHA> · already integrated` y no publica, no abre PR ni pide otro merge. Para distinguir un merge ya pedido de una entrega solo preparada, antes de pedir el merge anota en el diario existente, `.orq/diario.jsonl`, el hecho `delivery.merge_requested` con el ticket, su revisión, el número del PR, el SHA de la punta y el SHA de la base. Al repetir con `--merge`: si ese hecho existe para el mismo SHA, el PR sigue abierto y la base no contiene el commit, termina con código 3 y `unknown merge-state` con el PR y el SHA, y nunca pide un segundo merge; si no existe, es la primera petición. Cada resultado `refused` y cada `unknown merge-state` queda también anotado en el diario (`delivery.refused`, `delivery.unknown`). Se comprueba con A17, A20, A21 y A25.
- FR14: Dos ejecuciones simultáneas sobre el mismo repositorio no se pisan: la segunda espera el candado y luego lee el estado; hay un solo merge. Se comprueba con la prueba `TestDeliverConcurrentRunsMergeOnce`.
- FR15: `orq2 builder run` acepta `--record DIR --exam RUTA --base SHA` y entonces escribe `DIR/exam-<8 primeros caracteres del SHA>.json` con `sha`, `base`, `exit_code`, `exam_sha256`, `box`, `command` y `orq2_version`; el SHA y la huella se leen antes de arrancar la orden. Se comprueba con A24.
- FR16: `deliver` aparece en la lista de `orq2` sin argumentos y solo existe en `orq2`, como `builder`. La revisión lo comprueba contra `harness/internal/cli/comandos.go:25`.

## Non-functional requirements
- NFR1 (idempotence): after N ≥ 2 runs with the same inputs there is exactly 1 PR, 1 merge request, 1 receipt file and 1 integrated record (A8, A17, A21, A25).
- NFR2 (order of effects): 0 external writes (push, `gh pr create|edit|merge`, evidence file) happen before the guards of FR3, FR4 and FR5 pass (A2 to A6). Read-only `gh` calls are not effects.
- NFR3 (timeouts): every `git` and `gh` call runs under a deadline, default 60 s (`--timeout`), no outbound call without one (`criteria/backend.md` BE2).
- NFR4 (no retries): 0 automatic retries of `gh pr create` or `gh pr merge` inside one run; after a timeout the command makes at most 3 read-only polls, `--poll` apart (default 10 s), and then reports `unknown merge-state` (`criteria/backend.md` BE3, BE4).
- NFR5 (reuse): 1 implementation of the ancestry check, `gitx.EsAncestro`, called by both `slice.Repo.esAncestro` and `deliver`; 0 changes to `slice.Repo.Cerrar`; the 4 frozen tests of A23 stay green.
- NFR6 (layers): `harness/internal/cli/deliver*.go` imports neither `gitx` nor `os/exec`, and `TestLosImportsSoloBajan` enforces both (`harness/internal/arch_test.go:59`).
- NFR7 (permissions): the command reads or prints 0 tokens; it uses 0 force pushes, 0 pushes to BASE, 0 `--admin` and 0 `--auto`.
- NFR8 (dependencies): 0 new modules in `harness/go.mod`.
- NFR9 (trusted ref): 0 reads of the ticket, its approval, its builder zone or the exam hash from the candidate branch or the working tree; all four come from `origin/BASE` (A6, A10, A11). 0 paths are added by `--zone`.

## Implementation criteria
- Bar for this ticket, from the mentor: «No aprobar deliver si únicamente automatiza una secuencia de comandos sin controlar las condiciones de fallo». Every step that can fail has a named refusal or the `unknown` outcome, and each one has a check.
- Dependencies and flow control: no other ticket has to be merged first; the fixture uses the approved text of ticket 01. This ticket edits the CLI registry, `harness/internal/arch_test.go`, `skills/cthulhu/ceremonies.md` and `CTHULHU.md`, which tickets 04, 05, 06 and 07 also edit. Flow control is provisional: at most 3 builders and 2 reviewers at once, and at most 2 deliveries waiting for review or integration. Conflicting edits to shared files (the CLI registry, `harness/internal/arch_test.go`, `skills/cthulhu/*`, `CTHULHU.md`) are serialized, not parallel.
- Authority comes from the trusted ref. `deliver` runs `git fetch origin BASE` under the deadline before the first guard (a failed fetch is `refused base-unreadable`) and reads the ticket with `git show origin/BASE:<ticket path>`. The approval is `ticket.Check` with the configured owner on that text (`harness/internal/ticket/ticket.go:295`, `Listo` at `:43`, `config.Owner` as in `harness/internal/cli/ticket.go:71`), never on the candidate branch or the working tree. The builder zone is read from the same text: in the bullet that starts with `Builder zone:`, up to the first sentence that starts with `Nothing`, every backticked token with no space that, once a trailing `:line` reference is removed, contains `/` or `.` or is `Makefile`, is one zone; `**` and `*` are globs and a folder covers what is under it. A candidate cannot widen its own scope: editing the ticket is itself `refused protected-path`. The granularity is the path: «one line in `cli.go`» authorizes the file, and the reviewer checks the finer grain.
- `--zone` narrows and never widens: each value must be equal to or under one ticket zone, else `refused zone-widens`; the changed files must then be inside both. It exists so a stacked PR can be held to its own part of the ticket.
- Required checks are named, not counted. The required set is `ci` (the job `ci` of `.github/workflows/ci.yml:6`, which reports the context `ci`) plus `required_status_checks.contexts` of the protection read by FR10. For each name, `statusCheckRollup` of the PR head must hold an entry with that name, `status` `COMPLETED` and `conclusion` `SUCCESS`. A rollup with only other green checks is `refused ci-not-green: ci`.
- **TOCTOU.** A local check followed by a remote merge leaves a window: between the last read of `origin/BASE` and GitHub executing the merge, someone can push to BASE or to the PR head, and the local lock of FR14 cannot stop a remote writer. Three things close it, and only together: `--match-head-commit` makes GitHub refuse if the head moved; the branch protection of FR10 with `strict` required checks makes GitHub refuse if BASE moved, because the head is then no longer up to date; and FR12 reads the result from BASE after the merge instead of trusting the reply. The local guards of FR9 and FR11 are the early, named refusal; the server-side settings are the guarantee. Without FR10 the window stays open, which is why `deliver` refuses an unprotected base.
- Branch protection for `harness-v2`, the exact settings FR10 reads. The Owner authorizes and applies them apart from this ticket, with an account that administers the repository (`gh api -X PUT repos/MiguelAAR10/cthulhu-orchestrator/branches/harness-v2/protection --input protection.json`); the build does not apply them. The required context is the job `ci` of `.github/workflows/ci.yml:6`.

```json
{
  "required_status_checks": { "strict": true, "contexts": ["ci"] },
  "enforce_admins": true,
  "required_pull_request_reviews": null,
  "restrictions": null,
  "allow_force_pushes": false,
  "allow_deletions": false
}
```

- `deliver` reads them with `gh api repos/R/branches/BASE/protection` and requires `required_status_checks.strict == true`, a context list that is not empty and includes `ci`, `enforce_admins.enabled == true` and `allow_force_pushes.enabled == false`. A read that fails is a refusal, never a pass.
- Reuse, corrected by the audit (`docs/audit/01-architecture-delivery.md` A07). The delivery guards are private methods on `slice.Repo` (`harness/internal/slice/slice.go:240`), not on `slice.Estado`. Only the ancestry check is shared: add `gitx.EsAncestro(ctx, root, a, b)` next to `gitx.Codigo` (`harness/internal/gitx/gitx.go:79`); `slice.Repo.esAncestro` (`harness/internal/slice/caja.go:55-64`) becomes a call to it. `Cerrar` is not restructured. The receipt comparison of `harness/internal/slice/cierre.go:115` is not extracted: there the receipt comes from a trusted ref, here from a file the builder wrote, so `deliver` has its own explicit rule, receipt SHA = `--sha` = branch tip = PR `headRefOid`. The idea reused from `integrar` and `publicar` (`harness/internal/slice/cierre.go:203`, `:553`) is that a moved base stops the integration.
- `gitx` has no tests today (`go test ./internal/gitx/` prints `[no test files]`). Add `TestEsAncestro` and `TestGitSinRespuestaEsDesconocido`: a `git` that does not answer within the deadline returns the error that says «resultado desconocido» (`harness/internal/gitx/gitx.go:26-27`), because FR13 depends on it.
- Layering: flags and exit codes in `harness/internal/cli/deliver*.go`; the sequence in `harness/internal/app/deliver*.go`; `gh` is run only by a new adapter `harness/internal/ghx` (layer 0 in `harness/internal/arch_test.go:23-24`), built like `gitx`: a deadline on every call and the same «resultado desconocido» error on timeout. No Go code calls `gh` today (searched `harness/` for `"gh"`: no match).
- The `gh` surface is fixed by this ticket and pinned by the acceptance fake: `gh api repos/R --jq .permissions.push`; `gh api repos/R/branches/BASE/protection`; `gh pr list --repo R --head B --base BASE --state all --json number,state,headRefOid`; `gh pr create --repo R --base BASE --head B --title <ticket title> --body-file FILE`; `gh pr edit N --repo R --body-file FILE`; `gh pr view N --repo R --json headRefOid,statusCheckRollup,mergeStateStatus`; `gh pr view N --repo R --json state,mergeCommit`; `gh pr merge N --repo R --merge --match-head-commit SHA`. `not-mergeable` means `mergeStateStatus` is not `CLEAN`. `--match-head-commit` is in the installed `gh` 2.88.1 (`gh help pr merge`) and was not run live.
- `--repo` matches `origin` when the URL, without a final `.git`, ends in `/OWNER/NAME` or `:OWNER/NAME`.
- Lock: one `flock` on `$(git rev-parse --git-common-dir)/orq-deliver.lock`, taken before the first guard and held until the final read of BASE, through `orqdir.Candado` (`harness/internal/orqdir/orqdir.go:125`). The slice lock is not reused: it lives in `.orq/` (`harness/internal/slice/nucleo.go:65`), which a V1 product may not have. A wait longer than twice `--timeout` ends in `refused locked`.
- Receipt lines read: `**Commit:**` (`templates/delivery/verification-receipt.md:21`), `**Builder brief:** sha256` (`:26`), and two new lines the doc diff adds to that template, `**Verify command:**` and `**Mode:**` (`docs/adr/0002-execution-modes.md:14` already requires the mode on every receipt). The review file gains four plain lines, `Commit: <SHA>`, `Base: <base SHA>`, `Ticket revision: <sha256>` and `Verdict: accept|reject`, added to `templates/delivery/review-rubric.md:53`: a review of another candidate, of another base or of another revision of the contract is refused by name.
- Exam hash anchored in git, not beside the exam (`docs/audit/03-mission-control-verification.md` V05): the Orchestrator writes `exam.sh` from the approved acceptance block, and its `exam.sha256` is committed as `docs/deliveries/<NN>/exam.sha256` with the inputs commit, before the builder branch is cut (`skills/cthulhu/ceremonies.md:62`). `deliver` reads it from `origin/BASE`, never from the branch. With a separate Examiner the hash lands later and the builder merges BASE once.
- The ticket revision that the review and the integrated record name is `ticket.Revision` of the text at `origin/BASE` (`harness/internal/ticket/ticket.go:218`), the same value `orq2 ticket check` prints.
- Idempotency key: the pair (branch, SHA). No new state file: the stores stay git, the PR, the evidence folder (`docs/architecture/ARCHITECTURE.md:232`) and the journal that already exists.
- Journal facts (`docs/adr/0003-gears-as-events.md`; closes its gap 2). `deliver` appends to `.orq/diario.jsonl` with `diario.Anotar` (`harness/internal/diario/diario.go:51`), unchanged: `Tipo` `entrega`, `Paso` `merge_requested`, `refused` or `unknown`, and in `Datos` `ticket`, `revision`, `pr`, `sha`, `base`, plus `guard` and `reason` on a refusal. The names `delivery.merge_requested`, `delivery.refused` and `delivery.unknown` are the ADR's logical names for those lines; no field is added. `merge_requested` is written and fsynced before `gh pr merge` is started, so a request can exist without its fact only if the journal write fails, and then no merge is requested (`refused journal`). The rerun rule of FR13 reads that fact under the lock of FR14: same `sha`, PR open, BASE without the candidate means the earlier request is still uncertain, so the answer is `unknown merge-state: pr <N> <SHA> …` and 0 calls to `gh pr merge`. A journal line is a local record, not an external write in the sense of NFR2, and it is not a retry (NFR4). A request that GitHub never received stays `unknown` on every rerun: the way out is a person merging or closing the PR, or a new commit, which is a new SHA and a first request.
- Red first: each named test is committed failing before its fix and the failing output is pasted in the builder's findings (`criteria/quality-testing.md` QT4). The fake `gh` stands in for a system outside the product and its received arguments are asserted (`criteria/quality-testing.md` decision 9).
- Hard cases, each mapped to a check: wrong repository (A2); receipt for another SHA (A3); branch moved after the receipt (FR3); `gh` account without push (A4); verify command that is not `make ci` (A5); wrong brief hash (A5); ticket or CI file edited by the builder (A6); rerun before merge (A8); exam text with only `PASS` lines and no record (A9); exam with exit code 1 (A10); exam script changed after hashing (A10); draft ticket (A11); unprotected base (A12); red CI, CI of another SHA, PR behind (A13); no review, review of another SHA (A14); rerun after merge (A17); base moved after the exam (A18); closed PR of an earlier attempt (A19); `gh` hangs without merging (A20); rerun after an uncertain result (A21); two concurrent runs (FR14); an empty check list (FR11); a fix ticket with no exam (FR8); a run from a builder worktree (FR1); a file outside the ticket's zone (A6); a `--zone` that tries to add a path (A6); a `--zone` that narrows (A6); a ticket approved on the candidate but not on `origin/BASE` (`TestDeliverZonesComeFromBaseTicket`); a green check that is not `ci` (A13); a protection that requires a second context the PR does not have (A13); a protection with an empty context list or without `ci` (A12); a review of another base or of another ticket revision (A14); a rerun with `--merge` while the earlier request is still uncertain, the PR open and BASE without the candidate (A25); a `--merge` on a delivery prepared earlier without `--merge`, which is a first request (A16).
- Builder zone: `harness/internal/cli/deliver*.go`, `harness/internal/app/deliver*.go`, `harness/internal/ghx/**`, `harness/internal/gitx/**`, the body of `esAncestro` in `harness/internal/slice/caja.go`, the `--record` option in `harness/internal/cli/builder.go`, one line each in `harness/internal/cli/cli.go`, `harness/internal/cli/comandos.go` and `harness/internal/cli/alias.go`, `harness/internal/arch_test.go`, and the doc diff: `CTHULHU.md` §7 freezes `orq slice` by name and names `internal/slice` as frozen (`CTHULHU.md:97-103` does not say so today, while `docs/architecture/ARCHITECTURE.md:85` cites it); the frozen test lines of `docs/architecture/ARCHITECTURE.md:256-260` move by −3 (`slice_test.go:233`, `:150`, `:526`, `:685`); `skills/cthulhu/ceremonies.md` steps 8 to 12 name `orq2 deliver`, the exam record, the committed exam hash, and at `:81` say that the verify skill is the repository's CI entry point when one exists; the two templates above. Nothing in `harness/internal/panel/**`, `harness/internal/cli/metricas.go` or `scripts/`.
- Exam: acceptance is one script with fixed expected values, so no separate Examiner. The Orchestrator copies the A0 to A25 block verbatim into `exam.sh`. A24 needs `bwrap` and `make ci`, so it runs outside the box on the same SHA and is reported apart.
- Mutation: `harness/tools/mutar` on the functions that decide each refusal, the zone parser and the narrowing rule, the required-check match, the PR-state table, the exam verdict and the reconciliation (`criteria/quality-testing.md` decision 4). The reviewer reads mutation and cases beyond the exam: on ticket 01 the exam scored 9 of 9 while three requirements were broken (`docs/audit/README.md:17`).

## Flow
1. The Owner reads this ticket back and answers «aprobado»; `orq2 ticket check --ready tickets/02-delivery-guards.md` exits 0 and the ticket lands on `harness-v2` as a `docs(02)` commit, together with `docs/deliveries/02/exam.sha256`.
2. The Owner applies the branch protection block with his administrator account, or says no; without it the first real `--merge` refuses, by design.
3. The Planner writes the module map (`ghx`, `gitx.EsAncestro`, the `app` sequence) in `docs/deliveries/02/delivery-spec.md`; the reviewer checks it for risks before the build.
4. The Orchestrator runs the acceptance script on the base and saves the failing output.
5. The builder works on `feat/02-delivery-guards` in its own worktree: red tests, the adapter, the command, the doc diff; it runs `make ci` and fills `.cthulhu/receipt.md`.
6. This delivery is still integrated by hand, as ticket 01 was: the command cannot deliver the commit that creates it. The Orchestrator pushes, opens the PR, runs the hashed exam on the head and merges on the exact SHA with CI green on that SHA.
7. A reviewer of another vendor fills the rubric on that SHA, with the Spec and Standards lists apart.
8. Close: `docs/deliveries/02/recap-slice.md` with its metric rows filled, the receipt, review and exam record copied under `docs/deliveries/02/` by Atena, and one lesson. From the next ticket on, the Orchestrator's loop is to rerun `orq2 deliver` until it prints a final state.

## C4
- Context: the Orchestrator runs `orq2 deliver` on the host after the builder's receipt; it talks to the local git checkout, to `origin` and to GitHub through `gh`.
- Container: the existing `orq2` binary (`harness/cmd/orq`); no new binary and no service.
- Component: `harness/internal/cli/deliver*.go` (flags, exit codes) over `harness/internal/app/deliver*.go` (the guards in order) over `harness/internal/ghx` (new, `gh` under a deadline), `harness/internal/gitx` (`EsAncestro`, new), `harness/internal/orqdir` (`Candado`, `orqdir.go:125`) and `harness/internal/ticket` (`ticket.go:295`).
- Stack: Go 1.25 standard library, `git`, `gh`.

## Trade-offs
| Option | For | Against | Decision |
|---|---|---|---|
| One command with guards for the host steps | Removes the Orchestrator as a conversational bottleneck; each refusal names what is missing (`docs/architecture/ARCHITECTURE.md:203`) | A new command to maintain; its first run is still on trust | chosen |
| Keep the steps as instructions | Nothing to build | Five of eight invariants rest on an agent following a page (`docs/architecture/ARCHITECTURE.md:263`) | rejected |
| Check CI, review and base inside the command | The irreversible step cannot run on a red or unreviewed commit | Depends on `gh` JSON fields and on review files with two fixed lines | chosen |
| Leave CI and review to the Orchestrator, as first drafted | Smaller command | It only automates a sequence; the audit failed it (`docs/audit/01-architecture-delivery.md` D03, D04) | rejected |
| Zones and approval from the approved ticket on `origin/BASE` | The candidate cannot widen its own scope or approve itself; one source for what the builder may touch | The zone is prose read by a rule, at path granularity | chosen |
| Zones from a free `--zone` argument, as first revised | No parsing | Whoever types the command chooses the scope, so the guard guards nothing | rejected |
| Named required checks: `ci` plus what branch protection requires | A green check of another name cannot stand in for CI | A renamed job needs this ticket's list and the protection updated together | chosen |
| Any check green and at least one, as first revised | Survives a renamed job | A lint or a bot check alone passes as CI | rejected |
| Require GitHub branch protection and refuse without it | Closes the remote race that no local lock can close | Needs an Owner action and an administrator account; the active `gh` account has no push on this repository | chosen |
| Report a missing protection and merge anyway | Works today | The merged combination can be one nobody examined | rejected |
| Share only `gitx.EsAncestro` | No edit to the 240-line `Cerrar`; one ancestry rule | The receipt rule exists twice, with different inputs | chosen |
| Extract the slice guards into shared functions, as first drafted | One implementation per rule on paper | Maximum regression risk on the frozen path for a one-line compare whose trust does not transfer | rejected |
| Exam verdict from a record written by the run | A failing exam cannot pass as text; the real ticket 01 exam prints bare values, no `PASS` or `FAIL` | `orq2 builder run` gains one option | chosen |
| Scan the exam text for `FAIL` | Nothing to add | Passes a failing exam of the real format (`docs/audit/01-architecture-delivery.md` D11) | rejected |
| Build it now | The Owner asked for it; the audit names it a release blocker | `docs/BACKLOG.md:20` and `:47` place it after the three proof slices | chosen by the Owner's request |
| A `merge_requested` fact in the existing journal, written before the request | A rerun can tell an uncertain request from a prepared delivery; never a second request; no new store | A request GitHub never received stays `unknown` until a person merges or closes the PR | chosen |
| Ask GitHub again whether a merge was requested | No local record | GitHub shows the same state for both cases: PR open, BASE without the candidate | rejected |
| Local merge and push of the base | No dependency on `gh` | No PR record; the Orchestrator pushes product history itself | rejected |

## ADR
Status: proposed
Context: The V1 chain pushes, opens the PR and merges by agent instruction (`docs/architecture/ARCHITECTURE.md:258-260`), the base branches are unprotected with 0 rulesets, and a merged PR cannot be undone by the command that made it.
Decision: `orq2 deliver` is the only place that performs the push, the PR and the merge of a V1 delivery. What it may deliver is read from `origin/BASE`: the ticket's approval and its builder zone. It merges only through `gh pr merge --merge --match-head-commit <SHA>`, once, after the named check `ci` and every check the protection requires, the review, the exam record, the ticket, base freshness and branch protection are checked on that SHA, and it reports integration only after reading the base. The review file and the integrated record name the candidate SHA, the base SHA and the ticket revision together. An uncertain result is reconciled against the remote state, never retried.
Consequences: A delivery can be re-run safely and a red, unreviewed, stale or unexamined commit is refused by code, and a moved head or base by GitHub. Honest limits: this is Trusted Local, so `deliver` checks integrity, not authorship: a process running as the Owner's user can write the receipt, the review file, the exam record and the approval. `deliver` must not become a way around the Owner's permission rules: a `gh` started by the binary is not covered by the Claude deny list, so builder sessions deny `orq2 deliver*` in their own settings and their brief says so, and `deliver` merges only when every guard passes; it has no flag that skips one. Staging and production are undefined: integration is not release, and `deployed` and `healthy` do not exist in V1. The harness gains its first call to `gh`, so a change in that CLI can break delivery. To revert, remove the command, `ghx` and the `--record` option; `gitx.EsAncestro` stays harmless, and a merged PR is undone with a revert commit.

## Out of scope
Una caja para builders Claude o Codex, autenticar a quien aprueba, aplicar la protección de rama, ejecutar el examen, lanzar builders (ticket 06), mostrar el estado en Mission Control (ticket 03), despliegue y salud, PRs apilados en una sola llamada y reactivar `orq slice`, `orq plan` u `orq2 dispatch`.

## Acceptance criterion
Dado un proyecto de prueba con el ticket 01 aprobado en la base, con su zona de builder, la huella del examen guardada en la base, ramas del builder, un remoto local `exam/demo` y un `gh` de prueba que anota cada llamada, cuando se ejecuta `orq2 deliver` con y sin `--merge`, entonces las 25 comprobaciones A1 a A25 dan el valor esperado: en particular hay exactamente `1` PR y `1` merge tras repetir el comando, el merge lleva `--match-head-commit` con el SHA del recibo, una rama que toca un archivo fuera de la zona del ticket aprobado en la base se niega aunque se pase `--zone`, una comprobación verde que no es `ci` no basta, un `gh` que no responde termina en código `3`, y repetir `--merge` con ese resultado aún incierto y el PR abierto vuelve a dar `3` sin pedir un segundo merge. Se ejecutan con `bash` desde la raíz del repositorio, en el commit del PR; cualquier valor distinto es un fallo.

```sh
# A0 · proyecto de prueba: remoto local `exam/demo`, ticket 01 aprobado, huella del examen en la base, ramas del builder y un `gh` de prueba
export LC_ALL=C.UTF-8; R=$PWD; F=$(mktemp -d); mkdir -p "$F/bin" "$F/ev" "$F/gh" "$F/exam"
(cd "$R/harness" && go build -o "$F/bin/orq2" ./cmd/orq)
git init -q --bare -b main "$F/exam/demo.git"; git init -q -b main "$F/p"; cd "$F/p"
git config user.name exam; git config user.email exam@example.invalid
mkdir -p tickets .orq docs/deliveries/01; echo '{"owner":"Miguel"}' > .orq/config.json
cp "$R/tickets/01-mission-control-tui.md" tickets/
sed '/^## Status$/,$d' tickets/01-mission-control-tui.md > tickets/02-draft.md; printf '## Status\ndraft\n' >> tickets/02-draft.md
printf 'echo ok\n' > "$F/exam.sh"; X=$(sha256sum "$F/exam.sh" | cut -c1-64); echo "$X  exam.sh" > docs/deliveries/01/exam.sha256
printf 'brief\n' > "$F/brief.md"; BS=$(sha256sum "$F/brief.md" | cut -c1-64); Z=0000000000000000000000000000000000000000
git add -A; git commit -q -m 'docs(01): approved ticket and exam hash'; git remote add origin "$F/exam/demo.git"; git push -q origin main; M0=$(git rev-parse HEAD)
branch() { git checkout -q -b "$1" "${3:-main}"; mkdir -p "$(dirname "$2")"; echo "$1" >> "$2"; git add -A; git commit -q -m "feat: $1"; git rev-parse HEAD; git checkout -q main; }
ZD=harness/internal/missioncontrol; H=$(branch feat/01-demo $ZD/a.txt); S=$(printf %.8s "$H")   # $ZD está en la zona del ticket 01
HT=$(branch feat/01-ticket tickets/01-mission-control-tui.md); HP=$(branch feat/01-ci .github/workflows/ci.yml)
HL=$(branch feat/01-late $ZD/b.txt); HC=$(branch feat/01-closed $ZD/c.txt); HO=$(branch feat/01-out outside.txt)
REV=$("$F/bin/orq2" ticket check tickets/01-mission-control-tui.md | sed -n 's/.* revision \([0-9a-f]\{64\}\).*/\1/p')
receipt() { printf '# Verification receipt · delivery 01\n\n- **Commit:** `%s` on `%s`\n- **Verify command:** `%s`\n- **Builder brief:** sha256 `%s`\n- **Mode:** trusted-local\n' "$1" "${B:-feat/01-demo}" "${V:-make ci}" "${2:-$BS}" > "$F/receipt.md"; }
exam() { printf '{"sha":"%s","base":"%s","exit_code":%s,"exam_sha256":"%s","box":"bwrap","orq2_version":"exam"}\n' "$1" "$M0" "$2" "${3:-$X}" > "$F/ev/exam-$(printf %.8s "$1").json"; }
review() { printf '# Review · delivery 01\n\nCommit: %s\nBase: %s\nTicket revision: %s\nVerdict: %s\n' "$1" "${RB:-$(git --git-dir="$REMOTE" rev-parse main)}" "${RV:-$REV}" "$2" > "$F/ev/review-$(printf %.8s "${3:-$1}").md"; }
cat > "$F/bin/gh" <<'EOF'
#!/bin/sh
# gh de prueba: un PR por rama (número 7). Cada llamada queda en $GH_LOG; el estado vive en $GH_DIR.
echo "$*" >> "$GH_LOG"
head=$(echo "$*" | sed -n 's/.*--head \([^ ]*\).*/\1/p'); key=$(echo "$head" | tr / _)
case "$1 $2" in
"api repos/exam/demo") echo "${GH_PUSH:-true}" ;;
"api repos/exam/demo/branches/main/protection") [ -z "$GH_UNPROTECTED" ] || { echo '{"message":"Branch not protected"}'; exit 1; }
  echo '{"required_status_checks":{"strict":true,"contexts":'"${GH_CONTEXTS:-[\"ci\"]}"'},"enforce_admins":{"enabled":true},"allow_force_pushes":{"enabled":false},"allow_deletions":{"enabled":false}}' ;;
"pr list") cat "$GH_DIR/pr-$key" 2>/dev/null || echo '[]' ;;
"pr create") oid=$(git --git-dir="$REMOTE" rev-parse "refs/heads/$head"); echo "$oid" > "$GH_DIR/oid"; rm -f "$GH_DIR/state"
  printf '[{"number":7,"state":"OPEN","headRefOid":"%s"}]\n' "$oid" > "$GH_DIR/pr-$key"; echo https://example.invalid/pull/7 ;;
"pr edit") ;;
"pr view") case "$*" in
  *statusCheckRollup*) printf '{"headRefOid":"%s","mergeStateStatus":"%s","statusCheckRollup":[{"name":"%s","status":"COMPLETED","conclusion":"%s"}]}\n' "${GH_OID:-$(cat "$GH_DIR/oid")}" "${GH_MERGEABLE:-CLEAN}" "${GH_CHECK:-ci}" "${GH_CI:-SUCCESS}" ;;
  *) printf '{"state":"%s","mergeCommit":null}\n' "$(cat "$GH_DIR/state" 2>/dev/null || echo OPEN)" ;;
  esac ;;
"pr merge") sha=$(echo "$*" | sed -n 's/.*--match-head-commit \([0-9a-f]*\).*/\1/p')
  [ -n "$GH_NOOP" ] || { git --git-dir="$REMOTE" update-ref refs/heads/main "$sha"; echo MERGED > "$GH_DIR/state"; }
  [ -z "$GH_HANG" ] || sleep 20 ;;
*) exit 1 ;;
esac
EOF
chmod +x "$F/bin/gh"; export PATH="$F/bin:$PATH" GH_LOG="$F/gh.log" GH_DIR="$F/gh" REMOTE="$F/exam/demo.git"; : > "$GH_LOG"
d() { orq2 deliver --repo "${REPO:-exam/demo}" --ticket "${T:-tickets/01-mission-control-tui.md}" --branch "${B:-feat/01-demo}" --base main --sha "${SHA:-$H}" \
  --receipt "$F/receipt.md" --brief "$F/brief.md" --evidence "$F/ev" --timeout 2s --poll 1s "$@" > "$F/out" 2>&1; echo $?; }
n() { grep -c -- "$1" "$2"; }; pushed() { git --git-dir="$REMOTE" branch --list 'feat/*' | wc -l; }

# A1 · el comando existe y sin argumentos es un error de uso                 esperado: 2
orq2 deliver >/dev/null 2>&1; echo $?
# A2 · otro repositorio: se niega antes de cualquier efecto                  esperado: 1 1 0 0
receipt "$H"; REPO=other/name d; n '^refused repo' "$F/out"; pushed; wc -l < "$GH_LOG"
# A3 · el recibo nombra otro commit que --sha: se niega, no publica, no llama a gh   esperado: 1 1 0 0
receipt "$Z"; d; n '^refused sha' "$F/out"; pushed; wc -l < "$GH_LOG"
# A4 · la cuenta de gh no puede publicar en ese repositorio                  esperado: 1 1 0 0
receipt "$H"; GH_PUSH=false d; n '^refused gh-account' "$F/out"; pushed; n '^pr ' "$GH_LOG"
# A5 · el recibo no verificó con `make ci`, o su huella del brief no es la del brief   esperado: 1 1 1 1 0
V='go test ./...' receipt "$H"; d; n '^refused verify-command' "$F/out"; receipt "$H" "$Z$Z"; d; n '^refused brief-sha' "$F/out"; pushed
# A6 · la zona sale del ticket en `origin/main`: ruta protegida, archivo fuera de zona, y una `--zone` que solo puede estrechar, nunca ampliar   esperado: 1 1 1 1 1 1 1 1 1 1 0
B=feat/01-ticket receipt "$HT"; B=feat/01-ticket SHA=$HT d; n '^refused protected-path: tickets/' "$F/out"
B=feat/01-ci receipt "$HP"; B=feat/01-ci SHA=$HP d; n '^refused protected-path: .github/' "$F/out"
B=feat/01-out receipt "$HO"; B=feat/01-out SHA=$HO d; n '^refused scope: outside.txt' "$F/out"; B=feat/01-out SHA=$HO d --zone outside.txt; n '^refused zone-widens: outside.txt' "$F/out"
receipt "$H"; d --zone harness/cmd/cthulhu; n "^refused scope: $ZD/a.txt" "$F/out"; pushed
# A7 · primera corrida sin --merge: rama en el SHA exacto, un PR, recibo copiado, y dice qué falta   esperado: 0 1 1 1 1
receipt "$H"; d; git --git-dir="$REMOTE" rev-parse refs/heads/feat/01-demo | grep -c "^$H$"; n '^pr create' "$GH_LOG"; ls "$F/ev" | grep -c "^receipt-$S\.md$"; n "^published $H · waiting: exam-missing" "$F/out"
# A8 · repetir no duplica: sigue un PR y un recibo                           esperado: 0 1 1
d; n '^pr create' "$GH_LOG"; ls "$F/ev" | wc -l
# A9 · --merge sin registro del examen (un .txt con PASS no cuenta): se niega   esperado: 1 1 0
printf 'PASS A1 builds\n' > "$F/ev/exam-$S.txt"; d --merge; n '^refused exam-missing' "$F/out"; n '^pr merge' "$GH_LOG"
# A10 · el examen salió con código 1, o su huella no es la de la base        esperado: 1 1 1 1 0
exam "$H" 1; d --merge; n '^refused exam-failed' "$F/out"; exam "$H" 0 "$Z$Z"; d --merge; n '^refused exam-hash' "$F/out"; n '^pr merge' "$GH_LOG"
# A11 · ticket sin aprobar en `origin/main`: se niega                        esperado: 1 1 0
exam "$H" 0; T=tickets/02-draft.md d --merge; n '^refused ticket-not-ready' "$F/out"; n '^pr merge' "$GH_LOG"
# A12 · la base no tiene protección, o su lista de comprobaciones exigidas está vacía o no incluye `ci`: se niega   esperado: 1 1 1 1 1 1 0
GH_UNPROTECTED=1 d --merge; n '^refused branch-unprotected' "$F/out"; GH_CONTEXTS='[]' d --merge; n '^refused branch-unprotected' "$F/out"; GH_CONTEXTS='["lint"]' d --merge; n '^refused branch-unprotected' "$F/out"; n '^pr merge' "$GH_LOG"
# A13 · `ci` rojo, otra comprobación en verde que no es `ci`, una exigida por la protección que falta, CI de otro commit, o PR no integrable: se niega   esperado: 1 1 1 1 1 1 1 1 1 1 0
GH_CI=FAILURE d --merge; n '^refused ci-not-green: ci' "$F/out"; GH_CHECK=lint d --merge; n '^refused ci-not-green: ci' "$F/out"; GH_CONTEXTS='["ci","lint"]' d --merge; n '^refused ci-not-green: lint' "$F/out"
GH_OID=$Z d --merge; n '^refused ci-other-sha' "$F/out"; GH_MERGEABLE=BEHIND d --merge; n '^refused not-mergeable' "$F/out"; n '^pr merge' "$GH_LOG"
# A14 · sin visto bueno del revisor, o con el de otro commit, otra base u otra revisión del ticket: se niega   esperado: 1 1 1 1 1 1 1 1 0
d --merge; n '^refused review-missing' "$F/out"; review "$Z" accept "$H"; d --merge; n '^refused review-other-sha' "$F/out"
RB=$Z review "$H" accept; d --merge; n '^refused review-other-base' "$F/out"; RV=$(printf %064d 0) review "$H" accept; d --merge; n '^refused review-other-revision' "$F/out"; n '^pr merge' "$GH_LOG"
# A15 · todo en regla y sin --merge: dice `ready` y no integra               esperado: 0 1 0
review "$H" accept; d; n "^ready $H$" "$F/out"; n '^pr merge' "$GH_LOG"
# A16 · con --merge: un merge atado al SHA exacto, comprobado en la base, y un registro que nombra candidato, base, revisión del ticket y revisión   esperado: 0 1 1 1 1
d --merge; n "^pr merge 7 --repo exam/demo --merge --match-head-commit $H$" "$GH_LOG"; n "^integrated $H$" "$F/out"; ls "$F/ev" | grep -c "^integrated-$S\.txt$"; n "^integrated $H base $M0 ticket $REV review [0-9a-f]\{64\} pr 7$" "$F/ev/integrated-$S.txt"
# A17 · repetir tras integrar: ni otro merge ni otro PR                      esperado: 0 1 1 1
d --merge; n '^pr merge' "$GH_LOG"; n '^pr create' "$GH_LOG"; n "^integrated $H · already integrated$" "$F/out"
# A18 · la base avanzó después del examen: se niega y no integra             esperado: 1 1 1
B=feat/01-late receipt "$HL"; exam "$HL" 0; review "$HL" accept; B=feat/01-late SHA=$HL d --merge; n '^refused base-moved' "$F/out"; n '^pr merge' "$GH_LOG"
# A19 · un PR cerrado de un intento anterior: se niega y no crea otro        esperado: 1 1 2
printf '[{"number":9,"state":"CLOSED","headRefOid":"%s"}]\n' "$HC" > "$GH_DIR/pr-feat_01-closed"
B=feat/01-closed receipt "$HC"; B=feat/01-closed SHA=$HC d; n '^refused pr-state' "$F/out"; n '^pr create' "$GH_LOG"
# A20 · gh no responde y la base no tiene el commit: estado desconocido, nunca «refused» ni «integrated»   esperado: 3 1 0 0
git fetch -q origin main; git merge -q --ff-only origin/main; HH=$(branch feat/01-hang $ZD/d.txt)
B=feat/01-hang receipt "$HH"; exam "$HH" 0; review "$HH" accept
B=feat/01-hang SHA=$HH GH_HANG=1 GH_NOOP=1 d --merge; n '^unknown merge-state' "$F/out"; n '^refused' "$F/out"; n '^integrated' "$F/out"
# A21 · repetir tras un resultado incierto reconcilia con el remoto: el PR ya consta integrado y no se pide otro merge   esperado: 0 1 2
git push -q origin feat/01-hang 2>/dev/null; git --git-dir="$REMOTE" update-ref refs/heads/main "$HH"; echo MERGED > "$GH_DIR/state"
B=feat/01-hang SHA=$HH d --merge; n "^integrated $HH" "$F/out"; n '^pr merge' "$GH_LOG"
# A22 · una sola línea final, de un conjunto cerrado, y nunca «deployed»     esperado: 1 0
tail -n 1 "$F/out" | grep -cE '^(published|ready|integrated|unknown merge-state|refused) '; n deployed "$F/out"
# A23 · pruebas nombradas, guardias congeladas y capas                       esperado: 13
cd "$R/harness" && go test -count=1 -v ./internal/gitx/ ./internal/app/ ./internal/cli/ ./internal/slice/ ./internal/ -run '^(TestEsAncestro|TestGitSinRespuestaEsDesconocido|TestDeliverFetchesFromCloneOnly|TestDeliverRefusesOutsideZone|TestDeliverZonesComeFromBaseTicket|TestDeliverZoneFlagOnlyNarrows|TestDeliverTicketZoneOpensProtectedPath|TestDeliverConcurrentRunsMergeOnce|TestIntegraElSHADelRecibo|TestSinProgresoBloqueaYReintentarInvalidaRecibosViejos|TestDosCierresSimultaneosNoIntegranDosVeces|TestAceptadoSoloConElCommitEnMain|TestLosImportsSoloBajan)$' 2>/dev/null | grep -c '^--- PASS'
# A24 · fuera de la caja, en el mismo commit: el registro del examen lo escribe la corrida, y la entrada de CI está verde   esperado: 1 0
go test -count=1 -v ./internal/cli/ -run '^TestBuilderRunWritesExamRecord$' 2>/dev/null | grep -c '^--- PASS'; (cd "$R" && make ci >/dev/null 2>&1; echo $?)
# A25 · resultado incierto, PR aún abierto y base sin el commit: repetir sigue en «unknown» con el PR y el SHA, sin un segundo merge; la petición, las negativas y los inciertos quedan en el diario   esperado: 3 3 1 1 1 2 1
cd "$F/p"; git fetch -q origin main; git merge -q --ff-only origin/main; HQ=$(branch feat/01-open $ZD/e.txt); MR=$(n '^pr merge' "$GH_LOG")
jd() { jq -r "select(.tipo==\"entrega\" and .paso==\"$1\") | $2" .orq/diario.jsonl; }
B=feat/01-open receipt "$HQ"; exam "$HQ" 0; review "$HQ" accept
B=feat/01-open SHA=$HQ GH_HANG=1 GH_NOOP=1 d --merge; B=feat/01-open SHA=$HQ GH_NOOP=1 d --merge
n "^unknown merge-state: .*pr 7 .*$HQ" "$F/out"; echo $(( $(n '^pr merge' "$GH_LOG") - MR ))
jd merge_requested '[.datos.sha,.datos.pr,.datos.base,.datos.revision] | join(" ")' | grep -c "^$HQ 7 [0-9a-f]\{40\} $REV$"; jd unknown .datos.sha | grep -c "^$HQ$"; jd refused .datos.guard | grep -c '^exam-missing$'
```

Rojo de partida, observado el 2026-12-03 en `docs/09-release-audit` (`4456388`, sobre `harness-v2` `07403a0`), con el bloque ya corregido por las precisiones del mentor: `orq2 deliver` no existe, así que A1 da `1` (la ayuda general) en vez de `2`; de A2 a A21 cada llamada da `1` con todos los conteos en `0`, porque ninguna negativa se imprime: A6 da `1 0 1 0 1 0 1 0 1 0 0`, A12 `1 0 1 0 1 0 0`, A13 `1 0 1 0 1 0 1 0 1 0 0` y A14 `1 0 1 0 1 0 1 0 0`. A7 imprime además `fatal: ambiguous argument 'refs/heads/feat/01-demo'` porque nada se publica; A16 da `1 0 0 0` y `grep: …/ev/integrated-<sha8>.txt: No such file or directory`; A20 da `1` y no `3`; A21 da `1 0 0`; A22 da `0 0`. A23 da `5` de `13`: las cuatro guardias congeladas y `TestLosImportsSoloBajan` ya pasan y son guardias de regresión; `gitx` responde `[no test files]`. A24 da `0` en su primera parte; su segunda parte, `make ci`, da `0` en este commit (ejecutado aquí): es una guardia de regresión.

Rojo de A25, observado el 2026-12-03 en `docs/09-release-audit` sobre `7e4da9e`, ejecutando solo A0 y A25: da `1 1 0 0 0 0 0` en vez de `3 3 1 1 1 2 1`, con `jq: error: Could not open file .orq/diario.jsonl` en las tres lecturas del diario: `orq2 deliver` no existe, las dos llamadas dan `1` por la ayuda general, no se pide ningún merge y no hay diario.

## Ceremony
slice: an existing product gains a command, an adapter package and an option on `orq2 builder run`, more than three files change, and it adds the harness's first call to `gh`, so the five fix criteria do not hold.
What stays unproven after this ticket, stated plainly: the fake `gh` proves the arguments sent and the fields read, not GitHub's behaviour, so the first real `--merge` is the first live run of `--match-head-commit`, of `mergeStateStatus` and of the protection read; the protection block is not applied, and the active `gh` account cannot apply or perhaps even read it (`gh api repos/MiguelAAR10/cthulhu-orchestrator --jq .permissions` gives `admin: false`, `push: false`); the files `deliver` trusts can be written by any process of the same user; INV-01 is covered for paths only, and the zone is prose read by a rule, so a ticket whose `Builder zone:` line is loosely written authorizes loosely; `ci` is matched by context name, so another workflow that reports a context named `ci` would satisfy it; the review file's `Base:` and `Ticket revision:` lines are typed by the reviewer session and checked for equality, not for authorship; the fixture depends on `tickets/01-mission-control-tui.md` staying approved; the `merge_requested` fact is a line in a file any process of the same user can append or remove, and a request that never reached GitHub leaves the delivery `unknown` until a person acts.
Risk: external, irreversible

## Greenfield or brownfield
brownfield: `harness/internal/gitx/gitx.go`, `harness/internal/slice/cierre.go`, `harness/internal/slice/caja.go`, `harness/internal/slice/nucleo.go`, `harness/internal/slice/slice.go`, `harness/internal/orqdir/orqdir.go`, `harness/internal/cli/builder.go`, `harness/internal/cli/cli.go`, `harness/internal/cli/comandos.go`, `harness/internal/cli/ticket.go`, `harness/internal/arch_test.go`, `harness/internal/ticket/ticket.go`, `.github/workflows/ci.yml`, `Makefile`, `docs/architecture/ARCHITECTURE.md`, `docs/adr/0002-execution-modes.md`, `docs/audit/01-architecture-delivery.md`, `docs/audit/03-mission-control-verification.md`, `skills/cthulhu/ceremonies.md`, `templates/delivery/verification-receipt.md`, `templates/delivery/review-rubric.md`, `criteria/backend.md`, `criteria/quality-testing.md`, `harness/internal/diario/diario.go` and `docs/adr/0003-gears-as-events.md` exist and were read; the acceptance block was run on this branch, again after the mentor's precisions.

## Models per role
- plan: opus · one module map for the new `ghx` adapter and the guard order; no Fable
- build: codex · the same builder the Owner chose for ticket 01; `orq2 models` lists Codex as a key decision only, so this line is the Owner's call
- scout: none · the facts were read directly
- review: opus · a fresh read-only session of another vendor than the Codex builder, frozen for the whole deliverable
- exam: none · the hashed acceptance script is deterministic

## Status
approved
Approved by: Miguel, 2026-12-03
Approved revision: a1a9be6af73010298c377acaa7b4d042cf1a7d45c2cd05125c8f0502ef09b425
