// El elenco de AI Edgerunners, dibujado desde sus hojas de píxeles. Mascotas propias y de los
// modelos, sin relación con sus empresas.
import { $$, dark, still } from './v4-util.js'

const HOJAS = ['edge-prime-octo', 'dreamer', 'edge-octo', 'claude', 'codexy', 'grokbot']
const SHEET = {}, FRAMES = new Map()
export const listas = Promise.all(HOJAS.map((i) => fetch(`cast/${i}.json`).then((r) => r.json()).then((s) => { SHEET[i] = s }))).catch(() => {})

// Una mascota por papel, la misma en todas partes (equipo, Kanban, mapa y ficha): Atena, Edge Prime;
// orquestador, The Dreamer (el pulpo negro); constructor, Edge Octo con su portátil; investigador,
// el pulpo que piensa; revisor y el resto, la del modelo que trabaja. Sin papel ni modelo, ninguna.
export function hojaDe(agente) {
  return hojaRol(agente.clave === 'atena' ? 'atena' : agente.rol || agente.clave, `${agente.modelo || ''} ${agente.mascota || ''}`)
}
const IMAGEN = { 'pulpo-think': '/web/pulpo-think.png' } // arte que ya existe, en imagen y no en hoja
// Qué animación según el estado. Cada hoja tiene las suyas.
const ANIM = {
  trabajando: { claude: 'code', codexy: 'coding', grokbot: 'code', 'edge-octo': 'build', 'edge-prime-octo': 'command', dreamer: 'think' },
  esperando: { claude: 'coffee', codexy: 'thinking', grokbot: 'think', 'edge-octo': 'think', 'edge-prime-octo': 'think', dreamer: 'think' },
  descansando: { 'edge-octo': 'sleep', 'edge-prime-octo': 'sleep' },
}
export const animDe = (hoja, estado) => ANIM[estado]?.[hoja] || 'idle'

function anim(id, name) {
  const ink = id === 'dreamer' && !dark() // de día, The Dreamer va en tinta: en blanco no se ve
  const key = `${id}/${name}/${ink}`
  if (FRAMES.has(key)) return FRAMES.get(key)
  const s = SHEET[id], [list, fps] = s.anims[name] || s.anims.idle, uniq = [...new Set(list)], pal = Object.fromEntries(s.palette)
  let x0 = 1e3, x1 = 0, y0 = 1e3, y1 = 0
  for (const f of uniq) s.frames[f].forEach((r, y) => { for (let x = 0; x < r.length; x++) if (r[x] !== '.') { x0 = Math.min(x0, x); x1 = Math.max(x1, x); y0 = Math.min(y0, y); y1 = Math.max(y1, y) } })
  const W = x1 - x0 + 1, H = y1 - y0 + 1, img = {}
  for (const f of uniq) {
    const c = document.createElement('canvas'); c.width = W; c.height = H
    const g = c.getContext('2d'), d = g.createImageData(W, H)
    for (let y = 0; y < H; y++) for (let x = 0; x < W; x++) {
      const h = pal[s.frames[f][y + y0]?.[x + x0]]; if (!h) continue
      const n = parseInt(h.slice(1), 16), v = ink ? 16777215 - n : n
      d.data.set([v >> 16, (v >> 8) & 255, v & 255, 255], (y * W + x) * 4)
    }
    g.putImageData(d, 0, 0); img[f] = c
  }
  const out = { W, H, fps, list, img }
  FRAMES.set(key, out)
  return out
}

/** Un lienzo vacío que el bucle dibuja. `alto` es el alto aproximado en píxeles de pantalla. */
export function mascota(hoja, nombre = 'idle', alto = 48) {
  if (!hoja) { const v = document.createElement('span'); v.className = 'mc vacia'; v.setAttribute('aria-hidden', 'true'); v.style.width = v.style.height = Math.round(alto * 0.7) + 'px'; return v }
  if (IMAGEN[hoja]) {
    const i = document.createElement('img')
    Object.assign(i, { className: 'mc', src: IMAGEN[hoja], alt: '' })
    i.setAttribute('aria-hidden', 'true')
    i.style.height = alto + 'px'
    return i
  }
  const c = document.createElement('canvas')
  c.className = 'mc'
  c.setAttribute('aria-hidden', 'true')
  Object.assign(c.dataset, { m: hoja, a: nombre, z: alto })
  if (SHEET[hoja]) dibujar(c, performance.now())
  else { c.style.width = alto + 'px'; c.style.height = alto + 'px' } // hueco fijo hasta que llegue la hoja
  return c
}

function dibujar(c, t) {
  const { m, a, z } = c.dataset
  if (!SHEET[m]) return
  const k = anim(m, a), i = still() ? 0 : Math.floor(t / 1000 * k.fps) % k.list.length, tag = `${m}${a}${z}${i}${dark()}`
  if (c._t === tag) return
  c._t = tag
  const celda = Math.max(1, Math.round(+z / k.H))
  if (c.width !== k.W || c.height !== k.H) { c.width = k.W; c.height = k.H }
  c.style.width = k.W * celda + 'px'
  c.style.height = k.H * celda + 'px'
  const g = c.getContext('2d')
  g.clearRect(0, 0, k.W, k.H)
  g.drawImage(k.img[k.list[i]], 0, 0)
}
export const pintar = (t = performance.now()) => { for (const c of $$('canvas.mc')) if (c.offsetParent !== null) dibujar(c, t) }

let antes = 0
const bucle = (t) => {
  requestAnimationFrame(bucle)
  if (document.hidden || t - antes < 90) return
  antes = t
  pintar(t)
}
listas.then(() => { pintar(); requestAnimationFrame(bucle) })

/** La mascota de un papel cuando solo se sabe su nombre y su modelo («claude opus»). */
export function hojaRol(rol = '', modelo = '') {
  const r = rol.toLowerCase(), m = modelo.toLowerCase()
  if (r === 'atena') return 'edge-prime-octo'
  if (r.startsWith('orquestador')) return 'dreamer'
  if (r.startsWith('constructor')) return 'edge-octo'
  if (r.startsWith('investigador')) return 'pulpo-think'
  if (/claude|opus|sonnet|haiku/.test(m)) return 'claude'
  if (/codex|gpt/.test(m)) return 'codexy'
  if (m.includes('grok')) return 'grokbot'
  return ''
}
