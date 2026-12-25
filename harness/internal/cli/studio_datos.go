package cli

import "orq/internal/app"

// recuentoStudio son los números del trabajo, sin nada de cómo se enseñan.
type recuentoStudio struct {
	Pendientes int  // esperan al responsable
	Frentes    int  // aprobado y sin cerrar
	Backlog    int  // propuesto y sin aprobar
	SinContar  bool // algún proyecto no se pudo leer: un cero podría no serlo
}

// esPropuesta es una tarjeta que nadie ha aprobado todavía, le toque o no al responsable.
func esPropuesta(m app.MisionStudio) bool {
	n := len(m.Historia)
	return !m.Terminada && !m.Ilegible && !m.Detenida && n > 0 && m.Historia[n-1].Clave == "aprobar" && m.Historia[n-1].Estado != app.EtapaHecha
}

// esFrente es trabajo aprobado que aún no está cerrado: en marcha, parado, en cola o entregado sin aceptar.
func esFrente(m app.MisionStudio) bool {
	return !m.Ilegible && !esPropuesta(m) && (!m.Terminada || m.TuTurno)
}

func recontar(ps []proyectoStudio, ms []app.MisionStudio) recuentoStudio {
	var r recuentoStudio
	for _, m := range ms {
		if m.TuTurno {
			r.Pendientes++
		}
		if esFrente(m) {
			r.Frentes++
		}
		if esPropuesta(m) {
			r.Backlog++
		}
	}
	for _, x := range ps {
		r.SinContar = r.SinContar || x.Leido && x.Fallo != ""
	}
	return r
}
