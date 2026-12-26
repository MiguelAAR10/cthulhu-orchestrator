'use strict'
const world=$('#world'),box=$('#viewport'),sheet=$('#sheet'),detail=$('#detail')
const symbols=[
'M12 3 3 8l9 5 9-5-9-5ZM3 12l9 5 9-5M3 16l9 5 9-5',
'M4 5h16v11H4zM8 20h8M12 16v4M8 9l2 2-2 2M13 13h3',
'M3 19h18M6 15V9M12 15V4M18 15v-4',
'M5 3h14v18H5zM9 8h6M9 12h6M9 16h3',
'M12 2 3 6v6q1 7 9 10 8-3 9-10V6zM8 12l3 3 5-6',
'M3 4h18v16H3zM9 4v16M15 4v16M6 8v4M12 8v7M18 8v2',
'M12 3v5M4 14V9h16v5M2 14h5v6H2zM17 14h5v6h-5zM10 3h4v3h-4z',
'M3 12h4l3-8 4 16 3-8h4']
const branchIcons=[0,6,3,5,7,1,2],leafIcons=[3,1,5,2,0,7]
const areas={atlas:'producto',map:'producto',board:'producto',time:'producto',answers:'producto',team:'ejecucion'}
const places={map:'Mapa',board:'Kanban',time:'Evolución',answers:'Respuestas',atlas:'Visión y C4',team:'Ejecución'}
let data,runs=[],version,tab='map',active=null,groups=[],zoom=1,x=0,y=0,W,H,drag,timer,busy=false,drawn=''
const svgNode=k=>document.createElementNS('http:'+'//www.w3.org/2000/svg',k)

// Una función puede ser de varios componentes: cuelga del primero y su detalle nombra los demás.
function organize(){
 const map=data.map
 if(!map)return []
 return map.componentes.map((c,i)=>({
  kind:'component',id:c.id,label:c.nombre,raw:c,icon:branchIcons[i%branchIcons.length],
  leaves:map.funciones.filter(f=>f.componentes[0]===c.id).map((f,j)=>({kind:'function',id:f.id,label:f.nombre,raw:f,icon:leafIcons[(i+j)%leafIcons.length]}))
 }))
}
const look=f=>f.estado==='en marcha'?'inflight':['parada','espera tu decisión'].includes(f.estado)?'active':f.estado==='prevista'?'future':''
const functionState=f=>f.avance.porcentaje===100?'Integrado':cap(f.estado)
// Las compartidas cuelgan de otro componente: se cuentan aparte para que cuadre con lo dibujado.
const amounts=g=>{const own=g.leaves.length,rest=g.raw.funciones.length-own;return [own||!rest?count(own,'función','funciones'):'',rest?count(rest,'compartida'):''].filter(Boolean).join(' · ')}
const paint=()=>{world.style.transform='translate('+x+'px,'+y+'px) scale('+zoom+')'}
function fit(){
 const w=box.clientWidth,h=box.clientHeight;if(!w||!h)return
 zoom=Math.min(1.35,(w-22)/W,(h-16)/H)
 if(w<650)zoom=Math.min(1,(w-18)/W,Math.max(.78,(h-10)/H))
 x=(w-W*zoom)/2;y=Math.max(6,(h-H*zoom)/2);paint()
}
function scale(by,cx=box.clientWidth/2,cy=box.clientHeight/2){
 const prev=zoom;zoom=Math.min(2.5,Math.max(.12,zoom*by));x=cx-(cx-x)*zoom/prev;y=cy-(cy-y)*zoom/prev;paint()
}
$('#fit').onclick=fit;$('#plus').onclick=()=>scale(1.2);$('#minus').onclick=()=>scale(1/1.2)
box.addEventListener('wheel',e=>{e.preventDefault();const r=box.getBoundingClientRect();if(e.ctrlKey||e.metaKey)scale(Math.exp(-e.deltaY*.006),e.clientX-r.left,e.clientY-r.top);else{x-=e.deltaX;y-=e.deltaY;paint()}},{passive:false})
box.onpointerdown=e=>{if(e.button===0)drag=[e.clientX-x,e.clientY-y,e.clientX,e.clientY]}
box.onpointermove=e=>{if(!drag||!e.buttons)return;if(Math.hypot(e.clientX-drag[2],e.clientY-drag[3])>6){box.setPointerCapture(e.pointerId);x=e.clientX-drag[0];y=e.clientY-drag[1];paint()}}
window.addEventListener('pointerup',()=>drag=null);box.onpointercancel=()=>drag=null
// Al llegar con el teclado a una caja tapada, el navegador desplaza el marco: se mueve el mapa.
box.onscroll=()=>{if(!box.scrollLeft&&!box.scrollTop)return;x-=box.scrollLeft;y-=box.scrollTop;box.scrollLeft=box.scrollTop=0;paint()}
function graph(){
 const focused=document.activeElement?.dataset?.key
 world.replaceChildren()
 const mobile=box.clientWidth<650,svg=svgNode('svg'),map=data.map
 world.append(svg)
 $('#mapstate').hidden=true
 if(!map){W=H=1;const p=add(world,'p',data.faults.mapa||'No se pudo leer el mapa.');p.className='notice';x=y=20;zoom=1;paint();return}
 if(map.propuesta||!map.adoptado){
  const note=$('#mapstate');note.hidden=false;note.replaceChildren()
  add(note,'button',map.propuesta?'Propuesto · sin adoptar':groups.length?'Sin mapa · componentes de las carpetas':'Sin mapa ni código · qué hacer').onclick=()=>showProduct()
 }
 const pitch=mobile?79:88,gap=mobile?13:16
 for(const g of groups)g.rows=Math.max(1,g.leaves.length)
 // Sin funciones que colgar, muchos componentes en una sola columna no se leen: se reparten en varias.
 const flat=!mobile&&groups.length>8&&groups.every(g=>!g.leaves.length),cols=flat?Math.ceil(Math.sqrt(groups.length/1.5)):1
 const rows=flat?Math.ceil(groups.length/cols):groups.reduce((a,g)=>a+g.rows,0),blocks=flat?rows:groups.length
 W=mobile?410:flat?365+cols*280:groups.length?1055:246;H=mobile?115+rows*pitch+blocks*gap:Math.max(220,rows*pitch+blocks*gap)
 svg.setAttribute('width',W);svg.setAttribute('height',H)
 function wire(parent,left,cy,type,cls){
  const path=svgNode('path'),a=parent.right,b=parent.cy,m=(left+a)/2
  path.setAttribute('d',mobile&&type==='branch'?'M 28 65 V '+(cy-16)+' Q 28 '+cy+' 44 '+cy+' H '+left:'M '+a+' '+b+' C '+m+' '+b+' '+m+' '+cy+' '+left+' '+cy)
  path.setAttribute('class','wire '+cls);svg.append(path);return path
 }
 function node(obj,type,left,cy,width,height,sub,parent,cls=''){
  const n=add(world,'button',null,'node '+type+' '+cls)
  n.dataset.key=type+' '+(obj.id||'')
  Object.assign(n.style,{left:left+'px',top:cy-height/2+'px',width:width+'px',height:height+'px'})
  if(type==='root')n.append($('#octo').content.cloneNode(true))
  else{
   const svgIcon=svgNode('svg'),p=svgNode('path')
   for(const [k,v] of Object.entries({width:25,height:25,viewBox:'0 0 24 24',fill:'none',stroke:'currentColor','stroke-width':1.8,'stroke-linejoin':'round','stroke-linecap':'round'}))svgIcon.setAttribute(k,v)
   p.setAttribute('d',symbols[obj.icon]);svgIcon.append(p);add(n,'span',null,'icon').append(svgIcon)
  }
  const txt=add(n,'span');add(txt,'b',obj.label);if(sub)add(txt,'small',sub)
  n.onclick=()=>type==='root'?location.hash='atlas':type==='branch'?showComponent(obj.id):openFunction(obj.id)
  const chain=[n]
  if(parent)chain.push(wire(parent,left,cy,type,cls),...parent.chain)
  n.onmouseenter=n.onfocus=()=>chain.forEach(e=>e.classList.add('hot'))
  n.onmouseleave=n.onblur=()=>chain.forEach(e=>e.classList.remove('hot'))
  return {right:left+width,cy,chain}
 }
 const root=node({label:map.producto.nombre},'root',mobile?5:12,mobile?53:H/2,mobile?396:222,mobile?98:192,map.propuesta?'Mapa propuesto ↗':'Visión y arquitectura ↗')
 let top=mobile?115:0
 for(const [n,g] of groups.entries()){
  if(flat&&n%rows===0)top=0
  const cy=top+pitch*g.rows/2+8,c=g.raw,a=c.avance
  const amount=c.deducido?'Sin describir':(a.porcentaje==null?'sin medir':a.integradas+'/'+a.total+' · '+a.porcentaje+'%')
  const mid=node(g,'branch',mobile?47:365+(flat?Math.floor(n/rows)*280:0),cy,mobile?127:252,mobile?Math.min(100,g.rows*79):92,(mobile||c.deducido?'':amounts(g)+' · ')+amount,flat&&n>=rows?null:root)
  if(flat&&n>=rows)wire({right:mid.right-532,cy},mid.right-252,cy,'branch','')
  g.leaves.forEach((l,i)=>{
   const f=l.raw,a=f.avance
   const sub=[look(f)==='inflight'?'● En curso':functionState(f),a.porcentaje==null?'sin medir':a.integradas+'/'+a.total+' · '+a.porcentaje+'%',f.en_duda?'en duda':''].filter(Boolean).join(' · ')
   node(l,'leaf',mobile?208:746,top+pitch*(i+.5)+8,mobile?196:298,mobile?72:74,sub,mid,look(f))
  })
  top+=pitch*g.rows+gap
 }
 if(focused)[...world.children].find(n=>n.dataset.key===focused)?.focus({preventScroll:true})
}
function panel(title,sub){
 detail.replaceChildren();$('#crumb').textContent=data.name+(data.revision?' · '+data.revision.slice(0,8):'')
 add(detail,'h2',title);if(sub)add(detail,'p',sub)
 if(!sheet.open)sheet.showModal();sheet.scrollTop=0
}
function row(p,title,subtitle,fn){
 const r=add(p,'button',title,'row');if(subtitle)add(r,'small',subtitle);r.onclick=fn;return r
}
function order(p,text){return add(p,'code',text,'code order')}
function quotes(p,title,list){
 if(!list.length)return
 add(p,'h3',title)
 for(const q of list)add(p,'span',q.ruta+':'+q.linea+(q.estado==='vigente'?'':q.estado==='movida'?' · movida de línea':' · cambió desde que se citó'),'code')
}
function meter(p,a){
 if(a.porcentaje==null){add(p,'p',a.total?'Avance sin medir: no consta cómo acabó alguna de sus '+count(a.total,'misión','misiones')+'.':'Avance sin medir: ninguna misión está unida a esta parte del mapa.');return}
 add(p,'p',a.integradas+' de '+count(a.total,'misión integrada','misiones integradas')+' · '+a.porcentaje+'%')
 const bar=add(p,'progress');bar.max=a.total;bar.value=a.integradas;bar.setAttribute('aria-label','Misiones integradas')
}
function proposal(p){
 if(!data.map.propuesta)return
 const box=add(p,'div',null,'notice')
 add(box,'p','Mapa propuesto, sin adoptar. Para darlo por bueno, ejecuta en tu terminal, dentro del proyecto:')
 order(box,data.map.propuestos[0]?.orden)
}
function showProduct(){
 active=null
 const map=data.map;panel(map.producto.nombre,say(map.producto.que,'Nadie ha descrito todavía qué es este producto.'))
 proposal(detail)
 if(!map.adoptado&&!map.propuesta){
  const box=add(detail,'div',null,'notice')
  add(box,'p','Este proyecto no tiene mapa. Para crearlo, escribe en el chat, dentro del proyecto:');order(box,'/cthulhu Propón el mapa de este producto')
 }
 for(const g of groups)row(detail,g.label,g.raw.deducido?g.raw.rutas.join(', '):count(g.raw.funciones.length,'función','funciones')+' · '+percent(g.raw.avance),()=>showComponent(g.id))
}
function showComponent(id){
 active=null
 const map=data.map,c=map.componentes.find(c=>c.id===id);if(!c)return
 panel(c.nombre,say(c.proposito,'Nadie ha descrito todavía para qué sirve.'))
 proposal(detail)
 if(!c.deducido){
  meter(detail,c.avance)
  row(detail,'Arquitectura del área ↗','Ver componentes y relaciones',()=>{sheet.close();location.hash='atlas/c-'+encodeURIComponent(id)})
  add(detail,'h3','Lógica de negocio')
  const rules=map.reglas.filter(r=>r.componente===id)
  if(!rules.length)add(detail,'p','El mapa no nombra ninguna regla de esta parte.')
  for(const r of rules)row(detail,r.texto,ruleProof(r),()=>showRule(r.id))
  add(detail,'h3','Funciones')
  const list=map.funciones.filter(f=>f.componentes.includes(id))
  if(!list.length)add(detail,'p','El mapa no nombra ninguna función de esta parte.')
  for(const f of list)row(detail,f.nombre,functionState(f)+' · '+percent(f.avance),()=>openFunction(f.id))
 }else row(detail,'Arquitectura del área ↗','Ver componentes y relaciones',()=>{sheet.close();location.hash='atlas/c-'+encodeURIComponent(id)})
 add(detail,'h3','Dónde está')
 for(const r of c.rutas)add(detail,'span',r,'code')
}
function showRule(id){
 active=null
 const map=data.map,r=map.reglas.find(r=>r.id===id);if(!r)return
 panel(r.texto,'Regla de negocio · '+ruleProof(r));proposal(detail)
 const c=map.componentes.find(c=>c.id===r.componente)
 if(c)row(detail,'↖ '+c.nombre,'La parte que la vigila',()=>showComponent(c.id))
 const users=map.funciones.filter(f=>f.reglas.includes(id))
 if(users.length)add(detail,'h3','Funciones que la cumplen')
 for(const f of users)row(detail,f.nombre,functionState(f)+' · '+percent(f.avance),()=>openFunction(f.id))
 quotes(detail,'Código que la hace cumplir',r.codigo);quotes(detail,'Pruebas',r.pruebas)
}
function openFunction(id){
 const map=data.map,f=map?.funciones.find(f=>f.id===id);if(!f)return
 active=null
 const url='#map/'+encodeURIComponent(id)
 if(location.hash!==url)history.pushState({from:baseRoute()},'',url)
 panel(f.nombre,f.proposito)
 add(detail,'strong',functionState(f)+(f.en_duda?' · en duda':''))
 proposal(detail)
 if(f.en_duda)add(detail,'p','Cambió algo de lo que cita: hay que volver a comprobar que el mapa dice la verdad.')
 meter(detail,f.avance)
 const parts=map.componentes.filter(c=>f.componentes.includes(c.id))
 add(detail,'h3',parts.length>1?'Componentes':'Componente')
 for(const c of parts)row(detail,c.nombre,c.proposito,()=>showComponent(c.id))
 add(detail,'h3','Lógica de negocio')
 const rules=map.reglas.filter(r=>f.reglas.includes(r.id))
 if(!rules.length)add(detail,'p','El mapa no une ninguna regla a esta función.')
 for(const r of rules)row(detail,r.texto,ruleProof(r),()=>showRule(r.id))
 const needs=map.funciones.filter(o=>f.depende_de.includes(o.id)),feeds=map.funciones.filter(o=>o.depende_de.includes(id))
 if(needs.length||feeds.length)add(detail,'h3','Dependencias')
 for(const o of needs)row(detail,'Necesita · '+o.nombre,functionState(o),()=>openFunction(o.id))
 for(const o of feeds)row(detail,'La necesita · '+o.nombre,functionState(o),()=>openFunction(o.id))
 add(detail,'h3','Tickets')
 if(!f.misiones.length)add(detail,'p','Ninguno unido a esta función en el mapa.')
 for(const m of f.misiones)row(detail,m.titulo,'#'+short(m.id)+' · '+m.estado,()=>openTicket(m.id))
 if(f.misiones_cercanas.length){
  add(detail,'h3','Tocan los mismos archivos')
  add(detail,'p','No cuentan en el avance: el mapa no los une a esta función.')
  for(const m of f.misiones_cercanas)row(detail,m.titulo,'#'+short(m.id)+' · '+m.estado,()=>openTicket(m.id))
 }
 if(f.agentes.length){add(detail,'h3','Agentes');const ul=add(detail,'ul',null,'plain');for(const a of f.agentes)add(ul,'li',a)}
 quotes(detail,'Código',f.codigo);quotes(detail,'Pruebas',f.pruebas)
 if(!f.codigo.length)add(detail,'p','Aún no hay código citado: está solo prevista.')
}
const byKey=key=>data.tickets.find(t=>encodeURIComponent(t.id)===key)
let atlasRoute='atlas',lastTeam='team',lastProduct='map'
function navigate(route){if(location.hash!=='#'+route)history.pushState(null,'','#'+route)}
function baseRoute(){return tab==='team'?lastTeam:tab==='atlas'?atlasRoute:tab}
sheet.onclose=()=>{
 if(sheet.open)return
 const here=location.hash.split('/')[0]
 const closing=active?here==='#'+encodeURIComponent(active):location.hash.startsWith('#map/')
 active=null
 if(!closing)return
 if(history.state?.from)history.back()
 else history.replaceState(null,'','#'+baseRoute())
}
$('#close').onclick=()=>sheet.close()
sheet.onclick=e=>{if(e.target===sheet&&e.clientX<sheet.getBoundingClientRect().left)sheet.close()}
// La ficha y las otras vistas llegan en las entregas siguientes. Mientras, llevan a la pantalla anterior.
const older=(path,p,label)=>{const a=add(p,'a',label);a.href=path+'?p='+encodeURIComponent(project);return a}
function openTicket(id){
 const t=data.tickets.find(t=>t.id===id);active=null
 panel(t?.title||'Ticket #'+short(id),t?.raw.para_que);add(detail,'strong','#'+short(id)+(t?' · '+t.state:''))
 add(detail,'p','La ficha completa llega en la entrega siguiente.');older('/mision/'+encodeURIComponent(id),detail,'Abrir en la pantalla anterior ↗')
}
function later(root,path){
 root.replaceChildren();const wrap=add(root,'div',null,'answers-wrap'),card=add(wrap,'article',null,'answer-card')
 add(card,'h4',places[tab]);add(card,'p','Esta vista llega en una entrega siguiente. Sus datos se ven, de momento, en la pantalla anterior.')
 older(path,add(card,'div',null,'answer-actions'),'Abrir la pantalla anterior ↗')
}
function render(){
 if(!data)return
 const area=areas[tab]
 for(const b of document.querySelectorAll('[data-tab]')){b.setAttribute('aria-pressed',b.dataset.tab===tab);$('#'+b.dataset.tab).hidden=b.dataset.tab!==tab}
 for(const b of document.querySelectorAll('[data-area]'))b.setAttribute('aria-pressed',b.dataset.area===area)
 $('.subnav').hidden=tab==='team'
 $('#team').hidden=tab!=='team'
 document.body.classList.toggle('teamMode',tab==='team')
 if(tab==='atlas'){
  if(location.hash.startsWith('#atlas'))atlasRoute=location.hash.slice(1)
  renderAtlas(data.map,data.faults.mapa,atlasRoute,reading.get(project+' mapa'))
 }
 if(['board','time','answers','team'].includes(tab))later($('#'+tab),{board:'/sala',time:'/historia',answers:'/hoy',team:'/agentes'}[tab])
 if(tab==='map'){
  const key=project+reading.get(project+' mapa')+(box.clientWidth<650)
  if(drawn!==key){const same=drawn.startsWith(project+'{'),place=[zoom,x,y];graph();if(same&&drawn.endsWith(String(box.clientWidth<650))){[zoom,x,y]=place;paint()}else fit();drawn=key}
 }
}
for(const b of document.querySelectorAll('[data-area]'))b.onclick=()=>{
 const area=b.dataset.area;if(areas[tab]===area)return
 if(area==='ejecucion')showTab('team',lastTeam);else showTab(lastProduct,lastProduct==='atlas'?atlasRoute:lastProduct)
}
function showTab(next,route=next){
 if(sheet.open)sheet.close()
 tab=next;if(next!=='team')lastProduct=next
 if(location.hash||route!=='map')navigate(route)
 render()
}
for(const b of document.querySelectorAll('[data-tab]'))b.onclick=()=>showTab(b.dataset.tab)
window.onresize=()=>{if(data&&tab==='map'){drawn='';render()}}
function load(){
 document.title=data.name+' · Studio'
 groups=organize()
 const stats=$('#stats');stats.replaceChildren()
 const stat=(label,value)=>{const d=add(stats,'div');add(d,'small',label);add(d,'b',value);return d}
 const mine=data.tickets.filter(t=>t.column!=='cerrada'),n=mine.length,d=mine.filter(isDone).length
 const sure=!mine.some(t=>t.column==='desconocido'),ratio=n&&sure?Math.round(100*d/n):null
 const first=stat('Tickets integrados',!data.board?'Sin leer':n?d+' de '+n+(ratio==null?'':' · '+ratio+'%'):'Sin tickets')
 if(ratio!=null){const p=add(first,'progress');p.max=n;p.value=d;p.setAttribute('aria-label','Tickets integrados')}
 stat('Pendientes',!data.board?'Sin leer':n?n-d+(ratio==null?'':' · '+(100-ratio)+'%'):'Ninguno')
 const part=data.team?.antiguas_sin_mostrar?' · recientes':''
 stat('Ejecuciones'+(part||' totales'),runs.length||'Sin datos')
 const timed=runs.filter(r=>r.seconds!=null)
 stat('Tiempo acumulado'+(timed.length<runs.length?' · parcial':''),timed.length?spell(timed.reduce((a,r)=>a+r.seconds,0)):'Sin medir')
 const spent=(data.team?.misiones||[]).filter(m=>m.linea_de_tiempo.length),priced=spent.filter(m=>m.tokens!=null)
 stat('Tokens'+(priced.length&&priced.length<spent.length?' · parcial':''),priced.length?priced.reduce((a,m)=>a+m.tokens,0).toLocaleString('es'):'Sin medir')
 stat('Revisión',data.revision?data.revision.slice(0,8):'Sin leer')
 render()
}
function chooser(list){
 const sel=$('#projects'),name=$('#name')
 sel.hidden=list.length<2;name.hidden=!sel.hidden
 const key=JSON.stringify(list.map(p=>[p.id,p.nombre,p.ejemplo]))+project
 if(sel.dataset.key!==key){
  sel.dataset.key=key;sel.replaceChildren()
  for(const p of list){const o=add(sel,'option',p.nombre+(p.ejemplo?' · ejemplo':''));o.value=p.id}
  sel.value=project
 }
 const p=list.find(p=>p.id===project);name.textContent=p?.nombre||'Cthulhu'
 return p
}
$('#projects').onchange=e=>{location.href='?p='+encodeURIComponent(e.target.value)+'#'+(tab==='atlas'?'atlas':tab)}
async function sync(){
 clearTimeout(timer);if(document.hidden||busy)return;busy=true
 let word='Al día'
 try{
  if(!data){ // sin proyecto, o con uno que ya no existe, se abre el primero
   const wanted=project;project=''
   const list=(await api('proyectos')).datos||[]
   if(!list.length)throw Error('No hay ningún proyecto')
   project=(list.find(p=>p.id===wanted)||list[0]).id
   if(project!==wanted)history.replaceState(history.state,'','?p='+encodeURIComponent(project)+location.hash)
  }
  const v=(await api('estado')).datos.revision
  if(v!==version){
   const chosen=chooser((await api('proyectos')).datos||[])
   const first=!data,[map,board,team]=await Promise.all([api('mapa'),api('tablero'),api('equipo')])
   data={name:chosen.nombre,example:chosen.ejemplo,map:map.datos,board:board.datos,team:team.datos?.[0]?.ejecucion,
    faults:{mapa:map.fallo,tablero:board.fallo,equipo:team.fallo||team.datos?.[0]?.error},revision:map.datos?.c4.revision,tickets:shapeTickets(board.datos)}
   runs=shapeRuns(data.team)
   load()
   if(first)route()
   version=v
  }
  document.body.classList.remove('offline');$('#sync').className=''
  if(data.example)word='Datos de ejemplo'
 }catch(e){document.body.classList.add('offline');word='Sin sincronizar';$('#sync').className='bad';console.error(e)}
 finally{if($('#sync').textContent!==word)$('#sync').textContent=word;busy=false;if(!document.hidden)timer=setTimeout(sync,5000)}
}
document.addEventListener('visibilitychange',sync)
function route(){
 const [h,part,rev]=location.hash.slice(1).split('/')
 if(h==='map'&&part){tab='map';render();openFunction(decodeURIComponent(part))}
 else if(h==='atlas')showTab('atlas',location.hash.slice(1))
 else if(areas[h]||!h)showTab(h||'map')
 else if(byKey(h))openTicket(byKey(h).id,part,rev)
 else showTab('map')
}
window.onhashchange=()=>{if(data)route()}
sync()
