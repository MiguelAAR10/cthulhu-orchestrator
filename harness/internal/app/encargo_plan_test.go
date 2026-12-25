package app

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func tarjetaPrueba(clave, titulo, extra string) string {
	return fmt.Sprintf(`{"clave":%q,"motivo":"Va aquí por %s","hoy":"dato guarda una línea","citas":["dato:1"],"titulo":%q,"para_que":"Que alguien consiga %s","instrucciones":"Actualiza dato","toca":["dato"],"no_toca":["otro"],"termina_cuando":"Pasa","comando":["prueba","un argumento"],"clase":"test"%s}`, clave, clave, titulo, clave, extra)
}

func planPrueba(t *testing.T, s Encargos, tarjetas ...string) (PlanEncargo, error) {
	t.Helper()
	archivo := filepath.Join(t.TempDir(), "plan.json")
	if err := os.WriteFile(archivo, []byte(`{"necesidad":"Nadie sabe qué pasó","tarjetas":[`+strings.Join(tarjetas, ",")+`]}`), 0600); err != nil {
		t.Fatal(err)
	}
	return s.ProponerPlan(archivo)
}

func gitPrueba(t *testing.T, s Encargos, args ...string) {
	t.Helper()
	if _, err := gitxPrincipal(s, args...); err != nil {
		t.Fatal(err)
	}
}

func aprobarID(s Encargos, id string) error {
	return s.Aprobar(id, func(EstadoEncargo) error { return nil })
}

// La segunda tarjeta no arranca hasta que la primera está integrada, y entonces parte de ella.
func TestPlanLaDependienteEsperaALaIntegracion(t *testing.T) {
	s, _ := encargoPrueba(t, "feliz")
	p, err := planPrueba(t, s, tarjetaPrueba("uno", "Ver qué pasó", ""), tarjetaPrueba("dos", "Avisar a quien toca", `,"depende_de":["uno"]`))
	if err != nil {
		t.Fatal(err)
	}
	uno, dos := p.Tarjetas[0], p.Tarjetas[1]
	if uno.Espera != "" || dos.Espera == "" || dos.Despues[0] != uno.ID {
		t.Fatalf("plan %+v", p)
	}
	e, err := s.leer(dos.ID)
	if err != nil || !strings.Contains(e.Tarjeta(), "Después de integrar: "+uno.ID) || !strings.Contains(e.Tarjeta(), "(dato:1)") {
		t.Fatalf("la tarjeta no cuenta su origen: %v\n%s", err, e.Tarjeta())
	}
	if err = aprobarID(s, dos.ID); err == nil || !strings.Contains(err.Error(), "propuesto") {
		t.Fatalf("aprobó antes de tiempo: %v", err)
	}
	if err = aprobarID(s, uno.ID); err != nil {
		t.Fatal(err)
	}
	if err = s.Ejecutar(uno.ID); err != nil {
		t.Fatal(err)
	}
	// Entregada no es integrada.
	if err = aprobarID(s, dos.ID); err == nil || !strings.Contains(err.Error(), "no está en la rama actual") {
		t.Fatalf("confundió entregada con integrada: %v", err)
	}
	gitPrueba(t, s, "merge", "--ff-only", "-q", "encargo/"+uno.ID)
	if err = aprobarID(s, dos.ID); err == nil || !strings.Contains(err.Error(), "renovar") {
		t.Fatalf("construiría sin lo anterior: %v", err)
	}
	// Lo citado cambió: hay que volver a mirarlo.
	if _, err = s.Renovar(dos.ID, ""); err == nil || !strings.Contains(err.Error(), "dato cambió") {
		t.Fatalf("renovó con citas viejas: %v", err)
	}
	var campos map[string]any
	_ = json.Unmarshal([]byte(tarjetaPrueba("dos", "Avisar a quien toca", "")), &campos)
	delete(campos, "clave")
	delete(campos, "motivo")
	raw, _ := json.Marshal(campos)
	archivo := filepath.Join(t.TempDir(), "dos.json")
	if err = os.WriteFile(archivo, raw, 0600); err != nil {
		t.Fatal(err)
	}
	nueva, err := s.Renovar(dos.ID, archivo)
	if err != nil {
		t.Fatal(err)
	}
	if err = aprobarID(s, dos.ID); err == nil {
		t.Fatal("aprobó la sustituida")
	}
	if nueva.Resultado != "propuesto" || nueva.Propuesta.Orden != 2 || nueva.Aprobacion != nil {
		t.Fatalf("renovada %+v", nueva)
	}
	if p, err = s.Plan(uno.ID); err != nil || p.Tarjetas[1].ID != nueva.ID || p.Tarjetas[1].Espera != "" {
		t.Fatalf("el plan no sigue a la renovada: %v %+v", err, p)
	}
	if err = aprobarID(s, nueva.ID); err != nil {
		t.Fatal(err)
	}
}

// Si la primera falla y se renueva, la que depende espera a la nueva.
func TestPlanSigueALaRenovada(t *testing.T) {
	s, _ := encargoPrueba(t, "")
	p, err := planPrueba(t, s, tarjetaPrueba("uno", "Ver qué pasó", ""), tarjetaPrueba("dos", "Avisar a quien toca", `,"depende_de":["uno"]`))
	if err != nil {
		t.Fatal(err)
	}
	uno, dos := p.Tarjetas[0].ID, p.Tarjetas[1].ID
	if err = s.Cancelar(uno, "x"); err != nil {
		t.Fatal(err)
	}
	if err = aprobarID(s, dos); err == nil || !strings.Contains(err.Error(), "encargo renovar "+uno) {
		t.Fatalf("no dice cómo salir: %v", err)
	}
	nueva, err := s.Renovar(uno, "")
	if err != nil {
		t.Fatal(err)
	}
	if _, err = s.Renovar(uno, ""); err == nil {
		t.Fatal("dos sustitutas de la misma tarjeta")
	}
	if p, err = s.Plan(p.ID); err != nil || p.Tarjetas[0].ID != nueva.ID || p.Tarjetas[1].Despues[0] != nueva.ID {
		t.Fatalf("%v %+v", err, p)
	}
	aprobarPrueba(t, s, nueva)
	if _, err = s.Renovar(nueva.ID, ""); err == nil {
		t.Fatal("renovó algo aprobado")
	}
}

func TestPlanQueNoVale(t *testing.T) {
	s, _ := encargoPrueba(t, "")
	a, b := tarjetaPrueba("uno", "Ver qué pasó", ""), tarjetaPrueba("dos", "Avisar a quien toca", "")
	for nombre, c := range map[string]struct {
		tarjetas []string
		dice     string
	}{
		"vacío":            {nil, "de 1 a 5"},
		"seis":             {[]string{a, b, a, b, a, b}, "de 1 a 5"},
		"por capas":        {[]string{tarjetaPrueba("uno", "Crear la base de datos", ""), tarjetaPrueba("dos", "Backend de avisos", "")}, "por capas"},
		"mismo valor":      {[]string{a, strings.Replace(b, "consiga dos", "consiga uno", 1)}, "propio valor"},
		"depende de luego": {[]string{tarjetaPrueba("uno", "Ver qué pasó", `,"depende_de":["dos"]`), b}, "no va antes"},
		"cita inventada":   {[]string{strings.Replace(a, "dato:1", "dato:2", 1)}, "no existe"},
		"archivo ausente":  {[]string{strings.Replace(a, "dato:1", "nada.go:1", 1)}, "no existe"},
		"sin hoy":          {[]string{strings.Replace(a, `"hoy":"dato guarda una línea","citas":["dato:1"],`, "", 1)}, "qué existe ya"},
		"segunda mala":     {[]string{a, strings.Replace(b, `"clase":"test"`, `"clase":"otra"`, 1)}, "clase"},
	} {
		antes, _ := s.propuestas()
		_, err := planPrueba(t, s, c.tarjetas...)
		if err == nil || !strings.Contains(err.Error(), c.dice) {
			t.Errorf("%s: %v", nombre, err)
		}
		if luego, _ := s.propuestas(); len(luego) != len(antes) {
			t.Errorf("%s: dejó tarjetas sueltas", nombre)
		}
	}
	if _, err := planPrueba(t, s, a); err != nil {
		t.Fatal(err)
	}
	if _, err := planPrueba(t, s, a); err == nil || !strings.Contains(err.Error(), "ya existe") {
		t.Fatalf("propuso lo mismo dos veces: %v", err)
	}
}

// Un corte antes de guardar el plan deja tarjetas que nadie puede aprobar.
func TestPlanAMediasNoSeAprueba(t *testing.T) {
	s, _ := encargoPrueba(t, "")
	p, err := planPrueba(t, s, tarjetaPrueba("uno", "Ver qué pasó", ""))
	if err != nil {
		t.Fatal(err)
	}
	if err = os.Remove(s.rutaPlan(p.ID)); err != nil {
		t.Fatal(err)
	}
	if err = aprobarID(s, p.Tarjetas[0].ID); err == nil || !strings.Contains(err.Error(), "a medias") {
		t.Fatal(err)
	}
	trazaEncargo(t, "")
}

// Varias tarjetas a la vista no se aprueban con un solo sí.
func TestPlanUnSiPorTarjeta(t *testing.T) {
	s, _ := encargoPrueba(t, "")
	p, err := planPrueba(t, s, tarjetaPrueba("uno", "Ver qué pasó", ""), tarjetaPrueba("dos", "Avisar a quien toca", ""))
	if err != nil {
		t.Fatal(err)
	}
	uno, _ := s.leer(p.Tarjetas[0].ID)
	dos, _ := s.leer(p.Tarjetas[1].ID)
	c := nuevoChat(t)
	c.asistente(citada(uno) + "\n" + citada(dos))
	if id, err := RegistrarSi(c.aviso("p1", "sí")); err == nil || id != "" {
		t.Fatalf("un sí para dos: %q %v", id, err)
	}
	if id, err := RegistrarSi(c.aviso("p1", "sí "+dos.ID)); err != nil || id != dos.ID {
		t.Fatalf("%q %v", id, err)
	}
}
