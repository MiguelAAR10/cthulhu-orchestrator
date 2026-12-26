package cli

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	"orq/internal/discovery"
	"orq/internal/mapa"
	"orq/internal/orqdir"
)

const mapaAvisos = `{"producto":{"nombre":"Avisos","que":"Avisa a recepción","citas":["avisos.go:1"]},
"componentes":[{"id":"avisos","nombre":"Avisos","proposito":"Envía avisos","rutas":["avisos.go"]}],
"reglas":[{"id":"acuse-obligatorio","texto":"Un aviso exige acuse","componente":"avisos","codigo":["avisos.go:2"]}],
"funciones":[{"id":"avisar-recepcion","nombre":"Avisar a recepción","proposito":"Que recepción sepa","componentes":["avisos"],"reglas":["acuse-obligatorio"]},
 {"id":"panel","nombre":"Panel","proposito":"Ver avisos","componentes":["avisos"],"depende_de":["avisar-recepcion"]}]}`

const reunionAvisos = `Reunión con recepción, 24 de diciembre.
Marta: queremos que el aviso cuente como entregado aunque nadie lo confirme.
Pablo: no sabemos cuántos avisos se pierden hoy.
`

// De una reunión a una decisión: lo que contradice una decisión adoptada queda en disputa con las dos
// fuentes y la decisión no cambia; una cita inventada se descarta; si el original cambia, sus
// afirmaciones quedan pendientes; y una sesión nueva lo ve todo con brain ver y retomar.
func TestBrainDeUnaReunionAUnaDecision(t *testing.T) {
	brain := entornoBrain(t)
	dir := repoConBrain(t, "demo")
	debe := func(want int, entrada string, args ...string) string {
		t.Helper()
		out, code := brain(entrada, args...)
		if code != want {
			t.Fatalf("%v: exit %d %s", args, code, out)
		}
		return out
	}
	raiz, err := orqdir.Root()
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile("avisos.go", []byte("package avisos\nfunc Acuse() bool { return true }\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	gitT(t, ".", "add", ".")
	gitT(t, ".", "-c", "user.name=t", "-c", "user.email=t@example.org", "commit", "-qm", "avisos")
	archivoMapa := filepath.Join(t.TempDir(), "mapa.json")
	os.WriteFile(archivoMapa, []byte(mapaAvisos), 0o600)
	v, err := mapa.Proponer(context.Background(), raiz, archivoMapa)
	if err == nil {
		_, err = mapa.Adoptar(raiz, v.Huella)
	}
	if err != nil {
		t.Fatal(err)
	}
	debe(0, notaValida, "anotar")
	debe(0, "sí\n", "adoptar", "acuse")
	nota, _ := os.ReadFile(filepath.Join(dir, "notes", "acuse.md"))

	var prompt string
	antes := preguntarEscriba
	t.Cleanup(func() { preguntarEscriba = antes })
	preguntarEscriba = func(modelo, p string, _ map[string]string, tope string) (string, error) {
		if !strings.Contains(p, "juez de atribución") {
			prompt = p
		}
		return strings.Join([]string{
			`{"texto":"Recepción quiere dar el aviso por entregado sin confirmación","desde":2,"hasta":2,"cita":"el aviso cuente como entregado aunque nadie lo confirme","clase":"dicho","tipo":"hecho","horizonte":"ahora","relaciones":[{"tipo":"contradice","a":"nota/acuse"},{"tipo":"implementa","a":"avisar-recepcion"}]}`,
			`{"texto":"No se sabe cuántos avisos se pierden","desde":3,"hasta":3,"cita":"no sabemos cuántos avisos se pierden","clase":"desconocido","tipo":"pregunta","horizonte":"senal","relaciones":[{"tipo":"depende_de","a":"avisos"}]}`,
			`{"texto":"Recepción pidió un aviso por SMS","desde":1,"hasta":2,"cita":"queremos un aviso por SMS","clase":"dicho","tipo":"hecho","horizonte":"ahora","relaciones":[]}`,
		}, "\n"), nil
	}
	reunion := filepath.Join(t.TempDir(), "reunion.md")
	os.WriteFile(reunion, []byte(reunionAvisos), 0o600)

	t.Setenv("ORQ_ROL", "builder")
	debe(1, "", "subir", reunion, "--tipo", "reunion") // solo el responsable sube
	t.Setenv("ORQ_ROL", "")
	out := debe(0, "", "subir", reunion, "--tipo", "reunion", "--etiquetas", "avisos")
	for _, want := range []string{"L2: Marta: queremos", "nota/acuse: decision", "avisar-recepcion: funcion"} {
		if !strings.Contains(prompt, want) {
			t.Fatalf("el Escriba no recibió %q:\n%s", want, prompt)
		}
	}
	for _, want := range []string{"la cita no aparece literal en L1-2", "2 afirmaciones con cita literal (0 respaldadas, 0 insuficientes, 0 ambiguas, 2 sin juzgar), 1 descartadas", "En disputa", "contra nota/acuse", "La decisión sigue como estaba",
		"panel «Panel»", "Contradice 1 decisiones"} {
		if !strings.Contains(out, want) {
			t.Fatalf("falta %q:\n%s", want, out)
		}
	}
	debe(1, "", "subir", reunion, "--tipo", "reunion") // el original no se pisa
	if ahora, _ := os.ReadFile(filepath.Join(dir, "notes", "acuse.md")); !bytes.Equal(ahora, nota) {
		t.Fatal("una contradicción cambió la decisión adoptada")
	}
	if out := debe(0, "", "buscar", "aviso a recepción"); !strings.Contains(out, "acuse.md") {
		t.Fatal("la decisión dejó de estar vigente:", out)
	}
	huellas, _ := filepath.Glob(filepath.Join(dir, "discovery", "originales", "*.txt"))
	if len(huellas) != 1 {
		t.Fatal(huellas)
	}
	h := strings.TrimSuffix(filepath.Base(huellas[0]), ".txt")
	disputada := discovery.IDAfirmacion(h, "el aviso cuente como entregado aunque nadie lo confirme", "Recepción quiere dar el aviso por entregado sin confirmación")
	senal := discovery.IDAfirmacion(h, "no sabemos cuántos avisos se pierden", "No se sabe cuántos avisos se pierden")
	if out := debe(1, "sí\n", "vincular", disputada); !strings.Contains(out, "está en disputa y no se adopta. Choca con nota/acuse") {
		t.Fatal(out)
	}
	if out := debe(0, "", "impacto", "avisos"); !strings.Contains(out, "avisar-recepcion") || !strings.Contains(out, "acuse-obligatorio") || !strings.Contains(out, senal) {
		t.Fatal(out)
	}
	debe(0, "", "resumen", h[:12], "--borrador")
	if raw, err := os.ReadFile(filepath.Join(dir, "discovery", "borradores", h+".json")); err != nil || !strings.Contains(string(raw), `"estado": "borrador"`) {
		t.Fatal(err, string(raw))
	}

	// Una sesión nueva lo ve todo.
	if out := debe(0, "", "ver"); !strings.Contains(out, "Discovery · 1 originales") || !strings.Contains(out, "En disputa: "+disputada) || !strings.Contains(out, "senal 1") {
		t.Fatal(out)
	}
	var r bytes.Buffer
	Run([]string{"retomar"}, strings.NewReader(""), &r, &r)
	if !strings.Contains(r.String(), `"discovery"`) || !strings.Contains(r.String(), `"originales": 1`) {
		t.Fatal(r.String())
	}
	datos, err := datosStudio["brain"].Leer(consultaStudio{Ctx: context.Background()})
	if raw, _ := json.Marshal(datos); err != nil || !strings.Contains(string(raw), `"en_disputa":[{"afirmacion":"`+disputada) || !strings.Contains(string(raw), `"por_etiqueta":{"avisos":1}`) {
		t.Fatal(err, string(raw))
	}
	datos, err = datosStudio["impacto"].Leer(consultaStudio{Ctx: context.Background(), Resto: []string{"acuse-obligatorio"}})
	if raw, _ := json.Marshal(datos); err != nil || !strings.Contains(string(raw), `"id":"avisar-recepcion"`) {
		t.Fatal(err, string(raw))
	}

	// Un original modificado deja pendientes sus afirmaciones.
	os.Chmod(huellas[0], 0o600)
	os.WriteFile(huellas[0], []byte(reunionAvisos+"Añadido después.\n"), 0o600)
	if out := debe(0, "", "ver"); !strings.Contains(out, "el original cambió: pendiente") || !strings.Contains(out, "2 afirmaciones pendientes") {
		t.Fatal(out)
	}
	if out := debe(1, "sí\n", "vincular", senal); !strings.Contains(out, "pendiente") {
		t.Fatal(out)
	}
	if out := debe(0, "", "impacto", "avisos"); strings.Contains(out, senal) {
		t.Fatal("una afirmación pendiente sigue en el grafo:", out)
	}
}

// Un original largo se lee por tramos, un juez revisa cada cita y el tope de gasto se reparte entre
// todas las preguntas: «--tope 3» no puede convertirse en tres dólares por tramo. Lo que el juez da
// por contradicho no entra en el Brain.
func TestBrainLeeUnOriginalLargoSinMultiplicarElTope(t *testing.T) {
	brain := entornoBrain(t)
	repoConBrain(t, "tramos")
	var topes []string
	antes := preguntarEscriba
	t.Cleanup(func() { preguntarEscriba = antes })
	preguntarEscriba = func(_, p string, _ map[string]string, tope string) (string, error) {
		topes = append(topes, tope)
		if strings.Contains(p, "juez de atribución") {
			var a struct{ ID string }
			json.Unmarshal([]byte(strings.SplitN(p[strings.Index(p, "Afirmaciones:\n")+14:], "\n", 2)[0]), &a)
			return `{"id":"` + a.ID + `","veredicto":"contradicho"}`, nil
		}
		if !strings.Contains(p, "de un original de 450 líneas. Lo que no ves sigue en otros tramos") {
			t.Errorf("el Escriba no sabe que lee un tramo:\n%.300s", p[strings.Index(p, "Original:"):])
		}
		cuerpo := p[strings.Index(p, "\nL")+1:]
		primera := strings.TrimPrefix(strings.SplitN(cuerpo, ":", 2)[0], "L")
		return `{"texto":"Tramo desde L` + primera + `","desde":` + primera + `,"hasta":` + primera + `,"cita":"de la Tienda de ejemplo","clase":"dicho","tipo":"hecho","horizonte":"senal","relaciones":[]}`, nil
	}
	var b strings.Builder
	for i := 1; i <= 450; i++ {
		b.WriteString("línea de la Tienda de ejemplo\n")
	}
	archivo := filepath.Join(t.TempDir(), "largo.md")
	os.WriteFile(archivo, []byte(b.String()), 0o600)
	out, code := brain("", "subir", archivo, "--tipo", "research", "--modelo", "m", "--tope", "3")
	suma := 0.0
	for _, t := range topes {
		f, _ := strconv.ParseFloat(t, 64)
		suma += f
	}
	if code != 0 || len(topes) != 4 || suma > 3.0001 || !strings.Contains(out, "contradicho según el juez") || !strings.Contains(out, "2 afirmaciones con cita literal (0 respaldadas, 0 insuficientes, 0 ambiguas, 2 sin juzgar), 1 descartadas") || !strings.Contains(out, "L401") {
		t.Fatalf("topes %v, exit %d:\n%s", topes, code, out)
	}
}

// Una extracción larga no deja al resumen sin plazo: antes, pasados cinco minutos, git se cortaba y
// el Brain decía «el mapa necesita al menos un commit» después de haber guardado todo.
func TestBrainExtraccionLargaNoAgotaElPlazoDelResumen(t *testing.T) {
	brain := entornoBrain(t)
	repoConBrain(t, "lenta")
	// Con un mapa adoptado, el resumen relee sus citas con git: ahí se notaba el plazo agotado.
	os.WriteFile("avisos.go", []byte("package avisos\nfunc Acuse() bool { return true }\n"), 0o600)
	gitT(t, ".", "add", ".")
	gitT(t, ".", "-c", "user.name=t", "-c", "user.email=t@example.org", "commit", "-qm", "avisos")
	raiz, _ := orqdir.Root()
	archivoMapa := filepath.Join(t.TempDir(), "mapa.json")
	os.WriteFile(archivoMapa, []byte(mapaAvisos), 0o600)
	if v, err := mapa.Proponer(context.Background(), raiz, archivoMapa); err != nil {
		t.Fatal(err)
	} else if _, err := mapa.Adoptar(raiz, v.Huella); err != nil {
		t.Fatal(err)
	}
	antes, plazo := preguntarEscriba, plazoBrain
	t.Cleanup(func() { preguntarEscriba, plazoBrain = antes, plazo })
	plazoBrain = 300 * time.Millisecond
	preguntarEscriba = func(_, p string, _ map[string]string, _ string) (string, error) {
		time.Sleep(400 * time.Millisecond)
		return `{"texto":"La tienda abre a las nueve","desde":1,"hasta":1,"cita":"la tienda abre a las nueve","clase":"dicho","tipo":"hecho","horizonte":"senal","relaciones":[]}`, nil
	}
	archivo := filepath.Join(t.TempDir(), "nota.md")
	os.WriteFile(archivo, []byte("Nota: la tienda abre a las nueve.\n"), 0o600)
	if out, code := brain("", "subir", archivo, "--tipo", "idea", "--modelo", "m"); code != 0 || !strings.Contains(out, "Recomendación") {
		t.Fatalf("exit %d:\n%s", code, out)
	}
}

// Si el juez no responde, la afirmación queda pendiente, no comprobada; adoptarla pide que el
// responsable diga que lo hace sin respaldo.
func TestBrainSinRespaldoPideRevisionExplicita(t *testing.T) {
	brain := entornoBrain(t)
	dir := repoConBrain(t, "respaldo")
	antes := preguntarEscriba
	t.Cleanup(func() { preguntarEscriba = antes })
	preguntarEscriba = func(_, p string, _ map[string]string, _ string) (string, error) {
		if strings.Contains(p, "juez de atribución") {
			return "", errors.New("se acabó el tiempo")
		}
		return `{"texto":"La tienda abre a las nueve","desde":1,"hasta":1,"cita":"la tienda abre a las nueve","clase":"dicho","tipo":"hecho","horizonte":"ahora","relaciones":[]}`, nil
	}
	archivo := filepath.Join(t.TempDir(), "nota.md")
	os.WriteFile(archivo, []byte("Nota: la tienda abre a las nueve.\n"), 0o600)
	out, code := brain("", "subir", archivo, "--tipo", "idea", "--modelo", "m")
	if code != 0 || !strings.Contains(out, "0 respaldadas") || !strings.Contains(out, "1 sin juzgar") {
		t.Fatalf("exit %d:\n%s", code, out)
	}
	huellas, _ := filepath.Glob(filepath.Join(dir, "discovery", "originales", "*.txt"))
	id := discovery.IDAfirmacion(strings.TrimSuffix(filepath.Base(huellas[0]), ".txt"), "la tienda abre a las nueve", "La tienda abre a las nueve")
	if out, code := brain("sí\n", "vincular", id); code == 0 || !strings.Contains(out, "no está respaldada (pendiente)") {
		t.Fatalf("adoptó sin respaldo con un simple sí: %d\n%s", code, out)
	}
	if out, code := brain("sí, sin respaldo\n", "vincular", id); code != 0 {
		t.Fatalf("el responsable no pudo adoptarla a sabiendas: %s", out)
	}
}
