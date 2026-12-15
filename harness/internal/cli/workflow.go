package cli

import (
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"orq/internal/app"
	"orq/internal/business"
)

const workflowUsage = "  orq2 workflow start 'NECESIDAD' | workflow brain DIR ID | workflow brain off | workflow next | workflow drive < lote.json | workflow studio\n  orq2 workflow route INTENT [opciones de contexto] | workflow business CASOS REGISTRO REV   resumen local para Studio\n"

func runWorkflow(args []string, stdin io.Reader, out, errs io.Writer) int {
	fail := func(err error) int { fmt.Fprintln(errs, err); return 2 }
	if len(args) < 1 {
		fmt.Fprint(errs, workflowUsage)
		return 2
	}
	sha, err := app.WorkflowHead()
	if err != nil {
		if len(args) == 2 && args[0] == "start" {
			fmt.Fprintln(errs, "Sin revisión Git verificable. Orientación sin guardar actividad ni consultar Brain.")
			return workflowStart(args[1], out, errs, "")
		}
		return fail(err)
	}
	switch args[0] {
	case "drive":
		if len(args) != 1 {
			fmt.Fprint(errs, workflowUsage)
			return 2
		}
		return driveWorkflow(stdin, out, errs)
	case "next":
		if len(args) != 1 {
			fmt.Fprint(errs, workflowUsage)
			return 2
		}
		report, err := app.WorkflowNext()
		if err != nil {
			return fail(err)
		}
		if err := json.NewEncoder(out).Encode(report); err != nil {
			return fail(err)
		}
		return 0
	case "studio":
		if len(args) != 1 {
			fmt.Fprint(errs, workflowUsage)
			return 2
		}
		return runStudio(out, errs)
	case "start":
		if len(args) != 2 {
			fmt.Fprint(errs, workflowUsage)
			return 2
		}
		return workflowStart(args[1], out, errs, sha)
	case "brain":
		if err := configureBrain(args[1:], out); err != nil {
			return fail(err)
		}
		return 0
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
	report, err := app.ReplayBusiness(cases, raw, sha, args[3])
	if err != nil {
		return fail(err)
	}
	summary := businessSummary(report)
	summary["revision"] = args[3]
	summary["contract"] = report.SHA256["casos"]
	if err := app.RecordWorkflow(sha, "negocio", summary); err != nil {
		return fail(err)
	}
	if err := json.NewEncoder(out).Encode(report); err != nil {
		return fail(err)
	}
	if !report.Credited || !report.Passed() {
		return 1
	}
	return 0
}
