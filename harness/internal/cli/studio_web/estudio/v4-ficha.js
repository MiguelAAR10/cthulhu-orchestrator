// La evaluación de un ticket en seis vistas, como el prototipo original: negocio, arquitectura,
// ejecución, entrega, validar e historia. Poco texto; nunca rutas ni nombres de archivos.
import { el, glifo, known, say, plural, DESCONOCIDO } from './v4-util.js'
import { mascota, hojaRol } from './v4-mascotas.js'

export const VISTAS = [
  ['negocio', 'Negocio', 'negocio'], ['arquitectura', 'Arquitectura', 'ingenieria'], ['ejecucion', 'Ejecución', 'builder'],
  ['entrega', 'Entrega', 'resultados'], ['validar', 'Validar', 'evidencias'], ['historia', 'Historia', 'bandeja'],
]
const PASO = { hecha: 'probada', curso: 'marcha', espera: 'espera', fallida: 'parada', pendiente: 'prevista' }
const fecha = (t) => (t && !String(t).startsWith('0001') ? new Date(t).toLocaleString('es', { day: 'numeric', month: 'short', hour: '2-digit', minute: '2-digit', hour12: false }) : DESCONOCIDO)
const durar = (s) => { if (s == null) return null; const m = Math.round(s / 60); return m < 60 ? `${m} min` : `${Math.floor(m / 60)} h ${m % 60} min` }
const fila = (t, v, otro) => el('div', {}, el('dt', { text: t }), el('dd', { class: known(v) ? '' : 'nose', text: say(v, otro) }))
const SIN_MEDIR = 'Aún sin medir'
const bloque = (titulo, ...kids) => el('section.bloque', {}, el('h3', { text: titulo }), ...kids)
const puntos = (xs) => (xs?.length ? el('ul.puntos', {}, xs.map((t) => el('li', { text: t }))) : el('p.nose', { text: 'Ninguno' }))

/** Una barra de pasos en píxeles: cada paso un cuadro con su estado. */
export function pasos(lista = [], conNombre = false) {
  return el('ol.pasos' + (conNombre ? '.con-nombre' : ''), { 'aria-label': 'Pasos' }, lista.map((p) =>
    el('li', { title: `${p.nombre}: ${p.estado}${p.veces > 1 ? ` · ${p.veces} veces` : ''}` }, el('i.mark.s-' + (PASO[p.estado] || 'desc')), conNombre ? el('span', { text: p.nombre + (p.veces > 1 ? ` ×${p.veces}` : '') }) : null)))
}

function negocio(f) {
  const n = f.negocio || {}
  return [
    el('p.que', { text: say(n.para_que, 'Para qué: desconocido') }),
    n.que ? el('p.que.sec', { text: n.que }) : null,
    bloque('Termina cuando', puntos(n.termina_cuando)),
    bloque('Reglas que no puede romper', puntos(n.reglas)),
    el('dl.datos', {}, fila('Prioridad', n.prioridad), fila('Aprobado', n.aprobacion ? 'Sí' : f.te_toca ? 'Espera tu sí' : null), n.plan ? fila('Plan', `${n.orden} de ${n.total}`) : null),
  ]
}
function arquitectura(f) {
  const a = f.arquitectura || {}, comps = a.componentes || []
  const papel = { cambia: 'Cambia', permitido: 'Puede tocar', vecino: 'Al lado' }
  const grupos = Object.entries(papel).map(([k, t]) => [t, comps.filter((c) => c.papel === k)]).filter(([, cs]) => cs.length)
  const nombre = (id) => comps.find((c) => c.id === id)?.nombre || null
  return [
    el('p.que', { text: comps.length ? `Toca ${plural(comps.length, 'componente')}.` : 'Sin componentes conocidos para este ticket.' }),
    ...grupos.map(([t, cs]) => bloque(t, el('ul.chips', {}, cs.map((c) => el('li', { title: say(c.proposito, '') }, glifo('ingenieria'), c.nombre))))),
    (a.relaciones || []).length ? bloque('Cómo se conectan', el('ul.puntos', {}, a.relaciones.map((r) => el('li', { text: `${say(nombre(r.de), 'otro')} → ${say(nombre(r.a), 'otro')}` })))) : null,
    el('dl.datos', {}, fila('Zonas del código', (a.toca || []).length ? plural(a.toca.length, 'zona') : null), fila('Fuera de los componentes', (a.sin_componente || []).length ? plural(a.sin_componente.length, 'zona nueva', 'zonas nuevas') : 'Ninguna')),
  ]
}
function ejecucion(f) {
  const e = f.ejecucion || {}
  return [
    pasos(e.pasos, true),
    bloque('Quién hizo qué', el('ul.gente', {}, (e.agentes || []).map((a) => el('li', {}, mascota(hojaRol(a.rol, a.modelo), 'idle', 30), el('span', {}, el('b', { text: a.rol }), el('small', { text: `${say(a.modelo)} · ${say(a.haciendo, a.estado)}` })))))),
    el('dl.datos', {}, fila('Trabajo', durar(e.trabajo_s), SIN_MEDIR), fila('Espera', durar(e.espera_s), SIN_MEDIR), fila('Construcciones', e.construcciones != null ? String(e.construcciones) : null, SIN_MEDIR), fila('Fallos', e.fallos != null ? String(e.fallos) : null, SIN_MEDIR)),
    e.tiempos_incompletos ? el('p.aviso', { text: 'Hubo cortes: los tiempos están incompletos.' }) : null,
    e.causa ? el('p.aviso', { text: e.causa }) : null,
    e.siguiente ? el('p.que', { text: 'Siguiente: ' + e.siguiente }) : null,
  ]
}
function entrega(f) {
  const e = f.entrega || {}, ar = e.archivos || []
  const mas = ar.reduce((s, a) => s + (a.mas || 0), 0), menos = ar.reduce((s, a) => s + (a.menos || 0), 0)
  return [
    el('dl.datos', {}, fila('Veredicto', e.veredicto), fila('Cerrada', e.cierre ? fecha(e.cierre) : null), fila('Cambio', ar.length ? `${plural(ar.length, 'archivo')} · +${mas} −${menos}` : null), fila('Capturas', (e.capturas || []).length ? String(e.capturas.length) : 'Ninguna')),
    bloque('Criterios', (e.criterios || []).length ? el('ul.checks', {}, e.criterios.map((c) => el('li', {}, el('i.mark.s-' + (c.pruebas?.length ? 'probada' : 'prevista')), `${c.texto}${c.pruebas?.length ? ` · ${plural(c.pruebas.length, 'prueba')}` : ' · sin prueba'}`))) : el('p.nose', { text: 'Sin criterios registrados' })),
    bloque('Controles', (e.controles || []).length ? el('ul.checks', {}, e.controles.map((c) => el('li', {}, el('i.mark.s-' + (c.paso ? 'probada' : 'parada')), `${c.nombre}${c.obligatorio ? '' : ' (opcional)'} · ${say(c.resultado)}`))) : el('p.nose', { text: 'Sin controles registrados' })),
  ]
}
// Qué respalda cada obligación: un control con nombre que pasó, lo que vio el revisor o nada.
const respaldo = (c) => (c.controles || []).length ? 'control ' + c.controles.map((x) => `«${x}»`).join(', ') : (c.pruebas || []).length ? 'revisada a mano' : 'sin comprobar'
const enMain = (f) => /integrad/i.test(f.estado || '')
function validar(f) {
  const v = f.validar || {}, cs = f.entrega?.criterios || [], sin = cs.filter((c) => !(c.pruebas || []).length)
  return [
    el('p.que', { text: v.lista ? 'Hay una entrega lista para probar.' : enMain(f) ? 'Ya está en main: no queda nada por probar.' : say(v.aviso, 'Todavía no hay nada que probar.') }),
    cs.length ? bloque('Qué respalda cada obligación', el('ul.checks.respaldos', {}, cs.map((c) => el('li', {}, el('i.mark.s-' + ((c.pruebas || []).length ? 'probada' : 'prevista')),
      el('span', {}, el('b', { text: c.texto }), el('small', { text: `${c.clase} · ${respaldo(c)}` })))))) : null,
    cs.length ? bloque(`Sin comprobar · ${sin.length}`, sin.length ? puntos(sin.map((c) => c.texto)) : el('p.que', { text: 'Todas tienen algo que las respalda.' })) : null,
    (v.pasos || []).length ? bloque('Cómo probarlo', el('ol.pasos-txt', {}, v.pasos.map((p) => el('li', { text: p.texto })))) : null,
    !cs.length && (v.casos || []).length ? bloque('Casos', el('ul.puntos', {}, v.casos.map((c) => el('li', {}, el('b', { text: c.caso }), c.pregunta ? ' · ' + c.pregunta : '')))) : null,
    !cs.length ? el('p.nose', { text: 'Obligaciones y respaldos: desconocido. La tarjeta no trae ninguna.' }) : null,
  ]
}
function historia(f) {
  const h = f.historia || {}, vs = h.versiones || []
  return [
    h.antes ? el('p.que', { text: 'Antes: ' + h.antes }) : null,
    vs.length ? el('ol.linea', {}, vs.map((v) => el('li', { class: v.vigente ? 'vigente' : '' }, el('b', { text: `${v.titulo || v.id}` }), el('small', { text: `${say(v.resultado)} · ${fecha(v.ultimo)}${v.motivo ? ' · ' + v.motivo : ''}` }), (v.cambia || []).length ? el('small', { text: 'Cambió: ' + v.cambia.join(', ') }) : null))) : el('p.nose', { text: 'Una sola versión: no hay historia todavía.' }),
  ]
}
const PINTA = { negocio, arquitectura, ejecucion, entrega, validar, historia }

/** El contenido de la ficha. `alVista(clave)` cambia de vista. */
export function ficha(sobre, vista, { alVista, alPreguntar, alCerrar, cerrar }) {
  const f = sobre?.datos
  if (!f) return [el('header', {}, el('span.k', { text: 'Ticket' }), cerrar), el('h2', { text: 'Desconocido' }), el('p.aviso', { text: 'No se pudo leer: ' + say(sobre?.fallo, 'sin respuesta') })]
  vista = PINTA[vista] ? vista : 'negocio'
  const tabs = el('div.vistas', { role: 'group', 'aria-label': 'Vistas del ticket' }, VISTAS.map(([k, n, g]) =>
    el('button', { type: 'button', 'aria-pressed': String(k === vista), on: { click: () => alVista(k) } }, glifo(g), n)))
  return [
    el('header', {}, el('span.k', {}, glifo('builder'), 'Ticket' + (f.rotulo ? ' · ' + f.rotulo.toLowerCase() : '')), cerrar),
    el('h2', { text: f.titulo || f.id }),
    el('p.estado' + (f.te_toca ? '.roja' : ''), {}, el('i.mark.s-' + (f.te_toca ? 'espera' : enMain(f) ? 'probada' : 'marcha')), enMain(f) ? 'Ya está en main.' : say(f.estado)),
    tabs,
    el('div.vista', { role: 'region', 'aria-label': VISTAS.find((x) => x[0] === vista)[1] }, ...PINTA[vista](f).filter(Boolean)),
    (f.desconocido || []).length ? el('details.falta', {}, el('summary', { text: `Lo que falta saber · ${f.desconocido.length}` }), el('ul.puntos.muted', {}, f.desconocido.map((t) => el('li', { text: t })))) : null,
    el('footer', {}, el('button.btn.sm', { type: 'button', on: { click: () => alPreguntar(`Sobre el ticket «${f.titulo}»: `) } }, 'Pregúntale a Atena'), alCerrar ? null : null),
  ].filter(Boolean)
}
