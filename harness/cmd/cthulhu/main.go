// cthulhu opens Mission Control, the Founder's read-only terminal app for Cthulhu.
package main

import (
	"flag"
	"fmt"
	"io"
	"os"
	"time"

	tea "github.com/charmbracelet/bubbletea"

	"orq/internal/missioncontrol"
	"orq/internal/orqdir"
	"orq/internal/panel"
)

const refreshInterval = 5 * time.Second

type tickMsg time.Time

type snapshotLoader func(root string) (panel.ViewV1, error)

type programModel struct {
	root     string
	load     snapshotLoader
	interval time.Duration
	ui       missioncontrol.Model
}

func newProgramModel(root string, initial panel.ViewV1, width, height int, load snapshotLoader, interval time.Duration) programModel {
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
		ui:       missioncontrol.New(initial, width, height),
	}
}

func (p programModel) Init() tea.Cmd {
	return tea.Batch(p.ui.Init(), p.scheduleTick())
}

func (p programModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg.(type) {
	case tickMsg:
		return p, tea.Batch(p.fetchSnapshotCmd(), p.scheduleTick())
	case missioncontrol.RefreshRequestedMsg:
		return p, p.fetchSnapshotCmd()
	}

	next, cmd := p.ui.Update(msg)
	p.ui = next.(missioncontrol.Model)
	return p, cmd
}

func (p programModel) View() string {
	return p.ui.View()
}

func (p programModel) fetchSnapshotCmd() tea.Cmd {
	root := p.root
	load := p.load
	return func() tea.Msg {
		v, err := load(root)
		return missioncontrol.SnapshotMsg{View: v, Err: err}
	}
}

func (p programModel) scheduleTick() tea.Cmd {
	return tea.Tick(p.interval, func(t time.Time) tea.Msg {
		return tickMsg(t)
	})
}

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

func run(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("cthulhu", flag.ContinueOnError)
	fs.SetOutput(stderr)
	rootFlag := fs.String("root", "", "project checkout root (defaults to current repository or directory)")
	onceFlag := fs.Bool("once", false, "render one frame to stdout and exit")
	widthFlag := fs.Int("width", 100, "initial frame width in columns")
	heightFlag := fs.Int("height", 30, "initial frame height in rows")

	if err := fs.Parse(args); err != nil {
		return 2
	}
	if fs.NArg() > 0 {
		fmt.Fprintf(stderr, "cthulhu: unexpected argument %q\n", fs.Arg(0))
		return 2
	}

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

	if *onceFlag {
		m := missioncontrol.New(initial, *widthFlag, *heightFlag)
		fmt.Fprintln(stdout, m.View())
		return 0
	}

	pm := newProgramModel(root, initial, *widthFlag, *heightFlag, panel.Snapshot, refreshInterval)
	prog := tea.NewProgram(pm, tea.WithAltScreen(), tea.WithOutput(stdout))
	if _, err := prog.Run(); err != nil {
		fmt.Fprintf(stderr, "cthulhu: %v\n", err)
		return 1
	}
	return 0
}
