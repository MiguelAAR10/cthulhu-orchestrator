package cli

import _ "embed"

// ayudaPage explica cómo se usa. Dice lo mismo que docs/GUIA.md.
//
//go:embed studio_ayuda.html.tmpl
var ayudaPage string
