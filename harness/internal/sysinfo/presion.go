package sysinfo

import (
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

// Presion es la PSI de Linux (/proc/pressure): el porcentaje de tiempo, en los últimos 10 s, en que
// alguna tarea esperó por CPU, memoria o E/S (línea «some», campo avg10). Es mejor señal que la carga
// media: no mezcla la espera de disco con la de CPU y reacciona en segundos, no en un minuto.
type Presion struct {
	Disponible bool    // false en contenedores o kernels sin PSI: la señal se ignora
	CPU        float64 // some avg10, en %
	Memoria    float64 // some avg10, en %
	ES         float64 // some avg10, en %
}

// LeerPresionDe lee proc/pressure/{cpu,memory,io}. Si falta el archivo de memoria, PSI no está
// disponible y no es un error: la decisión sigue con la carga, la RAM y la CPU.
func LeerPresionDe(proc string) Presion {
	leer := func(nombre string) (float64, bool) {
		raw, err := os.ReadFile(filepath.Join(proc, "pressure", nombre))
		if err != nil {
			return 0, false
		}
		v, err := SomeAvg10(string(raw))
		return v, err == nil
	}
	var p Presion
	if p.Memoria, p.Disponible = leer("memory"); !p.Disponible {
		return Presion{}
	}
	p.CPU, _ = leer("cpu")
	p.ES, _ = leer("io")
	return p
}

// SomeAvg10 extrae avg10 de la línea «some» de un archivo PSI:
//
//	some avg10=1.53 avg60=0.87 avg300=0.40 total=123456
//	full avg10=0.00 avg60=0.00 avg300=0.00 total=0
func SomeAvg10(texto string) (float64, error) {
	for _, l := range strings.Split(texto, "\n") {
		fs := strings.Fields(l)
		if len(fs) == 0 || fs[0] != "some" {
			continue
		}
		for _, f := range fs[1:] {
			if v, ok := strings.CutPrefix(f, "avg10="); ok {
				return strconv.ParseFloat(v, 64)
			}
		}
	}
	return 0, fmt.Errorf("PSI sin línea some avg10: %q", texto)
}
