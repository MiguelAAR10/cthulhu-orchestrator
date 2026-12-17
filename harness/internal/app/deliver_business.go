package app

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path"
	"strconv"
	"strings"
	"syscall"

	"orq/internal/business"
	"orq/internal/ticket"
)

// The approved ticket can require evidence. Replay observations against the
// full contract on the trusted base, which also governs historical tickets.
func (d *delivery) businessGuards() []*deliveryGuard {
	refuse := func(code, reason string) []*deliveryGuard {
		return []*deliveryGuard{d.businessGuard(code, reason)}
	}
	if d.businessID != "" && len(d.number) != 2 {
		return refuse("unverified", displayPath(d.Ticket)+" requires a two-digit ticket number for supervised capture")
	}
	dir := path.Join("docs/deliveries", d.number)
	name := path.Join(dir, "business.json")
	cases, g := d.readBusinessBase(name)
	if g != nil {
		return []*deliveryGuard{g}
	}
	if cases == nil {
		return nil
	}
	if d.businessID != "" {
		declared, err := business.DeclaresObligation(cases, d.businessID)
		if err != nil {
			return refuse("invalid", "invalid "+name+" on the trusted base")
		}
		if !declared {
			return refuse("obligation-uncovered", name+" does not declare this obligation")
		}
		if _, g := d.readBusinessBase(path.Join(dir, "business.sh")); g != nil {
			return []*deliveryGuard{g}
		}
	}
	f, err := os.OpenFile(d.artifact("business", ".json"), os.O_RDONLY|syscall.O_NOFOLLOW|syscall.O_NONBLOCK, 0)
	if err != nil {
		if !d.ticketResolvesForCapture() {
			return refuse("unverified", displayPath(d.Ticket)+" cannot be resolved for supervised capture")
		}
		return refuse("missing", "expected business record for this commit")
	}
	defer f.Close()
	// The JSON encoder can expand one character into a six-byte escape.
	const limit = business.MaxRecordBytes
	info, err := f.Stat()
	if err != nil || !info.Mode().IsRegular() || info.Size() > limit {
		return refuse("invalid", "expected a bounded regular business record")
	}
	raw, err := io.ReadAll(io.LimitReader(f, limit+1))
	if err != nil || len(raw) > limit {
		return refuse("invalid", "cannot read business record")
	}
	report, err := replayBusiness(d.root, cases, raw, d.SHA, d.revision, d.number, d.baseSHA, d.Branch)
	if err == business.ErrStale {
		return refuse("stale", err.Error())
	}
	if err != nil {
		return refuse("invalid", "invalid business cases or record")
	}
	if err := d.writeBusinessReport(report); err != nil {
		return refuse("invalid", "could not save per-requirement evidence")
	}
	if !report.Credited && report.Resumen["aprobados"] == len(report.Casos) && !missingCoverage(report) {
		return refuse("unverified", "expected a supervised business exam for this ticket and candidate")
	}
	if !report.Passed() {
		code := "pending"
		if report.Resumen["fallidos"] > 0 {
			code = "failed"
		}
		reason := fmt.Sprintf("see business-report-%s.json", d.SHA[:8])
		if d.businessID != "" {
			var issues []string
			for _, obligation := range report.Obligaciones {
				if obligation.Estado != "aprobado" {
					issues = append(issues, obligation.ID+": "+displayPath(obligation.Motivo))
				}
			}
			reason = strings.Join(issues, " | ") + " (" + reason + ")"
		}
		return []*deliveryGuard{guard("business-"+code, reason)}
	}
	return nil
}

// Capture looks the ticket up by number: exactly one tickets/NN.md or
// tickets/NN-*.md, at the approved revision. Without it no record can be made.
func (d *delivery) ticketResolvesForCapture() bool {
	entries, err := d.authorityBytes("ls-tree", "--name-only", "-z", d.baseSHA, "--", "tickets/")
	if err != nil {
		return false
	}
	var files []string
	for name := range strings.SplitSeq(string(entries), "\x00") {
		file := path.Base(name)
		if file == d.number+".md" || strings.HasPrefix(file, d.number+"-") && strings.HasSuffix(file, ".md") {
			files = append(files, name)
		}
	}
	if len(files) != 1 {
		return false
	}
	raw, err := d.authorityBytes("show", d.baseSHA+":"+files[0])
	return err == nil && ticket.Revision(string(raw)) == d.revision
}

func (d *delivery) businessGuard(code, reason string) *deliveryGuard {
	if d.businessID != "" {
		reason = d.businessID + ": " + reason
	}
	return guard("business-"+code, reason)
}

func (d *delivery) readBusinessBase(name string) ([]byte, *deliveryGuard) {
	invalid := func(legacy, problem string) ([]byte, *deliveryGuard) {
		if d.businessID != "" {
			legacy = problem + " " + name + " on the trusted base"
		}
		return nil, d.businessGuard("invalid", legacy)
	}
	entry, err := d.authorityBytes("ls-tree", "-l", d.baseSHA, "--", name)
	if err != nil {
		return invalid("cannot inspect business cases on the base", "cannot inspect")
	}
	if len(entry) == 0 {
		if d.businessID != "" {
			return nil, d.businessGuard("contract-missing", "missing "+name+" on the trusted base")
		}
		return nil, nil
	}
	if len(d.number) != 2 {
		return nil, d.businessGuard("unverified", "supervised capture requires a two-digit ticket on the trusted base")
	}
	fields := strings.Fields(string(entry))
	if len(fields) != 5 || fields[0] != "100644" || fields[1] != "blob" || fields[4] != name {
		return invalid("expected a regular business.json on the base", "expected a regular 100644 file at")
	}
	size, err := strconv.Atoi(fields[3])
	if err != nil || size < 0 || size > business.MaxBytes || size == 0 && path.Base(name) == "business.json" {
		return invalid("invalid case file size", "invalid file size for")
	}
	raw, err := d.authorityBytes("cat-file", "blob", fields[2])
	if err != nil || len(raw) != size {
		return invalid("unreadable business cases", "cannot read")
	}
	return raw, nil
}

func (d *delivery) writeBusinessReport(report business.Report) error {
	raw, err := json.MarshalIndent(struct {
		SHA      string `json:"sha"`
		Revision string `json:"revision"`
		business.Report
	}{d.SHA, d.revision, report}, "", "  ")
	if err != nil {
		return err
	}
	return d.writeArtifact("business-report", ".json", append(raw, '\n'))
}
