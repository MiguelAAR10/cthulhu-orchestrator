package ticket

import "errors"

// Capacidad is one external skill the entry uses. Stub for the red tests; implemented next.
type Capacidad struct{}

// LeerCapacidades parses skills/cthulhu/capacidades.json. Stub for the red tests.
func LeerCapacidades(raw []byte) ([]Capacidad, error) { return nil, errors.New("not implemented") }
