// Studio solo lee: vuelve a pedir la misma página y cambia únicamente lo que cambió.
'use strict';
(() => {
  const raiz = document.documentElement;
  const corte = document.getElementById('corte');
  const cada = Number(document.body.dataset.cada) * 1000;
  let ultima = Date.now(), hora = document.getElementById('hora').textContent, pidiendo = false;
  raiz.classList.add('js');

  // igualar conserva los nodos que no cambian. Así siguen abiertos los desplegables, el foco,
  // la selección y la posición, y las mascotas no vuelven a empezar.
  function igualar(viejo, nuevo) {
    if (viejo.isEqualNode(nuevo)) return;
    if (viejo.nodeType !== nuevo.nodeType || viejo.nodeName !== nuevo.nodeName) return viejo.replaceWith(nuevo);
    if (viejo.nodeType !== Node.ELEMENT_NODE) { viejo.data = nuevo.data; return; }
    for (const { name } of [...viejo.attributes])
      if (!nuevo.hasAttribute(name) && !(name === 'open' && viejo.nodeName === 'DETAILS')) viejo.removeAttribute(name);
    for (const { name, value } of nuevo.attributes)
      if (viejo.getAttribute(name) !== value) viejo.setAttribute(name, value);
    const conId = new Map([...viejo.children].filter(n => n.id).map(n => [n.id, n]));
    let aqui = viejo.firstChild;
    for (const hijo of [...nuevo.childNodes]) {
      const suyo = hijo.id ? conId.get(hijo.id) : aqui && !aqui.id ? aqui : null;
      if (!suyo) { viejo.insertBefore(hijo, aqui); continue; }
      if (suyo === aqui) aqui = aqui.nextSibling;
      else viejo.insertBefore(suyo, aqui);
      igualar(suyo, hijo);
    }
    while (aqui) { const sobra = aqui; aqui = aqui.nextSibling; sobra.remove(); }
  }

  function avisar(texto) {
    raiz.classList.toggle('viejo', !!texto);
    if (corte.textContent !== texto) corte.textContent = texto;
    corte.hidden = !texto;
  }

  async function leer() {
    if (pidiendo) return;
    pidiendo = true;
    try {
      const r = await fetch(location.href, { cache: 'no-store', signal: AbortSignal.timeout(20000) });
      if (!r.ok) throw new Error(r.status === 404 ? 'Esta misión ya no está en el proyecto.' : 'Studio respondió con un error.');
      const doc = new DOMParser().parseFromString(await r.text(), 'text/html');
      if (!doc.getElementById('hora')) throw new Error('En esta dirección ya no responde Studio.');
      igualar(document.getElementById('contenido'), doc.getElementById('contenido'));
      igualar(document.getElementById('aviso'), doc.getElementById('aviso'));
      document.dispatchEvent(new Event('studio:leido'));
      hora = doc.getElementById('hora').textContent;
      document.getElementById('hora').textContent = hora;
      document.title = doc.title;
      ultima = Date.now();
      avisar('');
    } catch (e) {
      const causa = e.name === 'Error' ? e.message : 'Studio no responde. ¿Sigue abierto «cthulhu studio» y el túnel?';
      avisar(causa + ' Lo que ves es de las ' + hora + '. Reintento solo.');
    } finally { pidiendo = false; }
  }

  setInterval(() => {
    // Tras una suspensión o una respuesta que no llega, el dato es viejo aunque nadie haya fallado.
    if (Date.now() - ultima > cada * 3 && corte.hidden) avisar('Dato viejo: es de las ' + hora + '. Pido uno nuevo.');
    if (!document.hidden) leer();
  }, cada);
  document.addEventListener('visibilitychange', () => { if (!document.hidden) leer(); });

  document.addEventListener('click', async ev => {
    const b = ev.target.closest('button[data-copia]');
    if (!b) return;
    let dicho = 'Copiado';
    try { await navigator.clipboard.writeText(b.dataset.copia); }
    catch {
      getSelection().selectAllChildren(b.parentElement.querySelector('code'));
      dicho = 'Cópialo: Ctrl+C';
    }
    b.textContent = dicho;
    document.getElementById('dicho').textContent = dicho + ': ' + b.dataset.copia;
    setTimeout(() => { b.textContent = 'Copiar'; }, 2500);
  });
})();
