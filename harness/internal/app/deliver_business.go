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
)

// The trusted base opts a ticket in. Never use the builder's copy or a
// recorded verdict. Replay the observed actions against the original cases.
func (d *delivery) businessGuards() []*deliveryGuard {
	refuse := func(code, reason string) []*deliveryGuard {
		return []*deliveryGuard{guard("business-"+code, reason)}
	}
	name := path.Join("docs/deliveries", d.number, "business.json")
	entry, err := d.authorityBytes("ls-tree", "-l", d.baseSHA, "--", name)
	if err != nil {
		return refuse("invalid", "cannot inspect business cases on the base")
	}
	if len(entry) == 0 {
		return nil
	}
	if len(d.number) != 2 {
		return refuse("unverified", "supervised capture requires a two-digit ticket on the trusted base")
	}
	fields := strings.Fields(string(entry))
	if len(fields) != 5 || fields[0] != "100644" || fields[1] != "blob" || fields[4] != name {
		return refuse("invalid", "expected a regular business.json on the base")
	}
	size, err := strconv.Atoi(fields[3])
	if err != nil || size < 1 || size > business.MaxBytes {
		return refuse("invalid", "invalid case file size")
	}
	cases, err := d.authorityBytes("cat-file", "blob", fields[2])
	if err != nil {
		return refuse("invalid", "unreadable business cases")
	}
	f, err := os.OpenFile(d.artifact("business", ".json"), os.O_RDONLY|syscall.O_NOFOLLOW|syscall.O_NONBLOCK, 0)
	if err != nil {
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
		return refuse(code, fmt.Sprintf("see business-report-%s.json", d.SHA[:8]))
	}
	return nil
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
