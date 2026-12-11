// SPDX-License-Identifier: GPL-3.0-or-later
const el = id => document.getElementById(id);
const controls = document.querySelector(".pad");
const keys = {ArrowUp:"north", ArrowDown:"south", ArrowLeft:"west", ArrowRight:"east", " ":"wait"};
let tileset;
let busy = true;
let pending = null;

async function request(path, options) {
  const response = await fetch(path, options);
  if (!response.ok) throw new Error((await response.text()).trim() || "Could not read your view.");
  return response;
}

function sprite(symbol) {
  const tile = tileset.symbols[symbol];
  const icon = document.createElement("span");
  if (tile) {
    icon.className = "sprite";
    icon.style.setProperty("--image", 'url("/' + tileset.directory + tile.image + '")');
    icon.style.setProperty("--tint", tile.color);
  } else {
    icon.textContent = symbol;
  }
  return icon;
}

function square(symbols) {
  const cell = document.createElement("div");
  cell.className = "cell";
  cell.setAttribute("role", "cell");
  cell.classList.toggle("fog", symbols === "?");
  cell.classList.toggle("player", symbols.includes("@"));
  const counts = new Map();
  for (const symbol of symbols) counts.set(symbol, (counts.get(symbol) || 0) + 1);
  cell.style.gridTemplateColumns = "repeat(" + Math.ceil(Math.sqrt(counts.size)) + ", minmax(0,1fr))";
  const labels = [];
  for (const [symbol, count] of counts) {
    const chip = document.createElement("span");
    chip.className = "chip";
    chip.setAttribute("aria-hidden", "true");
    chip.append(sprite(symbol));
    if (count > 1) {
      const number = document.createElement("span");
      number.className = "count";
      number.textContent = "×" + count;
      chip.append(number);
    }
    labels.push((tileset.symbols[symbol]?.label || symbol) + (count > 1 ? " ×" + count : ""));
    cell.append(chip);
  }
  cell.title = labels.join(", ");
  cell.setAttribute("aria-label", cell.title);
  return cell;
}

function draw(view) {
  const rows = view.grid.trim().split("\n").map(line => {
    const row = document.createElement("div");
    row.className = "row";
    row.setAttribute("role", "row");
    for (const symbols of line.trim().split(/\s+/)) row.append(square(symbols));
    return row;
  });
  el("map").replaceChildren(...rows);
  const field = el("field");
  const player = field.querySelector(".player");
  if (player) {
    const outer = field.getBoundingClientRect(), inner = player.getBoundingClientRect();
    if (inner.top < outer.top || inner.bottom > outer.bottom) field.scrollTop += inner.top - outer.top - (field.clientHeight - inner.height) / 2;
    if (inner.left < outer.left || inner.right > outer.right) field.scrollLeft += inner.left - outer.left - (field.clientWidth - inner.width) / 2;
  }
  const paragraphs = [];
  const lines = view.text.split("\n").filter(Boolean);
  for (let i = 0; i < lines.length;) {
    const line = lines[i];
    let end = i + 1;
    while (end < lines.length && lines[end] === line) end++;
    const p = document.createElement("p");
    p.textContent = line + (end - i > 1 ? " (×" + (end - i) + ")" : "");
    paragraphs.push(p);
    i = end;
  }
  el("observation").replaceChildren(...paragraphs);
  el("observation").scrollTop = 0;
}

async function submit(turn) {
  if (busy) return;
  busy = true;
  pending = turn;
  el("retry").hidden = true;
  try {
    const response = await fetch("/turn", {method:"POST", headers:{"Content-Type":"application/json"}, body:JSON.stringify(turn)});
    if (!response.ok) {
      if (response.status < 500) pending = null;
      throw new Error((await response.text()).trim());
    }
    draw(await response.json());
    pending = null;
    el("status").textContent = "";
  } catch (err) {
    el("status").textContent = err.message;
    el("retry").hidden = !pending;
  } finally {
    busy = false;
  }
}

function act(key) {
  if (!busy && !pending) submit({id:crypto.randomUUID(), key});
}

controls.addEventListener("click", event => {
  const key = event.target.closest("button")?.dataset.key;
  if (key) act(key);
});
el("retry").onclick = () => { if (pending) submit(pending); };
document.addEventListener("keydown", event => {
  if (el("credits").open || event.altKey || event.ctrlKey || event.metaKey) return;
  if (event.key === " " && event.target.closest("button:not([data-key]),summary")) return;
  if (Object.hasOwn(keys,event.key)) {
    event.preventDefault();
    if (!event.repeat) act(keys[event.key]);
  }
});
el("show-credits").onclick = () => el("credits").showModal();

try {
  const [config, credits, first] = await Promise.all([
    request("/assets/tileset.json").then(r => r.json()),
    request("/assets/credits.txt").then(r => r.text()),
    request("/view").then(r => r.json())
  ]);
  tileset = config;
  el("credit-text").textContent = credits.trim();
  for (const [symbol, tile] of Object.entries(tileset.symbols)) {
    const item = document.createElement("span");
    item.className = "legend-item" + (symbol === "?" ? " fog" : "");
    item.append(sprite(symbol), tile.label);
    el("legend").append(item);
  }
  draw(first);
  busy = false;
} catch (err) {
  el("status").textContent = "Could not load the town. Reload to try again. " + err.message;
}
