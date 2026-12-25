package mapa

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"orq/internal/orqdir"
)

// Vinculo une una misión con una función del mapa por su ID estable. Lo propone Go cuando una misión
// entregada declara su función; cuenta solo cuando el responsable lo adopta.
type Vinculo struct {
	Mision      string    `json:"mision"`
	Funcion     string    `json:"funcion"`
	Estado      string    `json:"estado"` // propuesto o vigente
	Procedencia string    `json:"procedencia"`
	Fecha       time.Time `json:"fecha,omitzero"`
}

// Declarada es lo que dice la tarjeta de una misión entregada: su función, por ID o por nombre.
type Declarada struct {
	Mision, Funcion string
}

// resolver da el ID de la función que nombra la tarjeta, o vacío si no es de este mapa.
func (m Mapa) resolver(nombre string) string {
	for _, f := range m.Funciones {
		if f.ID == nombre {
			return f.ID
		}
	}
	hallada := ""
	for _, f := range m.Funciones {
		if strings.EqualFold(strings.TrimSpace(f.Nombre), strings.TrimSpace(nombre)) {
			if hallada != "" {
				return "" // dos con el mismo nombre: no se adivina
			}
			hallada = f.ID
		}
	}
	return hallada
}

// Enlazar devuelve una copia del mapa con los vínculos vigentes sumados a sus funciones, y los que
// faltan por adoptar. Un vínculo propuesto no cuenta en el avance.
func Enlazar(m Mapa, declaradas []Declarada, vigentes []Vinculo) (Mapa, []Vinculo) {
	out := m
	out.Funciones = slices.Clone(m.Funciones)
	suya := func(f Funcion, mision string) bool { return slices.Contains(f.Misiones, mision) }
	for _, v := range vigentes {
		for i := range out.Funciones {
			if f := &out.Funciones[i]; f.ID == v.Funcion && !suya(*f, v.Mision) {
				f.Misiones = append(slices.Clone(f.Misiones), v.Mision)
			}
		}
	}
	propuestos := []Vinculo{}
	for _, d := range declaradas {
		id := out.resolver(d.Funcion)
		i := slices.IndexFunc(out.Funciones, func(f Funcion) bool { return f.ID == id })
		if id == "" || i < 0 || suya(out.Funciones[i], d.Mision) || slices.ContainsFunc(propuestos, func(v Vinculo) bool { return v.Mision == d.Mision && v.Funcion == id }) {
			continue
		}
		propuestos = append(propuestos, Vinculo{Mision: d.Mision, Funcion: id, Estado: Propuesto, Procedencia: fmt.Sprintf("la tarjeta de la misión declara «%s»", d.Funcion)})
	}
	return out, propuestos
}

func rutaVinculos(raiz string) (string, error) {
	dir, err := sitio(raiz)
	return filepath.Join(dir, "vinculos.json"), err
}

// Vinculos son los adoptados por el responsable.
func Vinculos(raiz string) ([]Vinculo, error) {
	p, err := rutaVinculos(raiz)
	if err != nil {
		return nil, err
	}
	raw, err := leerArchivo(p, 4<<20)
	if os.IsNotExist(err) {
		return []Vinculo{}, nil
	}
	var vs []Vinculo
	if err == nil {
		err = json.Unmarshal(raw, &vs)
	}
	if err != nil {
		return nil, errors.New("vínculos de misiones ilegibles")
	}
	return vs, nil
}

// AdoptarVinculo lo hace vigente. Quien llama ya comprobó que lo decide el responsable y que la
// función está en el mapa adoptado.
func AdoptarVinculo(raiz, mision, funcion string) error {
	if !misionValida.MatchString(mision) || !idValido.MatchString(funcion) {
		return errors.New("misión o función inválida")
	}
	p, err := rutaVinculos(raiz)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(p), 0o700); err != nil {
		return err
	}
	soltar, err := orqdir.Candado(p)
	if err != nil {
		return err
	}
	defer soltar()
	vs, err := Vinculos(raiz)
	if err != nil {
		return err
	}
	if slices.ContainsFunc(vs, func(v Vinculo) bool { return v.Mision == mision && v.Funcion == funcion }) {
		return errors.New("ese vínculo ya está adoptado")
	}
	vs = append(vs, Vinculo{Mision: mision, Funcion: funcion, Estado: Vigente, Procedencia: "adoptado por el responsable", Fecha: time.Now().UTC()})
	raw, err := json.MarshalIndent(vs, "", " ")
	if err != nil {
		return err
	}
	return orqdir.WriteAtomic(p, raw)
}
