// Negocio → Evolución: la gráfica de tickets creados e integrados en el tiempo, y debajo lo que
// entró, del más reciente al más antiguo. Sin mensajes de commit ni archivos.
// Builder → Respuestas: lo que los agentes preguntan y lo que se decidió.
import { el, svg, glifo, known, say, plural, DESCONOCIDO } from './v4-util.js'

const dia = (t) => (t && !String(t).startsWith('0001') ? String(t).slice(0, 10) : null)
const bonita = (d) => new Date(d + 'T12:00:00').toLocaleDateString('es', { day: 'numeric', month: 'short' })

/** Dos escaleras acumuladas sobre los mismos días. */
function grafica(creadas, integradas) {
  const dias = [...new Set([...creadas, ...integradas])].sort()
  if (!dias.length) return el('p.vacia.grande', { text: 'Sin fechas todavía: la gráfica aparece con el primer ticket.' })
  const W = 860, H = 260, L = 44, R = 20, T = 18, B = 34
  const t0 = new Date(dias[0]).getTime(), t1 = Math.max(new Date(dias.at(-1)).getTime(), t0 + 864e5)
  const total = Math.max(1, creadas.length)
  const x = (d) => L + (new Date(d).getTime() - t0) / (t1 - t0) * (W - L - R), y = (n) => H - B - n / total * (H - T - B)
  const s = svg('svg', { viewBox: `0 0 ${W} ${H}`, class: 'grafica', role: 'img', 'aria-label': `Tickets: ${creadas.length} creados y ${integradas.length} integrados` })
  for (let i = 0; i <= 4; i++) {
    const n = Math.round(total * i / 4), yy = y(n)
    s.append(svg('path', { d: `M${L} ${yy}H${W - R}`, class: 'rejilla' }))
    const t = svg('text', { x: L - 8, y: yy + 4, 'text-anchor': 'end' }); t.textContent = n; s.append(t)
  }
  for (const d of [dias[0], dias.at(-1)]) { const t = svg('text', { x: x(d), y: H - 10, 'text-anchor': d === dias[0] ? 'start' : 'end' }); t.textContent = bonita(d); s.append(t) }
  const escalera = (lista, cls) => {
    const orden = [...lista].sort()
    let d = `M${L} ${y(0)}`, n = 0
    for (const f of orden) { n++; d += `H${x(f)}V${y(n)}` }
    d += `H${W - R}`
    s.append(svg('path', { d, class: 'serie ' + cls }))
    const t = svg('text', { x: W - R, y: y(n) - 8, 'text-anchor': 'end', class: 'etq ' + cls }); t.textContent = `${n} ${cls === 'creadas' ? 'creados' : 'integrados'}`; s.append(t)
  }
  escalera(creadas, 'creadas'); escalera(integradas, 'integradas')
  return s
}

// Minutos tuyos por misión aceptada: solo los suyos y, al lado, repartiendo también lo fallido,
// lo cancelado y lo que no se sabe de qué misión es. Sin dato, «desconocido».
const min = (v) => (v == null ? DESCONOCIDO : `${Math.round(v)} min`)
function minutos(sobre) {
  const m = sobre?.datos
  const celda = (k, v, s) => el('div.cifra', {}, el('span.k', { text: k }), el('b', { class: v == null ? 'nose' : '', text: min(v) }), el('small', { text: s }))
  return el('div.resumen.minutos', { role: 'group', 'aria-label': 'Minutos tuyos por misión aceptada' },
    celda('Tuyos por aceptada', m?.minutos_propios_por_aceptada, 'solo los de cada aceptada'),
    celda('Totales por aceptada', m?.minutos_totales_por_aceptada, 'también lo fallido y lo sin asignar'),
    aceptadas(m, sobre))
}
// Si alguna misión no se pudo leer, la cifra no es segura: «desconocido», nunca un 0.
function aceptadas(m, sobre) {
  const sabe = m && !m.datos_de_ejemplo && !(m.sin_saber > 0)
  const nota = m?.datos_de_ejemplo ? 'el ejemplo no se mide' : m?.sin_saber > 0 ? `${m.sin_saber} sin poder leer` : m ? '' : say(sobre?.fallo, 'sin respuesta')
  return el('div.cifra', {}, el('span.k', { text: 'Aceptadas' }), el('b', { class: sabe ? '' : 'nose', text: sabe ? String(m.aceptadas) : DESCONOCIDO }), el('small', { text: nota }))
}

export function crearEvolucion() {
  const raiz = el('section.hoja', { 'aria-label': 'Evolución' })
  return {
    raiz,
    cargar(sobre, medicion) {
      const t = sobre?.datos
      if (!t) { raiz.replaceChildren(el('p.aviso', { text: 'Evolución desconocida: ' + say(sobre?.fallo, 'sin respuesta') })); return }
      const creadas = (t.tarjetas || []).map((x) => dia(x.creada)).filter(Boolean)
      const integradas = (t.evolucion || []).map((x) => dia(x.entregado)).filter(Boolean)
      const sinFecha = (t.tarjetas || []).length - creadas.length
      raiz.replaceChildren(
        el('div.hoja-cab', {}, el('h2', { text: 'Evolución de los tickets' }), t.datos_de_ejemplo ? el('p.rotulo-in', { text: 'Ejemplo · datos inventados' }) : null),
        el('div.leyenda-g', {}, el('span.creadas', { text: 'Creados' }), el('span.integradas', { text: 'Integrados' }), sinFecha ? el('span.muted', { text: `${sinFecha} sin fecha` }) : null),
        grafica(creadas, integradas),
        minutos(medicion),
        el('h3', { text: 'Lo que entró' }),
        (t.evolucion || []).length ? el('ol.linea.ancha', {}, [...t.evolucion].reverse().map((v) => el('li.vigente', {},
          el('b', { text: (v.titulo || v.id).replace(/^Ejemplo:\s*/, '') }),
          el('small', { text: `${dia(v.entregado) ? bonita(dia(v.entregado)) : DESCONOCIDO}${known(v.funcion) ? ' · ' + v.funcion : ''}` }),
          v.para_que ? el('small', { text: v.para_que }) : null))) : el('p.vacia', { text: 'Todavía no se ha integrado nada.' }))
    },
  }
}

const ESTADO_R = { pendiente: ['espera', 'Te espera'], en_equipo: ['marcha', 'Espera a otro agente'], respondida: ['probada', 'Respondida'], propuesta: ['prevista', 'Propuesta'], vencida: ['parada', 'Vencida'], retirada: ['desc', 'Retirada'], perdida: ['parada', 'Respuesta perdida'] }
export function crearRespuestas({ alPreguntar }) {
  const raiz = el('section.hoja', { 'aria-label': 'Respuestas' })
  return {
    raiz,
    cargar(sobre) {
      const r = sobre?.datos
      if (!r) { raiz.replaceChildren(el('p.aviso', { text: 'Respuestas desconocidas: ' + say(sobre?.fallo, 'sin respuesta') })); return }
      const rs = r.respuestas || []
      raiz.replaceChildren(
        el('div.hoja-cab', {}, el('h2', { text: 'Preguntas y decisiones' }), sobre.ejemplo ? el('p.rotulo-in', { text: 'Ejemplo' }) : null),
        el('p.que', { text: r.pendientes ? plural(r.pendientes, 'pregunta te espera', 'preguntas te esperan') : 'Nada te espera aquí.' }),
        rs.length ? el('ul.respuestas', {}, rs.map((x) => {
          const [k, t] = ESTADO_R[x.estado] || ['desc', say(x.estado)]
          return el('li' + (k === 'espera' ? '.roja' : ''), {},
            el('span.k', {}, el('i.mark.s-' + k), `${t} · ${say(x.tipo, '')}`, el('em', { text: `${say(x.de, '?')} → ${say(x.para, '?')}` })),
            el('b', { text: x.que || x.titulo || x.id }),
            x.motivo ? el('small', { text: x.motivo }) : null,
            x.respuesta ? el('p.resp', { text: x.respuesta }) : null,
            k === 'espera' ? el('button.btn.sm', { type: 'button', on: { click: () => alPreguntar(`Sobre «${x.que || x.titulo}»: `) } }, 'Respóndele a Atena') : null)
        })) : el('div.vacia.grande', {}, glifo('bandeja'), el('p', { text: 'Sin preguntas ni decisiones registradas.' })),
        (r.desconocido || []).length ? el('p.muted', { text: 'Desconocido: ' + r.desconocido.join(' · ') }) : null)
    },
  }
}
