package cli

import (
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"syscall"

	"orq/internal/business"
)

func readBusinessFile(path string) ([]byte, error) {
	f, err := os.OpenFile(path, os.O_RDONLY|syscall.O_NONBLOCK|syscall.O_NOFOLLOW, 0)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	info, err := f.Stat()
	if err != nil {
		return nil, err
	}
	if !info.Mode().IsRegular() || info.Size() > business.MaxBytes {
		return nil, fmt.Errorf("%s: se requiere un archivo regular de hasta %d bytes", path, business.MaxBytes)
	}
	return io.ReadAll(io.LimitReader(f, business.MaxBytes+1))
}

func runBusiness(args []string, out, errs io.Writer) int {
	record := len(args) == 6 && args[3] == "--record"
	validHex := func(s string, n int) bool { _, err := hex.DecodeString(s); return len(s) == n && err == nil }
	if args[0] != "--business" || (len(args) != 3 && !record) || (record && (!validHex(args[4], 40) || !validHex(args[5], 64))) {
		fmt.Fprintln(errs, "uso: orq2 check --business CASOS RESULTADOS [--record SHA REV]")
		return 2
	}
	fail := func(err error) int { fmt.Fprintln(errs, err); return 2 }
	cases, err := readBusinessFile(args[1])
	if err != nil {
		return fail(err)
	}
	results, err := readBusinessFile(args[2])
	if err != nil {
		return fail(err)
	}
	report, err := business.Evaluate(cases, results)
	if err != nil {
		return fail(err)
	}
	if record {
		// JSON strings preserve the exact result file, including outer whitespace.
		err = json.NewEncoder(out).Encode(map[string]string{
			"sha": args[4], "revision": args[5], "cases_sha256": report.SHA256["casos"], "results_json": string(results),
		})
	} else {
		err = json.NewEncoder(out).Encode(report)
	}
	if err != nil {
		return fail(err)
	}
	if !report.Passed() {
		return 1
	}
	return 0
}
