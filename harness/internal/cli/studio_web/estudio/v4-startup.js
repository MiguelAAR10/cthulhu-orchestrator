// Startup → Competidores y señales. Solo lectura y solo datos guardados en el proyecto: Studio no
// sale a internet. Cada competidor con su enlace y la fecha en que se revisó por última vez.
import { el, glifo, icon, known, say, plural } from './v4-util.js'

const fecha = (d) => (d ? new Date(d + 'T12:00:00').toLocaleDateString('es', { day: 'numeric', month: 'short', year: 'numeric' }) : 'desconocida')
const enlace = (href, texto) => (href ? el('a.enlace', { href, target: '_blank', rel: 'noopener noreferrer' }, texto, icon('flecha')) : el('span.nose', { text: 'sin enlace' }))

export function crearStartup({ alPreguntar }) {
  const S = { d: null, sel: '' }
  const cuerpo = el('div.tab-cuerpo')
  const cab = el('div.tab-cab')
  const panel = el('aside.panel', { 'aria-label': 'Competidor', tabindex: '-1' })
  const raiz = el('section.tablero.startup', { 'aria-label': 'Competidores y señales' }, el('div.tab-izq', {}, cab, cuerpo), panel)

  function pintar() {
    const d = S.d
    if (!d) { cab.replaceChildren(); cuerpo.replaceChildren(el('p.aviso', { text: 'Competidores desconocidos: ' + say(S.fallo, 'sin respuesta') })); return }
    cab.replaceChildren(
      el('div.resumen', {}, el('div.cifra', {}, el('span.k', { text: 'Competidores' }), el('b', { text: String(d.competidores.length) })),
        el('div.cifra', {}, el('span.k', { text: 'Señales' }), el('b', { text: String(d.senales.length) })),
        el('div.cifra', {}, el('span.k', { text: 'Revisado' }), el('b.fecha', { text: d.hay ? fecha(d.revisado) : 'nunca' }), el('small', { text: d.hay ? 'según ' + d.revisado_segun : '' }))),
      el('p.rotulo-in.sololectura', { text: 'Solo lectura · datos guardados' }))
    if (!d.hay) {
      cuerpo.replaceChildren(el('div.vacia.grande', {}, glifo('startup'), el('p', { text: 'Este proyecto no tiene estudio de competidores guardado. Pídeselo a Atena.' })))
      raiz.classList.remove('con-panel'); return
    }
    const grupos = d.grupos.length ? d.grupos : [{ id: '', nombre: 'Competidores', que: '' }]
    const sin = d.competidores.filter((c) => !d.grupos.some((g) => g.id === c.grupo))
    cuerpo.replaceChildren(
      el('div.rivales', {}, grupos.map((g) => {
        const suyos = g.id ? d.competidores.filter((c) => c.grupo === g.id) : d.competidores
        return suyos.length ? el('section.grupo', {}, el('h3', {}, g.nombre, el('em', { text: String(suyos.length) })), g.que ? el('p.muted', { text: g.que }) : null,
          el('div.pila', {}, suyos.map(tarjeta))) : null
      }), d.grupos.length && sin.length ? el('section.grupo', {}, el('h3', { text: 'Sin grupo' }), el('div.pila', {}, sin.map(tarjeta))) : null),
      el('section.senales', {}, el('h3', {}, glifo('evidencias'), 'Señales'), d.senales.length ? el('ol.linea.ancha', {}, d.senales.map((s) => el('li', {},
        el('b', { text: s.texto }), el('small', {}, `${fecha(s.fecha)}${known(s.competidor) ? ' · ' + s.competidor : ''} · `, enlace(s.enlace, 'fuente'))))) : el('p.vacia', { text: 'Sin señales guardadas todavía.' })),
      el('p.muted', { text: `Fuente: ${say(d.fuente)}.` }))
    pintarPanel()
  }
  function tarjeta(c) {
    return el('button.tarjeta' + (c.id === S.sel ? '.foco' : ''), { type: 'button', on: { click: () => { S.sel = S.sel === c.id ? '' : c.id; pintar() } } },
      el('span.k', {}, el('b', { text: say(c.licencia, '') }), el('em.fecha', { text: 'revisado ' + fecha(c.revisado) })),
      el('span.nm', { text: c.nombre }), el('span.que', { text: say(c.que, '') }))
  }
  function pintarPanel() {
    const c = S.d?.competidores.find((x) => x.id === S.sel)
    raiz.classList.toggle('con-panel', !!c)
    if (!c) { panel.replaceChildren(); return }
    panel.replaceChildren(
      el('header', {}, el('span.k', {}, glifo('startup'), 'Competidor'), el('button.icon-btn.cerrar', { type: 'button', 'aria-label': 'Cerrar', on: { click: () => { S.sel = ''; pintar() } } }, icon('cerrar'))),
      el('h2', { text: c.nombre }), el('p.que', { text: say(c.que) }),
      el('dl.datos', {}, el('div', {}, el('dt', { text: 'Tomamos' }), el('dd', { text: say(c.tomamos) })), el('div', {}, el('dt', { text: 'Evitamos' }), el('dd', { text: say(c.evitamos) })),
        el('div', {}, el('dt', { text: 'Licencia' }), el('dd', { text: say(c.licencia) })), el('div', {}, el('dt', { text: 'Revisado' }), el('dd', { text: fecha(c.revisado) }))),
      el('p', {}, enlace(c.enlace, 'Ver el producto')), c.novedades ? el('p', {}, enlace(c.novedades, 'Sus novedades')) : null,
      el('footer', {}, el('button.btn.sm', { type: 'button', on: { click: () => alPreguntar(`Sobre ${c.nombre}: `) } }, 'Pregúntale a Atena')))
  }
  return {
    raiz,
    cargar(sobre) { S.d = sobre?.datos || null; S.fallo = sobre?.fallo || ''; pintar() },
    escape() { if (S.sel) { S.sel = ''; pintar(); return true } return false },
  }
}
