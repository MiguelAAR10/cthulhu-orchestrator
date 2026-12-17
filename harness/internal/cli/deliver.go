package cli

import (
	"context"
	"flag"
	"fmt"
	"io"
	"strings"
	"time"

	"orq/internal/app"
	"orq/internal/identidad"
)

const deliverSyntax = "orq2 deliver --repo OWNER/NAME --ticket T --branch B --base BASE --sha SHA --receipt FILE --brief FILE --evidence DIR [--from CLONE] [--zone RUTA]... [--merge] [--timeout DUR] [--poll DUR]"
const usoDeliverAyuda = "  " + deliverSyntax + "\n"

type deliverCommands struct{}

func (deliverCommands) Run(args []string, stdout, stderr io.Writer) int {
	switch args[0] {
	case "deliver":
		if identidad.EsOrq2() {
			return runDeliver(args[1:], stdout, stderr)
		}
	}
	fmt.Fprint(stderr, uso())
	return 1
}

func runDeliver(args []string, stdout, stderr io.Writer) int {
	var o app.DeliverOptions
	flags := flag.NewFlagSet("deliver", flag.ContinueOnError)
	flags.SetOutput(io.Discard)
	flags.StringVar(&o.Repo, "repo", "", "")
	flags.StringVar(&o.Ticket, "ticket", "", "")
	flags.StringVar(&o.Branch, "branch", "", "")
	flags.StringVar(&o.Base, "base", "", "")
	flags.StringVar(&o.SHA, "sha", "", "")
	flags.StringVar(&o.Receipt, "receipt", "", "")
	flags.StringVar(&o.Brief, "brief", "", "")
	flags.StringVar(&o.Evidence, "evidence", "", "")
	flags.StringVar(&o.From, "from", "", "")
	flags.Func("zone", "", func(value string) error {
		o.Zones = append(o.Zones, value)
		return nil
	})
	flags.BoolVar(&o.Merge, "merge", false, "")
	flags.DurationVar(&o.Timeout, "timeout", 60*time.Second, "")
	flags.DurationVar(&o.Poll, "poll", 10*time.Second, "")
	err := flags.Parse(args)
	if err != nil || flags.NArg() != 0 || !opcionesDeliver(o) {
		fmt.Fprintln(stderr, "uso: "+deliverSyntax)
		return 2
	}
	result := app.Deliver(context.Background(), o)
	if result.NoCriticalRuleDeclared {
		fmt.Fprintln(stderr, "business evidence: no critical rule declared")
	}
	switch result.State {
	case app.DeliverRefused:
		fmt.Fprintf(stderr, "refused %s: %s\n", result.Guard, result.Reason)
		return 1
	case app.DeliverUnknown:
		fmt.Fprintln(stderr, "unknown merge-state: "+result.Reason)
		return 3
	case app.DeliverPublished:
		fmt.Fprintf(stdout, "published %s · waiting: %s\n", o.SHA, strings.Join(result.Waiting, ", "))
	case app.DeliverReady:
		fmt.Fprintln(stdout, "ready "+o.SHA)
	case app.DeliverIntegrated:
		fmt.Fprintln(stdout, "integrated "+o.SHA)
	case app.DeliverAlreadyIntegrated:
		fmt.Fprintln(stdout, "integrated "+o.SHA+" · already integrated")
	}
	return 0
}

func opcionesDeliver(o app.DeliverOptions) bool {
	for _, required := range []string{o.Repo, o.Ticket, o.Branch, o.Base, o.SHA, o.Receipt, o.Brief, o.Evidence} {
		if required == "" {
			return false
		}
	}
	return o.Timeout > 0 && o.Timeout <= (1<<63-1)/2 && o.Poll > 0
}
