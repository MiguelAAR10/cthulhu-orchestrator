// Studio v4: el armazón. Modos, pestañas, equipo, Atena y cifras. Los datos salen de /api.
import { $, el, glifo, icon, api, proyecto, known, say, plural, hora, DESCONOCIDO } from './v4-util.js'
import { mascota, hojaDe, animDe, listas } from './v4-mascotas.js'
import { crearMapa } from './v4-mapa.js'
import { crearKanban } from './v4-kanban.js'
import { crearC4 } from './v4-c4.js'
import { crearEvolucion, crearRespuestas } from './v4-evolucion.js'
import { crearStartup } from './v4-startup.js'
import { iniciarAtena } from './v4-atena.js'

const MODOS = {
  negocio: { n: 'Negocio', num: '01', tabs: [['mapa', 'Mapa'], ['vision', 'Visión C4'], ['evolucion', 'Evolución']] },
  builder: { n: 'Builder', num: '02', tabs: [['kanban', 'Kanban'], ['respuestas', 'Respuestas']] },
  startup: { n: 'Startup', num: '03', tabs: [['competidores', 'Competidores y señales']] },
}
const ESTADO = { trabajando: ['run', 'Trabajando'], esperando: ['ask', 'Esperando'], descansando: ['ok', 'Descansando'], conectado: ['ok', 'Conectada'], desconectado: ['bad', 'Desconectada'] }
const estado = (e) => ESTADO[e] || ['', 'Desconocido']

const D = { proyectos: null, mapa: null, agentes: null, conexiones: null }
const main = $('#main')
const mapa = crearMapa({ alNavegar: (id) => navegar(`negocio/mapa/${encodeURIComponent(id)}`), alPreguntar: preguntar })
const leerFicha = (id) => api('ficha/' + encodeURIComponent(id)).catch((e) => ({ datos: null, fallo: e.message }))
const kanban = crearKanban({ alNavegar: (h) => navegar(h), alPreguntar: preguntar, leerFicha })
const leer = (n) => api(n).catch((e) => ({ dato: n, datos: null, fallo: e.message }))
const c4 = crearC4({ alNavegar: (h) => navegar(h), alPreguntar: preguntar })
const evolucion = crearEvolucion()
const respuestas = crearRespuestas({ alPreguntar: preguntar })
const startup = crearStartup({ alPreguntar: preguntar })
const proyectoActual = () => (D.proyectos || []).find((x) => x.id === proyecto())

// Cada pestaña hecha: qué pinta, cómo lee sus datos y cómo recibe el resto del enlace.
const VISTAS = {
  'negocio/vision': { obj: c4, leer: async () => c4.cargar(D.mapa || await leer('mapa')), mostrar: (resto) => c4.mostrar(resto) },
  'negocio/evolucion': { obj: evolucion, leer: async () => { const [t, m] = await Promise.all([leer('tablero'), leer('medicion')]); evolucion.cargar(t, m) } },
  'builder/respuestas': { obj: respuestas, leer: async () => respuestas.cargar(await leer('respuestas')) },
  'startup/competidores': { obj: startup, leer: async () => startup.cargar(await leer('startup')) },
  'builder/kanban': { obj: kanban, leer: async () => { const [t, e, a] = await Promise.all([leer('tablero'), leer('equipo'), leer('agentes')]); kanban.cargar({ tablero: t, equipo: e, agentes: a, proyecto: proyectoActual() }) }, mostrar: (resto) => kanban.mostrar(resto) },
}

// ---------- rutas: #modo/pestaña/nodo ----------
function ruta() {
  const [m, t, ...resto] = location.hash.slice(1).split('/')
  const modo = MODOS[m] ? m : 'negocio'
  const tab = MODOS[modo].tabs.find((x) => x[0] === t) ? t : MODOS[modo].tabs[0][0]
  let nodo = 'p'
  try { nodo = resto.length ? decodeURIComponent(resto.join('/')) : 'p' } catch { nodo = 'p' }
  return { modo, tab, nodo, resto: t === tab ? resto : [] }
}
const navegar = (h) => { if (location.hash.slice(1) !== h) location.hash = h }

let vistaActual = ''
function mostrar() {
  const r = ruta()
  for (const a of $('#modes').children) a.dataset.modo === r.modo ? a.setAttribute('aria-current', 'page') : a.removeAttribute('aria-current')
  $('#tabs').replaceChildren(...MODOS[r.modo].tabs.map(([k, n, etapa]) => el('a', { href: `#${r.modo}/${k}`, 'aria-current': k === r.tab ? 'page' : null }, n, etapa ? el('small', { text: ' · pronto' }) : null)))
  const clave = r.modo + '/' + r.tab
  if (clave === 'negocio/mapa') {
    if (vistaActual !== clave) main.replaceChildren(mapa.raiz)
    mapa.enfocar(r.nodo)
  } else if (VISTAS[clave]) {
    const v = VISTAS[clave]
    if (vistaActual !== clave) { main.replaceChildren(v.obj.raiz); v.leer().then(() => v.mostrar?.(ruta().resto)) }
    else v.mostrar?.(r.resto)
  } else {
    const [, n, etapa] = MODOS[r.modo].tabs.find((x) => x[0] === r.tab)
    main.replaceChildren(el('section.pronto', {}, mascota('edge-octo', 'build', 88), el('div', {},
      el('p.k', {}, glifo(r.modo === 'negocio' ? 'negocio' : r.modo), MODOS[r.modo].n),
      el('h1', { text: n }), el('p', { text: `Llega en la etapa ${etapa}. Mientras, Atena te lo cuenta.` }))))
  }
  vistaActual = clave
  document.title = `${MODOS[r.modo].n} · ${MODOS[r.modo].tabs.find((x) => x[0] === r.tab)[1]} · Cthulhu Studio`
}
addEventListener('hashchange', mostrar)

// ---------- proyecto ----------
async function elegirProyecto() {
  const s = await api('proyectos').catch(() => null)
  D.proyectos = s?.datos || null
  const ps = D.proyectos || []
  if (!proyecto() && ps.length) {
    const p = ps.find((x) => x.elegido) || ps.find((x) => !x.ejemplo && x.dado_de_alta) || ps[0]
    history.replaceState(null, '', '?p=' + encodeURIComponent(p.id) + location.hash)
  }
  const sel = $('#proyecto')
  sel.replaceChildren(...ps.map((p) => el('option', { value: p.id, selected: p.id === proyecto() ? true : null }, p.nombre + (p.ejemplo ? ' · ejemplo' : ''))))
  sel.parentElement.hidden = ps.length < 2
}
$('#proyecto').addEventListener('change', (e) => { location.search = '?p=' + encodeURIComponent(e.target.value) })

// ---------- equipo ----------
function pintarEquipo() {
  const a = D.agentes?.agentes
  const lista = $('#crew-l')
  if (!a) { lista.replaceChildren(el('li.nose', { text: 'Equipo desconocido: no se pudo leer.' })); return }
  lista.replaceChildren(...a.filter((x) => x.clave !== 'atena').map((x) => {
    const h = hojaDe(x), [cls, txt] = estado(x.estado)
    const modelo = known(x.modelo) ? x.modelo : 'modelo desconocido'
    return el('li', { title: `${x.rol} · ${modelo}${known(x.ahora) ? ' · ' + x.ahora : ''}` }, mascota(h, animDe(h, x.estado), 34),
      el('span', {}, el('b', { text: x.rol }), el('small.' + (cls || 'nose'), {}, el('i'), txt)))
  }))
}

// ---------- Atena: estado real y mensaje sin enviar ----------
function pintarAtena() {
  const c = D.conexiones, at = c?.atena
  const trabajo = at?.trabajo && at.trabajo !== DESCONOCIDO ? at.trabajo : at?.estado
  const [cls, txt] = c ? estado(trabajo) : ['', 'Desconocido']
  const isla = $('#island-b')
  isla.replaceChildren(mascota('edge-prime-octo', animDe('edge-prime-octo', at?.trabajo), 46), el('span', {}, el('b', { text: 'Atena' }), el('small.' + (cls || 'nose'), {}, el('i'), txt)))
  isla.setAttribute('aria-label', `Atena: ${txt}. Ver conexiones`)
  const fila = (n, x) => el('li', {}, el('b', { text: n }), el('span.' + (estado(x?.estado)[0] || 'nose'), {}, el('i'), say(x?.estado)), el('small', { text: say(x?.motivo, '') }))
  $('#island-p').replaceChildren(el('p.k', { text: 'Conexiones' }), el('ul.conex', {}, fila('Herdr', c?.herdr), fila('Atena', at), fila('Túnel', c?.tunel)),
    el('p.muted', { text: c ? 'Comprobado a las ' + hora(c.comprobado) : 'No se pudo comprobar.' }))
  $('#dock-m').replaceChildren(mascota('edge-prime-octo', animDe('edge-prime-octo', at?.trabajo), 64))
  $('#dock-e').replaceChildren(el('i.' + (cls || 'nose')), `Atena · ${txt.toLowerCase()}`)
}
$('#island-b').addEventListener('click', () => {
  const p = $('#island-p'), abrir = p.hidden
  p.hidden = !abrir
  $('#island-b').setAttribute('aria-expanded', String(abrir))
})
function preguntar(texto) {
  const t = $('#say')
  t.value = texto
  t.focus()
  t.setSelectionRange(texto.length, texto.length)
}

// ---------- cifras ----------
function pintarCifras() {
  const m = D.mapa?.datos, p = (D.proyectos || []).find((x) => x.id === proyecto())
  const fs = m?.funciones || [], rs = m?.reglas || []
  const celdas = [
    ['Capacidades', m ? fs.length : null, m ? `${fs.filter((f) => f.estado === 'con código y prueba').length} con prueba` : ''],
    ['Reglas', m ? rs.length : null, m ? `${rs.filter((r) => r.pruebas?.length).length} con prueba` : ''],
    ['Componentes', m ? (m.componentes || []).length : null, m && (m.componentes || []).some((x) => x.deducido) ? 'deducidos' : ''],
    ['Te espera', p?.decisiones ?? null, '', 'espera'],
    ['Frentes', p?.frentes ?? null, 'abiertos'],
    ['Propuestas', p?.backlog ?? null, 'sin aprobar'],
    ['Mapa', !m ? null : m.adoptado ? 'Adoptado' : m.propuesta ? 'Propuesto' : 'Sin mapa', D.mapa?.ejemplo ? 'ejemplo' : ''],
  ]
  $('#cifras').replaceChildren(...celdas.map(([n, v, s, k]) => {
    const roja = k === 'espera' && v > 0
    const box = el(roja ? 'button.cifra.roja' : 'div.cifra', roja ? { type: 'button', on: { click: irAEspera } } : {}, el('span.k', { text: n }), el('b', { class: v == null ? 'nose' : '', text: v == null ? DESCONOCIDO : String(v) }), s ? el('small', { text: s }) : null)
    return box
  }))
  const esperan = mapa.esperan()
  // La misma cifra que «Te espera» del proyecto; sin ella, lo que el mapa sabe que te espera.
  mapa.titular(p ? p.decisiones ?? null : m ? esperan.length + mapa.disputasQueEsperan() : null)
  const aviso = $('#espera')
  aviso.hidden = !esperan.length
  aviso.replaceChildren(`${plural(esperan.length, 'capacidad te espera', 'capacidades te esperan')}`, icon('flecha'))
}
function irAEspera() {
  const e = mapa.esperan()[0]
  if (e) navegar(`negocio/mapa/${encodeURIComponent(e.id)}`)
}
$('#espera').addEventListener('click', irAEspera)

// ---------- lecturas ----------
async function leerMapa(primera) {
  const [s, b] = await Promise.all([api('mapa').catch((e) => ({ dato: 'mapa', datos: null, fallo: e.message, fresco: true })), leer('brain')])
  if (!s.fresco && !b.fresco && !primera) return
  D.mapa = s
  mapa.cargar(s, b)
  if (primera) mostrar()
  pintarCifras()
}
async function leerVivos() {
  const [a, c] = await Promise.all([api('agentes').catch(() => null), api('conexiones').catch(() => null)])
  D.agentes = a?.datos || null
  D.conexiones = c?.datos || null
  pintarEquipo(); pintarAtena()
}
let revision = ''
async function vigilar() {
  const s = await api('estado').catch(() => null)
  const r = s?.datos?.revision
  if (r && revision && r !== revision) {
    await elegirProyecto(); await leerMapa(false)
    const x = ruta(), v = VISTAS[x.modo + '/' + x.tab]
    if (v) { await v.leer(); v.mostrar?.(x.resto) }
  }
  if (r) revision = r
}

// ---------- tema y teclado ----------
function pintarTema() {
  const oscuro = document.documentElement.dataset.theme === 'dark'
  const b = $('#theme')
  b.replaceChildren(icon(oscuro ? 'sol' : 'luna'))
  b.setAttribute('aria-pressed', String(oscuro))
  b.setAttribute('aria-label', oscuro ? 'Modo claro' : 'Modo oscuro')
}
$('#theme').addEventListener('click', () => {
  const t = document.documentElement.dataset.theme === 'dark' ? 'light' : 'dark'
  document.documentElement.dataset.theme = t
  try { localStorage.setItem('ct4-tema', t) } catch { /* sin almacenamiento: solo esta visita */ }
  pintarTema()
})
addEventListener('keydown', (e) => {
  const escribiendo = e.target.closest?.('textarea,input,select')
  if (e.key === 'Escape') {
    if (!$('#island-p').hidden) { $('#island-p').hidden = true; $('#island-b').setAttribute('aria-expanded', 'false'); $('#island-b').focus(); return }
    if (escribiendo) { e.target.blur(); return }
    const r = ruta(), clave = r.modo + '/' + r.tab
    if (clave === 'negocio/mapa' ? mapa.escape() : VISTAS[clave]?.obj.escape?.()) e.preventDefault()
    return
  }
  if (escribiendo || e.altKey || e.ctrlKey || e.metaKey) return
  const modo = { 1: 'negocio', 2: 'builder', 3: 'startup' }[e.key]
  if (modo) { navegar(modo); e.preventDefault() }
  if (e.key === '/') { $('#say').focus(); e.preventDefault() }
})
document.addEventListener('click', (e) => {
  if (!$('#island-p').hidden && !e.target.closest('#island')) { $('#island-p').hidden = true; $('#island-b').setAttribute('aria-expanded', 'false') }
})
$('.skip').addEventListener('click', (e) => { e.preventDefault(); main.focus() })

// ---------- arranque ----------
pintarTema()
iniciarAtena()
for (const [k, m] of Object.entries(MODOS)) $('#modes').append(el('a', { href: '#' + k, data: { modo: k } }, glifo(k === 'negocio' ? 'negocio' : k), el('span', {}, el('small', { text: m.num }), m.n)))
await elegirProyecto()
await leerMapa(true)
leerVivos()
await listas
pintarEquipo(); pintarAtena(); mapa.repintar()
document.fonts?.ready.then(() => mapa.repintar())
setInterval(vigilar, 15000)
setInterval(leerVivos, 20000)
