package app

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"orq/internal/diario"
	"orq/internal/ghx"
	"orq/internal/gitx"
	"orq/internal/orqdir"
)

type DeliverOptions struct {
	Repo, Ticket, Branch, Base, SHA string
	Receipt, Brief, Evidence, From  string
	Zones                           []string
	Merge                           bool
	Timeout, Poll                   time.Duration
}

type DeliverState int

const (
	DeliverRefused DeliverState = iota
	DeliverUnknown
	DeliverPublished
	DeliverReady
	DeliverIntegrated
	DeliverAlreadyIntegrated
)

type DeliverResult struct {
	State                  DeliverState
	Guard, Reason          string
	Waiting                []string
	NoCriticalRuleDeclared bool
}

type delivery struct {
	DeliverOptions
	ctx                                    context.Context
	root, baseSHA, revision, title, number string
	commonDir, origin, authority, history  string
	fix                                    bool
	pr                                     int
	receipt                                []byte
	reviewHash                             string
	businessID                             string
}

type deliveryGuard struct {
	name, reason string
}

func guard(name, reason string) *deliveryGuard {
	return &deliveryGuard{name, reason}
}

func Deliver(ctx context.Context, options DeliverOptions) DeliverResult {
	d := delivery{DeliverOptions: options, ctx: ctx}
	dir, g := d.checkout()
	if g != nil {
		return d.refuse(g)
	}
	release, err := deliveryLock(ctx, filepath.Join(dir, "orq-deliver"), 2*d.Timeout)
	if err != nil {
		return d.refuse(guard("locked", "could not acquire the repository delivery lock"))
	}
	defer release()
	d.commonDir = dir
	return d.run()
}

func (d *delivery) run() DeliverResult {
	authority, err := d.newHistory()
	if err != nil {
		return d.refuse(guard("base-unreadable", "could not create a private history store"))
	}
	defer os.RemoveAll(authority)
	d.authority, d.history = authority, authority
	if g := d.admit(); g != nil {
		return d.refuse(g)
	}
	// Journal events belong to the checkout, including when another candidate is cut here.
	if err := (Proyecto{Root: d.root}).Excluir(); err != nil {
		return d.refuse(guard("journal", "could not keep the local journal outside candidate commits"))
	}
	// Reconcile against the fetched base before any push, including on retries
	// whose candidate branch was deleted after the merge.
	if result := d.integratedAt(d.baseSHA); result != nil {
		return *result
	}

	if d.Merge {
		pending, err := d.mergeIntent()
		if err != nil {
			return d.refuse(guard("journal", "could not read prior merge requests"))
		}
		if pending != nil {
			d.pr = pending.pr
			return d.unknown("a merge request is already recorded and the base still lacks the commit")
		}
	}

	open, g := d.findPR()
	if g != nil {
		return d.refuse(g)
	}
	if g := d.push(); g != nil {
		return d.refuse(g)
	}
	history, err := d.newHistory()
	if err != nil {
		return d.refuse(guard("base-unreadable", "could not create a private history store after push"))
	}
	defer os.RemoveAll(history)
	d.history = history
	base, err := d.fetchHistory(true)
	if err != nil {
		return d.refuse(guard("base-unreadable", "could not fetch the base and candidate from origin after push"))
	}
	tip, err := d.historyGit("rev-parse", "--verify", remoteDeliveryRef(d.Branch))
	if err != nil || tip != d.SHA {
		return d.refuse(guard("ci-other-sha", "origin candidate branch does not point to the exact SHA"))
	}
	if result := d.integratedAt(base); result != nil {
		return *result
	}
	if result := d.publish(open); result != nil {
		return *result
	}
	if result := d.integrationChecks(); result != nil {
		return *result
	}
	if !d.Merge {
		return DeliverResult{State: DeliverReady, NoCriticalRuleDeclared: d.businessID == ""}
	}
	result := d.merge()
	result.NoCriticalRuleDeclared = result.State == DeliverIntegrated && d.businessID == ""
	return result
}

func (d *delivery) checkout() (string, *deliveryGuard) {
	out, err := d.git("rev-parse", "--path-format=absolute", "--show-toplevel", "--git-dir", "--git-common-dir")
	paths := strings.Split(out, "\n")
	if err != nil || len(paths) != 3 {
		return "", guard("worktree", "run in the Orchestrator's main checkout")
	}
	d.root = paths[0]
	if paths[1] != paths[2] {
		d.root = filepath.Dir(paths[2])
		return "", guard("worktree", "run in the Orchestrator's main checkout")
	}
	return paths[2], nil
}

func (d *delivery) git(args ...string) (string, error) {
	ctx, cancel := context.WithTimeout(d.ctx, d.Timeout)
	defer cancel()
	return gitx.Principal(ctx, d.root, args...)
}

func (d *delivery) gh(args ...string) ([]byte, error) {
	return ghx.Salida(d.ctx, d.root, d.Timeout, args...)
}

func (d *delivery) refuse(g *deliveryGuard) DeliverResult {
	if d.root != "" {
		data := d.journalData()
		data["guard"], data["reason"] = g.name, g.reason
		if err := diario.Anotar(d.journalPath(), diario.Evento{Tipo: "entrega", Paso: "refused", Datos: data}); err != nil {
			g.reason += " (could not record refusal in journal)"
		}
	}
	return DeliverResult{State: DeliverRefused, Guard: g.name, Reason: g.reason}
}

func (d *delivery) unknown(reason string) DeliverResult {
	reason = fmt.Sprintf("pr %d %s %s", d.pr, d.SHA, reason)
	data := d.journalData()
	data["reason"] = reason
	if err := diario.Anotar(d.journalPath(), diario.Evento{Tipo: "entrega", Paso: "unknown", Datos: data}); err != nil {
		reason += " (could not record outcome in journal)"
	}
	return DeliverResult{State: DeliverUnknown, Reason: reason}
}

func (d *delivery) journalPath() string {
	return diario.Ruta(filepath.Join(d.root, ".orq"))
}

func (d *delivery) journalData() map[string]any {
	return map[string]any{
		"ticket": d.Ticket, "revision": d.revision, "pr": d.pr,
		"sha": d.SHA, "base": d.baseSHA, "branch": d.Branch,
	}
}

// Candado blocks in flock. A timed-out waiter releases the lock if it eventually acquires it.
func deliveryLock(parent context.Context, path string, timeout time.Duration) (func(), error) {
	ctx, cancel := context.WithTimeout(parent, timeout)
	defer cancel()
	type acquisition struct {
		release func()
		err     error
	}
	acquired := make(chan acquisition)
	go func() {
		release, err := orqdir.Candado(path)
		select {
		case acquired <- acquisition{release, err}:
		case <-ctx.Done():
			if release != nil {
				release()
			}
		}
	}()
	select {
	case result := <-acquired:
		return result.release, result.err
	case <-ctx.Done():
		return nil, ctx.Err()
	}
}

func (d *delivery) artifact(kind, extension string) string {
	return filepath.Join(d.Evidence, kind+"-"+d.SHA[:8]+extension)
}

func (d *delivery) writeArtifact(kind, extension string, data []byte) error {
	if err := os.MkdirAll(d.Evidence, 0o755); err != nil {
		return err
	}
	return orqdir.WriteAtomic(d.artifact(kind, extension), data)
}
