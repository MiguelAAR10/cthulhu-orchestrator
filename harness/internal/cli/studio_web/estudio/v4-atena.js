// La barra de Atena: lo que escribes va a su sesión de Herdr con el prefijo «[Studio] ». Es la única
// escritura del Studio: POST con la llave de este arranque. La llave llega solo en el enlace que se
// imprime al arrancar (#llave=…, el fragmento no va al servidor); se guarda en sessionStorage y se
// quita de la barra. El servidor nunca la entrega: un proceso local que lea la página no puede enviar.
import { $, proyecto } from './v4-util.js'

const MAX = 2000
// Lo mismo que exige el servidor: nada de caracteres de control, salvo el salto de línea, ni
// invisibles de formato (categoría Cf), salvo U+200D, el de los emojis compuestos.
const CONTROL = /[\u0000-\u0009\u000b-\u001f\u007f-\u009f\u2028\u2029]|(?!\u200d)\p{Cf}/u
const CLAVE = 'ct4-llave'

// La llave: del enlace (#llave=…) la primera vez; después, de sessionStorage.
function leerLlave() {
  const m = location.hash.match(/^#llave=([0-9a-f]{64})$/)
  if (m) {
    try { sessionStorage.setItem(CLAVE, m[1]) } catch { /* sin almacenamiento: solo esta carga */ }
    history.replaceState(null, '', location.pathname + location.search)
    return m[1]
  }
  try { return sessionStorage.getItem(CLAVE) || '' } catch { return '' }
}

export function iniciarAtena() {
  const form = $('#ask'), say = $('#say'), boton = $('#send'), aviso = $('#dock-r')
  const token = leerLlave()
  let reloj = 0
  const decir = (texto, cls = '', segundos = 0) => {
    clearTimeout(reloj)
    aviso.textContent = texto; aviso.className = 'dock-r ' + cls
    if (segundos) reloj = setTimeout(() => { aviso.textContent = ''; aviso.className = 'dock-r' }, segundos * 1000)
  }
  if (!token) { boton.disabled = true; decir('Abre el Studio con tu enlace (cthulhu studio enlace)', 'mal') }
  let ocupado = false
  async function enviar() {
    const texto = say.value
    if (ocupado || !token) return
    if (!texto.trim()) { decir('Escribe algo primero.', 'mal'); say.focus(); return }
    if ([...texto].length > MAX) { decir(`Como mucho ${MAX} caracteres.`, 'mal'); return }
    if (CONTROL.test(texto)) { decir('El texto lleva un carácter de control: quítalo.', 'mal'); return }
    ocupado = true; boton.disabled = true; decir('Enviando…')
    try {
      const r = await fetch('/api/atena/enviar?p=' + encodeURIComponent(proyecto()), {
        method: 'POST', cache: 'no-store', signal: AbortSignal.timeout(20000),
        headers: { 'Content-Type': 'application/json', 'X-Studio-Token': token },
        body: JSON.stringify({ texto }),
      })
      const v = await r.json().catch(() => ({}))
      if (r.ok && v.enviado) { decir('✓ Enviado a Atena' + (v.aviso ? ' · ' + v.aviso : ''), 'bien', v.aviso ? 0 : 4); say.value = '' }
      else if (v.desconocido) { decir('No sé si llegó: mira la sesión de Atena antes de repetirlo.', 'mal'); say.value = '' }
      else if (r.status === 403) decir('Abre el Studio con tu enlace (cthulhu studio enlace)', 'mal')
      else decir('No se envió: ' + (v.error || 'Studio respondió ' + r.status), 'mal')
    } catch (e) {
      decir('No se envió: ' + (e.name === 'TimeoutError' ? 'Studio no respondió' : e.message), 'mal')
    } finally {
      ocupado = false; boton.disabled = !token
    }
  }
  form.addEventListener('submit', (e) => { e.preventDefault(); enviar() })
  say.addEventListener('keydown', (e) => { if (e.key === 'Enter' && (e.ctrlKey || e.metaKey)) { e.preventDefault(); enviar() } })
}
