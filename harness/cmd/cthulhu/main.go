// cthulhu is the Owner's single entry. Alone it answers «hoy»: what waits for the Owner in every
// project. With a command it runs the same engine as orq2. «cthulhu mission-control», or only flags,
// opens the earlier read-only panel over slices and tickets.
package main

import (
	"flag"
	"fmt"
	"io"
	"os"
	"runtime/debug"
	"strconv"
	"strings"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"orq/internal/cli"
	"orq/internal/missioncontrol"
	"orq/internal/orqdir"
	"orq/internal/panel"
	"orq/internal/sincolor"
)

const refreshInterval = 5 * time.Second

type tickMsg time.Time

type snapshotLoader func(root string) (panel.ViewV1, error)

func buildFixedRenderer(stdout io.Writer) *lipgloss.Renderer {
	r := lipgloss.NewRenderer(stdout)
	r.SetColorProfile(r.Output().Profile)
	r.SetHasDarkBackground(true)
	return r
}

type programModel struct {
	root     string
	load     snapshotLoader
	interval time.Duration
	inFlight bool
	nextSeq  uint64
	ui       missioncontrol.Model
}

func newProgramModel(root string, initial panel.ViewV1, width, height int, load snapshotLoader, interval time.Duration, opts ...missioncontrol.Option) programModel {
	if load == nil {
		load = panel.Snapshot
	}
	if interval <= 0 {
		interval = refreshInterval
	}
	return programModel{
		root:     root,
		load:     load,
		interval: interval,
		ui:       missioncontrol.New(initial, width, height, opts...),
	}
}

func (p programModel) Init() tea.Cmd {
	return tea.Batch(p.ui.Init(), p.scheduleTick())
}

func (p programModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tickMsg:
		load := p.startRefresh()
		return p, tea.Batch(load, p.scheduleTick())

	case missioncontrol.RefreshRequestedMsg:
		load := p.startRefresh()
		return p, load

	case missioncontrol.SnapshotMsg:
		if !p.inFlight || msg.Seq != p.nextSeq {
			return p, nil
		}
		p.inFlight = false
	}

	next, cmd := p.ui.Update(msg)
	p.ui = next.(missioncontrol.Model)
	return p, cmd
}

func (p *programModel) startRefresh() tea.Cmd {
	if p.inFlight {
		return nil
	}
	p.nextSeq++
	p.inFlight = true
	return p.fetchSnapshotCmd(p.nextSeq)
}

func (p programModel) View() string {
	return p.ui.View()
}

func (p programModel) fetchSnapshotCmd(seq uint64) tea.Cmd {
	root := p.root
	load := p.load
	return func() tea.Msg {
		v, err := load(root)
		return missioncontrol.SnapshotMsg{Seq: seq, View: v, Err: err}
	}
}

func (p programModel) scheduleTick() tea.Cmd {
	return tea.Tick(p.interval, func(t time.Time) tea.Msg {
		return tickMsg(t)
	})
}

func resolveDimensions(widthFlag, heightFlag int, widthSet, heightSet bool) (int, int) {
	w := widthFlag
	if !widthSet {
		if cols, err := strconv.Atoi(strings.TrimSpace(os.Getenv("COLUMNS"))); err == nil && cols > 0 {
			w = cols
		}
	}
	h := heightFlag
	if !heightSet {
		if lines, err := strconv.Atoi(strings.TrimSpace(os.Getenv("LINES"))); err == nil && lines > 0 {
			h = lines
		}
	}
	return w, h
}

func main() {
	sincolor.Restaurar()
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

func printVersion(stdout io.Writer) {
	release, revision, modified := "unknown", "unknown", "unknown"
	if info, ok := debug.ReadBuildInfo(); ok {
		release = info.Main.Version
		if release == "(devel)" {
			release = "2.0.0"
		}
		for _, setting := range info.Settings {
			switch setting.Key {
			case "vcs.revision":
				revision = setting.Value
			case "vcs.modified":
				modified = setting.Value
			}
		}
	}
	fmt.Fprintf(stdout, "cthulhu %s revision=%s modified=%s\n", release, revision, modified)
}

func run(args []string, stdout, stderr io.Writer) int {
	if len(args) == 0 {
		args = []string{"hoy"}
	}
	if args[0] == "mission-control" {
		args = args[1:]
	} else if !strings.HasPrefix(args[0], "-") {
		if args[0] == "ayuda" || args[0] == "help" {
			fmt.Fprint(stdout, cli.UsoCthulhu)
			return 0
		}
		return cli.Run(args, os.Stdin, stdout, stderr)
	}
	fs := flag.NewFlagSet("cthulhu", flag.ContinueOnError)
	fs.SetOutput(stderr)
	rootFlag := fs.String("root", "", "project checkout root (defaults to current repository or directory)")
	onceFlag := fs.Bool("once", false, "render one frame to stdout and exit")
	widthFlag := fs.Int("width", 100, "initial frame width in columns")
	heightFlag := fs.Int("height", 30, "initial frame height in rows")
	versionFlag := fs.Bool("version", false, "print build revision and exit")

	if err := fs.Parse(args); err != nil {
		return 2
	}
	if fs.NArg() > 0 {
		fmt.Fprintf(stderr, "cthulhu: unexpected argument %q\n", fs.Arg(0))
		return 2
	}
	if *versionFlag {
		printVersion(stdout)
		return 0
	}

	var widthSet, heightSet bool
	fs.Visit(func(f *flag.Flag) {
		switch f.Name {
		case "width":
			widthSet = true
		case "height":
			heightSet = true
		}
	})
	width, height := resolveDimensions(*widthFlag, *heightFlag, widthSet, heightSet)

	root := *rootFlag
	if root == "" {
		if detected, err := orqdir.Root(); err == nil && detected != "" {
			root = detected
		} else {
			root = "."
		}
	}

	initial, err := panel.Snapshot(root)
	if err != nil {
		fmt.Fprintf(stderr, "cthulhu: %v\n", err)
		return 1
	}

	renderer := buildFixedRenderer(stdout)

	if *onceFlag {
		m := missioncontrol.New(initial, width, height, missioncontrol.WithRenderer(renderer))
		fmt.Fprintln(stdout, m.View())
		return 0
	}

	pm := newProgramModel(root, initial, width, height, panel.Snapshot, refreshInterval, missioncontrol.WithRenderer(renderer))
	prog := tea.NewProgram(pm, tea.WithAltScreen(), tea.WithOutput(stdout))
	if _, err := prog.Run(); err != nil {
		fmt.Fprintf(stderr, "cthulhu: %v\n", err)
		return 1
	}
	return 0
}
