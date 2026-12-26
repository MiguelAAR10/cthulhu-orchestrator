// La barra de Atena: lo que escribes va a su sesión de Herdr con el prefijo «[Studio] ». Es la única
// escritura del Studio: POST con el token de esta página, que el servidor pone en cada arranque.
import { $, proyecto } from './v4-util.js'

const MAX = 2000
// Lo mismo que exige el servidor: nada de caracteres de control, salvo el salto de línea.
const CONTROL = /[\u0000-\u0009\u000b-\u001f\u007f-\u009f\u2028\u2029]/

export function iniciarAtena() {
  const form = $('#ask'), say = $('#say'), boton = $('#send'), aviso = $('#dock-r')
  const token = document.querySelector('meta[name="studio-token"]')?.content || ''
  const decir = (texto, cls = '') => { aviso.textContent = texto; aviso.className = 'dock-r ' + cls }
  if (!token) { boton.disabled = true; decir('Envío no disponible: recarga la página.', 'mal') }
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
      if (r.ok && v.enviado) { decir('Enviado a Atena' + (v.aviso ? ' · ' + v.aviso : ''), 'bien'); say.value = '' }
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
