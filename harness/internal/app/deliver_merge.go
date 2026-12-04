package app

import (
	"fmt"
	"time"

	"orq/internal/diario"
)

type mergeIntentRecord struct {
	base, revision, review string
	pr                     int
}

func (d *delivery) merge() DeliverResult {
	if missing := d.baseGuards(); len(missing) != 0 {
		return d.refuse(missing[0])
	}
	intent := mergeIntentRecord{base: d.baseSHA, revision: d.revision, review: d.reviewHash, pr: d.pr}
	data := d.journalData()
	data["review"] = intent.review
	if err := diario.Anotar(d.journalPath(), diario.Evento{Tipo: "entrega", Paso: "merge_requested", Datos: data}); err != nil {
		return d.refuse(guard("journal", "could not persist the merge request before contacting GitHub"))
	}
	if err := d.requestMerge(); err == nil && d.onRemoteBase() {
		return d.finishIntegration(intent, DeliverIntegrated)
	}
	var state string
	for range 3 {
		if !d.waitForPoll() {
			break
		}
		state, _ = d.remotePRState()
		if d.onRemoteBase() {
			return d.finishIntegration(intent, DeliverIntegrated)
		}
	}
	return d.unknown(d.prDescription(state))
}

func (d *delivery) onRemoteBase() bool {
	base, err := d.refreshBase()
	if err != nil {
		return false
	}
	contains, err := d.ancestor(d.SHA, base)
	return err == nil && contains
}

func (d *delivery) waitForPoll() bool {
	timer := time.NewTimer(d.Poll)
	defer timer.Stop()
	select {
	case <-timer.C:
		return true
	case <-d.ctx.Done():
		return false
	}
}

func (d *delivery) mergeIntent() (*mergeIntentRecord, error) {
	events, err := diario.Leer(d.journalPath())
	if err != nil {
		return nil, err
	}
	event, found := diario.Ultimo(events, func(event diario.Evento) bool {
		return event.Tipo == "entrega" && event.Paso == "merge_requested" &&
			event.Datos["sha"] == d.SHA && event.Datos["branch"] == d.Branch
	})
	if !found {
		return nil, nil
	}
	record := mergeIntentRecord{}
	record.base, _ = event.Datos["base"].(string)
	record.revision, _ = event.Datos["revision"].(string)
	record.review, _ = event.Datos["review"].(string)
	pr, _ := event.Datos["pr"].(float64)
	record.pr = int(pr)
	return &record, nil
}

func (d *delivery) alreadyIntegrated() DeliverResult {
	intent, err := d.mergeIntent()
	if err != nil {
		return d.refuse(guard("journal", "could not read prior merge requests"))
	}
	if intent == nil {
		return DeliverResult{State: DeliverAlreadyIntegrated}
	}
	d.pr = intent.pr
	return d.finishIntegration(*intent, DeliverAlreadyIntegrated)
}

func (d *delivery) finishIntegration(intent mergeIntentRecord, state DeliverState) DeliverResult {
	if !deliverySHA.MatchString(intent.base) || !deliveryDigest.MatchString(intent.revision) ||
		!deliveryDigest.MatchString(intent.review) || intent.pr <= 0 {
		return d.refuse(guard("journal", "merge request is missing integration evidence"))
	}
	record := fmt.Sprintf("integrated %s base %s ticket %s review %s pr %d\n", d.SHA, intent.base, intent.revision, intent.review, intent.pr)
	if err := d.writeArtifact("integrated", ".txt", []byte(record)); err != nil {
		return d.refuse(guard("evidence", "the base contains the commit, but its integration record could not be written"))
	}
	return DeliverResult{State: state}
}
