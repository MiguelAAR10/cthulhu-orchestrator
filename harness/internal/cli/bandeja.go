package cli

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"os/signal"
	"slices"
	"strings"
	"syscall"

	"orq/internal/app"
)

const usoBandeja = `  orq2 bandeja delegar --key CLAVE --brief RUTA --output RUTA --pane PANEL [--json]
  orq2 bandeja ver [--json]
`

func runBandeja(args []string, out, stderr io.Writer) int {
	if len(args) == 1 && slices.Contains([]string{"--help", "-h"}, args[0]) {
		fmt.Fprint(out, usoBandeja)
		return 0
	}
	if len(args) == 0 {
		fmt.Fprint(stderr, usoBandeja)
		return 2
	}
	fs := flag.NewFlagSet(args[0], flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	asJSON := fs.Bool("json", false, "")
	var e app.Encargo
	switch args[0] {
	case "delegar":
		fs.StringVar(&e.Key, "key", "", "")
		fs.StringVar(&e.Brief, "brief", "", "")
		fs.StringVar(&e.Output, "output", "", "")
		fs.StringVar(&e.Pane, "pane", "", "")
	case "ver":
	default:
		fmt.Fprint(stderr, usoBandeja)
		return 2
	}
	if err := fs.Parse(args[1:]); errors.Is(err, flag.ErrHelp) {
		fmt.Fprint(out, usoBandeja)
		return 0
	} else if err != nil || fs.NArg() != 0 {
		failure := &app.FalloBandeja{V: 1, Exit: 2, Code: "entrada_invalida", Source: "input",
			Commit: "none", Message: "argumentos inválidos. Consulta orq2 bandeja --help"}
		if *asJSON || slices.Contains(args[1:], "--json") {
			return emitirBandeja(out, stderr, failure, failure.Exit)
		}
		fmt.Fprintln(stderr, failure.Message)
		return failure.Exit
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	if args[0] == "ver" {
		view, err := app.ConsultarBandeja(ctx, app.Consulta{})
		exit := falloEnBandeja(err)
		if *asJSON {
			return emitirBandeja(out, stderr, view, exit)
		}
		imprimirBandeja(out, view)
		return exit
	}

	var receipt app.Recibo
	var err error
	if comoWorker() != "" {
		err = &app.FalloBandeja{V: 1, Exit: 3, Code: "checkout_no_autorizado", Source: "scope",
			Commit: "none", Message: "la delegación corresponde al orquestador en el checkout principal"}
	} else {
		receipt, err = app.Delegar(ctx, e)
	}
	receipt.V = 1
	exit := falloEnBandeja(err)
	if *asJSON {
		if err != nil {
			errors.As(err, &receipt.Error)
		}
		return emitirBandeja(out, stderr, receipt, exit)
	}
	if receipt.ID != "" {
		prefix := "Encargo"
		if receipt.Replay {
			prefix = "Recibo existente del encargo"
		}
		fmt.Fprintf(out, "%s %s · %s\n", prefix, receipt.ID, textoEstadoBandeja(receipt.Dispatch))
	}
	if err != nil {
		fmt.Fprintln(stderr, err)
	}
	return exit
}

func falloEnBandeja(err error) int {
	if err == nil {
		return 0
	}
	var failure *app.FalloBandeja
	if errors.As(err, &failure) {
		return failure.Exit
	}
	return 4
}

func emitirBandeja(out, stderr io.Writer, value any, exit int) int {
	if err := json.NewEncoder(out).Encode(value); err != nil {
		fmt.Fprintln(stderr, "no se pudo escribir la respuesta de la bandeja")
		return 4
	}
	return exit
}

func imprimirBandeja(out io.Writer, v app.VistaBandeja) {
	fmt.Fprintf(out, "Bandeja · %s\n", v.AsOf.Local().Format("02/01/2006 15:04:05 MST"))
	if !v.Complete {
		fmt.Fprintln(out, "Cobertura parcial")
		for _, failure := range v.Errors {
			if failure.Item != "" {
				fmt.Fprintf(out, "  %s · %s\n", failure.Item, failure.Message)
			} else {
				fmt.Fprintf(out, "  %s\n", failure.Message)
			}
		}
	}
	fmt.Fprintln(out, "\nRequiere atención")
	for _, item := range v.Items {
		if item.Attention.State == "por_tomar" {
			imprimirEncargo(out, item)
		}
	}
	if v.Counts.ToTake == 0 && v.Complete {
		fmt.Fprintln(out, "  Ningún encargo requiere atención.")
	}
	fmt.Fprintln(out, "\nEn seguimiento")
	for _, item := range v.Items {
		if item.Attention.State == "seguimiento" {
			imprimirEncargo(out, item)
		}
	}
	fmt.Fprintln(out, "\nPaneles sin encargo")
	for _, pane := range v.Unmatched {
		fmt.Fprintf(out, "  %s · %s · %s · resultado desconocido\n", pane.Pane, pane.Agent, textoEstadoBandeja(pane.Status))
	}
}

func imprimirEncargo(out io.Writer, item app.ItemBandeja) {
	ref := item.ID
	switch {
	case item.Brief != "":
		ref += " · " + item.Brief
	case item.Ticket != "":
		ref += " · ticket " + item.Ticket + " · " + item.Role
	}
	details := []string{textoEstadoBandeja(item.Execution.State)}
	if item.Dispatch != "" && item.Dispatch != "submitted" {
		details = append(details, textoEstadoBandeja(item.Dispatch))
	}
	if item.Execution.Source == "informe" {
		details = append(details, "informe recibido")
	}
	if item.Observation != nil && item.Observation.Match != "missing" && item.Observation.Match != "different" {
		details = append(details, "panel "+textoEstadoBandeja(item.Observation.Status))
	}
	if item.Attention.Next != "" {
		details = append(details, item.Attention.Owner+" debe "+strings.ReplaceAll(item.Attention.Next, "_", " "))
	}
	fmt.Fprintf(out, "  %s · %s\n", ref, strings.Join(details, " · "))
	for _, work := range item.Work {
		fmt.Fprintf(out, "    %s · %s\n", work.Ref, textoEstadoBandeja(work.Status))
	}
}

func textoEstadoBandeja(state string) string {
	switch state {
	case "submitted":
		return "aviso enviado"
	case "envio_incierto":
		return "envío incierto"
	case "no_enviado":
		return "aviso no enviado"
	case "working":
		return "trabajando"
	case "idle":
		return "en espera"
	case "blocked":
		return "bloqueado"
	case "done":
		return "turno acabado"
	case "unknown":
		return "estado desconocido"
	case "present":
		return "salida presente"
	case "digest_matched":
		return "salida con huella coincidente"
	case "changed":
		return "salida con huella distinta"
	case "missing":
		return "falta la salida"
	case "unreadable":
		return "salida ilegible"
	default:
		return state
	}
}
