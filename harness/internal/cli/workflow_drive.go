package cli

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"orq/internal/app"
	"path/filepath"
	"strings"
)

func driveWorkflow(in io.Reader, out, errs io.Writer) int {
	const limit = 256 << 10
	raw, err := io.ReadAll(io.LimitReader(in, limit+1))
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.DisallowUnknownFields()
	var jobs []app.DriveJob
	if err != nil || len(raw) > limit || dec.Decode(&jobs) != nil || dec.Decode(new(any)) != io.EOF || len(jobs) == 0 || len(jobs) > 32 {
		fmt.Fprintln(errs, "expected 1-32 trusted jobs on stdin")
		return 2
	}
	for i, j := range jobs {
		jobs[i].Resolve = resolveBuildContext
		spec := app.RunSpec{Ticket: j.Ticket, Attempt: j.Attempt, Role: "exam", Provider: j.Provider, Worktree: j.Worktree, Log: j.Log, Heavy: j.Heavy, Critical: j.Critical}
		if !validRun(spec) || j.Attempt > 1000000 || !filepath.IsAbs(j.Worktree) || !filepath.IsAbs(j.Log) || j.Branch == "" || !hexID(j.Base, 40) || len(j.Check) == 0 || j.Check[0] == "" ||
			(j.Heavy != "test" && j.Heavy != "build" && j.Heavy != "browser") ||
			(j.Build != nil && (len(j.Build) == 0 || j.Build[0] == "" || !hexID(j.Revision, 64))) ||
			(j.Business != "" && (j.Build != nil || j.Box || !filepath.IsAbs(j.Business) || !hexID(j.Revision, 64) || j.Task != "business")) ||
			(j.Business == "" && j.Build == nil && (j.Revision != "" || j.Task != "" || j.Box)) {
			fmt.Fprintln(errs, "invalid job, expected pinned branch, base, check and resource class")
			return 2
		}
	}
	if err := app.WorkflowDrive(jobs, out, errs); err != nil {
		return runError(errs, err)
	}
	return 0
}
func hexID(v string, n int) bool { return len(v) == n && strings.Trim(v, "0123456789abcdef") == "" }

func resolveBuildContext(body, need, pin string) (string, error) {
	s, err := brainForContract(need, body)
	if pin == "" && err == nil && s.Blocked == "" && len(s.Cards) == 0 {
		return "", nil
	}
	if err != nil || s.Blocked != "" || !s.Bound || len(s.Cards) == 0 || s.Digest != pin {
		return "", fmt.Errorf("selección de Brain no vigente")
	}
	for _, c := range s.Cards {
		if c.meta["context"] == "" {
			return "", fmt.Errorf("referencia sin contenido compartible")
		}
	}
	return s.Render(), nil
}
