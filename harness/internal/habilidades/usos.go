package habilidades

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
)

// UsosPorEncargo dice qué versiones recibió cada encargo, por huella. Falso si no se puede saber.
func UsosPorEncargo(raiz string) (map[string]map[string]bool, bool) {
	out := map[string]map[string]bool{}
	dir, err := carpeta(raiz)
	if err != nil {
		return nil, false
	}
	raw, err := os.ReadFile(filepath.Join(dir, "usos.jsonl"))
	if os.IsNotExist(err) {
		return out, true
	}
	if err != nil {
		return nil, false
	}
	for l := range bytes.Lines(raw) {
		var u uso
		if json.Unmarshal(l, &u) != nil {
			return nil, false
		}
		if out[u.Encargo] == nil {
			out[u.Encargo] = map[string]bool{}
		}
		out[u.Encargo][u.Huella] = true
	}
	return out, true
}
