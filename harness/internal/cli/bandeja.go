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
  orq2 bandeja ver [--anteriores | --esperar DURACION --desde SNAPSHOT [--avisar]] [--json]
  orq2 bandeja atender ID --key CLAVE --rev REV --by orquestador|atena --action informar|tomar|derivar|resolver [opciones] [--json]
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
	var q app.Consulta
	var action app.Accion
	var earlier bool
	values := args[1:]
	switch args[0] {
	case "delegar":
		fs.StringVar(&e.Key, "key", "", "")
		fs.StringVar(&e.Brief, "brief", "", "")
		fs.StringVar(&e.Output, "output", "", "")
		fs.StringVar(&e.Pane, "pane", "", "")
	case "ver":
		fs.BoolVar(&earlier, "anteriores", false, "")
		fs.DurationVar(&q.Esperar, "esperar", 0, "")
		fs.StringVar(&q.Desde, "desde", "", "")
		fs.BoolVar(&q.Avisar, "avisar", false, "")
	case "atender":
		if len(values) != 0 && !strings.HasPrefix(values[0], "-") {
			action.ID, values = values[0], values[1:]
		}
		flagsAtender(fs, &action)
	default:
		fmt.Fprint(stderr, usoBandeja)
		return 2
	}
	if err := fs.Parse(values); errors.Is(err, flag.ErrHelp) {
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
		var view app.VistaBandeja
		var err error
		q.Wait = q.Esperar != 0 || q.Desde != "" || q.Avisar
		fs.Visit(func(f *flag.Flag) { q.Wait = q.Wait || f.Name == "esperar" || f.Name == "desde" })
		role := os.Getenv("ORQ_ROL")
		switch {
		case q.Wait && earlier:
			err = &app.FalloBandeja{V: 1, Exit: 2, Code: "entrada_invalida", Source: "input",
				Commit: "none", Message: "consulta --anteriores por separado de la espera"}
		case q.Avisar && (comoWorker() != "" || role != "" && role != "orquestador"):
			err = &app.FalloBandeja{V: 1, Exit: 3, Code: "rol_no_autorizado", Source: "scope",
				Commit: "none", Message: "el aviso corresponde al orquestador de esta sesión"}
		default:
			view, err = app.ConsultarBandeja(ctx, q)
		}
		if view.V == 0 {
			if *asJSON {
				return emitirBandeja(out, stderr, err, falloEnBandeja(err))
			}
			fmt.Fprintln(stderr, err)
			return falloEnBandeja(err)
		}
		exit := falloEnBandeja(err)
		if earlier {
			view.Items = slices.DeleteFunc(view.Items, func(item app.ItemBandeja) bool { return item.Attention.State != "anterior" })
		}
		if *asJSON {
			return emitirBandeja(out, stderr, view, exit)
		}
		imprimirBandeja(out, view, earlier)
		return exit
	}

	var receipt app.Recibo
	var err error
	if comoWorker() != "" || args[0] == "atender" && !puedeAtenderBandeja(os.Getenv("ORQ_ROL"), action.By) {
		err = &app.FalloBandeja{V: 1, Exit: 3, Code: "checkout_no_autorizado", Source: "scope",
			Commit: "none", Message: "la acción corresponde al rol autorizado en el checkout principal"}
	} else if args[0] == "atender" {
		receipt, err = app.Atender(ctx, action)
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
		status := receipt.Dispatch
		if receipt.Action != "" {
			status = "acción registrada " + receipt.Action
		}
		fmt.Fprintf(out, "%s %s · %s\n", prefix, receipt.ID, textoEstadoBandeja(status))
	}
	if err != nil {
		fmt.Fprintln(stderr, err)
	}
	return exit
}

func flagsAtender(fs *flag.FlagSet, a *app.Accion) {
	fs.StringVar(&a.Key, "key", "", "")
	fs.StringVar(&a.Rev, "rev", "", "")
	fs.StringVar(&a.By, "by", "", "")
	fs.StringVar(&a.Action, "action", "", "")
	fs.StringVar(&a.Ref, "ref", "", "")
	fs.StringVar(&a.Result, "result", "", "")
	fs.StringVar(&a.Actor, "actor", "", "")
	fs.StringVar(&a.Next, "next", "", "")
	fs.StringVar(&a.To, "to", "", "")
	fs.StringVar(&a.Decision, "decision", "", "")
	fs.StringVar(&a.Outcome, "outcome", "", "")
	fs.StringVar(&a.Review, "review", "", "")
	fs.BoolVar(&a.Preserved, "preservado", false, "")
	fs.BoolVar(&a.NoHolders, "sin-titulares", false, "")
}

func puedeAtenderBandeja(role, by string) bool {
	return role == "" || role == by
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

func imprimirBandeja(out io.Writer, v app.VistaBandeja, earlier bool) {
	fmt.Fprintf(out, "Bandeja · %s\n", v.AsOf.Local().Format("02/01/2006 15:04:05 MST"))
	if v.Wait == "plazo_agotado" {
		fmt.Fprintln(out, "Terminó el plazo de espera.")
	}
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
	if v.Counts.Earlier > 0 || earlier {
		unit := "ejecuciones"
		if v.Counts.Earlier == 1 {
			unit = "ejecución"
		}
		fmt.Fprintf(out, "Trabajo anterior · %d %s, %d con fallo", v.Counts.Earlier, unit, v.Counts.EarlierFailed)
		if !earlier {
			fmt.Fprint(out, " · orq2 bandeja ver --anteriores")
		}
		fmt.Fprintln(out)
	}
	if earlier {
		for _, item := range v.Items {
			imprimirEncargo(out, item)
		}
		return
	}
	fmt.Fprintln(out, "\nRequiere atención")
	for _, item := range v.Items {
		if item.Attention.State == "por_tomar" || item.Attention.State == "tomado" {
			imprimirEncargo(out, item)
		}
	}
	fmt.Fprintln(out, "\nEn seguimiento")
	for _, item := range v.Items {
		if item.Attention.State == "seguimiento" {
			imprimirEncargo(out, item)
		}
	}
	if slices.ContainsFunc(v.Items, func(item app.ItemBandeja) bool { return item.Attention.State == "atendido" }) {
		fmt.Fprintln(out, "\nAtendidos")
		for _, item := range v.Items {
			if item.Attention.State == "atendido" {
				imprimirEncargo(out, item)
			}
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
	details := []string{textoEstadoBandeja(item.Execution.State), edadBandeja(item.AgeSeconds)}
	if item.Dispatch != "" {
		details = append(details, textoEstadoBandeja(item.Dispatch))
	}
	if item.Execution.Source == "informe" {
		details = append(details, "informe recibido")
	}
	switch item.ReportStatus {
	case "invalido":
		details = append(details, "informe sin validar")
	case "ausente":
		details = append(details, "informe ausente")
	case "cambio":
		details = append(details, "informe cambiado")
	}
	if item.Observation != nil && item.Observation.Match != "missing" && item.Observation.Match != "different" {
		details = append(details, "panel "+textoEstadoBandeja(item.Observation.Status))
	}
	if item.Attention.Actor != nil {
		details = append(details, "acuse de "+*item.Attention.Actor)
	}
	switch item.Notice {
	case "entregado":
		details = append(details, "aviso enviado a Herdr · recepción sin confirmar")
	case "no_entregado":
		reason := map[string]string{
			"ocupado": "consumidor ocupado", "bloqueado": "consumidor bloqueado",
			"ausente": "panel ausente", "identidad": "cambió la identidad del consumidor",
			"no_listo": "panel no disponible para avisos", "consulta": "panel sin comprobar",
		}[item.NoticeReason]
		if reason == "" {
			details = append(details, "aviso sin entregar")
		} else {
			details = append(details, "aviso sin entregar, "+reason)
		}
	case "entrega_incierta":
		details = append(details, "entrega del aviso incierta")
	}
	if item.Attention.Decision != nil {
		details = append(details, "decisión pendiente "+*item.Attention.Decision)
	}
	if item.Attention.Outcome != "" {
		details = append(details, "disposición "+item.Attention.Outcome, "aceptación pendiente")
	}
	if item.Attention.Next != "" {
		details = append(details, item.Attention.Owner+" debe "+strings.ReplaceAll(item.Attention.Next, "_", " "))
	}
	fmt.Fprintf(out, "  %s · %s\n", ref, strings.Join(details, " · "))
	for _, work := range item.Work {
		fmt.Fprintf(out, "    %s · %s\n", work.Ref, textoEstadoBandeja(work.Status))
	}
}

func edadBandeja(seconds *int64) string {
	switch {
	case seconds == nil:
		return "edad desconocida"
	case *seconds >= 86400:
		return fmt.Sprintf("desde hace %d d", *seconds/86400)
	case *seconds >= 3600:
		return fmt.Sprintf("desde hace %d h", *seconds/3600)
	case *seconds >= 60:
		return fmt.Sprintf("desde hace %d min", *seconds/60)
	default:
		return fmt.Sprintf("desde hace %d s", *seconds)
	}
}

func textoEstadoBandeja(state string) string {
	switch state {
	case "submitted":
		return "enviado a Herdr · recepción sin confirmar"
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
