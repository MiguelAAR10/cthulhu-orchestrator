package app

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"orq/internal/config"
	"orq/internal/gitx"
)

// Un proyecto de ejemplo enseña Studio sin gastar tokens. Sus misiones no son encargos: no tienen
// diario, ni carpeta, ni un ID que el motor acepte. Por eso no se pueden aprobar, ejecutar ni medir.
const (
	marcaEjemplo   = ".cthulhu-ejemplo.json"
	RotuloEjemplo  = "Datos de ejemplo"
	prefijoEjemplo = "Ejemplo: "
)

var errEjemplo = errors.New("esta carpeta es de ejemplo: aquí no se propone, aprueba ni ejecuta nada. Usa Cthulhu en un proyecto tuyo")

// EsEjemplo dice si una carpeta la creó «cthulhu demo».
func EsEjemplo(raiz string) bool {
	raw, err := os.ReadFile(filepath.Join(raiz, marcaEjemplo))
	var m struct {
		Ejemplo bool `json:"datos_de_ejemplo"`
	}
	return err == nil && json.Unmarshal(raw, &m) == nil && m.Ejemplo
}

var archivosEjemplo = map[string]string{
	marcaEjemplo: "{\"datos_de_ejemplo\": true}\n",
	".gitignore": ".orq/\n__pycache__/\n",
	"README.md": `# Tienda de ejemplo

**Datos de ejemplo.** Lo creó «cthulhu demo» para enseñar Studio. Las misiones que se ven no
ocurrieron: ningún agente trabajó aquí y no se pueden aprobar ni ejecutar.

Para verlo, desde esta carpeta: ` + "`cthulhu studio --puerto 13160`" + `. Para quitarlo, borra la carpeta.
`,
	"CONTEXT.md": "# Contexto\n\n- **Pedido:** lo que un cliente confirma. Una vez cobrado no se cobra otra vez.\n- **Cupón:** descuento con fecha de fin.\n",
	"tienda/pedidos.py": `"""Pedidos de la tienda de ejemplo."""

from tienda.cupones import descuento


def total(precios, cupon=None):
    """Suma el pedido y resta el cupón, sin bajar de cero."""
    suma = sum(precios)
    return max(0, suma - descuento(suma, cupon))
`,
	"tienda/cupones.py": `"""Cupones de la tienda de ejemplo."""

CUPONES = {"HOLA10": 10}


def descuento(suma, cupon):
    """Devuelve cuánto se resta. Un cupón desconocido no resta nada."""
    return suma * CUPONES.get(cupon, 0) // 100
`,
	"tests/__init__.py": "",
	"tests/test_pedidos.py": `import unittest

from tienda.pedidos import total


class Total(unittest.TestCase):
    def test_cupon(self):
        self.assertEqual(total([60, 40], "HOLA10"), 90)

    def test_cupon_desconocido(self):
        self.assertEqual(total([60, 40], "NADA"), 100)
`,
}

// CrearEjemplo escribe el proyecto en una carpeta nueva o vacía. Nunca pisa nada.
func CrearEjemplo(carpeta string) (string, error) {
	dir, err := filepath.Abs(carpeta)
	if err != nil {
		return "", err
	}
	ents, err := os.ReadDir(dir)
	switch {
	case err != nil && !errors.Is(err, os.ErrNotExist):
		return "", err
	case len(ents) > 0:
		return "", fmt.Errorf("%s no está vacía. Elige otra carpeta: aquí no se escribió nada", dir)
	}
	for ruta, texto := range archivosEjemplo {
		path := filepath.Join(dir, ruta)
		if err = os.MkdirAll(filepath.Dir(path), 0755); err != nil {
			return "", err
		}
		f, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0644)
		if err != nil {
			return "", err
		}
		_, err = f.WriteString(texto)
		if err = errors.Join(err, f.Close()); err != nil {
			return "", err
		}
	}
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	for _, args := range [][]string{
		{"init", "--quiet", "--initial-branch=main"},
		{"add", "-A"},
		{"-c", "user.name=Cthulhu demo", "-c", "user.email=demo@example.invalid", "-c", "commit.gpgsign=false", "-c", "core.hooksPath=/dev/null",
			"commit", "--quiet", "-m", "Proyecto de ejemplo"},
	} {
		if _, err = gitx.Principal(ctx, dir, args...); err != nil {
			return "", fmt.Errorf("los archivos están en %s, pero falló git: %w", dir, err)
		}
	}
	if real, err := filepath.EvalSymlinks(dir); err == nil {
		dir = real
	}
	return dir, nil
}

// Las horas parten del arranque, para que la muestra parezca de hoy sin moverse en cada lectura.
var origenEjemplo = time.Now()

// MisionesEjemplo son las misiones de muestra: una propuesta, una en curso, una retomada y una entregada.
func MisionesEjemplo() []MisionStudio {
	hace := func(min int) time.Time { return origenEjemplo.Add(-time.Duration(min) * time.Minute) }
	etapa := func(clave, estado string, de, a int, por, causa string) EtapaStudio {
		e := EtapaStudio{Clave: clave, Nombre: nombreEtapa[clave], Estado: estado, Inicio: hace(de), Por: por, Causa: causa}
		if a >= 0 {
			e.Fin = hace(a)
		}
		return e
	}
	agente := func(rol, modelo, estado, haciendo string, desde int) AgenteStudio {
		a := AgenteStudio{Rol: rol, Modelo: modelo, Estado: estado, Haciendo: haciendo}
		if desde > 0 {
			a.Desde = hace(desde)
		}
		return a
	}
	c := config.Defecto().Encargo // los modelos que usaría una instalación sin configurar
	dirige, construye, revisa := "claude "+c.Orquestador.Modelo, "claude "+c.Constructor.Modelo, "claude "+c.Revisor.Modelo
	const sigue = -1
	prueba := "python3 -m unittest"

	propuesta := MisionStudio{ID: "ejemplo-propuesta", Titulo: "Avisar cuando un cupón ya venció", ParaQue: "Que el cliente sepa por qué no le bajó el precio.",
		Estado: "Espera tu sí", Responsable: "Tú", TuTurno: true, Reglas: []string{"Un cupón vencido nunca descuenta.", "El pedido se puede confirmar sin cupón."}}
	propuesta.DetalleStudio = DetalleStudio{Instrucciones: "Añadir fecha de fin a los cupones y un mensaje claro al usarlos fuera de plazo.", Fin: "Un cupón vencido no descuenta y el mensaje dice la fecha.",
		Toca: []string{"tienda/cupones.py", "tests/"}, NoToca: []string{"tienda/pedidos.py"},
		Historia: []EtapaStudio{etapa("aprobar", EtapaEnEspera, 6, sigue, "", "")}}

	curso := MisionStudio{ID: "ejemplo-en-curso", Titulo: "Buscar pedidos por nombre del cliente", ParaQue: "Encontrar un pedido sin pedirle el número al cliente.",
		Estado: "En construir", Responsable: "Constructor " + construye, Rama: "encargo/ejemplo-en-curso", Reglas: []string{"La búsqueda no cambia ningún pedido."}}
	curso.DetalleStudio = DetalleStudio{Instrucciones: "Búsqueda sin distinguir mayúsculas ni tildes.", Fin: "Buscar «jose» encuentra a «José».", Toca: []string{"tienda/buscar.py", "tests/"}, Viva: true, Siguiente: "comprobar el cambio",
		Historia: []EtapaStudio{etapa("aprobar", EtapaHecha, 19, 14, "", ""), etapa("preparar", EtapaHecha, 14, 13, "", ""),
			etapa("construir", EtapaEnCurso, 12, sigue, "La búsqueda aún no existe en el código.", "")},
		Agentes: []AgenteStudio{agente("Orquestador", dirige, AgenteEspera, "Espera al constructor", 0),
			agente("Constructor", construye, AgenteTrabaja, "Construyendo el cambio", 12), agente("Revisor", revisa, AgenteDescansa, "Aún no le toca", 0)}}

	retomada := MisionStudio{ID: "ejemplo-retomada", Titulo: "Que un pago repetido no cobre dos veces", ParaQue: "Que nadie pague doble si se corta la conexión.",
		Estado: "En revisar", Responsable: "Revisor " + revisa, Rama: "encargo/ejemplo-retomada", Reglas: []string{"Un pedido se cobra una sola vez, aunque se repita la petición."},
		Evidencia: []string{"Comprobación: exit 0 · " + prueba}}
	retomada.DetalleStudio = DetalleStudio{Instrucciones: "Guardar cada cobro con el número de pedido y rechazar el segundo.", Fin: "Repetir el cobro devuelve el primero.", Toca: []string{"tienda/pagos.py", "tests/"}, Viva: true, Siguiente: "entregar, si el revisor aprueba",
		Historia: []EtapaStudio{etapa("aprobar", EtapaHecha, 52, 47, "", ""), etapa("preparar", EtapaHecha, 47, 46, "", ""),
			etapa("construir", EtapaInterrumpida, 46, 38, "Falta la regla de cobro único.", "Algo cortó al agente a mitad del trabajo. Cthulhu lo retomó solo."),
			etapa("construir", EtapaHecha, 37, 21, "Se retoma lo que quedó a medias.", ""),
			etapa("comprobar", EtapaHecha, 21, 20, "", ""), etapa("revisar", EtapaEnCurso, 3, sigue, "La comprobación pasó; falta otra mirada.", "")},
		Agentes: []AgenteStudio{agente("Orquestador", dirige, AgenteEspera, "Espera al revisor", 0),
			agente("Constructor", construye, AgenteTermino, "Entregó el cambio", 0), agente("Revisor", revisa, AgenteTrabaja, "Revisando el cambio", 3)}}

	entregada := MisionStudio{ID: "ejemplo-entregada", Titulo: "El total nunca baja de cero", ParaQue: "Que un cupón grande no deje un pedido en negativo.",
		Estado: "Terminada", Responsable: "Tú", TuTurno: true, Terminada: true, Rama: "encargo/ejemplo-entregada", Commit: "commit-de-ejemplo", Cambios: " 2 files changed, 14 insertions(+), 1 deletion(-)",
		Reglas: []string{"El total de un pedido nunca es negativo."}, Evidencia: []string{"Comprobación: exit 0 · " + prueba, "Revisión: aprobar"}}
	entregada.DetalleStudio = DetalleStudio{Instrucciones: "Limitar el descuento al importe del pedido.", Fin: "Un cupón mayor que el pedido deja el total en 0.", Toca: []string{"tienda/pedidos.py", "tests/"}, Cierre: hace(95),
		Historia: []EtapaStudio{etapa("aprobar", EtapaHecha, 130, 122, "", ""), etapa("preparar", EtapaHecha, 122, 121, "", ""),
			etapa("construir", EtapaHecha, 121, 108, "El límite no existía.", ""), etapa("comprobar", EtapaHecha, 108, 107, "", ""),
			etapa("revisar", EtapaHecha, 106, 98, "", ""), etapa("entregar", EtapaHecha, 97, 95, "", "")},
		Agentes: []AgenteStudio{agente("Orquestador", dirige, AgenteTermino, "Entregó la misión", 0),
			agente("Constructor", construye, AgenteTermino, "Entregó el cambio", 0), agente("Revisor", revisa, AgenteTermino, "Aprobó el cambio", 0)}}

	out := []MisionStudio{propuesta, entregada, curso, retomada}
	for i := range out {
		m := &out[i]
		m.Titulo = prefijoEjemplo + m.Titulo // así se reconoce en cualquier vista
		m.Prioridad, m.Minutos, m.Comando = "normal", Desconocido, prueba
		m.Pasos = pasosDe(m.Historia, rutaMision)
		m.contar(EstadoEncargo{})
		for _, h := range m.Historia {
			for _, t := range []time.Time{h.Inicio, h.Fin} {
				if t.After(m.Ultimo) {
					m.Ultimo = t
				}
			}
		}
	}
	return out
}
