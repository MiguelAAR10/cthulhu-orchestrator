package herdr

import (
	"context"
	"encoding/json"
	"fmt"
	"time"
)

// Agente es lo único que se mira de una sesión ajena: nunca su terminal ni su título.
type Agente struct {
	Nombre  string `json:"name"`
	Tipo    string `json:"agent"`
	Estado  string `json:"agent_status"`
	Carpeta string `json:"cwd"`
	Panel   string `json:"pane_id"`
	Espacio string `json:"workspace_id"`
}

// Agentes lista las sesiones abiertas. Solo lee.
func (d *Driver) Agentes(ctx context.Context) ([]Agente, error) {
	raw, err := d.correr(ctx, 3*time.Second, "agent", "list")
	if err != nil {
		return nil, err
	}
	var v struct {
		Result struct {
			Agents []Agente `json:"agents"`
		} `json:"result"`
	}
	if err = json.Unmarshal(raw, &v); err != nil {
		return nil, err
	}
	return v.Result.Agents, nil
}

// Espacio es un espacio de trabajo de herdr: su nombre visible y cuántos paneles tiene.
type Espacio struct {
	ID       string `json:"workspace_id"`
	Etiqueta string `json:"label"`
	Estado   string `json:"agent_status"`
	Paneles  int    `json:"pane_count"`
}

// Espacios lista los espacios de la sesión de herdr en uso. Solo lee.
func (d *Driver) Espacios(ctx context.Context) ([]Espacio, error) {
	raw, err := d.correr(ctx, 3*time.Second, "workspace", "list")
	if err != nil {
		return nil, err
	}
	var v struct {
		Result *struct {
			Workspaces []Espacio `json:"workspaces"`
		} `json:"result"`
	}
	if err = json.Unmarshal(raw, &v); err != nil || v.Result == nil {
		return nil, fmt.Errorf("herdr workspace list: respuesta inesperada")
	}
	return v.Result.Workspaces, nil
}

// SesionHerdr es una sesión persistente de herdr. Su carpeta y su socket no salen de aquí.
type SesionHerdr struct {
	Nombre     string
	EnMarcha   bool
	PorDefecto bool
}

// Sesiones lista las sesiones persistentes de herdr (`herdr session list --json`). Solo lee.
func (d *Driver) Sesiones(ctx context.Context) ([]SesionHerdr, error) {
	raw, err := d.correr(ctx, 3*time.Second, "session", "list", "--json")
	if err != nil {
		return nil, err
	}
	var v struct {
		Sessions *[]struct {
			Name    string `json:"name"`
			Running bool   `json:"running"`
			Default bool   `json:"default"`
		} `json:"sessions"`
	}
	if err = json.Unmarshal(raw, &v); err != nil || v.Sessions == nil {
		return nil, fmt.Errorf("herdr session list: respuesta inesperada")
	}
	out := make([]SesionHerdr, 0, len(*v.Sessions))
	for _, x := range *v.Sessions {
		out = append(out, SesionHerdr{x.Name, x.Running, x.Default})
	}
	return out, nil
}

// SesionEnUso es la sesión a la que hablan las consultas: la del panel, o la de por defecto.
func (d *Driver) SesionEnUso() string { return d.Entorno("HERDR_SESSION") }
