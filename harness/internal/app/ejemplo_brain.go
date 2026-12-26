package app

import (
	"strings"
	"time"

	"orq/internal/discovery"
)

// BrainEjemplo es el Brain de la tienda de muestra: una reunión ya leída sobre el mapa de ejemplo,
// con una disputa que te espera y otra sin prisa. Solo para enseñar Studio; nada de esto ocurrió.
func BrainEjemplo() *discovery.Indice {
	m, _ := mapaEjemplo()
	h := strings.Repeat("e", 64)
	fecha := time.Date(2026, 12, 20, 10, 0, 0, 0, time.UTC)
	rel := func(tipo, a string) []discovery.Relacion {
		return []discovery.Relacion{{Tipo: tipo, A: a, Procedencia: "escriba"}}
	}
	af := func(n, texto, clase, horizonte string, desde int, rs []discovery.Relacion) discovery.Afirmacion {
		return discovery.Afirmacion{ID: h[:8] + "-" + n, Original: h, Texto: prefijoEjemplo + texto, Cita: discovery.Cita{Desde: desde, Hasta: desde, Texto: texto},
			Clase: clase, Horizonte: horizonte, Relaciones: rs}
	}
	return discovery.Construir(discovery.Entrada{
		Mapa: m, Adoptado: true, Version: 1,
		Decisiones: []discovery.Decision{{Slug: "un-cobro-por-pedido", Titulo: "Cada pedido se cobra una sola vez", Fuente: "ejemplo"}},
		Originales: []discovery.Original{{Huella: h, Tipo: "reunion", Nombre: "ejemplo", Origen: "ejemplo", Etiquetas: []string{"caja"}, Fecha: fecha, Lineas: 12}},
		Extracciones: []discovery.Extraccion{{Original: h, Modelo: "ejemplo", Fecha: fecha, Descartadas: []discovery.Descartada{}, Afirmaciones: []discovery.Afirmacion{
			af("1", "La caja cobra con la pasarela de pago", "observado", "ahora", 2, rel("implementa", "cobrar")),
			af("2", "Un cupón grande puede dejar saldo a favor del cliente", "dicho", "proximo", 4, rel("contradice", "nunca-negativo")),
			af("3", "Algún día un pedido podría cobrarse en dos pagos", "hipotesis", "futuro", 7, rel("contradice", "nota/un-cobro-por-pedido")),
			af("4", "Cuántas devoluciones hay al mes", "desconocido", "senal", 10, rel("depende_de", "devolver")),
		}}},
		Intactos:   map[string]bool{h: true},
		Adopciones: map[string]string{},
	})
}
