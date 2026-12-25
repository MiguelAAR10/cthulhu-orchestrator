'use strict'

;(() => {
  const tones = ['clay', 'olive', 'blue']
  const views = {
    producto: ['Producto', '#atlas'],
    contexto: ['Contexto', '#atlas/contexto'],
    contenedores: ['Contenedores', '#atlas/contenedores'],
    componentes: ['Componentes', '#atlas/componentes'],
  }
  const tone = index => 'atlas-' + tones[index % tones.length]
  const go = id => '#atlas/c-' + encodeURIComponent(id)

  function link(parent, text, href, className) {
    const anchor = add(parent, 'a', text, className)
    anchor.href = href
    return anchor
  }

  function arrow(parent) {
    add(parent, 'span', '↗', 'atlas-arrow').setAttribute('aria-hidden', 'true')
  }

  function heading(parent, title, description) {
    const row = add(parent, 'div', null, 'atlas-heading')
    const titleNode = add(row, 'h2', title)
    titleNode.tabIndex = -1
    if (description) add(row, 'p', description)
  }

  function sources(parent, quotes) {
    for (const q of quotes) {
      const note = q.estado === 'vigente' ? '' : q.estado === 'movida' ? ' · movida' : ' · cambió desde que se citó'
      add(parent, 'span', (q.prueba ? 'Prueba · ' : '') + q.ruta + ':' + q.linea + note, 'atlas-source plain')
    }
  }

  function nav(parent, active) {
    const menu = add(parent, 'div', null, 'atlas-nav')
    menu.setAttribute('role', 'navigation')
    menu.setAttribute('aria-label', 'Niveles del atlas')
    for (const [key, [name, href]] of Object.entries(views)) {
      const anchor = link(menu, name, href)
      if (active === key) anchor.setAttribute('aria-current', 'page')
    }
  }

  function mascot(parent) {
    const art = add(parent, 'div', null, 'atlas-mascot')
    art.setAttribute('aria-hidden', 'true')
    art.append(document.querySelector('#octo').content.cloneNode(true))
  }

  function mapNotice(parent, map) {
    if (map.propuesta) {
      const box = add(parent, 'div', null, 'notice')
      add(box, 'p', 'Mapa propuesto, sin adoptar. Nadie ha confirmado todavía que lo que dice sea verdad. Si te convence, ejecuta en tu terminal, dentro del proyecto:')
      add(box, 'code', map.propuestos[0]?.orden, 'order')
    } else if (!map.adoptado) {
      const box = add(parent, 'div', null, 'notice')
      add(box, 'p', 'Este proyecto aún no tiene mapa. Los componentes salen de sus carpetas; las reglas y las funciones no se conocen. Para crearlo, escribe en el chat, dentro del proyecto:')
      add(box, 'code', '/cthulhu Propón el mapa de este producto', 'order')
    }
  }

  function overview(parent, map) {
    const intro = add(parent, 'div', null, 'atlas-hero')
    const text = add(intro, 'div', null, 'atlas-hero-text')
    add(text, 'p', 'Atlas de ' + map.producto.nombre + (map.propuesta ? ' · Propuesto' : ''), 'atlas-eyebrow')
    const headline = map.producto.nombre
    const title = add(text, 'h2', headline, headline.length > 24 ? 'long' : '')
    title.tabIndex = -1
    add(text, 'p', say(map.producto.que, 'Nadie ha descrito todavía qué es este producto.') + (known(map.producto.para_quien) ? ' Para ' + map.producto.para_quien[0].toLowerCase() + map.producto.para_quien.slice(1) : ''))
    const actions = add(text, 'div', null, 'atlas-actions')
    link(actions, 'Explorar arquitectura →', '#atlas/contexto', 'atlas-primary')
    link(actions, 'Ver el mapa de funciones', '#map', 'atlas-hero-source')
    mascot(intro)
    mapNotice(parent, map)

    const guide = add(parent, 'div', null, 'atlas-guide')
    heading(guide, map.adoptado || map.propuesta ? 'Qué puedes hacer' : 'Qué partes tiene')
    if (!map.componentes.length) add(guide, 'p', 'No se encontraron componentes. Comprueba que el proyecto tenga código confirmado en Git.')
    const cards = add(guide, 'div', null, 'atlas-capabilities')
    map.componentes.forEach((c, index) => {
      const anchor = link(cards, null, go(c.id), 'atlas-capability ' + tone(index))
      add(anchor, 'strong', c.nombre)
      add(anchor, 'span', say(c.proposito, 'Sin describir.'))
      if (!c.deducido) add(anchor, 'span', count(c.reglas.length, 'regla') + ' · ' + count(c.funciones.length, 'función', 'funciones') + ' · ' + percent(c.avance))
      arrow(anchor)
    })

  }

  function functionLinks(parent, functions) {
    const list = add(parent, 'ul', null, 'atlas-tickets')
    for (const f of functions) {
      const anchor = link(add(list, 'li'), null, '#map/' + encodeURIComponent(f.id), 'atlas-ticket')
      add(anchor, 'span', f.avance.porcentaje == null ? '—' : f.avance.porcentaje + '%', 'atlas-ticket-id')
      const label = add(anchor, 'span')
      add(label, 'strong', f.nombre)
      add(label, 'small', cap(f.estado) + (f.avance.porcentaje == null ? ' · avance sin medir' : ' · ' + f.avance.integradas + ' de ' + count(f.avance.total, 'misión integrada', 'misiones integradas')))
      arrow(anchor)
    }
  }

  function diagramNode(parent, title, detail, cl, href) {
    const node = href
      ? link(parent, null, href, 'atlas-diagram-node ' + cl)
      : add(parent, 'div', null, 'atlas-diagram-node ' + cl)
    add(node, 'strong', title)
    add(node, 'span', detail)
    if (href) arrow(node)
    return node
  }

  function wire(parent, text, arrowText = '→') {
    const edge = add(parent, 'div', null, 'atlas-wire')
    add(edge, 'span', text)
    add(edge, 'b', arrowText).setAttribute('aria-hidden', 'true')
  }

  function missing(parent, text) {
    const box = add(parent, 'div', null, 'atlas-paper atlas-generic')
    add(box, 'p', text)
    add(box, 'p', 'Para completarlo, escribe en el chat, dentro del proyecto:')
    add(box, 'code', '/cthulhu Completa el mapa de este producto con quién lo usa, con qué sistemas habla y qué se ejecuta por separado', 'order')
  }

  function context(parent, map) {
    const { personas, sistemas } = map.c4
    heading(parent, 'Quién usa ' + map.producto.nombre, 'Las personas que lo usan y los sistemas con los que habla.')
    if (!personas.length && !sistemas.length) {
      missing(parent, 'El mapa no dice quién usa el producto ni con qué sistemas habla.')
    } else {
      const diagram = add(parent, 'div', null, 'atlas-context-diagram atlas-paper')
      diagram.setAttribute('role', 'group')
      diagram.setAttribute('aria-label', 'Diagrama de contexto de ' + map.producto.nombre)
      const people = add(diagram, 'div', null, 'atlas-stack')
      if (!personas.length) diagramNode(people, 'Desconocido', 'El mapa no dice quién lo usa', 'atlas-peer-node')
      for (const p of personas) diagramNode(people, p.nombre, p.que, 'atlas-clay')
      wire(diagram, 'Usa')
      diagramNode(diagram, map.producto.nombre, say(map.producto.que, 'Sin describir'), 'atlas-core', '#atlas/contenedores')
      const peers = add(diagram, 'ul', null, 'atlas-peers')
      if (!sistemas.length) add(peers, 'li', 'El mapa no nombra otros sistemas.')
      for (const s of sistemas) {
        const item = add(peers, 'li', null, 'atlas-peer')
        wire(item, 'Habla con')
        diagramNode(item, s.nombre, s.que, 'atlas-peer-node')
      }
    }
    link(add(parent, 'div', null, 'atlas-diagram-footer'), 'Ver contenedores →', '#atlas/contenedores', 'atlas-secondary')
  }

  function containers(parent, map) {
    heading(parent, 'Cómo se organiza ' + map.producto.nombre, 'Lo que se ejecuta o se guarda por separado, las partes que lleva dentro y lo que necesita de fuera.')
    if (!map.c4.contenedores.length) {
      missing(parent, 'El mapa no dice qué se ejecuta por separado.')
    } else {
      const diagram = add(parent, 'div', null, 'atlas-container-diagram atlas-paper')
      diagram.setAttribute('role', 'group')
      diagram.setAttribute('aria-label', 'Contenedores y relaciones de ' + map.producto.nombre)
      const boundary = add(diagram, 'div', null, 'atlas-boundary')
      add(boundary, 'h3', map.producto.nombre)
      const names = new Map([...map.c4.contenedores, ...map.c4.sistemas].map(x => [x.id, x]))
      for (const box of map.c4.contenedores) {
        const row = add(boundary, 'div', null, 'atlas-container-row')
        diagramNode(row, box.nombre, [box.tecnologia, box.que].filter(Boolean).join(' · '), 'atlas-core')
        wire(row, 'Lleva dentro')
        const inside = add(row, 'div', null, 'atlas-stack')
        const parts = box.componentes || []
        if (!parts.length) diagramNode(inside, 'Sin describir', 'El mapa no dice qué partes lleva', 'atlas-peer-node')
        for (const id of parts) {
          const index = map.componentes.findIndex(c => c.id === id)
          if (index >= 0) diagramNode(inside, map.componentes[index].nombre, map.componentes[index].proposito, tone(index), go(id))
        }
        if (box.usa?.length) {
          wire(row, 'Usa')
          const needs = add(row, 'div', null, 'atlas-stack')
          for (const id of box.usa) diagramNode(needs, names.get(id)?.nombre || id, names.get(id)?.que || '', 'atlas-olive')
        }
      }
    }
    link(add(parent, 'div', null, 'atlas-diagram-footer'), 'Ver componentes →', '#atlas/componentes', 'atlas-secondary')
  }

  function components(parent, map, chosen) {
    heading(parent, 'Cómo funciona cada área', 'Recorre los componentes desde las reglas que cumplen hasta las funciones y archivos que las explican.')
    if (!map.componentes.length) {
      missing(parent, 'No se encontraron componentes en este proyecto.')
      return
    }
    const layout = add(parent, 'div', null, 'atlas-component-layout')
    const menu = add(layout, 'div', null, 'atlas-component-menu')
    menu.setAttribute('role', 'navigation')
    menu.setAttribute('aria-label', 'Componentes del atlas')
    const selected = map.componentes.find(c => c.id === chosen) || map.componentes[0]
    const home = c => map.c4.contenedores.find(x => (x.componentes || []).includes(c.id))?.nombre || (c.deducido ? c.rutas[0] : 'Componente')
    map.componentes.forEach((c, index) => {
      const anchor = link(menu, null, go(c.id), tone(index))
      add(anchor, 'small', home(c))
      add(anchor, 'strong', c.nombre)
      if (c === selected) anchor.setAttribute('aria-current', 'page')
    })

    const detail = add(layout, 'div', null, 'atlas-component-detail atlas-paper')
    add(detail, 'p', home(selected), 'atlas-eyebrow')
    add(detail, 'h3', selected.nombre)
    add(detail, 'p', say(selected.proposito, 'Nadie ha descrito todavía para qué sirve.'))
    const paint = tone(map.componentes.indexOf(selected))

    if (!selected.deducido) {
      add(detail, 'h3', 'Lógica de negocio')
      const steps = add(detail, 'ol', null, 'atlas-steps')
      const rules = map.reglas.filter(r => r.componente === selected.id)
      for (const r of rules) {
        const card = add(add(steps, 'li'), 'div', null, 'atlas-step ' + paint)
        add(card, 'strong', r.texto)
        add(card, 'span', ruleProof(r))
        sources(card, [...r.codigo, ...r.pruebas])
      }
      if (!rules.length) add(steps, 'li', 'El mapa no nombra ninguna regla de esta parte.')
      add(detail, 'h3', 'Funciones')
      const functions = map.funciones.filter(f => f.componentes.includes(selected.id))
      if (functions.length) functionLinks(detail, functions)
      else add(detail, 'p', 'El mapa no nombra ninguna función de esta parte.')
    }

    const inside = map.c4.componentes.find(c => c.id === selected.id)
    const relations = map.c4.relaciones.filter(r => r.de === selected.id || r.a === selected.id)
    if (relations.length) {
      add(detail, 'h3', 'Con quién habla')
      const list = add(detail, 'ul', null, 'atlas-evidence')
      for (const r of relations) {
        const out = r.de === selected.id, other = out ? r.a : r.de
        const item = add(list, 'li')
        item.append(out ? 'Usa ' : 'Lo usa ')
        link(item, map.componentes.find(c => c.id === other)?.nombre || other, go(other), 'atlas-source')
        item.append(' · ' + count(r.veces, 'enlace') + ' en el código')
      }
    }
    if (inside?.modulos.length) {
      add(detail, 'h3', 'Código')
      add(detail, 'p', count(inside.archivos, 'archivo') + ' · ' + count(inside.lineas, 'línea'))
      const list = add(detail, 'ul', null, 'atlas-evidence')
      for (const m of inside.modulos) {
        const item = add(list, 'li')
        add(item, 'span', m.ruta, 'atlas-source plain')
        if (m.proposito) item.append(' · ' + m.proposito)
        if (m.parte) item.append(' · solo una parte')
      }
      for (const f of inside.codigo.slice(0, 6)) add(add(list, 'li'), 'span', f.nombre + ' · ' + f.ruta + ':' + f.linea, 'atlas-source plain')
    } else {
      add(detail, 'h3', 'Código')
      add(detail, 'p', 'No se pudo relacionar esta parte con archivos leídos: ' + selected.rutas.join(', '))
    }
  }

  window.ruleProof = r => (r.en_duda ? 'En duda: cambió lo que cita' : r.pruebas.length ? 'Con prueba citada' : 'Sin prueba citada')

  window.renderAtlas = function renderAtlas(map, fault, routeHash, key) {
    const root = document.getElementById('atlas')
    const routePart = routeHash.split('/')[1] || 'producto'
    const chosen = routePart.startsWith('c-') ? decodeURIComponent(routePart.slice(2)) : ''
    const level = chosen ? 'componentes' : Object.hasOwn(views, routePart) ? routePart : 'producto'
    const routeChanged = root.dataset.route !== routePart
    if (!routeChanged && root.dataset.key === key) return
    const hadFocus = root.contains(document.activeElement), place = root.scrollTop

    root.replaceChildren()
    root.dataset.route = routePart
    root.dataset.key = key
    const wrap = add(root, 'div', null, 'atlas-wrap')
    if (!map) {
      const box = add(wrap, 'div', null, 'atlas-paper atlas-generic')
      heading(box, 'No se pudo leer el mapa', fault || 'Studio no recibió el mapa de este proyecto.')
      return
    }
    nav(wrap, level)
    if (level !== 'producto') mapNotice(wrap, map)
    if (level === 'contexto') context(wrap, map)
    else if (level === 'contenedores') containers(wrap, map)
    else if (level === 'componentes') components(wrap, map, chosen)
    else overview(wrap, map)
    if (map.falta.length) {
      const gaps = add(wrap, 'details', null, 'atlas-generic-group')
      add(gaps, 'summary', 'Lo que no se sabe · ' + map.falta.length)
      const list = add(gaps, 'ul', null, 'atlas-evidence')
      for (const f of map.falta) add(list, 'li', f)
    }
    root.scrollTop = routeChanged ? 0 : place
    if (hadFocus && routeChanged) root.querySelector('h2')?.focus({ preventScroll: true })
  }
})()
