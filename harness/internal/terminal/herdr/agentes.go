package herdr

import (
	"context"
	"encoding/json"
	"time"
)

// Agente es lo único que se mira de una sesión ajena: nunca su terminal ni su título.
type Agente struct {
	Nombre  string `json:"name"`
	Tipo    string `json:"agent"`
	Estado  string `json:"agent_status"`
	Carpeta string `json:"cwd"`
	Panel   string `json:"pane_id"`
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
