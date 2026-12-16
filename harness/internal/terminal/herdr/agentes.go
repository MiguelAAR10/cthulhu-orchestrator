package herdr

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"regexp"
	"strings"

	"orq/internal/terminal"
)

type AgenteObservado struct {
	Workspace, Pane, Agent, Status string
	Terminal, Session, Cwd         string
	StateSeq, CompletionSeq        *uint64
	Ready, LaunchPending           bool
}

// interactive_ready describes managed launches. Herdr checks the foreground
// process at submission for managed and hand-launched agents alike.
func (a AgenteObservado) ListoParaAviso() bool {
	return a.Terminal != "" && !a.LaunchPending &&
		(a.Ready || a.Agent == "codex" || a.Agent == "claude") &&
		(a.Status == "idle" || a.Status == "done")
}

type agenteHerdr struct {
	Workspace  string  `json:"workspace_id"`
	Pane       string  `json:"pane_id"`
	Terminal   string  `json:"terminal_id"`
	Agent      string  `json:"agent"`
	Status     string  `json:"agent_status"`
	State      *uint64 `json:"state_change_seq"`
	Completion *uint64 `json:"completion_seq"`
	Cwd        string  `json:"cwd"`
	Ready      bool    `json:"interactive_ready"`
	Pending    bool    `json:"launch_pending"`
	Session    *struct {
		Agent, Kind, Value string
	} `json:"agent_session"`
}

func (row agenteHerdr) sessionDigest() string {
	if row.Session == nil || row.Session.Agent != row.Agent || row.Session.Value == "" {
		return ""
	}
	sum := sha256.Sum256([]byte(row.Session.Kind + "\x00" + row.Session.Value))
	return hex.EncodeToString(sum[:])
}

var (
	workspaceID = regexp.MustCompile(`^w[A-Za-z0-9]+$`)
	paneID      = regexp.MustCompile(`^w[A-Za-z0-9]+:p[A-Za-z0-9]+$`)
	agentKind   = regexp.MustCompile(`^[a-z][a-z0-9_-]{0,63}$`)
)

func PanelValido(pane string) bool { return len(pane) <= 64 && paneID.MatchString(pane) }

// EspacioActual uses the caller's pane context, never the focused workspace.
func (d *Driver) EspacioActual() string {
	workspace := d.Entorno("HERDR_WORKSPACE_ID")
	if !d.Dentro() || len(workspace) > 32 || !workspaceID.MatchString(workspace) ||
		!strings.HasPrefix(d.PanelActual(), workspace+":") {
		return ""
	}
	return workspace
}

// Agentes exposes only the current workspace's typed metadata. Titles, names,
// tokens and raw native session references never leave the adapter.
func (d *Driver) Agentes(ctx context.Context) ([]AgenteObservado, error) {
	workspace := d.EspacioActual()
	if workspace == "" {
		return nil, errors.New("no se conoce el espacio de Herdr del invocador")
	}
	out, err := d.correr(ctx, LimiteLlamada, "agent", "list")
	if err != nil {
		return nil, errors.New("Herdr no respondió a la consulta de agentes")
	}
	var response struct {
		Error  json.RawMessage
		Result struct{ Agents []json.RawMessage }
	}
	if json.Unmarshal(out, &response) != nil || response.Error != nil || response.Result.Agents == nil {
		return nil, errors.New("respuesta de Herdr inválida")
	}

	var agents []AgenteObservado
	var partial error
	seen := make(map[string]bool)
	for _, raw := range response.Result.Agents {
		var scope struct {
			Workspace string `json:"workspace_id"`
		}
		if json.Unmarshal(raw, &scope) != nil || !workspaceID.MatchString(scope.Workspace) {
			partial = errors.New("Herdr devolvió agentes sin un espacio válido")
			continue
		}
		if scope.Workspace != workspace {
			continue
		}
		var row agenteHerdr
		if json.Unmarshal(raw, &row) != nil || !PanelValido(row.Pane) ||
			!strings.HasPrefix(row.Pane, workspace+":") || seen[row.Pane] ||
			row.Agent != "" && !agentKind.MatchString(row.Agent) {
			partial = errors.New("Herdr devolvió datos inválidos de un panel")
			continue
		}
		seen[row.Pane] = true
		if row.Agent == "" {
			continue
		}
		switch row.Status {
		case "working", "blocked", "idle", "done", "unknown":
		default:
			row.Status = "unknown"
			partial = errors.New("Herdr devolvió un estado de agente desconocido")
		}
		agents = append(agents, AgenteObservado{workspace, row.Pane, row.Agent, row.Status,
			row.Terminal, row.sessionDigest(), row.Cwd, row.State, row.Completion, row.Ready, row.Pending})
	}
	return agents, partial
}

var ErrAvisoRechazado = errors.New("Herdr rechazó el aviso antes de enviarlo")

// AvisarConfirmado uses the same submission as Avisar, with typed outcomes and
// no raw provider output in errors.
func (d *Driver) AvisarConfirmado(ctx context.Context, target AgenteObservado, text string) error {
	out, err := d.avisar(ctx, target.Pane, text)
	if errors.Is(err, terminal.ErrDesconocido) {
		return terminal.ErrDesconocido
	}
	var response struct {
		Result struct {
			Type  string
			Agent agenteHerdr
		}
		Error *struct{ Code string }
	}
	if json.Unmarshal(out, &response) == nil {
		if response.Error != nil {
			switch response.Error.Code {
			case "agent_blocked", "agent_not_found", "agent_not_ready", "pane_not_found":
				return ErrAvisoRechazado
			}
		}
		a := response.Result.Agent
		session := a.sessionDigest()
		if err == nil && response.Error == nil && response.Result.Type == "agent_prompted" &&
			a.Pane == target.Pane && a.Workspace == target.Workspace &&
			(target.Terminal == "" || a.Terminal == target.Terminal) &&
			(a.Agent == "" || a.Agent == target.Agent) &&
			(target.Session == "" || session == "" || session == target.Session) {
			return nil
		}
	}
	return terminal.ErrDesconocido
}
