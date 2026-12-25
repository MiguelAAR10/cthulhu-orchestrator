package app

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"time"

	"orq/internal/config"
	"orq/internal/gitx"
	"orq/internal/mapa"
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

// MisionesEjemplo son las misiones de muestra: propuesta, en curso, retomada, entregada e integrada.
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

	integrada := MisionStudio{ID: "ejemplo-integrada", Titulo: "Un cupón desconocido no descuenta", ParaQue: "Que un código mal escrito no cambie el precio.",
		Estado: "Integrada en main", Responsable: "Nadie", Terminada: true, Rama: "encargo/ejemplo-integrada", Commit: "commit-de-ejemplo", Cambios: " 2 files changed, 9 insertions(+)",
		Reglas: []string{"Un cupón que no existe vale cero."}, Evidencia: []string{"Comprobación: exit 0 · " + prueba, "Revisión: aprobar"}}
	integrada.DetalleStudio = DetalleStudio{Instrucciones: "Tratar un código que no está en la lista como descuento cero.", Fin: "Un código inventado deja el total igual.", Toca: []string{"tienda/cupones.py", "tests/"}, Cierre: hace(1500),
		Historia: []EtapaStudio{etapa("aprobar", EtapaHecha, 1540, 1535, "", ""), etapa("preparar", EtapaHecha, 1535, 1534, "", ""),
			etapa("construir", EtapaHecha, 1534, 1520, "La regla no estaba escrita.", ""), etapa("comprobar", EtapaFallida, 1520, 1519, "", "Una prueba esperaba 100 y recibió 90."),
			etapa("construir", EtapaHecha, 1518, 1512, "Se corrige lo que marcó la prueba.", ""), etapa("comprobar", EtapaHecha, 1512, 1511, "", ""),
			etapa("revisar", EtapaHecha, 1510, 1503, "", ""), etapa("entregar", EtapaHecha, 1502, 1500, "", "")},
		Agentes: []AgenteStudio{agente("Orquestador", dirige, AgenteTermino, "Entregó la misión", 0),
			agente("Constructor", construye, AgenteTermino, "Entregó el cambio", 0), agente("Revisor", revisa, AgenteTermino, "Aprobó el cambio", 0)}}

	out := []MisionStudio{propuesta, entregada, curso, retomada, integrada}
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

// lineaEjemplo pone hora y contexto a quien actuó en una misión de muestra. Una de las sesiones del
// orquestador se llenó y siguió en otra, para que se vea cómo se cuenta.
func lineaEjemplo(m MisionStudio, ahora time.Time) []TramoEjecucion {
	out := []TramoEjecucion{}
	contexto := func(tokens int64, modelo string) *Contexto {
		ventana, limite := int64(1_000_000), int64(200_000)
		return &Contexto{Tokens: &tokens, Ventana: &ventana, Limite: &limite, Pasado: tokens >= limite, Modelo: modelo}
	}
	poner := func(rol string, desde, hasta time.Time, estado string, c *Contexto) {
		t := TramoEjecucion{Rol: rol, Intento: 1, Inicio: desde, Estado: estado, Contexto: c, Segundos: enSegundos(ahora.Sub(desde))}
		if !hasta.IsZero() {
			t.Fin, t.Segundos = &hasta, enSegundos(hasta.Sub(desde))
		}
		out = append(out, t)
	}
	modelo := map[string]string{}
	for _, a := range m.Agentes {
		modelo[a.Rol] = a.Modelo
	}
	fin := time.Time{}
	for i, h := range m.Historia {
		rol := map[string]string{"construir": "Constructor", "comprobar": "Cthulhu", "revisar": "Revisor"}[h.Clave]
		if rol == "" {
			continue
		}
		estado := AgenteTermino
		switch h.Estado {
		case EtapaEnCurso:
			estado = AgenteTrabaja
		case EtapaInterrumpida:
			estado = tramoCortado
		case EtapaFallida:
			estado = tramoFallo
		}
		var c *Contexto
		if rol != "Cthulhu" {
			c = contexto(int64(38_000+17_000*i), modelo[rol])
		}
		poner(rol, h.Inicio, h.Fin, estado, c)
		fin = h.Fin
	}
	if len(out) > 0 {
		desde, estado := out[0].Inicio, AgenteTermino
		if fin.IsZero() {
			estado = AgenteTrabaja
		}
		if m.Construcciones > 1 { // la que se llenó
			corte := out[1].Inicio
			poner("Orquestador", desde, corte, AgenteTermino, contexto(204_000, modelo["Orquestador"]))
			out[len(out)-1].Renovada, desde = true, corte
		}
		poner("Orquestador", desde, fin, estado, contexto(61_000, modelo["Orquestador"]))
	}
	return out
}

// mapaEjemplo es el mapa de la tienda de muestra. Sus citas señalan los archivos de archivosEjemplo.
func mapaEjemplo() (mapa.Mapa, map[string]mapa.Cita) {
	const pedido, tope, descuento = "tienda/pedidos.py:6", "tienda/pedidos.py:9", "tienda/cupones.py:6"
	const pruebaCupon, pruebaNada = "tests/test_pedidos.py:7", "tests/test_pedidos.py:10"
	m := mapa.Mapa{
		Producto: mapa.Producto{Nombre: "Tienda de ejemplo", Que: "Una tienda pequeña que cobra pedidos y aplica cupones.", ParaQuien: "Quien atiende la caja.", Citas: []string{"README.md:1"}},
		Componentes: []mapa.Componente{
			{ID: "pedidos", Nombre: "Pedidos", Proposito: "Suma lo que se compra y lo cobra una sola vez.", Rutas: []string{"tienda/pedidos.py"}},
			{ID: "cupones", Nombre: "Cupones", Proposito: "Decide cuánto se descuenta.", Rutas: []string{"tienda/cupones.py"}},
		},
		Reglas: []mapa.Regla{
			{ID: "nunca-negativo", Texto: "El total de un pedido nunca es negativo.", Componente: "pedidos", Codigo: []string{tope}, Pruebas: []string{pruebaCupon}},
			{ID: "cupon-desconocido", Texto: "Un cupón que no existe vale cero.", Componente: "cupones", Codigo: []string{descuento}, Pruebas: []string{pruebaNada}},
		},
		Funciones: []mapa.Funcion{
			{ID: "cobrar", Nombre: "Cobrar un pedido", Proposito: "Que el cliente pague lo justo, una vez.", Componentes: []string{"pedidos"}, Reglas: []string{"nunca-negativo"}, Misiones: []string{"ejemplo-entregada", "ejemplo-retomada"}, Codigo: []string{pedido}, Pruebas: []string{pruebaCupon}},
			{ID: "buscar", Nombre: "Buscar un pedido", Proposito: "Encontrarlo sin saber su número.", Componentes: []string{"pedidos"}, Misiones: []string{"ejemplo-en-curso"}},
			{ID: "aplicar-cupon", Nombre: "Aplicar un cupón", Proposito: "Bajar el precio con un código.", Componentes: []string{"cupones", "pedidos"}, Reglas: []string{"cupon-desconocido"}, Misiones: []string{"ejemplo-integrada"}, Codigo: []string{descuento}, Pruebas: []string{pruebaNada}},
			{ID: "vencer-cupon", Nombre: "Avisar de un cupón vencido", Proposito: "Explicar por qué no bajó el precio.", Componentes: []string{"cupones"}, Depende: []string{"aplicar-cupon"}, Misiones: []string{"ejemplo-propuesta"}},
			{ID: "devolver", Nombre: "Devolver un pedido", Proposito: "Deshacer una compra.", Componentes: []string{"pedidos"}, Depende: []string{"cobrar"}},
		},
		Personas:     []mapa.Vecino{{ID: "caja", Nombre: "Quien atiende la caja", Que: "Cobra y aplica cupones."}},
		Sistemas:     []mapa.Vecino{{ID: "banco", Nombre: "Pasarela de pago", Que: "Autoriza cada cobro."}},
		Contenedores: []mapa.Contenedor{{ID: "programa", Nombre: "Programa de la tienda", Tecnologia: "Python", Que: "Calcula y cobra los pedidos.", Componentes: []string{"pedidos", "cupones"}, Usa: []string{"banco"}, Citas: []string{pedido}}},
	}
	citas := map[string]mapa.Cita{"README.md:1": {Ruta: "README.md", Linea: 1, Estado: mapa.CitaVigente}}
	for _, c := range []mapa.Cita{{Ruta: "tienda/pedidos.py", Linea: 6}, {Ruta: "tienda/pedidos.py", Linea: 9}, {Ruta: "tienda/cupones.py", Linea: 6},
		{Ruta: "tests/test_pedidos.py", Linea: 7, Prueba: true}, {Ruta: "tests/test_pedidos.py", Linea: 10, Prueba: true}} {
		c.Estado = mapa.CitaVigente
		citas[c.String()] = c
	}
	return m, citas
}

func funcionEjemplo(id string) string {
	m, _ := mapaEjemplo()
	for _, f := range m.Funciones {
		if slices.Contains(f.Misiones, id) {
			return f.Nombre
		}
	}
	return Desconocido
}
