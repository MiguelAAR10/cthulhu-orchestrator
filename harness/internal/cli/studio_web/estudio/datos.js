'use strict'
// Lee /api y lo deja con la forma que esperan las vistas. Todo texto del proyecto entra por
// textContent, nunca como HTML. Lo que falta queda en null y cada vista lo dice con palabras.
const $=s=>document.querySelector(s)
const add=(p,k,text,cls)=>{const el=document.createElement(k);if(text!=null)el.textContent=text;if(cls)el.className=cls;p.append(el);return el}
const known=v=>v!=null&&v!==''&&v!=='desconocido'
const say=(v,other='Desconocido')=>known(v)?v:other
const cap=s=>s?s[0].toUpperCase()+s.slice(1):s
const count=(n,one,many=one+'s')=>n+' '+(n===1?one:many)
const short=id=>/^[0-9a-f]{12}$/.test(id)?id.slice(0,6):id.replace(/^ejemplo-/,'')
const percent=a=>a?.porcentaje==null?'sin medir':a.porcentaje+'%'
const spell=n=>{
 if(n==null)return 'Sin medir'
 if(n<1)return '< 1 s'
 const s=Math.round(n),h=Math.floor(s/3600),m=Math.floor(s%3600/60)
 return (h?h+' h ':'')+(h||m?m+' min ':'')+s%60+' s'
}
const moment=(t,o={day:'numeric',month:'short',hour:'2-digit',minute:'2-digit',hour12:false})=>t&&!t.startsWith('0001')?new Date(t).toLocaleString('es',o):'Sin fecha'

// Las columnas del tablero con las palabras del Studio.
const states={propuesta:'Borrador',en_cola:'En cola',en_curso:'En curso',en_revision:'En revisión',parada:'Parado',entregada:'Entregado',integrada:'Integrado',cerrada:'Cerrado',desconocido:'Estado desconocido'}
const isDone=t=>t.column==='integrada'

let project=new URLSearchParams(location.search).get('p')||''
const reading=new Map() // nombre → último texto recibido, para no repintar sin cambios
async function api(name){
 const r=await fetch('/api/'+name+'?p='+encodeURIComponent(project),{cache:'no-cache',signal:AbortSignal.timeout(20000)})
 if(!r.ok)throw Error(r.status===404?'Ese dato ya no existe':'Studio respondió '+r.status)
 const text=await r.text(),fresh=reading.get(project+' '+name)!==text
 reading.set(project+' '+name,text)
 return {...JSON.parse(text),fresh}
}

function shapeTickets(board){
 return (board?.tarjetas||[]).map(t=>({
  id:t.id,title:t.titulo,column:t.columna,state:states[t.columna]||states.desconocido,raw:t,
  group:known(t.funcion)?t.funcion:t.componentes?.length?t.componentes.join(' · '):'Sin función',
  history:t.versiones||[]
 }))
}
// Cada tramo de la línea de tiempo es una ejecución. Un corte no tiene hora de fin: no se inventa.
function shapeRuns(team){
 return (team?.misiones||[]).flatMap(m=>m.linea_de_tiempo.map(l=>({
  ticket:m.id,role:l.rol,attempt:l.intento,started:l.inicio,seconds:l.segundos,live:l.estado==='trabaja',
  result:l.estado,context:l.contexto,renewed:l.renovada,model:l.contexto?.modelo||m.equipo.find(e=>e.rol===l.rol)?.modelo
 })))
}
