# Relevo operacional · contract for PR #33

**Outcome.** Miguel can leave and return without chasing workers. The next orquestador can identify every pending encargo, its evidence, the responsible role and the next safe action. A missing observer limits detection. It never settles work.

**Baseline.** Code references describe `966eae956cf24f40a07bd8d52252f93300699adc`. Go paths start at `harness/internal/`. In `app/`, B = `bandeja.go`, A = `bandeja_atender.go`, E = `bandeja_esperar.go`, I = `bandeja_informe.go`, G = `bandeja_registro.go`. Proposed rules and test expectations below describe the target.

**Intent.** Brain `producto/vision.md:3–11,34–38` and `CONTEXT.md:7–13,33–45`. Session 01 `spec-001/SPEC-001.md:93–106,121–139,302–322`, amended by `encargos/relevo-build.md:18–25,37–40,48–57,61–65` and `encargos/cierre-relevo.md:3–39,65–66,69`.

## Why change the rule

**FACT.** In `~/cthulhu-evidence/revision-cuYp/`, `revision_extra_test.go.txt:34–64,65–80,12–33` and `extra2.log:1–18` show two runs of each failure. The second finish stayed in seguimiento with the same Rev, one consumer got two prompts, and an 80 ms wait took over 801 ms.

**Interpretation.** DEF-01 loses the turno *before* Rev. B:495–506 collapses ordinary pane states. A:189–212 reapplies an old continuation. B:393–403 includes completion only while asking for the informe. Adding a counter just to Rev cannot reopen attention.

DEF-02 switches from Rev to a file fingerprint when the owner changes (E:62–90,279–295,483–490). Even a perfect cursor cannot protect a replay from an older cursor. DEF-03 is independent. The file opens nonblocking but the lock blocks (`diario/condicional.go:86–101`).

**Decision proposed.** Keep the three verbs and one append-only project journal J. Give each material event a stable identity. Use Rev only to reject stale actions. Separate the facts below without adding a queue, service or database.

## Model

| Concept | Identity and existing carrier |
|---|---|
| Encargo | A delegation of one intento. Project + `ext/<op>` from registro or `run/<op>` from unsliced inicio. `Encargo` is the request, `encargoRegistrado` or `recordedRun` the record (B:18–39, G:44–109, `app/run_records.go:23–59`). |
| Intento | One execution opportunity for a tarea. The encargo ID distinguishes it even before launch. Replacement needs a fresh key and ID. Supervised admission also has ticket, branch and intento number (`app/run_records.go:88–91`). |
| Turno | One observed worker completion within an interactive intento. Use encargo + dispatch binding + advancing `completion_seq`. `vinculoBandeja` holds the baseline, `AgenteObservado` the sample (G:69–77, `terminal/herdr/agentes.go:15–28`). |
| Resultado | Encargo + declaration stage (pregunta or terminal), or the run's fin. `declaracionBandeja` and `recordedRun.end` carry the value. A matching relay and file describe one stage. Conflicting values are a discrepancy. A turno alone supplies no resultado (A:34–47, I:47–106). |
| Evidencia | Source + scoped reference + version or fingerprint where available. `ReportHash`, `TrabajoBandeja`, `Candidate`, `Log` and `fileStamp` distinguish declaration, artifact and observed changes (A:49–59,465–492, B:85–126). Unknown digest stays unknown. |
| Responsabilidad | Encargo + current assignment to a role. Latest applicable tomar event identifies the claim by an actor for a specific cause. `seguimientoBandeja` folds actions into `AtencionBandeja` (A:61–66,134–163, B:140–149). |
| Aviso | Project + encargo + cause + logical recipient. Today the only recipient is the project's orquestador, even during a referral. Store the digest in `avisoBandeja.Revision`. Pane and Target guard the physical destination (E:142–150,250–277,409–448). |
| Verificación | Candidate + obligation + check and its evidence. `ItemBandeja.Verification` is only a summary. `Attention.Review` points to another encargo (B:111,148, A:381–392). |
| Aceptación | Authorized decision for that candidate and applicable obligations. Relevo has only `ItemBandeja.Acceptance`, initially `pendiente`. It holds no decision record (B:112,380–384). |

## One transition rule

Replace `seguimientoBandeja.aplicar` with one pure function, `reducirEncargo` in `app/bandeja_atender.go`. Give it the ordered history for one ID, normalized observations, relevant review facts and an optional action. It returns the item, current cause, wake eligibility and allowed action or conflict.

Use it for checking open encargos in `Delegar`, `ver`, wait, notice reservation and `Atender`. Keep schema checks and indexing in `plegar`, sampling in adapters, and conditional writes in `diario.AnotarSi`. Sample outside the lock. Inside, reread J and validate the project and history. Check replay before relevant events, path stamps, expected Rev and current authority. Reject changed inputs. Never call Herdr while holding J.

Use three different comparisons. A change in who acts must invalidate an old command without causing a second aviso.

| Question | Compare |
|---|---|
| What newly needs attention? | `accionBandeja.Cycle` pins the cause seen by the claimant. Compare against fresh evidence. Use the same cause in the snapshot and wait. |
| Can this actor still act? | `ItemBandeja.Rev` covers cause, relevant evidence and action history. Exclude notices, sampling time and routine pane activity. |
| Could a prompt already have been sent? | Look up the aviso digest in J regardless of cursor, current owner, terminal or consumer session. |

1. **Register.** Serialize project + key and normalized request hash. A replay returns the recorded ID and known dispatch, even if uncertain. A different payload conflicts. Delegation compares normalized paths and pane, without hashing brief contents (G:168–175). Only the creator of a synced registro may prompt once. Keep the pane and output guards (G:356–445,462–473).
2. **Observe execution.** Show registrado, observed activo or incierto. A validated informe, sourced `informar` or fin supplies terminado, fallo or pregunta. Keep the original question when a terminal `.final` or relay arrives. Output alone proves no outcome. A terminal declaration outranks later pane noise.
3. **Identify the cause.** Scope every cause by project and encargo. Use the resultado identity, an unreported turno, or a distinct inspection reason with its material evidence (blocked, disputed report, missing work, uncertain send or binding). Exclude role, actor, action, sample time and ordinary activity. Changed evidence can require inspection without inventing another resultado.
4. **Compare turns.** Compare a completion to the dispatch baseline and the last completion covered by the action. Carry the last observed number through tomar, derivar and continuar, including across working samples where it disappears. A counter below that number warrants inspection. With no dispatch counter, use the first observed post-dispatch completion as a hint only. Equal numbers, viewing done → idle and resuming work do not advance it. An initial done without a counter warrants one weak inspection. Missing counters are unknown. Do not clear recorded debt on their absence. Never manufacture a second turno from status flips or `state_change_seq`.
5. **Open attention.** seguimiento → por_tomar for a new cause. An observed end without informe requests `pedir_informe`, including direct idle with a newer counter. A later declaration supersedes that request. Treat a new report and its missing output in one sample as one wake for the report with a warning. Keep an invalid or conflicting report visible as an inspection, preserving the last valid declaration. Missing identity or regressing evidence calls for inspection. Do not attribute another session's turn. Preserve the last known need through partial reads.
6. **Take.** tomar → tomado for the responsible role, actor and next step. Pin the cause and available declaration. An existing claim requires an inspection reference to recover. seguimiento, por_tomar and tomado all count as pending. A newer cause during a claim invalidates its power to resolve and returns to por_tomar. Keep prior acts visible.
7. **Refer.** Only the current claimant can derivar → por_tomar with a new role, decision and evidence. Clear the claimant. Keep the cause and any open decision. Under Atena, a newly published worker report or `.final` wakes the orquestador without transferring ownership. Mere referral, output creation or a previously claimed report does not wake it.
8. **Dispose.** Only the current claimant can use `resolver`. Choose `continuar` to return an open inspection to seguimiento for this cause only. A terminal result or disputed report blocks that path. For atendido, `devuelto` and `revision` require a supported result or answered question and intact promised work. A `revision` also needs a link to an independent, completed review without cycles. Only Atena may record an authorized `detener` with preservation and no holders (A:324–400). New substantive evidence reopens it. Mere withdrawal after settlement stays visible locally.
9. **Notify separately.** The snapshot carries known causes and signals change. It grants no rights. Ignore removals, ordinary pane activity and previously handled causes. For eligible new attention, plain wait returns the view. With `--avisar`, wait for the bound Codex consumer, reserve the stable key in J, recheck the target, submit only the fixed ID prompt and record the outcome (E:309–390,451–462). While busy or blocked, keep waiting without spending the notice. A change of identity stops delivery. Suppress a pending wake if that cause was already taken before reservation.
10. **Recover a send.** Only a recorded pre-send skip may release an aviso reservation. Pending reservation or interrupted submission means `entrega_incierta` for aviso, `envio_incierto` for delegation. Never automatically resend either. A confirmed pre-input rejection yields `no_enviado` or `no_entregado`. Any aviso leaves attention, verification and acceptance unchanged.

Delete the owner switch in `revisionAviso`, duplicate wake keys in `revisionesEspera`, the last-unrelated-notice fallback in `avisoActual`, and the `pedir_informe` special case in `fijarRevision`. Remove `ciclosPanelOrdinario`, `legacyCycles`, old Relevo hash forms and all readers for unreleased formats.

## What receiving an encargo means

**FACT supplied by Atena, 2026-12-16.** Herdr 0.9.5 reported `idle` and `interactive_ready=true` at Codex's “Trust this folder?” dialog. A prompt could reach the dialog. This was a startup observation, with no delivery test. The candidate checks readiness and `agent_prompted` (G:519–546, `terminal/herdr/agentes.go:24–27,132–161`). Neither checks which UI received the input.

**In this change.** Separate registration, transport submission and evidence of receipt. Keep `submitted` and aviso `entregado` as transport outcomes only. Replace ambiguous display text (`cli/bandeja.go:272–275,319–326`) with “enviado a Herdr · recepción sin confirmar”. For an encargo, an ID-bound reply or valid informe supports receipt under assisted trust. For an aviso, submission alone cannot prove a reader saw it. A consumer's tomar proves responsibility only. No automatic trust approval.

Extend the dedicated-pane check in `skills/cthulhu/ceremonies.md:136`. The orquestador needs independent evidence that startup finished, such as a prior worker reply in that same live session. If a dialog is known or suspected, withhold input and inspect. If a prompt may already have gone to the dialog, keep the encargo visibly unconfirmed. At the next handoff or wait boundary inspect unresolved submissions before rearming. Never retry automatically. Test apparent readiness plus a successful transport reply with no worker response. No invented receipt, start or completion.

**Outside this change.** A positive startup handshake, authenticated worker acknowledgement or automatic dialog handling changes the worker protocol or permissions. Miguel decides those separately. A stricter readiness Boolean cannot distinguish the observed cases.

## Guarantees and counterexamples

| Rule and owner | FACT · existing protection | Contract limit or gap | Required sequence and observable outcome |
|---|---|---|---|
| R01 Relevo | G:356–422 and A:246–270 serialize key replay. | At most one dispatch attempt per retained project key and normalized request. Different keys can express different intent. No exactly-once worker execution. | Hold first send → replay same key → same ID, no extra prompt. Alter payload → conflict. Release → one send total. |
| R02 Relevo | B:603–627 detects finishes. A:196–212 can mask one. | DEF-01. A genuinely newer observed finish must outlive the prior claim or continuation. | done 9 → tomar → idle 9 → working → done 9 → continuar → working → done 15 without report → fresh Rev, por_tomar, one wake. Also finish before continuar → stale action rejected. |
| R03 Relevo | A:134–163 preserves declarations across derivar. | E:77–90 changes notice identity by owner. | pregunta → tomar → derivar → Atena takes → same resultado throughout. Then `.final` → new resultado, same role, new attention. |
| R04 Relevo | E:317–369 reserves before sending. | DEF-02. At most one attempted aviso per cause and logical recipient with intact J. Delivery may be zero. | Save cursor → pregunta → notify → tomar → derivar → reuse saved cursor in the same session and a replacement → no second send. Lose first reply → uncertain, still no resend. |
| R05 Relevo | B:475–506,618–623 distinguish report and hint. | Only observable or recorded ends can be recovered. Unseen turns and disappearing unrecorded hints cannot be reconstructed. | Baseline 4 → idle 7 → repeat 7 → one pending inspection, no terminal result. Later valid report → new wake. Wrong ID → visible discrepancy. |
| R06 Relevo | I:178–201 checks project and ID. B:582–597 compares binding. | Require the current intento and claim. Files and actor names cannot authenticate a writer with shared access. | Replace worker with fresh ID → old report arrives or pane reused → old evidence stays separate. Current item cannot close on old ID, old claim or observation. |
| R07 Relevo | E:95–139,177–194 and `cli/bandeja.go:74` handle timeouts and signals. | DEF-03. Bound all cooperative work including setup, lock acquisition and notices. Kernel stalls and scheduling preclude hard real time. | Hold J beyond 80 ms → exit 5 before unlock. Cancel while blocked → 130. Expire after reservation → no late prompt, uncertainty retained. |
| R08 supervisor | `app/run_process.go:240–269` retires vida before fin. | No promise to recover an unrecorded exit. Supervisor owns process survival and durable exit. | Lose supervisor between retirement and fin → Relevo projects incierto and preserves references (B:687–703). No relaunch. |
| R09 Verificación | B:380–384 defaults to sin_dictamen and pendiente. | Verificación issues an independent dictamen. Aceptación requires a separate decision by the authorized decision maker. | Report → linked review → atendido still leaves acceptance pending. |
| R10 Entrega | A:356–366 checks stop declarations. | Relevo cannot prove safe deletion or prevent external cleanup. | Pending claim, draft or unknown holders → retain. Even atendido grants no deletion authority. |
| R11 Relevo | B:177–211,342–377 preserves intact rows and errors. | Partial reads must stay explicit, even at timeout. A transient source error must not erase prior knowledge. | Fail Herdr once → recover without false wake. Lose the same source twice consecutively → sin_cobertura. Corrupt J → intact rows, complete=false, exit 4, Relevo writes blocked. |
| R12 Relevo | G:129–136,192–195,257–265 and `terminal/herdr/agentes.go:92–123` scope records and observations. | Workspace membership cannot prove project authority. No protection against arbitrary local file access. | Same key in two projects → independent IDs. Copy a foreign report or J → reject. Foreign workspace stays absent. Linked worktrees read one project. |

Only Relevo gaps are in scope. Relevo preserves J and evidence references during interruption recovery. Cut between registro and envio or between aviso_registro and aviso_envio → pull uncertain state after restart → replay without another prompt (G:97–109, E:317–345). Supervisor admission and exclusion of stale processes remain supervisor responsibilities.

For R01 and R12, possible failures under competing delegations and inconsistent path checks remain hypotheses. Reproduce before changing guards. Preserve the existing replay test (`cli/bandeja_test.go:253–295`).

## Wait budget and coverage

Keep one bounded wait per consumer, up to 24 hours (E:21–22,95–116). Start one deadline at wait entry. Propagate the remaining context through project discovery (`orqdir/orqdir.go:19–26`), samples, chunked reads, shared and exclusive journal locks, notice reservation, Herdr call and final read. Use nonblocking flock with cancellable bounded backoff. E:179 currently passes the parent context. Never leave a detached writer or sender after a timeout.

Before each effect recheck cancellation. After possible submission, report uncertainty if persistence cannot be confirmed. Exit 5 means window ended, never “nothing changed” (`cli/bandeja.go:185–190`). Explicit cancellation returns 130. Return the last dated view with any gaps, or incomplete if there was no valid sample.

Keep `VistaBandeja.Wait` for the return reason and source health in `CoberturaBandeja` (B:54–75). Derive `coverage.orquestador` at `as_of` only from evidence the current command already has. If a conclusion would require new persisted state, report `desconocida`. Add no storage, resident supervisor, heartbeat or automatic takeover.

- **activa** only for a presently observed live wait with a usable return path and healthy required sources, within budget. A normal return with `cambio` describes coverage through that sample only. The pane lock (E:226–247) excludes a second wait there. It cannot establish quota or prove a session will consume a result.
- **interrumpida** when the command observes an explicit stop, its own wait expiring, loss of coverage or confirmed context or quota exhaustion. Keep `sin_cobertura` for persistent source or target loss (E:152–159,207–215). Stop rearming, retain role and claims, and signal the gap to Atena at handoff if possible. No response-time claim during it.
- **desconocida** on a plain read without fresh observer evidence or whenever the command cannot establish coverage. A complete view cannot establish rearm, detect silent death or reveal remaining quota.
- **Takeover.** Atena designates a replacement. Pull all pending work first, including tomado and uncertain sends. Inspect prior effects. Recover with current Rev, new actor and reference. Two claims race → one winner. Returning session rereads. Its stale resolver fails, and replay of its old key yields history only. No automatic authority by expiry. Separate panes can observe concurrently.

## Journal compatibility

**FACT supplied by Atena** (`encargos/cierre-relevo.md:65`). The six real `diario.jsonl` files found under `~/projects` and `~/worktrees` contained zero Relevo events. Compatibility covers released supervised run history only.

Read existing lanzamiento rows unchanged and in order. Keep `anterior` for unclaimed runs finished before first registration, never for an open or claimed run (B:235–246,296–319).

Use one Relevo event format. Record the cause and any observed turno directly on actions, with `prev` as the expected Rev. Reserve avisos by the stable cause and recipient digest. Validate event links. Unknown or damaged Relevo rows yield a partial view and block writes.

Before the trial, read a copy of released supervised history with the candidate. Append new Relevo events to the copy and read it with the installed `orq2`. Both readers must reproduce the same supervised history as before. Compatibility remains unproven until tested.

## Interfaces to neighboring components

- **Contexto → Relevo.** Provide authorized project, tarea, restrictions, brief and output references. Return the encargo ID, evidence gaps and next step for resumption.
- **Relevo → Verificación.** Supply intento, candidate when known, result, evidence references and discrepancies. Consume only version-bound findings and an authorized acceptance decision. A review link alone supplies neither.
- **Relevo → Entrega.** Expose pending responsibility, preserved work, uncertainty and available verdict references. Entrega checks integration, holders and authority before any cleanup.

## Builder order and exit evidence

1. Recreate DEF-01–03 red on the pinned SHA. Use a fake Herdr, private J and real process barriers. Hold the lock until the child exits with a bounded watchdog. Use controlled cancellation and clocks instead of sleeps.
2. Combine the Relevo sequences at the CLI before changing behavior. For other owners, assert only the projected facts and limits. Run plain and notifying waits. Combine a busy consumer, referral before send, stale cursor, later `.final`, old actor return and lost send reply. Count actual prompts, journal reservations, recipients and pending IDs. Include apparent readiness at startup.
3. Implement the single transition rule and the single event format first. Then use the same causes for wait and notice, and enforce the shared deadline across blocking paths. Test a changed parent, linked paths and concurrent sends separately. Change those guards only on a reproduced failure.
4. Check released history and new events on copies, compare text and JSON, and verify cancellation before and after submission. Require independent checks on the exact candidate before the handoff trial with 14B (blind CSV review) and 17a (diary and recap reconciliation). Stop and revisit the rule if failures cluster. No merge or installation.

**For Miguel.** The proposal treats the project role as the recipient across sessions. A per-session delivery policy could repeat notices after takeover. Positive receipt, stronger identity or continuous unattended coverage require separate scope and architecture decisions. No such mechanism is assumed here.

## References

- [client-go workqueue, Add and Done](https://github.com/kubernetes/client-go/blob/v0.31.0/util/workqueue/queue.go#L221-L294) keeps a change dirty during processing. A new finish survives disposition of the old one. Omit its in-memory queue and worker loop.
- [AWS, Making retries safe with idempotent APIs](https://aws.amazon.com/builders-library/making-retries-safe-with-idempotent-APIs/) separates caller intent from identical parameters. Replay the same key and reject mismatches. Omit automatic transport retries and key expiry.
- [Asynq, processor](https://github.com/hibiken/asynq/blob/v0.25.1/processor.go#L267-L301) checks the lease before recording completion. Check current claim and revision before writing here. Omit Redis, timed leases and automatic requeue.
