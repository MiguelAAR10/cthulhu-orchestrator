package panel

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"syscall"

	"orq/internal/config"
	"orq/internal/ticket"
)

type ticketRecord struct {
	path, title string
	status      Sourced[*string]
	draftReady  bool
}

// Keep the bounded reads here in step with config.OwnerDe. The paths and default
// come from config, and the meaning of a ready approval comes from ticket.Check.
func readOwner(projectConfig string) (string, error) {
	owner := config.OwnerDefecto
	for _, path := range []string{config.RutaUsuario(), projectConfig} {
		if path == "" {
			continue
		}
		var layer struct {
			Owner *string `json:"owner"`
		}
		err := leerJSON(path, &layer)
		if os.IsNotExist(err) {
			continue
		}
		if err != nil {
			return "", err
		}
		if layer.Owner != nil {
			owner = strings.TrimSpace(*layer.Owner)
			if owner == "" {
				return "", errors.New("empty Owner")
			}
		}
	}
	return owner, nil
}

func readTickets(root, projectConfig string, blockedProjectConfig bool, ownerAt func(string) (string, error)) []ticketRecord {
	paths, err := archivosAcotados(filepath.Join(root, "tickets"), ".md")
	if err != nil {
		return nil
	}
	owner, ownerErr := ownerAt(projectConfig)
	if blockedProjectConfig {
		ownerErr = syscall.ELOOP
	}
	records := []ticketRecord{}
	for _, filename := range paths {
		raw, err := leerAcotado(filename, MaxArchivo)
		if err != nil {
			continue
		}
		path := "tickets/" + filepath.Base(filename)
		title, _ := strings.CutPrefix(primeraLinea(string(raw)), "# ")
		check := ticket.Check(string(raw), ticket.Opciones{Owner: owner})
		records = append(records, ticketRecord{
			path: path, title: title, status: ticketStatus(path, check, ownerErr),
			draftReady: check.Estado == "draft" && check.Completo(),
		})
	}
	if len(paths) != 0 && len(records) == 0 {
		return nil
	}
	return records
}

func ticketStatus(path string, check ticket.Resultado, ownerErr error) Sourced[*string] {
	source := path + "#Status"
	if check.Estado == "approved" && (ownerErr != nil || !check.Listo()) {
		return textValue("stale", source+" (revision)")
	}
	return textValue(check.Estado, source)
}

func ticketNumber(path string) string {
	name := filepath.Base(path)
	if len(name) >= 5 && (name[2] == '-' || name[2:] == ".md") && validTicketNumber(name[:2]) {
		return name[:2]
	}
	return ""
}

func validTicketNumber(nn string) bool {
	return len(nn) == 2 && nn[0] >= '0' && nn[0] <= '9' && nn[1] >= '0' && nn[1] <= '9'
}

func ticketsByNumber(records []ticketRecord) map[string]ticketRecord {
	index := make(map[string]ticketRecord)
	for _, row := range records {
		if nn := ticketNumber(row.path); nn != "" {
			if _, duplicate := index[nn]; duplicate {
				index[nn] = ticketRecord{}
			} else {
				index[nn] = row
			}
		}
	}
	return index
}
