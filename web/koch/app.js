'use strict';
const el = id => document.getElementById(id);
const canvas = document.querySelector('canvas');
const ctx = canvas.getContext('2d');
const scale = el('scale'), level = el('level'), exact = el('number');
let table, timer, svg, filename;

// Python stores one horizontal edge per divisor, in signed 16-bit units.
// Rotate that same edge onto each clockwise side of an equilateral triangle.
function outline(divisor, depth) {
  const corners = [[500,50],[500+225*Math.sqrt(3),725],[500-225*Math.sqrt(3),725]];
  const base = (divisor - 201) * 4096 * 4;
  const points = [];
  corners.forEach(([x,y], side) => {
    const [u,v] = corners[(side+1)%3];
    for (let i=0; i<4096; i+=4**(6-depth)) {
      const offset = base + i*4;
      const a = table.getInt16(offset,true)/32000;
      const b = table.getInt16(offset+2,true)/32000;
      points.push((x+a*(u-x)-b*(v-y)).toFixed(3)+','+(y+a*(v-y)+b*(u-x)).toFixed(3));
    }
  });
  return 'M'+points.join(' L')+' Z';
}

function draw() {
  const d = Number(scale.value), n = Number(level.value);
  const ink = el('ink').value, bg = el('paper').value, width = el('width').value;
  el('count').value = n;
  el('weight').value = Number(width).toFixed(1);
  if (!table) return;
  const path = outline(d,n);
  el('stage').style.backgroundColor = bg;
  ctx.setTransform(2.048,0,0,2.048,0,0);
  ctx.fillStyle = bg;
  ctx.fillRect(0,0,1000,1000);
  ctx.lineWidth = Number(width);
  ctx.lineJoin = 'round';
  ctx.strokeStyle = ink;
  ctx.stroke(new Path2D(path));
  el('ratio').textContent = (d/100).toFixed(2);
  el('segments').textContent = (3*4**n).toLocaleString('en-US');
  el('length').textContent = ((2-200/d)**n).toFixed(3)+'×';
  filename = 'koch-'+(d/100).toFixed(2)+'-n'+n;
  svg = '<svg xmlns="http://www.w3.org/2000/svg" width="2048" height="2048" viewBox="0 0 1000 1000">'+
    '<rect width="1000" height="1000" fill="'+bg+'"/><path d="'+path+'" fill="none" stroke="'+ink+
    '" stroke-width="'+width+'" stroke-linejoin="round"/></svg>';
}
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
el('svg').onclick = () => save(new Blob([svg],{type:'image/svg+xml'}),filename+'.svg');
el('png').onclick = () => {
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
el('js').onclick = () => show('app.js');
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
