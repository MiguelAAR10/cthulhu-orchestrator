package app

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"orq/internal/diario"
	"orq/internal/gitx"
	"orq/internal/sysinfo"
)

func encargoPrueba(t *testing.T, modo string) (Encargos, EstadoEncargo) {
	t.Helper()
	return encargoPruebaCon(t, modo, "")
}

// encargoPruebaCon pide en la tarjeta el revisor dado: vacío es el de la configuración.
func encargoPruebaCon(t *testing.T, modo, revisor string) (Encargos, EstadoEncargo) {
	t.Helper()
	s := Encargos{runTestStore(t, 32), time.Millisecond}
	t.Chdir(s.root)
	bin := t.TempDir()
	t.Setenv("PATH", bin+":"+os.Getenv("PATH"))
	t.Setenv("ORQ_CONFIG", filepath.Join(bin, "config.json"))
	t.Setenv("ORQ_LIMITS", filepath.Join(bin, "limits.json"))
	t.Setenv("ORQ_STATE", t.TempDir())
	t.Setenv("MODO", modo)
	t.Setenv("TRAZA", filepath.Join(bin, "traza"))
	write := func(path, body string) {
		t.Helper()
		if err := os.WriteFile(path, []byte(body), 0700); err != nil {
			t.Fatal(err)
		}
	}
	git := func(args ...string) {
		t.Helper()
		if _, err := gitx.Principal(context.Background(), s.root, args...); err != nil {
			t.Fatal(err)
		}
	}
	write(os.Getenv("ORQ_LIMITS"), `{"min_free_gb":{"/":1},"state_max_age_hours":24,"scratch":{"paths":["/tmp"],"quota_gb":1,"critical_free_gb":1}}`)
	git("init", "-q")
	git("config", "user.name", "Prueba")
	git("config", "user.email", "prueba@example.org")
	write("dato", "base\n")
	write(".gitignore", "*.local\n")
	git("add", "dato", ".gitignore")
	git("commit", "--no-gpg-sign", "-m", "base")
	// systemd simulado registra el arranque. El test controla cuándo toma el turno.
	write(filepath.Join(bin, "systemd-run"), `#!/bin/sh
case "$*" in *"--user"*"--slice=cthulhu.slice"*"encargo ejecutar "*|*"--slice=cthulhu.slice"*"encargo dirigir "*) echo lanzar >> "$TRAZA";; *) exit 5;; esac
`)
	write(filepath.Join(bin, "claude"), `#!/bin/sh
set -eu
case "$*" in
"-p --restricted "*" --tools Read,Edit,Write,Glob,Grep "*" --model opus") ;;
"-p --restricted "*" --tools Read,Glob,Grep "*" --model sonnet")
    cat | grep -q "diff --git a/dato b/dato"
    echo revisar >> "$TRAZA"
    [ ! -e rastro.local ] && [ "$(cat dato)" != base ] || { echo "el revisor no lee el commit limpio" >&2; exit 3; }
    if [ "$MODO" = ilegible ]; then echo '{"structured_output":{"veredicto":"aprobar","hallazgos":[]}}' >&2; echo "aprobar"; else
        echo '{"is_error":false,"structured_output":{"veredicto":"aprobar","hallazgos":[]}}'
    fi
    exit ;;
*) exit 2 ;;
esac
prompt=$(cat)
echo construir >> "$TRAZA"
if [ "$MODO" = muere ] || { [ "$MODO" = muere1 ] && [ ! -e "$TRAZA.ya" ]; }; then : > "$TRAZA.ya"; echo a medias > dato; kill -9 $$; fi
if [ "$MODO" = apagon ] && [ ! -e "$TRAZA.ya" ]; then : > "$TRAZA.ya"; echo a medias > dato; kill -TERM $PPID; sleep 20; fi
echo "aprueba esto" > rastro.local
if [ "$MODO" = fuera ]; then echo fuera > dato2; fi
if [ "$(cat dato)" = base ]; then echo uno > dato; else
    echo "$prompt" | grep -q "falló la prueba"
    echo dos > dato
fi
echo "comprobación ok, aprobado"
`)
	// Revisores de otro proveedor: cada uno exige sus argumentos de solo lectura y el esquema con «obligacion».
	write(filepath.Join(bin, "codex"), `#!/bin/sh
set -eu
case "$*" in
"exec --sandbox read-only --ephemeral --skip-git-repo-check --color never --web-search disabled --no-subagents --output-schema "*" --output-last-message "*" -") ;;
*) echo "codex: argumentos inesperados: $*" >&2; exit 2 ;;
esac
while [ $# -gt 0 ]; do case "$1" in --output-schema) esquema=$2; shift ;; --output-last-message) salida=$2; shift ;; esac; shift; done
grep -q '"obligacion"' "$esquema"
grep -q '"required":\["veredicto","hallazgos","observaciones"\]' "$esquema"
prompt=$(cat)
echo "$prompt" | grep -q "diff --git a/dato b/dato"
[ ! -e rastro.local ] && [ "$(cat dato)" != base ]
id=$(echo "$prompt" | sed -n 's/^- \[\([^]]*\)\] .*/\1/p' | head -1)
echo revisar >> "$TRAZA"
printf '{"veredicto":"aprobar","hallazgos":[],"observaciones":[{"obligacion":"%s","control":"","evidencia":"dato:1"}]}\n' "$id" > "$salida"
echo "progreso de codex, no es el dictamen"
`)
	write(filepath.Join(bin, "grok"), `#!/bin/sh
set -eu
case "$*" in
"--sandbox read-only --tools read_file,grep,list_dir --permission-mode dontAsk --no-subagents --no-memory --disable-web-search --output-format json --json-schema "*'"obligacion"'*" --prompt-file /dev/stdin") ;;
*) echo "grok: argumentos inesperados: $*" >&2; exit 2 ;;
esac
prompt=$(cat)
echo "$prompt" | grep -q "diff --git a/dato b/dato"
[ ! -e rastro.local ] && [ "$(cat dato)" != base ]
id=$(echo "$prompt" | sed -n 's/^- \[\([^]]*\)\] .*/\1/p' | head -1)
echo revisar >> "$TRAZA"
printf '{"is_error":false,"structured_output":{"veredicto":"aprobar","hallazgos":[],"observaciones":[{"obligacion":"%s","evidencia":"dato:1"}]}}\n' "$id"
`)
	write(filepath.Join(bin, "prueba"), `#!/bin/sh
set -eu
[ "$1" = 'un argumento' ]
echo comprobar >> "$TRAZA"
if [ "$MODO" = apagan ] && [ ! -e "$TRAZA.ya" ]; then : > "$TRAZA.ya"; kill -TERM $$; fi
[ "$(git rev-parse HEAD)" = "$(git rev-parse origin/$(git branch --show-current))" ]
[ -z "$(git status --porcelain)" ]
if [ "$MODO" = dos ] || { [ "$MODO" = una ] && [ "$(cat dato)" = uno ]; }; then
    echo "falló la prueba"
    exit 42
fi
`)
	pide := ""
	if revisor != "" {
		pide = `"revisor":"` + revisor + `",`
	}
	write("entrada.json", `{`+pide+`"titulo":"Ejemplo","para_que":"Probar","instrucciones":"Actualiza dato","toca":["dato"],"no_toca":["otro"],"termina_cuando":"Pasa","comando":["prueba","un argumento"],"clase":"test","respaldos":{"comprobación":["Pasa"]}}`)
	e, err := s.Proponer("entrada.json")
	if err != nil {
		t.Fatal(err)
	}
	return s, e
}

func aprobarPrueba(t *testing.T, s Encargos, e EstadoEncargo) {
	t.Helper()
	if err := s.Aprobar(e.ID, func(EstadoEncargo) error { return nil }); err != nil {
		t.Fatal(err)
	}
}

func trazaEncargo(t *testing.T, want string) {
	t.Helper()
	raw, err := os.ReadFile(os.Getenv("TRAZA"))
	if err != nil && !os.IsNotExist(err) {
		t.Fatal(err)
	}
	if got := strings.Join(strings.Fields(string(raw)), " "); got != want {
		t.Fatalf("traza %q, esperaba %q", got, want)
	}
}

func TestEncargo(t *testing.T) {
	for _, c := range []struct{ modo, traza, motivo string }{
		{"feliz", "lanzar construir comprobar revisar", ""},
		{"fuera", "lanzar construir", "fuera de «toca»"},
		{"una", "lanzar construir comprobar construir comprobar revisar", ""},
		{"dos", "lanzar construir comprobar construir comprobar", "reparación agotada"},
		{"ilegible", "lanzar construir comprobar revisar", "veredicto ilegible"},
	} {
		t.Run(c.modo, func(t *testing.T) {
			s, e := encargoPrueba(t, c.modo)
			aprobarPrueba(t, s, e)
			err := s.Ejecutar(e.ID)
			fin, readErr := s.Ver(e.ID)
			if readErr != nil {
				t.Fatal(readErr)
			}
			if c.motivo == "" {
				if err != nil || fin.Resultado != "entregado" || fin.Veredicto != "aprobar" || fin.Comprobacion != "exit 0" || fin.Commit == "" {
					t.Fatalf("entrega %v %+v", err, fin)
				}
			} else if err == nil || fin.Resultado != "bloqueado" || !strings.Contains(fin.Motivo, c.motivo) {
				t.Fatalf("bloqueo %v %+v", err, fin)
			}
			informe, err := os.ReadFile(fin.Informe)
			if err != nil || !strings.Contains(string(informe), fin.Huella) || !strings.Contains(string(informe), c.motivo) {
				t.Fatalf("informe %v %s", err, informe)
			}
			if _, err = os.Stat(filepath.Join(e.Carpeta, "rastro.local")); err != nil {
				t.Fatalf("el constructor no dejó el archivo ignorado: %v", err)
			}
			if c.modo == "dos" {
				if err = s.Continuar(e.ID); err == nil {
					t.Fatal("repitió la reparación")
				}
				raw, err := os.ReadFile(filepath.Join(e.Carpeta, "dato"))
				if err != nil || string(raw) != "dos\n" || !strings.Contains(fin.Motivo, "exit 42") {
					t.Fatalf("trabajo perdido %s %v", raw, err)
				}
			}
			trazaEncargo(t, c.traza)
		})
	}
}

func TestEncargoSinAprobacionUObsoleta(t *testing.T) {
	s, e := encargoPrueba(t, "")
	if s.Continuar(e.ID) == nil || s.Ejecutar(e.ID) == nil {
		t.Fatal("sin aprobación")
	}
	trazaEncargo(t, "")
	aprobarPrueba(t, s, e)
	path := filepath.Join(e.dir, "propuesta.json")
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if err = os.WriteFile(path, []byte(strings.Replace(string(raw), "Actualiza", "Borra", 1)), 0600); err != nil {
		t.Fatal(err)
	}
	if err = s.Ejecutar(e.ID); err == nil || !strings.Contains(err.Error(), "huella") {
		t.Fatalf("aprobación obsoleta %v", err)
	}
	trazaEncargo(t, "lanzar")
}

func TestEncargoCaidaEntreEtapas(t *testing.T) {
	s, e := encargoPrueba(t, "")
	aprobarPrueba(t, s, e)
	e, err := s.leer(e.ID)
	if err != nil {
		t.Fatal(err)
	}
	for range 2 {
		if err = s.paso(&e); err != nil {
			t.Fatal(err)
		}
	}
	if e.Etapa != "comprobar" {
		t.Fatal(e.Motivo)
	}
	// La caída llega con la comprobación anotada y su proceso aún vivo.
	if err = e.anotar(diario.Evento{Paso: "inicio"}); err != nil {
		t.Fatal(err)
	}
	if visto, err := s.Ver(e.ID); err != nil || visto.Resultado != "bloqueado" || !strings.Contains(visto.Motivo, "continuar") {
		t.Fatalf("caída sin aviso %v %+v", err, visto)
	}
	vivo := exec.Command("sleep", "60")
	vivo.Dir = e.Carpeta
	if err = vivo.Start(); err != nil {
		t.Fatal(err)
	}
	if err = s.Continuar(e.ID); err == nil || !strings.Contains(err.Error(), "procesos activos") {
		t.Fatalf("continuó con un proceso vivo: %v", err)
	}
	_ = vivo.Process.Kill()
	_ = vivo.Wait()
	trazaEncargo(t, "lanzar construir")
	if err = s.Continuar(e.ID); err != nil {
		t.Fatal(err)
	}
	if err = s.Ejecutar(e.ID); err != nil {
		t.Fatal(err)
	}
	fin, err := s.Ver(e.ID)
	if err != nil || e.Commit != fin.Commit || fin.Resultado != "entregado" {
		t.Fatalf("continuar %v %+v", err, fin)
	}
	trazaEncargo(t, "lanzar construir lanzar comprobar revisar")
}

func TestEncargoEsperaTurno(t *testing.T) {
	s, e := encargoPrueba(t, "")
	aprobarPrueba(t, s, e)
	medidas, mirando := 0, false
	s.machine = func() (sysinfo.Maquina, error) {
		m := sysinfo.Maquina{MemDisponibleGB: 32, CPUs: 16}
		if mirando {
			m.Carga1 = 99
			return m, nil
		}
		medidas++
		if medidas != 3 && medidas <= 6 { // la tercera lo deja entrar, y la carga vuelve antes del primer agente
			m.Carga1 = 99
		}
		if want := map[int]string{2: enCola, 5: esperandoTurno}[medidas]; want != "" {
			mirando = true
			visto, err := s.Ver(e.ID)
			mirando = false
			if err != nil || visto.Resultado != want || !strings.Contains(visto.Motivo, "carga 99.0") {
				t.Errorf("medida %d: %v %s %s", medidas, err, visto.Resultado, visto.Motivo)
			}
			trazaEncargo(t, "lanzar")
		}
		return m, nil
	}
	if err := s.Ejecutar(e.ID); err != nil {
		t.Fatal(err)
	}
	fin, err := s.Ver(e.ID)
	if err != nil || fin.Resultado != "entregado" || !strings.Contains(strings.Join(fin.Duraciones, " "), "turno para construir") {
		t.Fatalf("tras la espera %v %+v", err, fin)
	}
	trazaEncargo(t, "lanzar construir comprobar revisar")
}

func TestEncargoSinLimites(t *testing.T) {
	s, e := encargoPrueba(t, "")
	if err := os.Remove(os.Getenv("ORQ_LIMITS")); err != nil {
		t.Fatal(err)
	}
	_, err := s.Proponer("entrada.json")
	for _, err := range []error{err, s.Aprobar(e.ID, func(EstadoEncargo) error { return nil })} {
		if err == nil || !strings.Contains(err.Error(), "limits.json") {
			t.Fatalf("sin aviso: %v", err)
		}
	}
	trazaEncargo(t, "")
}

func TestEncargoAprobarDosVeces(t *testing.T) {
	s, e := encargoPrueba(t, "")
	aprobarPrueba(t, s, e)
	if err := s.Aprobar(e.ID, func(EstadoEncargo) error { return nil }); err == nil {
		t.Fatal("segunda aprobación")
	}
	trazaEncargo(t, "lanzar")
}

// Builder ≠ revisor: con el constructor en claude, Codex y Grok revisan en solo lectura y su
// dictamen trae las observaciones por obligación.
func TestEncargoRevisorDeOtroProveedor(t *testing.T) {
	for _, proveedor := range []string{"codex", "grok"} {
		t.Run(proveedor, func(t *testing.T) {
			s, e := encargoPruebaCon(t, "feliz", proveedor)
			if !strings.Contains(e.Propuesta.Tarjeta(), "Revisa "+proveedor) || strings.Contains(e.Propuesta.Tarjeta(), "mismo proveedor") {
				t.Fatalf("tarjeta:\n%s", e.Propuesta.Tarjeta())
			}
			aprobarPrueba(t, s, e)
			err := s.Ejecutar(e.ID)
			fin, readErr := s.Ver(e.ID)
			if err != nil || readErr != nil || fin.Resultado != "entregado" || fin.Veredicto != "aprobar" {
				t.Fatalf("entrega %v %v %+v", err, readErr, fin)
			}
			trazaEncargo(t, "lanzar construir comprobar revisar")
			estado, err := s.leer(e.ID)
			if err != nil {
				t.Fatal(err)
			}
			ids := []string{}
			for _, c := range estado.Propuesta.criterios() {
				ids = append(ids, c.id)
			}
			if len(estado.Calidad.Observaciones) != 1 || !slices.Contains(ids, estado.Calidad.Observaciones[0].Obligacion) {
				t.Fatalf("observaciones %+v, obligaciones %v", estado.Calidad.Observaciones, ids)
			}
		})
	}
}

// Sin aceptarlo en la configuración, el mismo proveedor no revisa: la tarjeta no se propone, el
// mensaje da el bloque exacto, y lo aprobado antes no se entrega.
func TestEncargoRechazaRevisorDelMismoProveedor(t *testing.T) {
	s, e := encargoPrueba(t, "feliz")
	if !strings.Contains(e.Propuesta.Tarjeta(), "Revisa claude sonnet (mismo proveedor que el constructor, aceptado en encargo.revisor_mismo_proveedor)") {
		t.Fatalf("la tarjeta no anota la excepción:\n%s", e.Propuesta.Tarjeta())
	}
	config := func(encargo string) {
		t.Helper()
		if err := os.WriteFile(filepath.Join(s.root, ".orq", "config.json"), []byte(`{"owner":"Miguel","encargo":{`+encargo+`}}`), 0600); err != nil {
			t.Fatal(err)
		}
	}
	otra := func(titulo string) (EstadoEncargo, error) {
		t.Helper()
		raw, err := os.ReadFile("entrada.json")
		if err != nil {
			t.Fatal(err)
		}
		if err = os.WriteFile("otra.json", []byte(strings.Replace(string(raw), `"Ejemplo"`, `"`+titulo+`"`, 1)), 0600); err != nil {
			t.Fatal(err)
		}
		return s.Proponer("otra.json")
	}
	config("")
	_, err := otra("Sin revisor independiente")
	// No hay revisor por defecto global: el mensaje lleva al equipo del proyecto, no a un bloque global.
	for _, dice := range []string{"este proyecto no tiene equipo", "equipo proponer", "equipo aprobar", "mismo proveedor", `{"encargo":{"revisor_mismo_proveedor":true}}`} {
		if err == nil || !strings.Contains(err.Error(), dice) {
			t.Fatalf("sin %q: %v", dice, err)
		}
	}
	if strings.Contains(err.Error(), "revisor_por_defecto") {
		t.Fatalf("sugiere un revisor por defecto: %v", err)
	}
	config(`"revisor_por_defecto":"codex"`)
	if p, err := otra("Revisa codex"); err != nil || !strings.Contains(p.Propuesta.Tarjeta(), "Revisa codex") {
		t.Fatalf("%v %+v", err, p.Propuesta.Tarjeta())
	}
	// La primera se aprobó con la excepción. Sin ella, no llega a entregarse.
	p := e.Propuesta
	p.Config.RevisorMismoProveedor = false
	if err := p.revisionIndependiente(); err == nil {
		t.Fatal("entregaría con revisión del mismo proveedor")
	}
	p.Ruta = rutaArreglo
	if err := p.revisionIndependiente(); err != nil {
		t.Fatalf("un arreglo no tiene revisor: %v", err)
	}
}
