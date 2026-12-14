package cli

import (
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"orq/internal/app"
	"orq/internal/business"
)

const workflowUsage = "  orq2 workflow route INTENT [opciones de contexto] | workflow business CASOS REGISTRO REV   resumen local para Studio\n"

func runWorkflow(args []string, out, errs io.Writer) int {
	fail := func(err error) int { fmt.Fprintln(errs, err); return 2 }
	if len(args) < 2 {
		fmt.Fprint(errs, workflowUsage)
		return 2
	}
	sha, err := app.WorkflowHead()
	if err != nil {
		return fail(err)
	}
	switch args[0] {
	case "route":
		return routeContext(append([]string{"--route"}, args[1:]...), out, errs, sha)
	case "business":
		if len(args) != 4 {
			fmt.Fprint(errs, workflowUsage)
			return 2
		}
	default:
		fmt.Fprint(errs, workflowUsage)
		return 2
	}
	if _, err := hex.DecodeString(args[3]); err != nil || len(args[3]) != 64 {
		return fail(fmt.Errorf("revisión inválida"))
	}
	cases, err := readBusinessFile(args[1])
	if err != nil {
		return fail(err)
	}
	raw, err := readBoundedFile(args[2], business.MaxRecordBytes)
	if err != nil {
		return fail(err)
	}
	report, err := business.Replay(cases, raw, sha, args[3])
	if err != nil {
		return fail(err)
	}
	r := report.Resumen
	if err := app.RecordWorkflow(sha, "negocio", map[string]any{"passed": r["aprobados"], "failed": r["fallidos"], "pending": r["pendientes"]}); err != nil {
		return fail(err)
	}
	if err := json.NewEncoder(out).Encode(report); err != nil {
		return fail(err)
	}
	if !report.Passed() {
		return 1
	}
	return 0
}
