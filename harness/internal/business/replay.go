package business

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"unicode/utf8"
)

// A JSON string may expand each input byte into a six-byte escape.
const MaxRecordBytes = 6*MaxBytes + 4096

var ErrStale = errors.New("business evidence names a different candidate, ticket revision or case digest")

// Replay verifies the binding before judging the raw results. The record
// belongs to the independent verifier, outside the builder's checkout.
func Replay(cases, record []byte, sha, revision string) (Report, error) {
	var obj map[string]string
	dec := json.NewDecoder(bytes.NewReader(record))
	dec.UseNumber()
	if !utf8.Valid(record) || !uniqueKeys(dec, 0) || json.Unmarshal(record, &obj) != nil || obj["results_json"] == "" {
		return Report{}, errors.New("invalid business record")
	}
	for key, want := range map[string]string{"sha": sha, "revision": revision, "cases_sha256": fmt.Sprintf("%x", sha256.Sum256(cases))} {
		if want == "" || obj[key] != want {
			return Report{}, ErrStale
		}
	}
	// The record alone can only identify an import. The supervisor journal
	// must independently confirm the operation before any credit is given.
	report, err := Evaluate(cases, []byte(obj["results_json"]))
	if err != nil {
		return Report{}, err
	}
	report.Historical = true
	switch {
	case len(obj) == 4:
		report.Origin = "historica"
	case len(obj) == 5 && (obj["origin"] == "externa" || obj["origin"] == "simulacion"):
		report.Origin = obj["origin"]
	case len(obj) == 5 && obj["operation"] != "":
		report.Operation = obj["operation"]
	default:
		return Report{}, errors.New("invalid business provenance")
	}
	if report.Operation == "" {
		report.RequireCapture()
	}
	return report, nil
}
