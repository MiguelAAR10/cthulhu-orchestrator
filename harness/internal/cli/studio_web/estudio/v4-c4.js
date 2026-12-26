// Negocio → Visión C4: contexto, contenedores y componentes, por niveles. Pulsar una caja acerca
// al nivel siguiente; Escape o la miga suben. Lo más bajo es un componente: nunca módulos ni archivos.
import { el, svg, glifo, icon, known, say, plural } from './v4-util.js'

const NIVELES = [['contexto', 'Contexto', 'Quién lo usa y con qué habla'], ['contenedores', 'Contenedores', 'Qué se ejecuta por separado'], ['componentes', 'Componentes', 'Las piezas y cómo se llaman']]

export function crearC4({ alNavegar, alPreguntar }) {
  const S = { m: null, nivel: 'contexto', sel: '' }
  const niveles = el('div.seg', { role: 'group', 'aria-label': 'Nivel' })
  const miga = el('p.c4-dice')
  const lienzo = el('div.c4-lienzo')
  const panel = el('aside.panel', { 'aria-label': 'Detalle', tabindex: '-1' })
  const raiz = el('section.c4', { 'aria-label': 'Visión C4' }, el('div.c4-izq', {}, el('div.tab-cab', {}, niveles, miga), lienzo), panel)
  const ir = (nivel, sel = '') => alNavegar(`negocio/vision/${nivel}${sel ? '/' + encodeURIComponent(sel) : ''}`)

  function caja(id, tipo, nombre, que, extra, alPulsar, cls = '') {
    return el(`button.c4-caja.t-${tipo}${cls}${id === S.sel ? '.foco' : ''}`, { type: 'button', data: { id }, on: { click: alPulsar } },
      el('span.k', { text: tipo === 'persona' ? 'Persona' : tipo === 'sistema' ? 'Sistema externo' : tipo === 'producto' ? 'Producto' : tipo === 'contenedor' ? 'Contenedor' : 'Componente' }),
      el('span.nm', { text: nombre }), que ? el('span.que', { text: que }) : null, extra ? el('span.meta', { text: extra }) : null)
  }
  // Las líneas se dibujan cuando las cajas ya ocupan su sitio.
  function lineas(pares) {
    const s = svg('svg', { class: 'c4-lineas', 'aria-hidden': 'true' })
    lienzo.append(s)
    requestAnimationFrame(() => {
      const r0 = lienzo.getBoundingClientRect()
      s.setAttribute('width', lienzo.scrollWidth); s.setAttribute('height', lienzo.scrollHeight)
      for (const [a, b, etiqueta] of pares) {
        const ea = lienzo.querySelector(`[data-id="${CSS.escape(a)}"]`), eb = lienzo.querySelector(`[data-id="${CSS.escape(b)}"]`)
        if (!ea || !eb) continue
        const A = ea.getBoundingClientRect(), B = eb.getBoundingClientRect()
        const ax = A.left + A.width / 2 - r0.left + lienzo.scrollLeft, ay = A.top + A.height / 2 - r0.top + lienzo.scrollTop
        const bx = B.left + B.width / 2 - r0.left + lienzo.scrollLeft, by = B.top + B.height / 2 - r0.top + lienzo.scrollTop
        const toca = S.sel && (a === S.sel || b === S.sel)
        s.append(svg('path', { d: Math.abs(ay - by) < 4 ? `M${ax} ${ay}H${bx}` : `M${ax} ${ay}V${(ay + by) / 2}H${bx}V${by}`, class: toca ? 'on' : '' }))
        if (etiqueta) { const t = svg('text', { x: (ax + bx) / 2 + 6, y: (ay + by) / 2 - 6 }); t.textContent = etiqueta; s.append(t) }
      }
    })
  }

  function pintar() {
    const m = S.m, c4 = m?.c4 || {}
    niveles.replaceChildren(...NIVELES.map(([k, n]) => el('button', { type: 'button', 'aria-pressed': String(k === S.nivel), on: { click: () => ir(k) } }, n)))
    miga.textContent = NIVELES.find((x) => x[0] === S.nivel)[2]
    lienzo.replaceChildren()
    lienzo.scrollTop = 0 // cada nivel se abre encuadrado desde arriba: nada queda cortado
    if (!m) { lienzo.append(el('p.aviso', { text: 'Visión desconocida: ' + say(S.fallo, 'sin respuesta') })); return }
    const nombre = say(m.producto?.nombre, 'Producto')
    if (S.nivel === 'contexto') {
      const fila = (cls, ...k) => el('div.c4-fila' + cls, {}, ...k)
      lienzo.append(
        fila('', ...(c4.personas || []).map((p) => caja(p.id, 'persona', p.nombre, p.que, null, () => ir('contexto', p.id))), (c4.personas || []).length ? null : el('p.vacia', { text: 'Quién lo usa: desconocido' })),
        fila('.centro', caja('producto', 'producto', nombre, say(m.producto?.que, ''), 'Pulsa para acercar', () => ir('contenedores'))),
        fila('', ...(c4.sistemas || []).map((x) => caja(x.id, 'sistema', x.nombre, x.que, null, () => ir('contexto', x.id))), (c4.sistemas || []).length ? null : el('p.vacia', { text: 'Con qué habla: desconocido' })))
      lineas([...(c4.personas || []).map((p) => [p.id, 'producto', 'usa']), ...(c4.sistemas || []).map((x) => ['producto', x.id])])
    } else if (S.nivel === 'contenedores') {
      const cs = c4.contenedores || []
      const borde = el('div.c4-borde', {}, el('p.k', { text: nombre }), el('div.c4-fila', {}, cs.length ? cs.map((c) => caja(c.id, 'contenedor', c.nombre, c.que, known(c.tecnologia) ? c.tecnologia + ' · ' + plural((c.componentes || []).length, 'componente') : null, () => ir('componentes', c.id))) : el('p.vacia', { text: 'Contenedores: desconocido. El mapa no dice qué se ejecuta por separado.' })))
      lienzo.append(borde, el('div.c4-fila', {}, (c4.sistemas || []).map((x) => caja(x.id, 'sistema', x.nombre, x.que, null, () => ir('contenedores', x.id)))))
      lineas(cs.flatMap((c) => (c.usa || []).map((u) => [c.id, u])))
    } else {
      const comps = c4.componentes || [], porId = Object.fromEntries((m.componentes || []).map((x) => [x.id, x]))
      const fila = el('div.c4-rejilla', {}, comps.length ? comps.map((x) => caja(x.id, 'componente', x.nombre, say(porId[x.id]?.proposito, ''), x.archivos != null ? `${x.archivos} archivos · ${x.lineas ?? '?'} líneas` : null, () => ir('componentes', x.id))) : el('p.vacia', { text: 'Sin componentes descritos.' }))
      lienzo.append(fila)
      if ((c4.modulos_sin_componente || []).length) lienzo.append(el('p.muted.c4-nota', { text: `${plural(c4.modulos_sin_componente.length, 'carpeta', 'carpetas')} sin componente asignado.` }))
      lineas((c4.relaciones || []).map((r) => [r.de, r.a, r.veces > 1 ? '×' + r.veces : '']))
    }
    pintarPanel()
  }
  function pintarPanel() {
    raiz.classList.toggle('con-panel', !!S.sel)
    if (!S.sel) { panel.replaceChildren(); return }
    const c4 = S.m?.c4 || {}
    const todo = [...(c4.personas || []).map((x) => ['Persona', x]), ...(c4.sistemas || []).map((x) => ['Sistema externo', x]), ...(c4.contenedores || []).map((x) => ['Contenedor', x]), ...(c4.componentes || []).map((x) => ['Componente', x])]
    const [tipo, x] = todo.find(([, y]) => y.id === S.sel) || []
    if (!x) { panel.replaceChildren(); return }
    const desc = (S.m.componentes || []).find((y) => y.id === x.id)
    const nombreDe = (id) => todo.find(([, y]) => y.id === id)?.[1].nombre || id
    const rel = (c4.relaciones || []).filter((r) => r.de === x.id || r.a === x.id)
    panel.replaceChildren(
      el('header', {}, el('span.k', {}, glifo('ingenieria'), tipo), el('button.icon-btn.cerrar', { type: 'button', 'aria-label': 'Cerrar detalle', on: { click: () => ir(S.nivel) } }, icon('cerrar'))),
      el('h2', { text: x.nombre }), el('p.que', { text: say(x.que || desc?.proposito) }),
      el('dl.datos', {}, x.tecnologia ? el('div', {}, el('dt', { text: 'Tecnología' }), el('dd', { text: x.tecnologia })) : null,
        x.archivos != null ? el('div', {}, el('dt', { text: 'Tamaño' }), el('dd', { text: `${x.archivos} archivos · ${x.lineas} líneas` })) : null,
        desc ? el('div', {}, el('dt', { text: 'Capacidades' }), el('dd', { text: (desc.funciones || []).length ? String(desc.funciones.length) : 'Ninguna' })) : null),
      rel.length ? el('details', { open: true }, el('summary', { text: `Se conecta con · ${rel.length}` }), el('ul.puntos', {}, rel.map((r) => el('li', { text: r.de === x.id ? `Llama a ${nombreDe(r.a)}${r.veces > 1 ? ` (${r.veces} veces)` : ''}` : `Lo llama ${nombreDe(r.de)}` })))) : null,
      desc ? el('button.btn.sm', { type: 'button', on: { click: () => alNavegar('negocio/mapa/' + encodeURIComponent('x:' + x.id)) } }, 'Verlo en el mapa') : null,
      el('footer', {}, el('button.btn.sm', { type: 'button', on: { click: () => alPreguntar(`Sobre «${x.nombre}»: `) } }, 'Pregúntale a Atena')))
  }

  return {
    raiz,
    cargar(sobre) { S.m = sobre?.datos || null; S.fallo = sobre?.fallo || ''; pintar() },
    mostrar([nivel, sel]) {
      S.nivel = NIVELES.some((x) => x[0] === nivel) ? nivel : 'contexto'
      try { S.sel = sel ? decodeURIComponent(sel) : '' } catch { S.sel = '' }
      pintar()
    },
    escape() {
      if (S.sel) { ir(S.nivel); return true }
      const i = NIVELES.findIndex((x) => x[0] === S.nivel)
      if (i > 0) { ir(NIVELES[i - 1][0]); return true }
      return false
    },
  }
}
