package app

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"slices"

	"orq/internal/gitx"
	"orq/internal/orqdir"
)

type BuilderExamOptions struct {
	Record, Exam, Base string
}

type BuilderExamRecord struct {
	SHA        string   `json:"sha"`
	Base       string   `json:"base"`
	ExitCode   int      `json:"exit_code"`
	ExamSHA256 string   `json:"exam_sha256"`
	Box        string   `json:"box"`
	Clone      string   `json:"clone"`
	Command    []string `json:"command"`
	Version    string   `json:"orq2_version"`
	dir        string
}

// The approved ceremony copies the sealed exam into the checkout and passes
// that same checkout as its only argument. Keep writer and reader in sync.
func examCommand(clone string, command []string) bool {
	return filepath.IsAbs(clone) && filepath.Clean(clone) == clone &&
		slices.Equal(command, []string{"bash", ".exam.sh", clone})
}

func (o BuilderExamOptions) Prepare(clone string, command []string, version string) (*BuilderExamRecord, error) {
	if o == (BuilderExamOptions{}) {
		return nil, nil
	}
	if o.Record == "" || o.Exam == "" || !deliverySHA.MatchString(o.Base) {
		return nil, errors.New("--record DIR, --exam PATH and --base SHA are required together")
	}
	if !examCommand(clone, command) || o.Exam != filepath.Join(clone, ".exam.sh") {
		return nil, errors.New("exam command must be bash .exam.sh <absolute clone> with --exam <clone>/.exam.sh")
	}
	fi, err := os.Lstat(o.Exam)
	if err != nil || !fi.Mode().IsRegular() {
		return nil, errors.New("exam command requires a regular .exam.sh file in the checkout")
	}
	sha, err := gitx.Principal(context.Background(), clone, "rev-parse", "--verify", "HEAD^{commit}")
	if err != nil || !deliverySHA.MatchString(sha) {
		return nil, errors.New("could not read the exam checkout commit")
	}
	raw, err := os.ReadFile(o.Exam)
	if err != nil {
		return nil, err
	}
	return &BuilderExamRecord{
		SHA: sha, Base: o.Base, ExamSHA256: digest(raw), Box: "bwrap",
		Clone: clone, Command: slices.Clone(command), Version: version, dir: o.Record,
	}, nil
}

func (r *BuilderExamRecord) Write(exit int) error {
	if r == nil {
		return nil
	}
	r.ExitCode = exit
	raw, err := json.Marshal(r)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(r.dir, 0o755); err != nil {
		return err
	}
	return orqdir.WriteAtomic(filepath.Join(r.dir, "exam-"+r.SHA[:8]+".json"), append(raw, '\n'))
}
