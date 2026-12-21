const $ = (selector) => document.querySelector(selector);
const pool = [],
  events = [];
let pending = [],
  clock = 0,
  credit = 0,
  running = true,
  serial = 0;
let total, failed, completed, elapsed, cursor;
const hints = [
  "Rotate through online servers in order, regardless of response time.",
  "Use weights to divide traffic proportionally. Try weights of 3, 2 and 1.",
  "Choose the fewest active requests. Ties rotate. Try increasing one response time.",
  "Map each source IP to a stable server while the pool is unchanged. Try a single client.",
  "Choose an online server uniformly at random for each request.",
];
const metrics = [
  "Requests",
  "In flight",
  "Completed",
  "Failed",
  "Mean latency",
];
$(".metrics").innerHTML = metrics
  .map((m) => "<div>" + m + "<strong></strong></div>")
  .join("");
const counters = document.querySelectorAll(".metrics strong");
function log(message) {
  events.unshift((clock / 1000).toFixed(2).padStart(7) + "s   " + message);
  events.length = Math.min(events.length, 6);
  $("#log").textContent = events.join("\n");
}
function reset() {
  pending = [];
  events.length = 0;
  clock = credit = total = failed = completed = elapsed = cursor = 0;
  for (const s of pool) s.active = s.count = s.score = 0;
  $("#hint").textContent = hints[$("#algo").selectedIndex];
  log("Ready • " + $("#algo").value);
  render();
}
// Allocate a free color so removing a node never changes the others.
const palette = [
  "#50e6bf",
  "#ffc65c",
  "#bb9bff",
  "#60c5ff",
  "#ff879f",
  "#d4ed66",
];
function addServer() {
  const el = document.createElement("article");
  const s = {
    color: palette.find(
      (color) => !pool.some((server) => server.color === color),
    ),
    name: "web-" + String(++serial).padStart(2, "0"),
    online: true,
    el,
    active: 0,
    count: 0,
    score: 0,
  };
  el.style.setProperty("--route", s.color);
  el.innerHTML = `<div class="row"><b>${s.name}</b><button>Go offline</button><button aria-label="Remove ${s.name}">Remove</button></div>
  <div class="pair"><label>Weight<input type="number" min="1" max="100" value="1"></label>
  <label>Latency (ms)<input type="number" min="10" max="10000" value="${[120, 350, 700][pool.length] || 250}"></label></div>
  <p></p><progress aria-label="Traffic share" max="1" value="0"></progress>`;
  const [toggle, remove] = el.querySelectorAll("button");
  [s.weight, s.latency] = el.querySelectorAll("input");
  for (const input of [s.weight, s.latency])
    input.onchange = () => {
      input.value = bounded(input);
      pool.forEach((node) => (node.score = 0));
    };
  function drop() {
    failed += s.active;
    pending = pending.filter((job) => job.server !== s);
    s.active = 0;
    pool.forEach((node) => (node.score = 0));
  }
  toggle.onclick = () => {
    drop();
    s.online = !s.online;
    toggle.textContent = s.online ? "Go offline" : "Restore";
    el.classList.toggle("off", !s.online);
    log(s.name + (s.online ? " restored" : " offline"));
    render();
  };
  remove.onclick = () => {
    drop();
    pool.splice(pool.indexOf(s), 1);
    el.remove();
    log(s.name + " removed");
    render();
  };
  $("#pool").append(el);
  pool.push(s);
}
function bounded(input) {
  return Math.min(+input.max, Math.max(+input.min, Math.round(+input.value)));
}
function choose(nodes, ip) {
  switch ($("#algo").selectedIndex) {
    case 1: {
      // Smooth weighted round robin
      let sum = 0,
        best = nodes[0];
      for (const s of nodes) {
        const w = bounded(s.weight);
        sum += w;
        s.score += w;
        if (s.score > best.score) best = s;
      }
      best.score -= sum;
      return best;
    }
    case 2: {
      const low = Math.min(...nodes.map((s) => s.active));
      const tied = nodes.filter((s) => s.active === low);
      return tied[cursor++ % tied.length];
    }
    case 3: {
      let hash = 2166136261;
      for (const c of ip) hash = Math.imul(hash ^ c.charCodeAt(0), 16777619);
      return nodes[(hash >>> 0) % nodes.length];
    }
    case 4:
      return nodes[Math.floor(Math.random() * nodes.length)];
    default:
      return nodes[cursor++ % nodes.length];
  }
}
function request() {
  const ip = "192.0.2." + (1 + (total++ % +$("#clients").value));
  const nodes = pool.filter((s) => s.online);
  if (!nodes.length) {
    failed++;
    log(ip + " → 503 • no online servers");
    return;
  }
  const server = choose(nodes, ip);
  server.count++;
  server.active++;
  const duration = bounded(server.latency);
  pending.push({ server, start: clock, duration });
  log(ip + " → " + server.name + " • " + duration + " ms");
}
function advance(ms) {
  clock += ms;
  pending = pending.filter((job) => {
    if (clock - job.start < job.duration) return true;
    job.server.active--;
    completed++;
    elapsed += job.duration;
    return false;
  });
}
function render() {
  const values = [
    total,
    pending.length,
    completed,
    failed,
    completed ? Math.round(elapsed / completed) + " ms" : "—",
  ];
  counters.forEach((el, i) => (el.textContent = values[i]));
  $("#status").textContent =
    (running ? "LIVE" : "PAUSED") +
    " • " +
    pool.filter((s) => s.online).length +
    "/" +
    pool.length +
    " ONLINE";
  $("#add").disabled = pool.length >= 6;
  const routed = pool.reduce((n, s) => n + s.count, 0);
  const y = (i) => 100 + (i - (pool.length - 1) / 2) * 32;
  let dots = "";
  let picture = '<path d="M145 100H400" stroke="#516583"/>';
  pool.forEach((s, i) => {
    const share = s.count / (routed || 1);
    s.el.querySelector("p").textContent =
      s.active +
      " active · " +
      s.count +
      " routed · " +
      (100 * share).toFixed(1) +
      "%";
    s.el.querySelector("progress").value = share;
    s.el.querySelectorAll("button")[1].disabled = pool.length === 1;
    const color = s.online ? s.color : "#92a2b8";
    picture += `<path d="M400 100L756 ${y(i)}" stroke="${color}" stroke-width="2" opacity=".58" stroke-dasharray="${s.online ? "none" : "5 6"}"/><text x="768" y="${y(i) + 5}" fill="${color}">${s.name}${s.online ? "" : " ×"}</text>`;
  });
  for (const job of pending.slice(-80)) {
    // Skip the label inside the balancer so markers do not obscure its text.
    const travel = ((clock - job.start) / job.duration) * 491;
    const t = (travel < 195 ? travel : travel + 120) / 611;
    dots += `<circle r="6" stroke="#091426" stroke-width="1.5" fill="${job.server.color}" cx="${145 + 611 * t}" cy="${100 + (y(pool.indexOf(job.server)) - 100) * Math.max(0, (611 * t - 255) / 356)}"/>`;
  }
  $("svg").innerHTML =
    picture +
    '<rect x="340" y="77" width="120" height="46" rx="12" fill="#233857"/><g fill="white" text-anchor="middle"><text x="92" y="105">Clients</text><text x="400" y="105">Balancer</text></g>' +
    dots;
}
function pause(state) {
  running = !state;
  $("#run").textContent = running ? "Pause" : "Resume";
  render();
}
$("#run").onclick = () => pause(running);
$("#step").onclick = () => {
  pause(true);
  credit = 0;
  advance(1000 / +$("#rate").value);
  request();
  render();
};
$("#rate").oninput = () => ($("#rateOut").value = $("#rate").value);
$("#clear").onclick = $("#algo").onchange = reset;
$("#add").onclick = () => {
  addServer();
  render();
};
for (let i = 0; i < 3; i++) addServer();
reset();
let last = performance.now(),
  painted = 0;
function frame(now) {
  const delta = Math.min(150, now - last);
  last = now;
  if (running) {
    let remaining = delta;
    const interval = 1000 / +$("#rate").value;
    credit = Math.min(credit, interval);
    while (remaining + credit >= interval) {
      const untilNext = interval - credit;
      advance(untilNext);
      remaining -= untilNext;
      credit = 0;
      request();
    }
    advance(remaining);
    credit += remaining;
    if (now - painted >= 40) {
      render();
      painted = now;
    }
  }
  requestAnimationFrame(frame);
}
requestAnimationFrame(frame);
