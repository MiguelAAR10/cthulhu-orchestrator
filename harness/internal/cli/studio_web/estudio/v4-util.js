// Ayudas comunes del Studio v4. Todo texto del proyecto entra por textContent: nunca como HTML.
export const $ = (s, r = document) => r.querySelector(s)
export const $$ = (s, r = document) => [...r.querySelectorAll(s)]

/** el('button.nodo', {type: 'button'}, hijos…): crea un elemento. Las cadenas son texto, no HTML. */
export function el(tag, attrs = {}, ...kids) {
  const [name, ...cls] = tag.split('.')
  const n = document.createElement(name || 'div')
  if (cls.length) n.className = cls.join(' ')
  for (const [k, v] of Object.entries(attrs || {})) {
    if (v == null || v === false) continue
    if (k === 'on') for (const [ev, f] of Object.entries(v)) n.addEventListener(ev, f)
    else if (k === 'text') n.textContent = v
    else if (k === 'data') for (const [dk, dv] of Object.entries(v)) n.dataset[dk] = dv
    else n.setAttribute(k, v === true ? '' : String(v))
  }
  for (const k of kids.flat(Infinity)) if (k != null && k !== false) n.append(k instanceof Node ? k : String(k))
  return n
}
export const svg = (tag, attrs = {}) => {
  const n = document.createElementNS('http:' + '//www.w3.org/2000/svg', tag)
  for (const [k, v] of Object.entries(attrs)) n.setAttribute(k, String(v))
  return n
}

export const DESCONOCIDO = 'desconocido'
export const known = (v) => v != null && v !== '' && v !== DESCONOCIDO
export const say = (v, otro = DESCONOCIDO) => (known(v) ? String(v) : otro)
export const plural = (n, uno, varios = uno + 's') => `${n} ${n === 1 ? uno : varios}`
export const still = () => matchMedia('(prefers-reduced-motion: reduce)').matches
export const dark = () => document.documentElement.dataset.theme === 'dark'

/** Glifos de las capas del Brain y de los modos. Están en glifos.woff2. */
export const GLIFO = { bandeja: '信', evidencias: '迹', negocio: '客', procesos: '系', ingenieria: '構', resultados: '行', builder: '造', startup: '探' }
export const glifo = (k) => el('i.gl', { 'aria-hidden': 'true', lang: 'zh', text: GLIFO[k] || '' })

// Iconos de píxel: cada fila es una cadena, # pinta.
const PIX = {
  luna: '..####...|.###.....|###......|###......|###......|####....#|.#######.|..#####..|...###...',
  sol: '#...#...#|.#.....#.|...###...|..#####..|#.#####.#|..#####..|...###...|.#.....#.|#...#...#',
  mas: '.........|....#....|....#....|....#....|.#######.|....#....|....#....|....#....|.........',
  menos: '.........|.........|.........|.........|.#######.|.........|.........|.........|.........',
  cerrar: '.........|.#.....#.|..#...#..|...#.#...|....#....|...#.#...|..#...#..|.#.....#.|.........',
  ajustar: '###...###|#.......#|#.......#|.........|.........|.........|#.......#|#.......#|###...###',
  volver: '.........|...#.....|..##.....|.#######.|..##.....|...#.....|.........|.........|.........',
  flecha: '.........|.....#...|.....##..|.#######.|.....##..|.....#...|.........|.........|.........',
  candado: '...###...|..#...#..|..#...#..|.#######.|.#######.|.###.###.|.###.###.|.#######.|.........',
}
export function icon(n, cls = '') {
  const rows = PIX[n].split('|')
  const s = svg('svg', { viewBox: `0 0 ${rows[0].length} ${rows.length}`, class: `ic ${cls}`.trim(), 'aria-hidden': 'true', focusable: 'false' })
  let d = ''
  rows.forEach((r, y) => [...r].forEach((c, x) => { if (c === '#') d += `M${x} ${y}h1v1h-1z` }))
  s.append(svg('path', { d }))
  return s
}

// El proyecto elegido va en ?p=. Las respuestas iguales no se vuelven a pintar.
export const proyecto = () => new URLSearchParams(location.search).get('p') || ''
const ultimo = new Map()
export async function api(nombre) {
  const r = await fetch('/api/' + nombre + '?p=' + encodeURIComponent(proyecto()), { cache: 'no-cache', signal: AbortSignal.timeout(15000) })
  if (!r.ok) throw Error(r.status === 404 ? 'Ese dato no existe todavía' : 'Studio respondió ' + r.status)
  const txt = await r.text(), clave = proyecto() + ' ' + nombre
  const fresco = ultimo.get(clave) !== txt
  ultimo.set(clave, txt)
  return { ...JSON.parse(txt), fresco }
}

export const hora = (t) => (t && !String(t).startsWith('0001') ? new Date(t).toLocaleTimeString('es', { hour: '2-digit', minute: '2-digit', hour12: false }) : DESCONOCIDO)
