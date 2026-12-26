// Builder → Kanban: quién hace qué y cuántos frentes hay. Por frente (columnas por estado) o por
// agente (una fila por papel). Al pulsar un ticket, su evaluación en un solo panel.
import { el, glifo, icon, known, say, plural, proyecto, DESCONOCIDO } from './v4-util.js'
import { mascota, hojaRol, animDe } from './v4-mascotas.js'
import { ficha } from './v4-ficha.js'

// Lo terminado va plegado: se cuenta, y se abre si se quiere ver.
const TERMINADO = new Set(['integrada', 'cerrada'])
const COLUMNAS = [['propuesta', 'Espera tu sí', 1], ['en_cola', 'En cola'], ['en_curso', 'En curso', 1], ['en_revision', 'En revisión', 1], ['parada', 'Parado'], ['entregada', 'Entregado', 1], ['integrada', 'Integrado', 1], ['cerrada', 'Cerrado'], ['desconocido', 'Desconocido']]
const ACTIVO = { trabaja: 'trabajando', espera: 'esperando', descansa: 'descansando' }
const ESTADO_PAPEL = { trabaja: 'Trabajando', espera: 'Esperando', termino: 'Terminó' }
const SIN_ASIGNAR = 'Sin asignar'
const corto = (t = '') => t.replace(/^Ejemplo:\s*/, '')

export function crearKanban({ alNavegar, alPreguntar, leerFicha }) {
  const S = { tablero: null, equipo: null, modo: 'frente', id: '', vista: 'negocio', ficha: null }
  const cab = el('div.tab-cab')
  const cuerpo = el('div.tab-cuerpo')
  const panel = el('aside.panel', { 'aria-label': 'Evaluación del ticket', tabindex: '-1' })
  const raiz = el('section.tablero', { 'aria-label': 'Kanban' }, el('div.tab-izq', {}, cab, cuerpo), panel)
  const ruta = (modo = S.modo, id = '', vista = '') => `builder/kanban/${modo}${id ? '/' + encodeURIComponent(id) + (vista ? '/' + vista : '') : ''}`

  const misiones = () => {
    const p = (S.equipo || []).find((x) => x.id_proyecto === proyecto())
    return p?.ejecucion?.misiones || []
  }
  const mision = (id) => misiones().find((m) => m.id === id)
  const activos = (m) => (m?.equipo || []).filter((e) => ACTIVO[e.estado])

  function tarjeta(t) {
    const m = mision(t.id), b = el('button.tarjeta' + (t.te_toca ? '.roja' : '') + (t.id === S.id ? '.foco' : ''), { type: 'button', on: { click: () => alNavegar(ruta(S.modo, t.id, S.vista)) } })
    b.append(el('span.k', {}, el('b', { text: say(t.prioridad, '') }), t.te_toca ? el('em', { text: 'Te espera' }) : null),
      el('span.nm', { text: corto(t.titulo) || t.id }),
      known(t.funcion) ? el('span.cap', {}, glifo('procesos'), t.funcion) : null,
      el('span.pie', {}, m ? pasosMini(m) : null, el('span.caras', {}, activos(m).filter((e) => e.estado !== 'descansa').slice(0, 3).map((e) => mascota(hojaRol(e.rol, e.modelo), animDe(hojaRol(e.rol, e.modelo), ACTIVO[e.estado]), 24)))))
    return b
  }
  const pasosMini = (m) => el('span.px', { title: `${m.pasos_hechos} de ${m.pasos_total} pasos` }, Array.from({ length: m.pasos_total || 0 }, (_, i) => el('i' + (i < m.pasos_hechos ? '.on' : ''))))

  function porFrente() {
    const ts = S.tablero?.tarjetas || []
    const cols = COLUMNAS.filter(([k, , fijo]) => fijo || ts.some((t) => t.columna === k))
    return el('div.columnas', {}, cols.map(([k, n]) => {
      const suyas = ts.filter((t) => (t.columna || 'desconocido') === k)
      const pila = suyas.length ? el('div.pila', {}, suyas.map(tarjeta)) : el('p.vacia', { text: '—' })
      return el('section.columna', { 'aria-label': n }, el('h3', {}, n, el('em', { text: String(suyas.length) })),
        TERMINADO.has(k) && suyas.length && !suyas.some((t) => t.id === S.id) ? el('details.plegado', {}, el('summary', { text: plural(suyas.length, 'terminado') }), pila) : pila)
    }))
  }
  // Una fila por papel del equipo, con lo que ese papel tiene ahora (cada ticket una vez) y lo que
  // terminó, plegado. Los tickets de un papel que no está en el equipo van juntos en «Sin asignar»,
  // con su papel en la tarjeta: nunca una fila sin nombre.
  function porAgente() {
    const ms = misiones(), roles = new Map(), sueltos = { rol: SIN_ASIGNAR, modelo: '', items: [], suelta: true }
    const equipo = S.agentes ? S.agentes.filter((a) => a.clave !== 'atena').map((a) => a.rol).filter(known) : null
    const delEquipo = (rol) => known(rol) && (!equipo || equipo.includes(rol))
    for (const r of equipo || []) roles.set(r, { rol: r, modelo: (S.agentes.find((a) => a.rol === r) || {}).modelo, items: [] })
    for (const m of ms) for (const e of m.equipo || []) {
      if (e.estado === 'no participa') continue
      const cuenta = ACTIVO[e.estado] && e.estado !== 'descansa' || e.estado === 'termino'
      if (!delEquipo(e.rol)) { if (cuenta) sueltos.items.push({ m, e }); continue }
      if (!roles.has(e.rol)) roles.set(e.rol, { rol: e.rol, modelo: e.modelo, items: [] })
      if (cuenta) roles.get(e.rol).items.push({ m, e })
      if (!known(roles.get(e.rol).modelo)) roles.get(e.rol).modelo = e.modelo
    }
    const filas = [...roles.values(), ...(sueltos.items.length ? [sueltos] : [])]
    for (const r of filas) {
      const ahora = new Map(), hechos = new Map()
      for (const x of r.items) if (x.e.estado !== 'termino' && !ahora.has(x.m.id)) ahora.set(x.m.id, x)
      for (const x of r.items) if (x.e.estado === 'termino' && !ahora.has(x.m.id) && !hechos.has(x.m.id)) hechos.set(x.m.id, x)
      r.ahora = [...ahora.values()]; r.hechos = [...hechos.values()]
    }
    if (!filas.length) return el('p.vacia.grande', { text: ms.length ? 'Nadie trabaja en estos tickets ahora.' : 'Sin misiones: no hay nadie trabajando.' })
    return el('div.carriles', {}, filas.map((r) => {
      const h = r.suelta ? 'edge-octo' : hojaRol(r.rol, r.modelo), trabajando = r.ahora.some((x) => x.e.estado === 'trabaja')
      const mini = ({ m, e }) => {
        const t = (S.tablero?.tarjetas || []).find((x) => x.id === m.id)
        return el('button.tarjeta.mini' + (m.id === S.id ? '.foco' : ''), { type: 'button', on: { click: () => alNavegar(ruta('agente', m.id, S.vista)) } },
          el('span.k', {}, el('small.' + ({ trabaja: 'run', espera: 'ask' }[e.estado] || 'ok'), {}, el('i'), ESTADO_PAPEL[e.estado] || say(e.estado)), t?.prioridad ? el('b', { text: t.prioridad }) : null),
          el('span.nm', { text: corto(m.titulo) }), r.suelta ? el('span.papel', { text: 'Papel: ' + say(e.rol, 'sin papel') }) : null, el('span.que', { text: say(e.ahora, '') }), pasosMini(m))
      }
      return el('section.carril' + (r.suelta ? '.sin-asignar' : ''), { 'aria-label': r.rol },
        el('div.quien', {}, mascota(h, trabajando ? animDe(h, 'trabajando') : 'idle', 46), el('span', {}, el('b', { text: r.rol }),
          el('small', { text: r.suelta ? 'papel fuera del equipo' : say(r.modelo, 'modelo desconocido') }), el('small', { text: r.ahora.length ? plural(r.ahora.length, 'frente ahora', 'frentes ahora') : 'Sin frentes ahora' }))),
        el('div.pila.fila', {}, r.ahora.length ? r.ahora.map(mini) : null,
          r.hechos.length ? el('details.plegado', { open: r.hechos.some((x) => x.m.id === S.id) ? true : null }, el('summary', { text: plural(r.hechos.length, 'terminado') }), el('div.pila.fila', {}, r.hechos.map(mini))) : null,
          !r.ahora.length && !r.hechos.length ? el('p.vacia', { text: 'Sin frentes ahora' }) : null))
    }))
  }
  // Frentes: tickets con alguien trabajando o esperando ahora. La misma cuenta arriba y en las filas.
  const frentesAhora = () => new Set(misiones().filter((m) => (m.equipo || []).some((e) => e.estado === 'trabaja' || e.estado === 'espera')).map((m) => m.id)).size

  function pintar() {
    const ts = S.tablero?.tarjetas, ms = misiones()
    const p = S.proyecto
    const frentes = S.equipo ? frentesAhora() : p?.frentes, esperan = (ts || []).filter((t) => t.te_toca).length
    const agentes = new Set(ms.flatMap((m) => (m.equipo || []).filter((e) => e.estado === 'trabaja').map((e) => e.rol))).size
    cab.replaceChildren(
      el('div.resumen', {}, el('div.cifra', {}, el('span.k', { text: 'Frentes' }), el('b', { class: frentes == null ? 'nose' : '', text: frentes == null ? DESCONOCIDO : String(frentes) })),
        el('div.cifra', {}, el('span.k', { text: 'Trabajando' }), el('b', { text: S.equipo ? String(agentes) : DESCONOCIDO, class: S.equipo ? '' : 'nose' }), el('small', { text: 'agentes' })),
        el('div.cifra' + (esperan ? '.roja' : ''), {}, el('span.k', { text: 'Te esperan' }), el('b', { text: ts ? String(esperan) : DESCONOCIDO, class: ts ? '' : 'nose' }))),
      el('div.seg', { role: 'group', 'aria-label': 'Cómo agrupar' }, [['frente', 'Por frente'], ['agente', 'Por agente']].map(([k, n]) =>
        el('button', { type: 'button', 'aria-pressed': String(S.modo === k), on: { click: () => alNavegar(ruta(k, S.id, S.id ? S.vista : '')) } }, n))),
      S.tablero?.datos_de_ejemplo ? el('p.rotulo-in', { text: 'Ejemplo · datos inventados' }) : null)
    if (S.fallo) cuerpo.replaceChildren(el('p.aviso', { text: 'Tablero desconocido: ' + S.fallo }))
    else if (!ts?.length && S.modo === 'frente') cuerpo.replaceChildren(el('div.vacia.grande', {}, mascota('edge-octo', 'sleep', 64), el('p', { text: 'Aún no hay tickets. Cuéntale a Atena qué necesitas.' })))
    else cuerpo.replaceChildren(S.modo === 'agente' ? porAgente() : porFrente())
    raiz.classList.toggle('con-panel', !!S.id)
  }
  const cerrar = () => el('button.icon-btn.cerrar', { type: 'button', 'aria-label': 'Cerrar evaluación', on: { click: () => alNavegar(ruta()) } }, icon('cerrar'))
  async function pintarFicha() {
    if (!S.id) { panel.replaceChildren(); return }
    if (S.ficha?.id !== S.id) S.ficha = { id: S.id, sobre: await leerFicha(S.id) }
    panel.replaceChildren(...ficha(S.ficha.sobre, S.vista, { alVista: (v) => alNavegar(ruta(S.modo, S.id, v)), alPreguntar, cerrar: cerrar() }))
  }

  return {
    raiz,
    cargar({ tablero, equipo, agentes, proyecto: p }) {
      S.agentes = agentes?.datos?.agentes || null
      S.tablero = tablero?.datos || null
      S.fallo = tablero?.fallo || (!tablero ? 'sin respuesta' : '')
      S.equipo = equipo?.datos || null
      S.proyecto = p
      pintar()
    },
    async mostrar(resto) {
      const [modo, id, vista] = resto
      S.modo = modo === 'agente' ? 'agente' : 'frente'
      let dec = ''
      try { dec = id ? decodeURIComponent(id) : '' } catch { dec = '' }
      S.id = dec
      S.vista = vista || 'negocio'
      pintar()
      await pintarFicha()
    },
    escape() { if (S.id) { alNavegar(ruta()); return true } return false },
  }
}
