// La sala: el botón de tema y el cuadradito que viaja. Solo mueve lo que el diario ya registró.
'use strict';
(() => {
  const raiz = document.documentElement;
  const boton = document.getElementById('tema');
  const sistema = matchMedia('(prefers-color-scheme:dark)');
  const quieto = matchMedia('(prefers-reduced-motion:reduce)');
  const oscuro = () => raiz.dataset.tema ? raiz.dataset.tema === 'oscuro' : sistema.matches;
  const rotular = () => { boton.textContent = oscuro() ? 'Modo claro' : 'Modo oscuro'; };
  boton.addEventListener('click', () => {
    raiz.dataset.tema = oscuro() ? 'claro' : 'oscuro';
    try { localStorage.setItem('studio-tema', raiz.dataset.tema); } catch { /* vale para esta página */ }
    rotular();
  });
  sistema.addEventListener('change', rotular);
  rotular();

  const cuentas = new Map(); // cuántas entregas se habían visto de cada misión
  const turnos = new WeakMap(); // un viaje nuevo corta el anterior
  const pasos = cinta => [...cinta.querySelectorAll('.viajes li')];

  async function viajar(cinta, tramos) {
    const paquete = cinta.querySelector('.bandeja .paquete');
    const dice = cinta.querySelector('.dice');
    if (!paquete || !tramos.length || quieto.matches) return;
    const turno = { dice: '' };
    turnos.set(cinta, turno);
    paquete.getAnimations().forEach(a => a.cancel());
    const casa = paquete.getBoundingClientRect();
    const sitio = clave => {
      const b = cinta.querySelector(`[data-puesto="${clave}"] .bandeja`);
      if (!b) return null;
      const r = b.getBoundingClientRect();
      return `translate(${r.left - casa.left}px,${r.top - casa.top}px)`;
    };
    for (const t of tramos) {
      const de = sitio(t.dataset.de), a = sitio(t.dataset.a);
      dice.textContent = turno.dice = t.textContent;
      if (!de || !a) continue;
      const marcha = paquete.animate([{ transform: de }, { transform: a, offset: .7 }, { transform: a }],
        { duration: 1000, easing: 'cubic-bezier(.25,1,.5,1)', fill: 'both' });
      try { await marcha.finished; } catch { if (turnos.get(cinta) === turno) turnos.delete(cinta); return; }
      if (turnos.get(cinta) !== turno) return;
      marcha.cancel();
    }
    turnos.delete(cinta);
    const todos = pasos(cinta);
    if (todos.length) dice.textContent = todos.at(-1).textContent;
  }

  function mirar(primera) {
    for (const cinta of document.querySelectorAll('.cinta')) {
      const todos = pasos(cinta), antes = cuentas.get(cinta.id);
      cuentas.set(cinta.id, todos.length);
      const turno = turnos.get(cinta); // la lectura nueva trae el último texto: se repone el del viaje en curso
      if (turno?.dice) cinta.querySelector('.dice').textContent = turno.dice;
      if (!primera && antes !== undefined && todos.length > antes) viajar(cinta, todos.slice(antes).slice(-6));
    }
  }
  mirar(true);
  document.addEventListener('studio:leido', () => mirar(false));
  document.addEventListener('click', ev => {
    const cinta = ev.target.closest('.repetir')?.closest('.cinta');
    if (cinta) viajar(cinta, pasos(cinta));
  });
})();
