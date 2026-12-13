// SPDX-License-Identifier: GPL-3.0-or-later
const el = id => document.getElementById(id);
const controls = document.querySelector(".pad");
const keys = {ArrowUp:"north", ArrowDown:"south", ArrowLeft:"west", ArrowRight:"east", " ":"wait"};
let tileset;
let busy = true;
let pending = null;
let turns = 0; // The game's turn count when last drawn, to notice turns played elsewhere.

async function request(path, options) {
  const response = await fetch(path, options);
  if (!response.ok) throw new Error((await response.text()).trim() || "Could not read your view.");
  return response;
}

function sprite(key) {
  const tile = tileset.tiles[key];
  const icon = document.createElement("span");
  if (tile) {
    icon.className = "sprite";
    icon.style.setProperty("--image", 'url("/' + tileset.directory + tile.image + '")');
    icon.style.setProperty("--tint", tile.color);
  } else {
    icon.textContent = key;
  }
  return icon;
}

function tileKey(thing) {
  if (thing.kind === "door" && thing.name === "graveyard gate") return "gate." + thing.state;
  if (thing.kind === "item" && thing.name.startsWith("grave of ")) return "grave";
  for (const key of [thing.kind + "." + thing.detail, thing.kind + "." + thing.state, thing.kind]) {
    if (Object.hasOwn(tileset.tiles, key)) return key;
  }
  return "item";
}

function square(observed, graveyard) {
  const cell = document.createElement("div");
  cell.className = "cell";
  cell.setAttribute("role", "cell");
  const things = observed.in_sight ? observed.things || [] : [];
  const counts = new Map();
  const names = new Set();
  for (const thing of things) {
    const key = tileKey(thing);
    counts.set(key, (counts.get(key) || 0) + 1);
    names.add(thing.detail === "you" ? "You" : thing.name);
  }
  if (!observed.in_sight) counts.set("unseen", 1);
  else if (!things.length || observed.ground === "wall") counts.set(graveyard && observed.ground === "floor" ? "graveyard.floor" : observed.ground, 1);
  cell.classList.toggle("fog", !observed.in_sight);
  cell.classList.toggle("ground", counts.has("floor") || counts.has("graveyard.floor"));
  cell.classList.toggle("player", things.some(thing => thing.detail === "you"));
  cell.style.gridTemplateColumns = "repeat(" + Math.ceil(Math.sqrt(counts.size)) + ", minmax(0,1fr))";
  const labels = [];
  for (const [key, count] of counts) {
    const chip = document.createElement("span");
    chip.className = "chip";
    chip.setAttribute("aria-hidden", "true");
    chip.append(sprite(key));
    const badge = count > 12 ? "12+" : "×" + count;
    if (count > 1) {
      const number = document.createElement("span");
      number.className = "count";
      number.textContent = badge;
      chip.append(number);
    }
    labels.push((tileset.tiles[key]?.label || key) + (count > 1 ? " " + badge : ""));
    cell.append(chip);
  }
  cell.title = [...new Set([...labels, ...names])].join(", ");
  cell.setAttribute("aria-label", cell.title);
  return cell;
}

// Preserve the first sighting's place in the account, even when other lines
// separate two eggs of the same kind. Only combine eggs in the same holder.
function groupEggs(lines) {
  const countsByHolder = new Map();
  const result = [];
  for (const line of lines) {
    const match = /^You see (?:the|an?) ((?:[^.]+? )?egg) in ((?:the|your) [^.]+)\.$/.exec(line);
    if (!match) {
      result.push(line);
      continue;
    }
    const [, name, holder] = match;
    if (!countsByHolder.has(holder)) {
      countsByHolder.set(holder, {index: result.length, counts: new Map()});
      result.push(line);
    }
    const {counts} = countsByHolder.get(holder);
    counts.set(name, (counts.get(name) || 0) + 1);
  }
  for (const [holder, {index, counts}] of countsByHolder) {
    const items = [];
    for (const [name, count] of counts) {
      if (count === 1) {
        items.push((/^[aeiou]/i.test(name) ? "an " : "a ") + name);
      } else {
        items.push((countWords[count] ?? count) + " " + name + "s");
      }
    }
    result[index] = "In " + holder + ": " + listFormat.format(items) + ".";
  }
  return result;
}

const countWords = ["zero", "one", "two", "three", "four", "five", "six", "seven", "eight", "nine", "ten", "eleven", "twelve"];
const listFormat = new Intl.ListFormat("en-US", {type: "conjunction"});

function draw(view) {
  const graveyard = view.text.split("\n", 1)[0] === "You are in the graveyard.";
  const rows = view.squares.map(squares => {
    const row = document.createElement("div");
    row.className = "row";
    row.setAttribute("role", "row");
    for (const observed of squares) row.append(square(observed, graveyard));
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
  const lines = groupEggs(view.text.split("\n").filter(Boolean));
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

function showConversation(option) {
  const menu = el("conversation");
  menu.replaceChildren();
  if (!option) return;
  const heading = document.createElement("strong");
  heading.textContent = "Talk to " + option.label;
  menu.append(heading);
  for (const choice of option.lines) {
    const button = document.createElement("button");
    button.textContent = choice.Words;
    button.onclick = () => startTurn("speak", option.target, choice.Line, "say “" + choice.Words + "” to " + option.label);
    menu.append(button);
  }
  const close = document.createElement("button");
  close.textContent = "Leave conversation";
  close.onclick = () => menu.replaceChildren();
  menu.append(close);
}

function drawActions(view) {
  const panel = el("actions");
  panel.replaceChildren();
  const options = view.options || [];
  for (const [key, title] of [["approach","Walk to"],["go_into","Go into"],["go_home","Go home"],["speak","Talk"]]) {
    const choices = options.filter(o => o.key === key);
    if (!choices.length) continue;
    if (key === "go_home") {
      const button = document.createElement("button");
      button.textContent = title;
      button.onclick = () => startTurn(key, undefined, undefined, "go home");
      panel.append(button);
      continue;
    }
    const select = document.createElement("select");
    select.setAttribute("aria-label",title);
    select.add(new Option(title + "…", ""));
    choices.forEach((o,i) => select.add(new Option(o.label, String(i))));
    select.onchange = () => {
      if (!select.value || busy || pending) return;
      const choice = choices[Number(select.value)];
      select.value = "";
      if (key === "speak") showConversation(choice);
      else startTurn(key, choice.target, undefined, (key === "approach" ? "walk to " : "go into ") + choice.label);
    };
    panel.append(select);
  }
  showConversation(options.find(o => o.key === "speak" && o.target === view.listener));
}

let stopWalking = false;
el("stop").onclick = () => { stopWalking = true; };

function startTurn(key, target, line, label) {
  if (!busy && !pending) submit({id:crypto.randomUUID(), key, target, line, label});
}

async function submit(turn) {
  if (busy) return;
  busy = true;
  stopWalking = false;
  const journey = ["approach","go_into","go_home"].includes(turn.key);
  el("retry").hidden = true;
  el("stop").hidden = !journey;
  try {
    while (true) {
      pending = turn;
      const response = await fetch("/turn", {method:"POST", headers:{"Content-Type":"application/json"}, body:JSON.stringify(turn)});
      if (!response.ok) {
        if (response.status < 500) pending = null;
        throw new Error((await response.text()).trim());
      }
      const view = await response.json();
      turns = view.turns;
      draw(view);
      drawActions(view);
      el("status").textContent = view.message || "";
      pending = null;
      if (!journey || !view.continue || view.listener || stopWalking) break;
      turn = {...turn, id:crypto.randomUUID()};
    }
  } catch (err) {
    el("status").textContent = err.message;
    el("retry").hidden = !pending;
  } finally {
    busy = false;
    el("stop").hidden = true;
  }
}

function act(key) {
  if (!busy && !pending) submit({id:crypto.randomUUID(), key, label: key === "wait" ? "wait" : "walk " + key});
}

// Follow turns played elsewhere, such as in the terminal this page was opened from.
async function follow() {
  if (busy || pending) return;
  try {
    const now = await (await request("/turns")).json();
    if (now === turns || busy || pending) return;
    const view = await (await request("/view")).json();
    turns = view.turns;
    draw(view);
    drawActions(view);
  } catch (err) {
    el("status").textContent = "Lost touch with the game. " + err.message;
  }
}

controls.addEventListener("click", event => {
  const key = event.target.closest("button")?.dataset.key;
  if (key) act(key);
});
el("retry").onclick = () => { if (pending) submit(pending); };
document.addEventListener("keydown", event => {
  if (event.target.closest("select") || el("credits").open || event.altKey || event.ctrlKey || event.metaKey) return;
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
  for (const [key, tile] of Object.entries(tileset.tiles)) {
    const item = document.createElement("span");
    item.className = "legend-item" + (key === "unseen" ? " fog" : "");
    item.append(sprite(key), tile.label);
    el("legend").append(item);
  }
  turns = first.turns;
  draw(first);
  drawActions(first);
  busy = false;
  setInterval(follow, 1000);
} catch (err) {
  el("status").textContent = "Could not load the town. Reload to try again. " + err.message;
}
