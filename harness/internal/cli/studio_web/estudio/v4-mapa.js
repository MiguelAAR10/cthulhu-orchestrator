// Negocio → Mapa: un grafo que se recorre con clic y zoom. Una cosa a la vez: el elegido va al
// centro, lo que sostiene va a la izquierda y lo que contiene a la derecha. Las seis capas del
// Brain filtran lo que se ve. Nunca enseña rutas ni nombres de archivos: lo más bajo es un componente.
import { el, svg, glifo, icon, known, say, plural, still, api, DESCONOCIDO, $$ } from './v4-util.js'
import { mascota, hojaRol } from './v4-mascotas.js'

export const CAPAS = [
  { k: 'bandeja', n: 'Bandeja', d: 'Lo que llega sin ordenar' },
  { k: 'evidencias', n: 'Evidencias', d: 'Pruebas y lo que falta saber' },
  { k: 'negocio', n: 'Negocio', d: 'Qué es y para quién' },
  { k: 'procesos', n: 'Procesos y reglas', d: 'Qué sabe hacer y qué no rompe' },
  { k: 'ingenieria', n: 'Ingeniería', d: 'Componentes' },
  { k: 'resultados', n: 'Resultados', d: 'Avance y misiones' },
]
const CAPA = { p: 'negocio', c: 'procesos', r: 'procesos', x: 'ingenieria', m: 'resultados', b: 'bandeja', e: 'evidencias', v: 'negocio', o: 'bandeja', d: 'evidencias', mas: 'procesos' }
const TIPO = { p: 'Producto', c: 'Capacidad', r: 'Regla', x: 'Componente', m: 'Misión', b: 'Sin ordenar', e: 'Evidencia', v: 'Falta el mapa', o: 'Original', d: 'En disputa', mas: 'Más' }
// Del Brain: el tipo de un original, la clase y el horizonte de una afirmación, en palabras.
const ORIGEN = { reunion: 'Reunión', daily: 'Daily', documento: 'Documento', entrevista: 'Entrevista', nota: 'Nota', correo: 'Correo', chat: 'Chat' }
const CLASE = [['observado', 'observadas'], ['dicho', 'dichas'], ['inferido', 'inferidas'], ['hipotesis', 'hipótesis'], ['desconocido', 'por saber']]
const TIPO_AF = [['hecho', 'hechos'], ['hipotesis', 'hipótesis'], ['decision', 'decisiones'], ['requisito', 'requisitos'], ['propuesta', 'propuestas'], ['pregunta', 'preguntas']]
// Estado en código de una afirmación, calculado desde el mapa en el commit actual.
const CODIGO_AF = [['probado', 'con código y prueba'], ['parcial', 'con código, sin prueba'], ['cambió', 'el código cambió'], ['sin_codigo', 'sin código']]
const enCodigo = (a) => (CODIGO_AF.find(([k]) => k === a.codigo?.estado) || [])[1]
const HORIZONTE = [['ahora', 'ahora'], ['proximo', 'próximo'], ['futuro', 'futuro'], ['senal', 'señal']]
const MAX_BRAIN = 6
const diaCorto = (t) => (t && !String(t).startsWith('0001') ? new Date(t).toLocaleDateString('es', { day: 'numeric', month: 'short' }) : DESCONOCIDO)
// Nunca un archivo: lo que parezca una ruta o un nombre de archivo se cuenta, no se enseña.
const sinArchivos = (t = '') => (t.includes('→') ? t.split(':')[0] : t).replace(/\S*\/\S+|\S+\.(md|go|js|py|json|txt|ts|css|html)\b/g, 'un archivo')
const brainId = (id) => (/^[crx]:/.test(id) ? id.slice(2) : '')
const ESTADO = {
  'espera tu decisión': ['espera', 'Te espera'], 'en marcha': ['marcha', 'En marcha'], 'con código y prueba': ['probada', 'Con código y prueba'],
  'con código, sin prueba citada': ['sintest', 'Con código, sin prueba'], prevista: ['prevista', 'Prevista'], parada: ['parada', 'Parada'],
}
const estado = (s) => ESTADO[s] || ['desc', known(s) ? s : 'Estado desconocido']
const MAX_ANILLO = 15
// Al abrir, solo el producto y lo que sabe hacer: la bandeja y las evidencias (originales y
// disputas) aparecen al elegir su capa. Nunca más pequeño que 0,85 al encuadrar: se lee.
const CAPAS_AL_ABRIR = ['negocio', 'procesos', 'ingenieria', 'resultados']
const ESCALA_MIN = 0.85, HUECO = 16

// ---------- el modelo: de /api/mapa a nodos con nombre corto ----------
function modelo(sobre, brain) {
  const m = sobre?.datos, N = new Map(), B = brain?.datos || null
  const fallo = sobre?.fallo || (!m ? 'Sin respuesta' : '')
  const prod = m?.producto || {}
  N.set('p', { id: 'p', t: 'p', nombre: say(prod.nombre, 'Producto desconocido'), que: say(prod.que), para: say(prod.para_quien), raw: prod })
  const bfallo = B ? '' : say(brain?.fallo, 'sin respuesta')
  // Sin Brain, las listas vacías no son ceros: se dice «sin Brain», nunca «0 afirmaciones».
  if (!m) return { N, m: null, fallo, ejemplo: !!sobre?.ejemplo, B, bfallo }
  for (const f of m.funciones || []) N.set('c:' + f.id, { id: 'c:' + f.id, t: 'c', nombre: f.nombre || f.id, que: say(f.proposito), st: estado(f.estado), raw: f })
  for (const r of m.reglas || []) N.set('r:' + r.id, { id: 'r:' + r.id, t: 'r', nombre: r.texto || r.id, st: r.en_duda ? ['parada', 'En duda'] : r.pruebas?.length ? ['probada', 'Con prueba'] : ['sintest', 'Sin prueba citada'], raw: r })
  for (const x of m.componentes || []) N.set('x:' + x.id, { id: 'x:' + x.id, t: 'x', nombre: x.nombre || DESCONOCIDO, que: say(x.proposito), st: x.deducido ? ['prevista', 'Deducido de las carpetas'] : ['probada', 'Descrito en el mapa'], raw: x })
  const misiones = new Map()
  for (const f of m.funciones || []) for (const mi of f.misiones || []) misiones.set(mi.id, mi)
  for (const mi of misiones.values()) N.set('m:' + mi.id, { id: 'm:' + mi.id, t: 'm', nombre: mi.titulo || mi.id, st: mi.integrada ? ['probada', 'Integrada'] : ['desc', say(mi.estado, 'Estado desconocido')], raw: mi })
  for (const mi of m.misiones_sin_funcion || []) N.set('b:' + mi.id, { id: 'b:' + mi.id, t: 'b', nombre: mi.titulo || mi.id, st: ['prevista', 'Sin capacidad'], raw: mi })
  if (m.propuesta && !m.adoptado) N.set('b:propuesta', { id: 'b:propuesta', t: 'b', nombre: 'Mapa propuesto, sin adoptar', st: ['prevista', 'Espera tu sí'], raw: { propuesta: m.propuestos?.[0] } })
  if (!(m.funciones || []).length && !(m.componentes || []).length) N.set('v:mapa', { id: 'v:mapa', t: 'v', nombre: 'Aún no hay mapa', que: 'Atena puede proponerlo cuando se lo pidas.', st: ['prevista', 'Sin mapa'], raw: {} })
  if (B) {
    for (const o of [...(B.originales || [])].sort((a, b) => String(b.fecha).localeCompare(String(a.fecha))).slice(0, MAX_BRAIN)) {
      const st = !o.intacto ? ['parada', 'El original cambió'] : o.extraido ? ['probada', plural(o.afirmaciones, 'afirmación', 'afirmaciones')] : ['prevista', 'Sin leer todavía']
      N.set('o:' + o.huella, { id: 'o:' + o.huella, t: 'o', nombre: `${ORIGEN[o.tipo] || say(o.tipo, 'Original')} · ${diaCorto(o.fecha)}`, st, raw: o })
    }
    for (const d of (B.en_disputa || []).slice(0, MAX_BRAIN)) {
      N.set('d:' + d.afirmacion, { id: 'd:' + d.afirmacion, t: 'd', nombre: d.texto || d.afirmacion, st: d.te_espera ? ['espera', 'Te espera'] : ['desc', 'En disputa, sin prisa'], raw: d })
    }
  }
  return { N, m, fallo, ejemplo: !!sobre?.ejemplo, B, bfallo }
}

// Todas las afirmaciones del Brain, de todos los horizontes.
const afirmaciones = (B) => Object.values(B?.por_horizonte || {}).flat()

// Lo que rodea a un nodo, por lados. Es la única fuente de las conexiones.
function vecinos(M, id) {
  const { N, m } = M, n = N.get(id), out = { L: [], R1: [], R2: [], B: [], aristas: [] }
  const link = (a, b, k = 'h', punteada = false) => out.aristas.push({ a, b, k, punteada })
  const has = (i) => N.has(i)
  if (!n) return out
  if (n.t === 'p') {
    const caps = [...N.values()].filter((x) => x.t === 'c'), anillo = caps.length ? caps : [...N.values()].filter((x) => x.t === 'x')
    out.anillo = anillo.slice(0, anillo.length > MAX_ANILLO + 1 ? MAX_ANILLO : anillo.length).map((x) => x.id)
    if (anillo.length > out.anillo.length) {
      N.set('mas', { id: 'mas', t: 'mas', nombre: `y ${anillo.length - out.anillo.length} más`, st: ['desc', ''], raw: { ids: anillo.slice(MAX_ANILLO).map((x) => x.id) } })
      out.anillo.push('mas')
    }
    for (const a of out.anillo) link('p', a, 'rad')
    for (const c of caps) for (const d of c.raw.depende_de || []) if (out.anillo.includes('c:' + d) && out.anillo.includes(c.id)) link('c:' + d, c.id, 'rad', true)
    out.arriba = [...N.values()].filter((x) => 'bvod'.includes(x.t)).map((x) => x.id)
    for (const b of out.arriba) link('p', b, 'v', true)
    return out
  }
  if (n.t === 'c') {
    const f = n.raw
    out.L = ['p', ...(f.depende_de || []).map((d) => 'c:' + d).filter(has)]
    link('p', id)
    for (const d of out.L.slice(1)) link(d, id, 'h', true)
    out.R1 = (f.reglas || []).map((r) => 'r:' + r).filter(has)
    const comps = new Set((f.componentes || []).map((x) => 'x:' + x).filter(has))
    for (const r of out.R1) { link(id, r); const c = 'x:' + N.get(r).raw.componente; if (has(c)) { comps.add(c); link(r, c) } }
    out.R2 = [...comps]
    for (const c of out.R2) if (!out.aristas.some((e) => e.b === c)) link(id, c)
    out.B = (f.misiones || []).map((mi) => 'm:' + mi.id).filter(has)
    for (const b of out.B) link(id, b, 'v')
    return out
  }
  if (n.t === 'r') {
    out.L = [...N.values()].filter((x) => x.t === 'c' && (x.raw.reglas || []).includes(n.raw.id)).map((x) => x.id)
    if (!out.L.length) out.L = ['p']
    for (const l of out.L) link(l, id)
    const c = 'x:' + n.raw.componente
    if (has(c)) { out.R1 = [c]; link(id, c) }
    out.B = evidencias(M, n)
    for (const b of out.B) link(id, b, 'v')
    return out
  }
  if (n.t === 'x') {
    out.L = (n.raw.funciones || []).map((f) => 'c:' + f).filter(has)
    if (!out.L.length) out.L = ['p']
    for (const l of out.L) link(l, id)
    out.R1 = (n.raw.reglas || []).map((r) => 'r:' + r).filter(has)
    for (const r of out.R1) link(id, r)
    return out
  }
  if (n.t === 'm') {
    out.L = [...N.values()].filter((x) => x.t === 'c' && (x.raw.misiones || []).some((mi) => 'm:' + mi.id === id)).map((x) => x.id)
    for (const l of out.L) link(l, id)
    return out
  }
  out.L = ['p']
  link('p', id, 'h', true)
  return out
}

// Evidencias de una regla: cuántas pruebas y citas la sostienen. Solo cifras, nunca rutas.
function evidencias(M, n) {
  const r = n.raw, ids = []
  const pon = (k, nombre, st) => { const id = `e:${r.id}:${k}`; M.N.set(id, { id, t: 'e', nombre, st, raw: {} }); ids.push(id) }
  const pr = (r.pruebas || []).filter((c) => c.estado === 'vigente').length
  pon('pruebas', pr ? plural(pr, 'prueba la comprueba', 'pruebas la comprueban') : 'Ninguna prueba citada', pr ? ['probada', 'Comprobada'] : ['prevista', 'Sin comprobar'])
  const co = (r.codigo || []).length
  pon('codigo', co ? `Está en ${plural(co, 'sitio', 'sitios')} del código` : 'No se encontró en el código', co ? ['probada', 'Encontrada'] : ['prevista', 'Sin encontrar'])
  if (r.en_duda) pon('duda', 'En duda: cambió algo de lo que cita', ['parada', 'En duda'])
  return ids
}

// ---------- la vista ----------
export function crearMapa({ alNavegar, alPreguntar }) {
  const S = { M: null, foco: 'p', pila: ['p'], cam: { x: 0, y: 0, k: 1 }, pos: new Map(), els: new Map(), aristas: [], capas: new Set(CAPAS_AL_ABRIR), panel: !matchMedia('(min-width: 861px)').matches }
  const cables = svg('svg', { class: 'cables', 'aria-hidden': 'true' })
  const mundo = el('div.mundo', {}, cables)
  const miga = el('nav.miga', { 'aria-label': 'Dónde estás' })
  const rotulo = el('p.rotulo')
  const nota = el('p.nota', { 'aria-live': 'polite' })
  const zoom = el('div.zoom', { role: 'group', 'aria-label': 'Zoom' },
    el('button.icon-btn', { type: 'button', 'aria-label': 'Alejar', title: 'Alejar ( - )', on: { click: () => zoomPor(1 / 1.25) } }, icon('menos')),
    el('button.icon-btn', { type: 'button', 'aria-label': 'Ajustar a la pantalla', title: 'Ajustar ( 0 )', on: { click: () => encuadrar() } }, icon('ajustar')),
    el('button.icon-btn', { type: 'button', 'aria-label': 'Acercar', title: 'Acercar ( + )', on: { click: () => zoomPor(1.25) } }, icon('mas')))
  const leyenda = el('details.leyenda', {}, el('summary', { text: 'Leyenda' }),
    el('ul', {}, [['espera', 'Te espera'], ['marcha', 'En marcha'], ['probada', 'Con código y prueba'], ['sintest', 'Con código, sin prueba'], ['prevista', 'Prevista o deducida'], ['parada', 'Parada o en duda']].map(([k, t]) => el('li', {}, el('i.mark.s-' + k), t))))
  const lienzo = el('div.lienzo', { tabindex: '0', role: 'group', 'aria-roledescription': 'mapa', 'aria-label': 'Mapa del producto. Arrastra para mover, rueda o + y − para acercar, Escape para subir un nivel.' }, mundo, miga, rotulo, nota, zoom, leyenda)
  const capas = el('div.capas', { role: 'group', 'aria-label': 'Capas del Brain: filtra lo que ves' })
  const panel = el('aside.panel', { 'aria-label': 'Detalle', tabindex: '-1' })
  // Qué es y qué te pide, en una línea sobre el lienzo.
  const titular = el('p.titular', { 'aria-live': 'polite' })
  // Bajo 860 px el lienzo se cambia por una lista que se pulsa: el producto arriba, sus capacidades debajo.
  const listaMovil = el('nav.lista-movil', { 'aria-label': 'Mapa en lista' })
  const raiz = el('section.mapa', { 'aria-label': 'Mapa del producto' }, capas, el('div.lienzo-col', {}, titular, lienzo, listaMovil), panel)

  // ---- cámara ----
  const aplicar = () => {
    mundo.style.transform = `translate(${S.cam.x}px,${S.cam.y}px) scale(${S.cam.k})`
    lienzo.classList.toggle('lejos', S.cam.k < 0.5)
  }
  let camAnim = 0
  function irA(cam, suave = true) {
    cancelAnimationFrame(camAnim)
    if (!suave || still()) { S.cam = cam; aplicar(); return }
    const a = { ...S.cam }, t0 = performance.now(), D = 420
    const paso = (t) => {
      const u = Math.min(1, (t - t0) / D), e = 1 - Math.pow(1 - u, 4)
      S.cam = { x: a.x + (cam.x - a.x) * e, y: a.y + (cam.y - a.y) * e, k: a.k + (cam.k - a.k) * e }
      aplicar()
      if (u < 1) camAnim = requestAnimationFrame(paso)
    }
    camAnim = requestAnimationFrame(paso)
  }
  const limitar = (k) => Math.max(0.35, Math.min(2.4, k))
  function zoomPor(f, cx, cy) {
    const r = lienzo.getBoundingClientRect()
    cx ??= r.width / 2; cy ??= r.height / 2
    const k = limitar(S.cam.k * f), wx = (cx - S.cam.x) / S.cam.k, wy = (cy - S.cam.y) / S.cam.k
    irA({ x: cx - wx * k, y: cy - wy * k, k }, false)
  }
  function caja(ids) {
    let x0 = Infinity, y0 = Infinity, x1 = -Infinity, y1 = -Infinity
    for (const id of ids) {
      const p = S.dest?.get(id) || S.pos.get(id), e = S.els.get(id)
      if (!p || !e || e.hidden) continue
      const w = e.offsetWidth / 2, h = e.offsetHeight / 2
      x0 = Math.min(x0, p.x - w); x1 = Math.max(x1, p.x + w); y0 = Math.min(y0, p.y - h); y1 = Math.max(y1, p.y + h)
    }
    return x0 === Infinity ? { x0: -100, y0: -100, x1: 100, y1: 100 } : { x0, y0, x1, y1 }
  }
  function encuadrar(suave = true) {
    const r = lienzo.getBoundingClientRect(), b = caja([...S.els.keys()])
    const top = lienzo.clientWidth < 600 ? 84 : 56, pad = 36, w = Math.max(1, r.width - pad * 2), h = Math.max(1, r.height - top - pad - 40)
    const k = limitar(Math.max(ESCALA_MIN, Math.min(1.25, w / (b.x1 - b.x0), h / (b.y1 - b.y0))))
    // Si a 0,85 no cabe, se alinea arriba a la izquierda: lo que sostiene y el elegido se ven; el resto, arrastrando.
    const x = (b.x1 - b.x0) * k > w ? pad - b.x0 * k : pad + w / 2 - ((b.x0 + b.x1) / 2) * k
    const y = (b.y1 - b.y0) * k > h ? top - b.y0 * k : top + h / 2 - ((b.y0 + b.y1) / 2) * k
    irA({ x, y, k }, suave)
  }

  // arrastrar, rueda y pellizco
  const dedos = new Map()
  let arrastre = null
  lienzo.addEventListener('pointerdown', (e) => {
    if (e.target.closest('button,summary,a,details ul')) return
    dedos.set(e.pointerId, { x: e.clientX, y: e.clientY })
    lienzo.setPointerCapture(e.pointerId)
    arrastre = { x: e.clientX, y: e.clientY, cx: S.cam.x, cy: S.cam.y, d: dedos.size === 2 ? distancia() : 0, k: S.cam.k }
    lienzo.classList.add('moviendo')
  })
  const distancia = () => { const [a, b] = [...dedos.values()]; return Math.hypot(a.x - b.x, a.y - b.y) }
  lienzo.addEventListener('pointermove', (e) => {
    if (!arrastre || !dedos.has(e.pointerId)) return
    dedos.set(e.pointerId, { x: e.clientX, y: e.clientY })
    if (dedos.size === 2 && arrastre.d) {
      const r = lienzo.getBoundingClientRect(), [a, b] = [...dedos.values()]
      zoomPor(limitar(arrastre.k * distancia() / arrastre.d) / S.cam.k, (a.x + b.x) / 2 - r.left, (a.y + b.y) / 2 - r.top)
      return
    }
    irA({ ...S.cam, x: arrastre.cx + e.clientX - arrastre.x, y: arrastre.cy + e.clientY - arrastre.y }, false)
  })
  const soltar = (e) => { dedos.delete(e.pointerId); if (!dedos.size) { arrastre = null; lienzo.classList.remove('moviendo') } }
  lienzo.addEventListener('pointerup', soltar)
  lienzo.addEventListener('pointercancel', soltar)
  lienzo.addEventListener('wheel', (e) => {
    e.preventDefault()
    const r = lienzo.getBoundingClientRect()
    zoomPor(Math.exp(-e.deltaY * (e.deltaMode ? 0.05 : 0.0018)), e.clientX - r.left, e.clientY - r.top)
  }, { passive: false })
  lienzo.addEventListener('keydown', (e) => {
    if (e.altKey || e.ctrlKey || e.metaKey) return
    const mover = { ArrowLeft: [60, 0], ArrowRight: [-60, 0], ArrowUp: [0, 60], ArrowDown: [0, -60] }[e.key]
    if (e.key === '+' || e.key === '=') zoomPor(1.25)
    else if (e.key === '-') zoomPor(1 / 1.25)
    else if (e.key === '0') encuadrar()
    else if (mover && e.target === lienzo) irA({ ...S.cam, x: S.cam.x + mover[0], y: S.cam.y + mover[1] }, false)
    else return
    e.preventDefault()
  })
  new ResizeObserver(() => S.M && encuadrar(false)).observe(lienzo)

  // ---- nodos ----
  function nodoEl(n) {
    const [sk, st] = n.st || ['desc', '']
    const b = el(`button.nodo.k-${n.t}.s-${sk}`, { type: 'button', data: { id: n.id } })
    b.addEventListener('click', () => (n.t === 'mas' ? abrirLista(n) : n.id === S.foco ? alternarPanel() : alNavegar(n.id)))
    if (n.t === 'p') {
      b.append(el('span.k', { text: S.M.ejemplo ? 'Producto · ejemplo' : 'Producto' }), el('span.nm', { text: n.nombre }), el('span.meta', { text: 'Para ' + lower(n.para) }))
      return b
    }
    const cab = el('span.k', {}, el('i.mark.s-' + sk), TIPO[n.t])
    b.append(cab, el('span.nm', { text: n.nombre }))
    b.setAttribute('aria-label', `${TIPO[n.t]}: ${n.nombre}. ${st}`)
    if ((n.t === 'c' || n.t === 'x') && S.medido) {
      const av = n.raw.avance
      b.append(el('span.meta.res', {}, pixeles(av?.porcentaje), el('span', { text: av?.porcentaje == null ? 'sin medir' : av.porcentaje + ' %' })))
    }
    if (n.t === 'c') {
      const pr = (n.raw.pruebas || []).length
      if (pr || n.raw.en_duda) cab.append(el('span.ev', { title: n.raw.en_duda ? 'En duda' : plural(pr, 'prueba'), text: n.raw.en_duda ? '迹 ?' : '迹 ' + pr }))
      const ag = agentesDe(n.raw.agentes)
      if (ag.length) b.append(el('span.equipo.res', { title: (n.raw.agentes || []).join(', ') }, ag.map((h) => mascota(h, 'idle', 22))))
    }
    return b
  }
  function pixeles(pct) {
    const llenos = pct == null ? 0 : Math.round(pct / 20)
    return el('span.px', { 'aria-hidden': 'true' }, [0, 1, 2, 3, 4].map((i) => el('i' + (i < llenos ? '.on' : ''))))
  }

  // ---- disposición por foco ----
  // Coloca cada nodo ya creado: mide su alto real y no deja hueco por lo que la capa oculta.
  function disponer(v) {
    const P = new Map(), visto = (id) => !S.els.get(id)?.hidden, alto = (id) => S.els.get(id)?.offsetHeight || 60
    P.set(S.foco, { x: 0, y: 0 })
    const apilar = (ids, x, gap, y0 = null) => {
      ids = ids.filter(visto)
      const total = ids.reduce((s, id) => s + alto(id), 0) + gap * Math.max(0, ids.length - 1)
      let y = y0 ?? -total / 2
      for (const id of ids) { P.set(id, { x, y: y + alto(id) / 2 }); y += alto(id) + gap }
    }
    if (lienzo.clientWidth < 600) { // estrecho: un árbol de arriba abajo, legible sin pellizcar
      const antes = v.anillo ? v.arriba : v.L, despues = v.anillo ? v.anillo : [...v.R1, ...v.R2, ...v.B]
      const h0 = alto(S.foco) / 2
      const arriba = antes.filter(visto), total = arriba.reduce((s, id) => s + alto(id) + 18, 0)
      apilar(arriba, -24, 18, -h0 - 26 - total + 18)
      apilar(despues, 36, 18, h0 + 30)
      for (const ar of v.aristas) ar.k = 't'
      return P
    }
    if (v.anillo) {
      const anillos = Math.ceil(v.anillo.length / 8)
      v.anillo.forEach((id, i) => {
        const ring = Math.floor(i / 8), enEste = Math.min(8, v.anillo.length - ring * 8), j = i % 8
        const a = -Math.PI / 2 + (j / enEste) * Math.PI * 2 + ring * 0.35
        P.set(id, { x: Math.cos(a) * (330 + ring * 260), y: Math.sin(a) * (190 + ring * 140) })
      })
      const ry = 190 + (anillos - 1) * 140
      // La bandeja y el Brain, en fila encima del anillo: no ensanchan el mapa ni tapan capacidades.
      const fila = v.arriba.filter(visto), ancho = (id) => S.els.get(id)?.offsetWidth || 200
      const total = fila.reduce((s, id) => s + ancho(id), 0) + 24 * Math.max(0, fila.length - 1)
      let x = -total / 2
      for (const id of fila) { P.set(id, { x: x + ancho(id) / 2, y: -ry - 170 }); x += ancho(id) + 24 }
    } else {
      apilar(v.L, -340, 26); apilar(v.R1, 330, 22); apilar(v.R2, 640, 22)
      apilar(v.B, 0, 14, alto(S.foco) / 2 + 50)
    }
    separar(P)
    return P
  }
  // Ningún par de nodos a menos de 16 px: empuja por el eje que menos se pisa. El elegido no se mueve.
  function separar(P) {
    const ids = [...P.keys()].filter((id) => S.els.get(id) && !S.els.get(id).hidden)
    const tam = new Map(ids.map((id) => [id, { w: S.els.get(id).offsetWidth, h: S.els.get(id).offsetHeight }]))
    for (let vuelta = 0; vuelta < 60; vuelta++) {
      let movio = false
      for (let i = 0; i < ids.length; i++) for (let j = i + 1; j < ids.length; j++) {
        const a = P.get(ids[i]), b = P.get(ids[j]), ta = tam.get(ids[i]), tb = tam.get(ids[j])
        const ox = (ta.w + tb.w) / 2 + HUECO - Math.abs(a.x - b.x), oy = (ta.h + tb.h) / 2 + HUECO - Math.abs(a.y - b.y)
        if (ox <= 0 || oy <= 0) continue
        movio = true
        const eje = oy <= ox ? 'y' : 'x', d = (eje === 'y' ? oy : ox) * (b[eje] >= a[eje] ? 1 : -1)
        if (ids[i] === S.foco) b[eje] += d
        else if (ids[j] === S.foco) a[eje] -= d
        else { a[eje] -= d / 2; b[eje] += d / 2 }
      }
      if (!movio) break
    }
  }

  // ---- pintar con transición: lo que sigue se mueve, lo nuevo nace donde estaba el elegido ----
  let anim = 0
  function pintar(suave = true) {
    const dentro = lienzo.contains(document.activeElement) && document.activeElement !== lienzo
    const v = vecinos(S.M, S.foco), aristas = v.aristas
    const ids = [S.foco, ...(v.anillo || []), ...(v.arriba || []), ...v.L, ...v.R1, ...v.R2, ...v.B].filter((id, i, a) => a.indexOf(id) === i)
    const conAvance = ids.map((id) => S.M.N.get(id)).filter((n) => n.t === 'c' || n.t === 'x')
    S.medido = conAvance.some((n) => n.raw.avance?.porcentaje != null)
    nota.textContent = conAvance.length && !S.medido && S.capas.has('resultados') ? 'Avance: sin medir en este nivel' : ''
    const origen = S.pos.get(S.foco) || { x: 0, y: 0 }
    for (const [id, e] of S.els) if (!ids.includes(id)) { e.remove(); S.els.delete(id); S.pos.delete(id) }
    for (const id of ids) {
      const n = S.M.N.get(id)
      const viejo = S.els.get(id), nuevo = nodoEl(n)
      if (viejo) viejo.replaceWith(nuevo)
      else { mundo.append(nuevo); S.pos.set(id, { ...origen }); nuevo.classList.add('nace') }
      S.els.set(id, nuevo)
      nuevo.classList.toggle('foco', id === S.foco)
      nuevo.hidden = id !== S.foco && !S.capas.has(CAPA[n.t])
    }
    const P = disponer(v)
    for (const id of ids) if (!P.has(id)) P.set(id, { ...(S.pos.get(id) || origen) })
    S.aristas = aristas
    S.dest = P
    const desde = new Map([...P.keys()].map((id) => [id, { ...S.pos.get(id) }]))
    cancelAnimationFrame(anim)
    const t0 = performance.now(), D = suave && !still() ? 440 : 0
    const paso = (t) => {
      const u = D ? Math.min(1, (t - t0) / D) : 1, e = 1 - Math.pow(1 - u, 4)
      for (const [id, d] of P) {
        const a = desde.get(id), p = { x: a.x + (d.x - a.x) * e, y: a.y + (d.y - a.y) * e }
        S.pos.set(id, p)
        const e3 = S.els.get(id); if (e3) e3.style.transform = `translate(${p.x}px,${p.y}px) translate(-50%,-50%)`
      }
      dibujarCables()
      if (u < 1) anim = requestAnimationFrame(paso)
      else for (const e2 of S.els.values()) e2.classList.remove('nace')
    }
    paso(t0)
    pintarLista()
    encuadrar(suave)
    if (dentro) S.els.get(S.foco)?.focus({ preventScroll: true })
  }
  function dibujarCables() {
    cables.replaceChildren()
    for (const ar of S.aristas) {
      const a = S.pos.get(ar.a), b = S.pos.get(ar.b), ea = S.els.get(ar.a), eb = S.els.get(ar.b)
      if (!a || !b || !ea || !eb || ea.hidden || eb.hidden) continue
      let d
      if (ar.k === 'rad') d = `M${a.x} ${a.y}L${b.x} ${b.y}`
      else if (ar.k === 't') d = `M${a.x} ${a.y}H-118V${b.y}H${b.x}`
      else if (ar.k === 'v') d = `M${a.x} ${a.y}V${(a.y + b.y) / 2}H${b.x}V${b.y}`
      else { const mx = (a.x + b.x) / 2; d = `M${a.x} ${a.y}H${mx}V${b.y}H${b.x}` }
      const toca = ar.a === S.foco || ar.b === S.foco
      cables.append(svg('path', { d, class: (toca ? 'on' : '') + (ar.punteada ? ' dash' : '') }))
    }
  }

  // ---- la lista de móvil: los mismos nodos, en filas que se pulsan ----
  function pintarLista() {
    const N = S.M.N, filas = []
    const fila = (n, extra = '') => {
      const [sk, st] = n.st || ['desc', '']
      const av = n.raw?.avance?.porcentaje
      return el(`button.lfila.k-${n.t}.s-${sk}${extra}`, { type: 'button', 'aria-current': n.id === S.foco ? 'true' : null, on: { click: () => (n.t === 'mas' ? abrirLista(n) : n.id === S.foco ? alternarPanel(true) : alNavegar(n.id)) } },
        el('span.k', {}, n.t === 'p' ? null : el('i.mark.s-' + sk), n.t === 'p' ? (S.M.ejemplo ? 'Producto · ejemplo' : 'Producto') : TIPO[n.t]),
        el('span.nm', { text: n.nombre }),
        el('span.meta', { text: n.t === 'p' ? 'Para ' + lower(n.para) : [st, av == null ? '' : av + ' %'].filter(Boolean).join(' · ') }))
    }
    filas.push(fila(N.get('p')))
    const foco = N.get(S.foco)
    if (foco && foco.t !== 'p' && foco.t !== 'c') filas.push(fila(foco, '.aqui'))
    const visibles = [...N.values()].filter((n) => n.t === 'c' || ('bvod'.includes(n.t) && S.capas.has(CAPA[n.t])))
    if (!visibles.some((n) => n.t === 'c')) for (const n of N.values()) if (n.t === 'x' && S.capas.has('ingenieria')) visibles.push(n)
    for (const n of visibles) filas.push(fila(n))
    listaMovil.replaceChildren(...filas)
  }

  // ---- panel: un solo detalle, corto; el resto al pedirlo ----
  function alternarPanel(abrir = !S.panel) {
    S.panel = abrir
    raiz.classList.toggle('con-panel', abrir)
    if (abrir) llenarPanel()
    encuadrar()
  }
  const cerrarBtn = () => el('button.icon-btn.cerrar', { type: 'button', 'aria-label': 'Cerrar detalle', on: { click: () => alternarPanel(false) } }, icon('cerrar'))
  const fila = (t, v, otro) => el('div', {}, el('dt', { text: t }), el('dd', { class: known(v) ? '' : 'nose', text: say(v, otro) }))
  const lista = (titulo, ids) => {
    const N = S.M.N, ok = ids.filter((i) => N.has(i))
    if (!ok.length) return null
    return el('details', {}, el('summary', { text: `${titulo} · ${ok.length}` }),
      el('ul.saltos', {}, ok.map((i) => el('li', {}, el('button', { type: 'button', on: { click: () => alNavegar(i) } }, el('i.mark.s-' + (N.get(i).st?.[0] || 'desc')), N.get(i).nombre)))))
  }
  // ---- el Brain en el panel: cifras por clase y horizonte, disputas y lo que depende ----
  const cuentaPor = (lista, clave, nombres) => nombres.map(([k, n]) => [n, lista.filter((a) => a[clave] === k).length]).filter(([, c]) => c).map(([n, c]) => `${c} ${n}`).join(' · ')
  function brainPanel(M) {
    const B = M.B
    if (!B) return el('details', { open: true }, el('summary', { text: 'Brain · desconocido' }), el('p.nose', { text: 'No se pudo leer el Brain: ' + M.bfallo }))
    if (B.sin_brain) return el('details', { open: true }, el('summary', { text: 'Brain · sin Brain' }), el('p.nose', { text: 'Este proyecto no tiene Brain: afirmaciones y disputas, desconocidas.' }))
    const as = afirmaciones(B), ds = B.en_disputa || [], esperan = ds.filter((d) => d.te_espera).length
    const tipos = Object.entries(B.por_tipo || {}).map(([k, c]) => `${c} ${(ORIGEN[k] || k).toLowerCase()}`).join(' · ')
    const sin = !(B.originales || []).length
    const dl = el('dl.datos', {},
      fila('Originales', sin ? null : `${(B.originales || []).length}${tipos ? ' · ' + tipos : ''}`),
      fila('Por clase', as.length ? cuentaPor(as, 'clase', CLASE) : null),
      fila('Por horizonte', as.length ? cuentaPor(as, 'horizonte', HORIZONTE) : null),
      fila('Por tipo', as.some((a) => a.tipo) ? cuentaPor(as, 'tipo', TIPO_AF) : null),
      fila('En código', as.some((a) => a.codigo?.estado) ? CODIGO_AF.map(([k, n]) => [n, as.filter((a) => a.codigo?.estado === k).length]).filter(([, c]) => c).map(([n, c]) => `${c} ${n}`).join(' · ') : null),
      el('div', {}, el('dt', { text: 'En disputa' }), el('dd', { class: esperan ? 'roja' : '', text: ds.length ? `${ds.length}${esperan ? ` · ${esperan} te ${esperan === 1 ? 'espera' : 'esperan'}` : ' · ninguna te espera'}` : 'Ninguna' })))
    const avisos = (B.incompleto || []).map(sinArchivos)
    return el('details', { open: true }, el('summary', { text: `Brain · ${plural(as.length, 'afirmación', 'afirmaciones')}` }), dl,
      avisos.length ? el('ul.puntos.muted', {}, avisos.map((t) => el('li', { text: t }))) : null)
  }
  // Lo que el Brain dice de este nodo: afirmaciones que lo nombran.
  function dichoDe(n) {
    const id = brainId(n.id), as = id ? afirmaciones(S.M.B).filter((a) => (a.relaciones || []).some((r) => r.a === id)) : []
    if (!as.length) return null
    return el('details', {}, el('summary', { text: `Lo que dice el Brain · ${as.length}` }), el('ul.puntos', {}, as.map((a) => el('li', { class: a.estado === 'en disputa' ? 'disputa' : '', text: [`${a.texto} · ${say(a.clase)}, ${say(a.horizonte)}`, a.tipo && say(a.tipo), a.madurez && say(a.madurez), enCodigo(a)].filter(Boolean).join(' · ') }))))
  }
  // «Si cambia»: qué depende de este nodo según el grafo del Brain. Se pide al abrirlo.
  function siCambia(n) {
    const id = brainId(n.id)
    if (!id) return null
    const cuerpo = el('div.si-cambia', {}, el('p.nose', { text: 'Leyendo…' }))
    const d = el('details', {}, el('summary', { text: 'Si cambia' }), cuerpo)
    let pedido = false
    d.addEventListener('toggle', async () => {
      if (!d.open || pedido) return
      pedido = true
      const r = await api('impacto/' + encodeURIComponent(id)).catch((e) => ({ datos: null, fallo: e.message }))
      cuerpo.replaceChildren(...impacto(r))
    })
    return d
  }
  function impacto(r) {
    const im = r?.datos
    if (!im) return [el('p.nose', { text: 'Desconocido: ' + say(r?.fallo, 'sin respuesta') })]
    const afs = (im.otros || []).filter((o) => o.tipo === 'afirmacion').length
    const nombres = [...(im.capacidades || []), ...(im.reglas || []), ...(im.componentes || [])].map((a) => a.nombre || a.id)
    const dice = !im.encontrado ? 'Este punto no está en el grafo del Brain: lo que toca es desconocido.'
      : nombres.length ? `Si cambia, toca: ${nombres.join(', ')}.` : 'Si cambia, no toca ninguna otra capacidad, regla ni componente.'
    const out = [el('p.que', { text: dice + (im.encontrado && afs ? ` También ${plural(afs, 'afirmación', 'afirmaciones')} del Brain.` : '') })]
    const saltos = [...(im.capacidades || []).map((a) => 'c:' + a.id), ...(im.reglas || []).map((a) => 'r:' + a.id), ...(im.componentes || []).map((a) => 'x:' + a.id)].filter((i) => S.M.N.has(i))
    if (saltos.length) out.push(el('ul.saltos', {}, saltos.map((i) => el('li', {}, el('button', { type: 'button', on: { click: () => alNavegar(i) } }, el('i.mark.s-' + (S.M.N.get(i).st?.[0] || 'desc')), S.M.N.get(i).nombre)))))
    const inc = (im.incompleto || []).map(sinArchivos)
    if (inc.length) out.push(el('details', {}, el('summary', { text: `Lo que falta saber · ${inc.length}` }), el('ul.puntos', {}, inc.map((t) => el('li', { text: t })))))
    return out
  }

  function llenarPanel() {
    const n = S.M.N.get(S.foco), M = S.M
    if (!n) return
    const kids = [el('header', {}, el('span.k', {}, glifo(CAPA[n.t]), TIPO[n.t] + (M.ejemplo ? ' · ejemplo' : '')), cerrarBtn()), el('h2', { text: n.nombre })]
    const dl = el('dl.datos')
    if (n.t === 'p') {
      kids.push(el('p.que', { text: n.que }))
      dl.append(fila('Para quién', n.para), fila('Mapa', !M.m ? null : M.m.adoptado ? 'Adoptado' : M.m.propuesta ? 'Propuesto, sin adoptar' : 'Sin mapa'))
      kids.push(dl, brainPanel(M))
      if (M.fallo) kids.push(el('p.aviso', { text: 'No se pudo leer: ' + M.fallo }))
      const falta = [...(M.m?.falta || []), ...afirmaciones(M.B).filter((a) => a.clase === 'desconocido').map((a) => a.texto)]
      if (falta.length) kids.push(el('details', {}, el('summary', { text: `Lo que falta saber · ${falta.length}` }), el('ul.puntos', {}, falta.map((t) => el('li', { text: t })))))
      kids.push(lista('Capacidades', [...M.N.keys()].filter((i) => i.startsWith('c:'))), lista('Componentes', [...M.N.keys()].filter((i) => i.startsWith('x:'))))
    } else if (n.t === 'c') {
      const f = n.raw, av = f.avance
      kids.push(el('p.que', { text: n.que }))
      dl.append(fila('Estado', n.st[1]), fila('Avance', av?.porcentaje == null ? null : `${av.porcentaje} % · ${av.integradas} de ${plural(av.total, 'misión', 'misiones')}`, 'Aún sin medir'), fila('Pruebas', f.pruebas?.length ? plural(f.pruebas.length, 'prueba') : 'Ninguna citada'))
      kids.push(dl)
      if (f.en_duda) kids.push(el('p.aviso', { text: 'En duda: cambió algo de lo que cita.' }))
      kids.push(siCambia(n), dichoDe(n), lista('Reglas que cumple', (f.reglas || []).map((r) => 'r:' + r)), lista('Componentes', (f.componentes || []).map((x) => 'x:' + x)), lista('Misiones', (f.misiones || []).map((m) => 'm:' + m.id)), lista('Depende de', (f.depende_de || []).map((d) => 'c:' + d)))
      if ((f.agentes || []).length) kids.push(el('details', {}, el('summary', { text: `Quién trabajó · ${f.agentes.length}` }), el('ul.puntos', {}, f.agentes.map((a) => el('li', { text: a })))))
    } else if (n.t === 'r') {
      const r = n.raw
      dl.append(fila('Estado', n.st[1]), fila('Pruebas', r.pruebas?.length ? plural(r.pruebas.length, 'prueba') : 'Ninguna citada'), fila('Dónde vive', M.N.get('x:' + r.componente)?.nombre))
      kids.push(dl, siCambia(n), dichoDe(n), lista('Capacidades que la usan', [...M.N.values()].filter((x) => x.t === 'c' && (x.raw.reglas || []).includes(r.id)).map((x) => x.id)))
    } else if (n.t === 'x') {
      const x = n.raw, av = x.avance
      kids.push(el('p.que', { text: n.que }))
      dl.append(fila('Origen', n.st[1]), fila('Avance', av?.porcentaje == null ? null : `${av.porcentaje} %`, 'Aún sin medir'))
      kids.push(dl, siCambia(n), dichoDe(n), lista('Capacidades que sirve', (x.funciones || []).map((f) => 'c:' + f)), lista('Reglas que guarda', (x.reglas || []).map((r) => 'r:' + r)))
    } else if (n.t === 'm') {
      dl.append(fila('Estado', n.st[1]))
      kids.push(dl, el('p.que', { text: 'La evaluación completa del ticket llega con Builder.' }))
    } else if (n.t === 'o') {
      const o = n.raw
      dl.append(fila('Tipo', ORIGEN[o.tipo] || o.tipo), fila('Llegó', diaCorto(o.fecha)), fila('Tamaño', o.lineas ? plural(o.lineas, 'línea') : null),
        fila('Afirmaciones', o.extraido ? String(o.afirmaciones) : 'Sin leer todavía'), fila('Etiquetas', (o.etiquetas || []).join(', ') || 'Ninguna'), fila('Original', o.intacto ? 'Intacto, de solo lectura' : 'Cambió: sus afirmaciones quedan pendientes'))
      kids.push(dl)
    } else if (n.t === 'd') {
      const d = n.raw, a = afirmaciones(M.B).find((x) => x.id === d.afirmacion)
      kids.push(el('p.estado' + (d.te_espera ? '.roja' : ''), {}, el('i.mark.s-' + n.st[0]), n.st[1]))
      dl.append(fila('Contradice', d.contra_texto), fila('Clase', a?.clase), fila('Horizonte', a?.horizonte))
      kids.push(dl, el('p.que', { text: d.te_espera ? 'Pide decidir ya. La decisión vigente no cambia sola.' : 'No pide decidir ahora. La decisión vigente sigue como estaba.' }))
    } else if (n.t === 'b' && n.id === 'b:propuesta') {
      kids.push(el('p.que', { text: (n.raw.propuesta?.resumen || []).join(' · ') || 'Hay una propuesta de mapa.' }), el('p.que', { text: 'Atena la adopta cuando le des tu sí.' }))
    } else {
      kids.push(el('p.que', { text: n.que || n.st?.[1] || '' }))
      if (n.t === 'v') { const falta = M.m?.falta || []; if (falta.length) kids.push(el('ul.puntos', {}, falta.map((t) => el('li', { text: t })))) }
    }
    kids.push(el('footer', {}, el('button.btn.sm', { type: 'button', on: { click: () => alPreguntar(`Sobre «${n.nombre}»: `) } }, 'Pregúntale a Atena')))
    panel.replaceChildren(...kids.filter(Boolean))
  }
  function abrirLista(n) {
    S.panel = true
    raiz.classList.add('con-panel')
    panel.replaceChildren(el('header', {}, el('span.k', { text: 'El resto' }), cerrarBtn()), el('h2', { text: n.nombre }),
      el('ul.saltos', {}, n.raw.ids.map((i) => el('li', {}, el('button', { type: 'button', on: { click: () => alNavegar(i) } }, el('i.mark.s-' + (S.M.N.get(i).st?.[0] || 'desc')), S.M.N.get(i).nombre)))))
    encuadrar()
  }

  // ---- capas y miga ----
  function pintarCapas() {
    const M = S.M, N = [...M.N.values()], cuenta = (t) => N.filter((x) => t.includes(x.t)).length
    const pr = (M.m?.reglas || []).reduce((s, r) => s + (r.pruebas?.length || 0), 0) + (M.m?.funciones || []).reduce((s, f) => s + (f.pruebas?.length || 0), 0)
    const B = M.B && !M.B.sin_brain ? M.B : null, as = afirmaciones(B), ds = B?.en_disputa || [], ors = B?.originales || []
    const sinB = M.B?.sin_brain ? 'sin Brain' : 'Brain desconocido', hayMapa = !!M.m
    // Sin Brain o sin mapa, la cifra es «?» (desconocido), nunca un 0.
    const num = { bandeja: B ? cuenta('bv') + ors.length : '?', evidencias: B ? pr + as.length : '?', negocio: 1, procesos: hayMapa ? cuenta('cr') : '?', ingenieria: hayMapa ? cuenta('x') : '?', resultados: hayMapa ? cuenta('m') : '?' }
    const dice = {
      bandeja: B ? `${plural(ors.length, 'original', 'originales')} · ${cuenta('bv')} sin ordenar` : sinB,
      evidencias: B ? `${plural(pr, 'prueba')} · ${plural(as.length, 'afirmación', 'afirmaciones')}${ds.length ? ` · ${ds.length} en disputa` : ''}` : `${plural(pr, 'prueba')} · ${sinB}`,
    }
    const aqui = CAPA[M.N.get(S.foco)?.t]
    for (const c of CAPAS) lienzo.classList.toggle('sin-' + c.k, !S.capas.has(c.k))
    capas.replaceChildren(el('p.k', { text: 'Capas' }), ...CAPAS.map((c) => el('button', {
      type: 'button', 'aria-pressed': String(S.capas.has(c.k)), 'aria-current': c.k === aqui ? 'true' : null, title: c.d,
      on: { click: () => { S.capas.has(c.k) ? S.capas.delete(c.k) : S.capas.add(c.k); pintarCapas(); pintar(false) } },
    }, glifo(c.k), el('span', {}, el('b', {}, el('span.l1', { text: c.n.split(' ')[0] }), el('span.l2', { text: c.n.slice(c.n.split(' ')[0].length) })), el('small', { text: dice[c.k] || c.d })), cifraCapa(c.k, num[c.k], ds))))
  }
  // En rojo solo lo que te espera: en Evidencias, las disputas que piden tu decisión, no el total.
  function cifraCapa(k, n, ds) {
    const esperan = k === 'evidencias' ? ds.filter((d) => d.te_espera).length : 0
    return esperan ? el('em.roja', { title: plural(esperan, 'disputa te espera', 'disputas te esperan'), text: String(esperan) }) : el('em', { text: String(n) })
  }
  function pintarMiga() {
    const N = S.M.N
    miga.replaceChildren(...S.pila.filter((i) => N.has(i)).flatMap((id, i, a) => {
      const last = i === a.length - 1
      const b = el('button', { type: 'button', 'aria-current': last ? 'location' : null, on: { click: () => !last && alNavegar(id) } }, N.get(id).nombre)
      return i ? [el('span.sep', { 'aria-hidden': 'true', text: '›' }), b] : [b]
    }))
    if (S.pila.length > 1) miga.prepend(el('button.volver', { type: 'button', 'aria-label': 'Subir un nivel', on: { click: subir } }, icon('volver'), 'Volver'))
  }
  function subir() {
    if (S.pila.length > 1) alNavegar(S.pila[S.pila.length - 2])
  }

  return {
    raiz,
    cargar(sobre, brain) {
      S.M = modelo(sobre, brain)
      if (!S.M.N.has(S.foco)) { S.foco = 'p'; S.pila = ['p'] }
      const r = []
      if (S.M.ejemplo) r.push(['ejemplo', 'Ejemplo · datos inventados'])
      else if (S.M.m?.propuesta && !S.M.m?.adoptado) r.push(['prop', 'Propuesto · sin adoptar'])
      if (S.M.fallo) r.push(['nose', 'Desconocido · no se pudo leer'])
      rotulo.replaceChildren(...r.map(([k, t]) => el('span.' + k, { text: t })))
      raiz.classList.toggle('con-panel', S.panel)
      pintarCapas(); pintarMiga(); pintar(false); if (S.panel) llenarPanel()
    },
    enfocar(id) {
      if (!S.M) return
      id = S.M.N.has(id) ? id : 'p'
      const i = S.pila.indexOf(id)
      S.pila = i >= 0 ? S.pila.slice(0, i + 1) : [...S.pila, id].slice(-6)
      if (id === 'p') S.pila = ['p']
      else if (id !== S.foco) { S.panel = true; raiz.classList.add('con-panel') }
      S.foco = id
      pintarCapas(); pintarMiga(); pintar(true)
      if (S.panel) llenarPanel()
    },
    escape() {
      if (S.panel && matchMedia('(min-width: 861px)').matches) { alternarPanel(false); return true }
      if (S.pila.length > 1) { subir(); return true }
      return false
    },
    esperan() { return S.M ? [...S.M.N.values()].filter((n) => n.t === 'c' && n.st[0] === 'espera') : [] },
    disputasQueEsperan() { return (S.M?.B?.en_disputa || []).filter((d) => d.te_espera).length },
    repintar() { if (S.M) pintar(false) },
    /** n: cuántas cosas esperan tu sí; null si no se sabe. */
    titular(n) {
      titular.textContent = 'Tu producto en un mapa. ' + (n == null ? 'Lo que espera tu sí, desconocido.' : n > 0 ? `${plural(n, 'cosa espera', 'cosas esperan')} tu sí.` : 'Nada espera tu sí.')
    },
    enfocarLienzo() { lienzo.focus({ preventScroll: true }) },
    foco: () => S.foco,
    nodos: () => $$('.nodo', mundo),
  }
}

const lower = (s) => (s && s !== DESCONOCIDO ? s[0].toLowerCase() + s.slice(1) : 'desconocido')
// «Constructor · claude opus» → la mascota de su modelo. El orquestador es de casa.
function agentesDe(lista = []) {
  const out = []
  for (const a of lista) {
    const [rol, modelo = ''] = a.split(' · ')
    const h = hojaRol(rol, modelo)
    if (h && !out.includes(h)) out.push(h)
  }
  return out.slice(0, 4)
}
