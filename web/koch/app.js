'use strict';
const el = id => document.getElementById(id);
const canvas = document.querySelector('canvas');
const ctx = canvas.getContext('2d');
const scale = el('scale'), level = el('level'), exact = el('number');
let table, timer, filename;

const shape = el('shape');
let geometry, painting;
const sides = {triangle:3, square:4, pentagon:5, hexagon:6, octagon:8, star:10, curve:1};

// Use clockwise vertices in screen coordinates so peaks point outward.
// Keep each seed's framing fixed throughout the construction animation.
function vertices(name) {
  if (name === 'curve') return [[50,630],[950,630]];
  const count = sides[name];
  const offset = count % 2 === 0 && name !== 'star' ? Math.PI/count : 0;
  const radius = name === 'star' ? 447 : 450 / Math.max(1,
    Math.cos(Math.PI/count) + Math.sin(Math.PI/count)/Math.sqrt(3));
  return Array.from({length:count}, (_,i) => {
    const angle = offset + 2*Math.PI*i/count;
    const r = name === 'star' && i%2 ? radius*.56 : radius;
    return [500+r*Math.sin(angle),500-r*Math.cos(angle)];
  });
}

// Rotate the Python-generated edge onto each side. Cache the vector path
// while panning so a 40,960-segment star never needs rebuilding per frame.
function outline(name,d,n) {
  const corners = vertices(name);
  const points = [];
  for (let side=0; side<sides[name]; side++) {
    const [x,y] = corners[side], [u,v] = corners[(side+1)%corners.length];
    for (let i=0; i<4096; i+=4**(6-n)) {
      const offset = ((d-201)*4096+i)*4;
      const a = table.getInt16(offset,true)/32000;
      const b = table.getInt16(offset+2,true)/32000;
      points.push((x+a*(u-x)-b*(v-y)).toFixed(4)+','+(y+a*(v-y)+b*(u-x)).toFixed(4));
    }
  }
  const path = 'M'+points.join(' L')+(name==='curve' ? ' L950,630' : ' Z');
  return {key:[name,d,n].join('-'),path,vector:new Path2D(path)};
}

let z=1, left=0, topY=0;
const clamp = (x,min,max) => Math.min(max,Math.max(min,x));
function view(zoom,x,y) {
  z=clamp(zoom,1,32);
  const limit=1000-1000/z;
  left=clamp(x,0,limit);
  topY=clamp(y,0,limit);
  el('zoom').value=Math.round(z*100)+'%';
  el('minus').disabled=z===1;
  el('plus').disabled=z===32;
  canvas.classList.toggle('magnified',z>1);
  if (!painting) painting=requestAnimationFrame(draw);
}
function fit() { view(1,0,0); }
function magnify(factor,anchor=[.5,.5],to=anchor) {
  const next=clamp(z*factor,1,32);
  // Preserve the point under the pointer, including a moving pinch midpoint.
  view(next,left+1000*(anchor[0]/z-to[0]/next),topY+1000*(anchor[1]/z-to[1]/next));
}
function draw() {
  cancelAnimationFrame(painting);
  painting=0;
  const d=Number(scale.value), n=Number(level.value), name=shape.value;
  el('count').value=n;
  el('weight').value=Number(el('width').value).toFixed(1);
  if (!table) return;
  if (geometry?.key !== [name,d,n].join('-')) geometry=outline(name,d,n);
  const bg=el('paper').value;
  ctx.setTransform(1,0,0,1,0,0);
  ctx.fillStyle=bg;
  ctx.fillRect(0,0,canvas.width,canvas.height);
  const k=canvas.width*z/1000;
  ctx.setTransform(k,0,0,k,-left*k,-topY*k);
  ctx.lineWidth=Number(el('width').value)/z;
  ctx.lineJoin='round';
  ctx.strokeStyle=el('ink').value;
  ctx.stroke(geometry.vector);
  el('ratio').textContent=(d/100).toFixed(2);
  el('segments').textContent=(sides[name]*4**n).toLocaleString('en-US');
  el('metric').textContent=name==='curve'?'LENGTH':'PERIMETER';
  el('length').textContent=((2-200/d)**n).toFixed(3)+'×';
  filename='koch-'+name+'-'+(d/100).toFixed(2)+'-n'+n+'-'+Math.round(z*100)+'pct';
}
function exportSVG() {
  draw();
  const size=1000/z;
  const box=[left,topY,size,size].join(' ');
  return '<svg xmlns="http://www.w3.org/2000/svg" width="2048" height="2048" overflow="hidden" viewBox="'+box+'">'+
    '<rect x="'+left+'" y="'+topY+'" width="'+size+'" height="'+size+'" fill="'+el('paper').value+'"/>'+
    '<path d="'+geometry.path+'" fill="none" stroke="'+el('ink').value+'" stroke-width="'+
    (Number(el('width').value)/z)+'" stroke-linejoin="round"/></svg>';
}

shape.onchange=()=>{ stop(); fit(); draw(); };
el('plus').onclick=()=>magnify(2);
el('minus').onclick=()=>magnify(.5);
el('fit').onclick=fit;
function point(event) {
  const r=canvas.getBoundingClientRect();
  return [(event.clientX-r.left)/r.width,(event.clientY-r.top)/r.height];
}
canvas.addEventListener('wheel',event=>{
  if (event.ctrlKey || event.metaKey) return;
  const dy=event.deltaY*(event.deltaMode===1?16:event.deltaMode===2?500:1);
  if ((z===1 && dy>0)||(z===32 && dy<0)) return;
  event.preventDefault();
  magnify(Math.exp(-dy*.002),point(event));
},{passive:false});
canvas.ondblclick=event=>magnify(2,point(event));
const fingers=new Map();
function gesture() {
  const [a,b=a]=fingers.values();
  return {center:[(a[0]+b[0])/2,(a[1]+b[1])/2],span:Math.max(.001,Math.hypot(a[0]-b[0],a[1]-b[1]))};
}
canvas.onpointerdown=event=>{
  if (event.button!==0 || fingers.size>=2) return;
  canvas.setPointerCapture(event.pointerId);
  fingers.set(event.pointerId,point(event));
  canvas.classList.add('dragging');
};
canvas.onpointermove=event=>{
  if (!fingers.has(event.pointerId)) return;
  const old=gesture();
  fingers.set(event.pointerId,point(event));
  const now=gesture();
  magnify(now.span/old.span,old.center,now.center);
};
canvas.onpointerup=canvas.onpointercancel=canvas.onlostpointercapture=event=>{
  fingers.delete(event.pointerId);
  if (!fingers.size) canvas.classList.remove('dragging');
};
canvas.onkeydown=event=>{
  if (event.ctrlKey || event.metaKey || event.altKey) return;
  const step=100/z;
  switch (event.key) {
    case '+': case '=': magnify(2); break;
    case '-': magnify(.5); break;
    case '0': fit(); break;
    case 'ArrowLeft': view(z,left-step,topY); break;
    case 'ArrowRight': view(z,left+step,topY); break;
    case 'ArrowDown': view(z,left,topY+step); break;
    case 'ArrowUp': view(z,left,topY-step); break;
    default: return;
  }
  event.preventDefault();
};
fit();
function stop() {
  clearInterval(timer);
  timer = null;
  el('play').textContent = '▷ Play construction';
}
scale.oninput = () => { exact.value = (scale.value/100).toFixed(2); draw(); };
exact.oninput = () => {
  if (exact.value && exact.validity.valid) {
    scale.value = Math.round(exact.valueAsNumber*100);
    draw();
  }
};
exact.onchange = exact.onblur = scale.oninput;
level.oninput = () => { stop(); draw(); };
for (const id of ['ink','paper','width']) el(id).oninput = draw;
el('reset').onclick = () => {
  stop();
  shape.value="triangle";
  fit();
  for (const input of document.querySelectorAll('input')) input.value = input.defaultValue;
  draw();
};
el('play').onclick = () => {
  if (timer) return stop();
  const end = Number(level.value) || 6;
  level.value = 0;
  draw();
  el('play').textContent = 'Stop construction';
  timer = setInterval(() => {
    level.stepUp();
    draw();
    if (Number(level.value) >= end) stop();
  },800);
};
function save(blob,name) {
  if (!blob) return;
  const link = document.createElement('a');
  link.href = URL.createObjectURL(blob);
  link.download = name;
  link.click();
  setTimeout(()=>URL.revokeObjectURL(link.href),30000);
}
el('svg').onclick = () => save(new Blob([exportSVG()],{type:'image/svg+xml'}),filename+'.svg');
el('png').onclick = () => {
  draw();
  const name = filename+'.png';
  canvas.toBlob(blob=>save(blob,name));
};
const dialog = document.querySelector('dialog'), code = document.querySelector('pre');
let selected;
async function show(file) {
  selected = file;
  code.textContent = 'Loading…';
  try {
    const response = await fetch('/koch/'+file);
    if (!response.ok) throw Error();
    const text = await response.text();
    if (selected === file) { code.textContent = text; code.scrollTop = 0; }
  } catch { if (selected === file) code.textContent = 'Unable to load source.'; }
}
el('source').onclick = () => { dialog.showModal(); show('python.txt'); };
el('py').onclick = () => show('python.txt');
el('js').onclick = () => show('app.js?v=2');
el('close').onclick = () => dialog.close();
fetch('/koch/edges.bin').then(response => {
  if (!response.ok) throw Error();
  return response.arrayBuffer();
}).then(buffer => {
  if (buffer.byteLength !== 100*4096*4) throw Error();
  table = new DataView(buffer);
  draw();
  el('status').hidden = true;
  for (const id of ['svg','png','play']) el(id).disabled = false;
}).catch(()=>{ el('status').textContent = 'Could not load curves. Reload the page to retry.'; });
