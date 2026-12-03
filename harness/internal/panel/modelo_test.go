package panel

import (
	"bytes"
	"encoding/json"
	"flag"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	"orq/internal/plan"
	"orq/internal/slice"
)

var actualizar = flag.Bool("update", false, "rewrite the golden files")

// ahora is fixed so the goldens never depend on the clock.
var ahora = time.Date(2026, 11, 20, 4, 49, 0, 0, time.UTC)

func fixture(t *testing.T) Vista {
	t.Helper()
	f, _ := Leer(filepath.Join("testdata", "orq"))
	f.Binario, f.Slug = "orq2", "real-estate-fixture"
	return Construir(f, ahora)
}

func golden(t *testing.T, nombre string, got []byte) {
	t.Helper()
	p := filepath.Join("testdata", nombre)
	if *actualizar {
		if err := os.WriteFile(p, got, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	want, err := os.ReadFile(p)
	if err != nil {
		t.Fatalf("%v (run go test ./internal/panel -update)", err)
	}
	if !bytes.Equal(got, want) {
		t.Fatalf("%s changed; diff it or rerun with -update\n%s", nombre, got)
	}
}

func JSONDe(t *testing.T, v Vista) []byte {
	t.Helper()
	raw, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	return append(raw, '\n')
}

func TestVistaGolden(t *testing.T) {
	golden(t, "vista.golden.json", JSONDe(t, fixture(t)))
}

func TestJSONIdaYVuelta(t *testing.T) {
	v := fixture(t)
	var back Vista
	if err := json.Unmarshal(JSONDe(t, v), &back); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(v, back) {
		t.Fatal("Vista does not survive a JSON round trip")
	}
	if back.Esquema != 1 {
		t.Fatalf("esquema %d", back.Esquema)
	}
}

func columnaDeTarjeta(v Vista, nn string) []string {
	var cols []string
	for _, c := range v.Proyectos[0].Columnas {
		for _, k := range c.Tarjetas {
			if k.NN == nn {
				cols = append(cols, c.ID)
			}
		}
	}
	return cols
}

func TestColumnasDelFixture(t *testing.T) {
	v := fixture(t)
	want := map[string]string{
		"01": ColAprobacion, "02": ColBloqueado, "03": ColDecision, "04": ColSinDato,
		"05": ColConstruccion, "06": ColCerrando, "07": ColCerrado, "08": ColCerrado, "09": ColHistoria,
	}
	for nn, col := range want {
		if got := columnaDeTarjeta(v, nn); len(got) != 1 || got[0] != col {
			t.Errorf("S-%s in %v, want [%s]", nn, got, col)
		}
	}
	var ids []string
	for _, c := range v.Proyectos[0].Columnas {
		ids = append(ids, c.ID)
	}
	if strings.Join(ids, ",") != "historia,aprobacion,construccion,bloqueado,decision,cerrando,cerrado,sin_dato" {
		t.Fatalf("column order %v", ids)
	}
}

func TestCadaSliceUnaColumna(t *testing.T) {
	// A slice open again after a closed record is shown once, as open; a story with a slice is not repeated.
	f := Fuentes{
		Slices:    []slice.Estado{{NN: "01", Fase: slice.Implementando}, {NN: "02", Fase: slice.Verificado}},
		Registros: []slice.Registro{{NN: "01", Result: "rechazado"}, {NN: "03", Result: "aceptado"}, {NN: "03", Intento: 2, Result: "aceptado"}},
		Canal:     []LineaCanal{{Tipo: "historia", Texto: "STORY S-01"}, {Tipo: "historia", Texto: "STORY S-03"}, {Tipo: "historia", Texto: "STORY S-04"}, {Tipo: "historia", Texto: "STORY S-04 again"}},
	}
	v := Construir(f, ahora)
	for _, nn := range []string{"01", "02", "03", "04"} {
		if got := columnaDeTarjeta(v, nn); len(got) != 1 {
			t.Errorf("S-%s in %d columns: %v", nn, len(got), got)
		}
	}
}

func TestFaseDesconocida(t *testing.T) {
	v := Construir(Fuentes{Slices: []slice.Estado{{NN: "07", Fase: "NUEVA_FASE"}}}, ahora)
	if got := columnaDeTarjeta(v, "07"); len(got) != 1 || got[0] != ColSinDato {
		t.Fatalf("unknown phase went to %v", got)
	}
	v = Construir(Fuentes{Slices: []slice.Estado{{NN: "07", Fase: slice.Implementando}}}, ahora)
	for _, c := range v.Proyectos[0].Columnas {
		if c.ID == ColSinDato {
			t.Fatal("empty Sin dato column is shown")
		}
	}
}

func TestSinDatoNuncaCero(t *testing.T) {
	v := Construir(Fuentes{Slices: []slice.Estado{{NN: "01", Fase: slice.Implementando, Titulo: "x"}}}, ahora)
	k := v.Proyectos[0].Columnas[2].Tarjetas[0]
	for nombre, d := range map[string]Dato{"dificultad": k.Dificultad, "tiempo": k.Tiempo, "estimado": k.Estimado, "por_que": k.PorQue, "sha_rojo": k.Evidencia.SHARojo} {
		if d.Sabe || d.Texto() != SinDato {
			t.Errorf("%s = %+v, want sin dato", nombre, d)
		}
	}
	if k.Datos.Texto() != "sin recibo" || k.Evidencia.Recibo != nil {
		t.Errorf("datos %+v", k.Datos)
	}
	// Uncounted receipt: counts stay sin dato, never 0.
	v = Construir(Fuentes{Slices: []slice.Estado{{NN: "01", Fase: slice.Verificado, Test: "t.py", Recibo: &slice.Recibo{Resultado: "paso"}}}}, ahora)
	r := v.Proyectos[0].Columnas[4].Tarjetas[0].Evidencia.Recibo
	if r.Ejecutados.Sabe || r.Fallidos.Sabe || r.Ejecutados.Texto() != SinDato {
		t.Fatalf("uncounted receipt shows counts: %+v", r)
	}
	if !r.Exit.Sabe || r.Exit.Valor != "0" {
		t.Fatalf("a recorded exit 0 is a fact: %+v", r.Exit)
	}
	raw, _ := json.Marshal(v)
	if strings.Contains(string(raw), `"ejecutados":0`) {
		t.Fatal("a bare 0 in the JSON")
	}
}

func TestDificultadYPasos(t *testing.T) {
	f := Fuentes{
		Slices: []slice.Estado{{NN: "01", Fase: slice.Implementando, SHARojo: "abc",
			Tarjeta: &slice.Tarjeta{Lista: ahora, Aprobada: ahora}}},
		Planes: map[string]plan.Plan{"01": {Debatido: true, Tareas: []plan.Tarea{{ID: "T1", Dificultad: "media", Estado: "hecha"}, {ID: "T2", Dificultad: "alta"}}}},
		Canal:  []LineaCanal{{Tipo: "historia", Attempt: "S-01/a1", Texto: "x"}},
	}
	k := Construir(f, ahora).Proyectos[0].Columnas[2].Tarjetas[0]
	if k.Dificultad.Texto() != "alta" {
		t.Errorf("dificultad %+v", k.Dificultad)
	}
	var est []string
	for _, p := range k.Pasos {
		est = append(est, p.Estado)
	}
	if strings.Join(est, ",") != "ok,ok,ok,ok,ok,now,no,no" || k.Pasos[5].Nota != "1/2 hechas" {
		t.Fatalf("pasos %+v", k.Pasos)
	}
	if strings.Join(k.Comandos, "|") != "orq2 slice estado" {
		t.Fatalf("comandos %v", k.Comandos)
	}
}

func TestCerradoMuestraTreinta(t *testing.T) {
	var rs []slice.Registro
	for i := 0; i < 45; i++ {
		rs = append(rs, slice.Registro{NN: string(rune('A'+i/26)) + string(rune('a'+i%26)), Result: "aceptado", Cerrado: ahora.Add(time.Duration(i) * time.Minute)})
	}
	v := Construir(Fuentes{Registros: rs}, ahora)
	for _, c := range v.Proyectos[0].Columnas {
		if c.ID == ColCerrado && (len(c.Tarjetas) != 30 || c.Mas != 15 || c.Tarjetas[0].NN != rs[44].NN) {
			t.Fatalf("cerrado %d shown, %d more, first %s", len(c.Tarjetas), c.Mas, c.Tarjetas[0].NN)
		}
	}
}

func TestDuracion(t *testing.T) {
	for d, want := range map[time.Duration]string{45 * time.Minute: "45m", 125 * time.Minute: "2h05m", 50 * time.Hour: "2d02h", -time.Minute: "0m"} {
		if got := Duracion(d); got != want {
			t.Errorf("%v = %s, want %s", d, got, want)
		}
	}
}
