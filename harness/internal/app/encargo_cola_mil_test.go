package app

import (
	"cmp"
	"encoding/json"
	"fmt"
	"maps"
	"math/rand/v2"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"orq/internal/diario"
)

// colaSintetica clona un encargo aprobado n-1 veces, cada uno con su propia ruta (y uno de cada
// diez chocando con el anterior), sin pasar por git ni por el modelo.
func colaSintetica(t *testing.T, n int) (Encargos, []string) {
	t.Helper()
	s, e := encargoPrueba(t, "")
	aprobarPrueba(t, s, e)
	raw, err := os.ReadFile(filepath.Join(e.dir, "propuesta.json"))
	if err != nil {
		t.Fatal(err)
	}
	eventos, err := diario.Leer(diario.Ruta(e.dir))
	if err != nil {
		t.Fatal(err)
	}
	ids := []string{e.ID}
	for i := 1; i < n; i++ {
		id := fmt.Sprintf("%012x", i)
		ruta := fmt.Sprintf("f%d", i-i%10/9) // el 9, 19, 29… comparten ruta con el anterior
		propia := []byte(strings.Replace(string(raw), `"toca":["dato"]`, `"toca":["`+ruta+`"]`, 1))
		dir := s.dir(id)
		if err = os.MkdirAll(dir, 0700); err != nil {
			t.Fatal(err)
		}
		if err = os.WriteFile(filepath.Join(dir, "propuesta.json"), propia, 0600); err != nil {
			t.Fatal(err)
		}
		for _, v := range eventos {
			v.Op = huellaEncargo(id, propia)
			if err = diario.Anotar(diario.Ruta(dir), v); err != nil {
				t.Fatal(err)
			}
		}
		ids = append(ids, id)
	}
	return s, ids
}

// Cuando todos los motores piden sitio en la misma vuelta, los diarios se leen unas pocas veces,
// no una por motor: antes eran tantas lecturas completas como encargos esperando.
func TestColaUnaVueltaLeePocasVeces(t *testing.T) {
	s, ids := colaSintetica(t, 40)
	antes := lecturasCola.Load()
	for _, id := range ids {
		e, err := s.leer(id)
		if err != nil {
			t.Fatal(err)
		}
		if _, err = s.entrar(&e); err != nil {
			t.Fatal(err)
		}
	}
	if n := lecturasCola.Load() - antes; n > 6 {
		t.Fatalf("%d lecturas completas de la cola para %d motores", n, len(ids))
	}
}

// Mide una ronda de la cola con muchos encargos esperando: cada motor pide sitio una vez.
// Solo corre con CTHULHU_COLA_N (por ejemplo 1000): es una medición, no una prueba rápida.
func TestColaRondaConMuchosEncargos(t *testing.T) {
	n, _ := strconv.Atoi(os.Getenv("CTHULHU_COLA_N"))
	if n == 0 {
		t.Skip("define CTHULHU_COLA_N para medir")
	}
	s, ids := colaSintetica(t, n)
	rondas, _ := strconv.Atoi(os.Getenv("CTHULHU_COLA_RONDAS"))
	for ronda := 1; ronda <= max(rondas, 1); ronda++ {
		inicio, dentro := time.Now(), 0
		for _, id := range ids {
			e, err := s.leer(id)
			if err != nil {
				t.Fatal(err)
			}
			ok, err := s.entrar(&e)
			if err != nil {
				t.Fatal(err)
			}
			if ok {
				dentro++
			}
		}
		t.Logf("%d encargos, ronda %d: %s, entraron %d", n, ronda, time.Since(inicio).Round(time.Millisecond), dentro)
	}
	cola, err := s.Cola()
	if err != nil || len(cola.EnMarcha) == 0 || len(cola.EnMarcha)+len(cola.Esperan) != n {
		t.Fatalf("%v en marcha %d, esperan %d", err, len(cola.EnMarcha), len(cola.Esperan))
	}
}

// repartirAntes es el reparto de antes, que recorría todos los de delante para cada uno.
func repartirAntes(todos []EstadoEncargo, aLaVez int, ahora time.Time) map[string]cupo {
	var delante, cola []EstadoEncargo
	for _, e := range todos {
		switch {
		case e.turno:
			delante = append(delante, e)
		case !e.espera.IsZero():
			cola = append(cola, e)
		}
	}
	slices.SortFunc(cola, func(a, b EstadoEncargo) int {
		return cmp.Or(a.rango(ahora)-b.rango(ahora), a.espera.Compare(b.espera), strings.Compare(a.ID, b.ID))
	})
	dentro := len(delante)
	out := map[string]cupo{}
	for i, e := range cola {
		c := cupo{puesto: i + 1, motivo: choque(e, delante)}
		if c.motivo == "" {
			if dentro++; dentro > aLaVez {
				c.motivo = fmt.Sprintf("caben %d a la vez y hay %d por delante", aLaVez, len(delante))
			}
		}
		out[e.ID] = c
		delante = append(delante, e)
	}
	return out
}

// El índice da exactamente el mismo reparto, con sus motivos, que recorrerlos todos.
func TestColaIndiceIgualQueRecorrer(t *testing.T) {
	rutas := []string{"a", "a/b", "a/b/c", "a/bc", "b", "b/x", "c", "c/d/e"}
	r := rand.New(rand.NewPCG(1, 2))
	ahora := time.Now()
	for vuelta := range 2000 {
		var todos []EstadoEncargo
		for i := range 1 + r.IntN(12) {
			e := EstadoEncargo{ID: fmt.Sprintf("%02d", i), Prioridad: prioridades[r.IntN(3)], espera: ahora.Add(-time.Duration(r.IntN(100)) * time.Minute)}
			e.Propuesta.Titulo, e.Propuesta.Config.EsperaS = e.ID, 3600
			for range 1 + r.IntN(3) {
				e.Propuesta.Toca = append(e.Propuesta.Toca, rutas[r.IntN(len(rutas))])
			}
			switch r.IntN(6) {
			case 0:
				e.turno, e.espera = true, time.Time{}
			case 1:
				e.espera = time.Time{}
			case 2:
				if r.IntN(4) == 0 {
					e = EstadoEncargo{ID: e.ID, ilegible: true, turno: true}
				}
			}
			todos = append(todos, e)
		}
		n := 1 + r.IntN(3)
		if got, want := repartir(todos, n, ahora), repartirAntes(todos, n, ahora); !maps.Equal(got, want) {
			t.Fatalf("vuelta %d: %+v\nesperaba %+v", vuelta, got, want)
		}
	}
}

// Con una proyección vieja que da por candidatos a dos que tocan lo mismo, entra uno solo.
func TestColaProyeccionViejaNoDejaEntrarADosQueChocan(t *testing.T) {
	s, uno := encargoPrueba(t, "")
	aprobarPrueba(t, s, uno)
	dos := otroEncargo(t, s, "dato", "")
	raw, _ := json.Marshal(proyeccionCola{Version: s.versionCola(), Hecha: time.Now(), ALaVez: 2, Candidatos: map[string]bool{uno.ID: true, dos.ID: true}})
	if err := os.WriteFile(s.rutaProyeccion(), raw, 0600); err != nil {
		t.Fatal(err)
	}
	dentro := 0
	for _, id := range []string{dos.ID, uno.ID} {
		e, _ := s.leer(id)
		ok, err := s.entrar(&e)
		if err != nil {
			t.Fatal(err)
		}
		if ok {
			dentro++
		}
	}
	if dentro != 1 {
		t.Fatalf("entraron %d que cambian lo mismo", dentro)
	}
}
