// SPDX-License-Identifier: GPL-3.0-or-later
// The opening, the pause screen and what they lead to, and the tips in play.
"use strict";

const $ = (id) => document.getElementById(id);

// What's kept between goes. A browser that keeps nothing still plays.
const kept = {
  get(name, otherwise) {
    try { return JSON.parse(localStorage.getItem("underslop-" + name)) ?? otherwise; } catch { return otherwise; }
  },
  set(name, value) {
    try { localStorage.setItem("underslop-" + name, JSON.stringify(value)); } catch {}
  },
};

// The keyboard picture: each row's keys, how wide each is, its group and what
// it does. Keys with no group aren't used.
const BOARD = [
  [["Esc", 1, "move", "pause"], ["1", 1, "spell", "fire"], ["2", 1, "spell", "water"], ["3", 1, "spell", "ice"], ["4", 1, "spell", "electric"], ["5", 1, "spell", "gas"]],
  [["", 1], ["Q", 1, "spell", "next"], ["W", 1, "move", "forward"], ["E", 1, "spell", "power"], ["R", 1, "drink", "health"], ["", 1]],
  [["Caps", 1, "move", "sneak"], ["A", 1, "move", "left"], ["S", 1, "move", "back"], ["D", 1, "move", "right"], ["F", 1, "drink", "shield"], ["", 1]],
  [["Shift", 1, "move", "duck"], ["Z", 1, "spell", "slop"], ["X", 1, "move", "sprint"], ["C", 1, "move", "dodge"], ["V", 1, "fight", "guard"], ["", 1]],
  [["", 1], ["Space", 4, "move", "jump"], ["", 1]],
];
$("keys").replaceChildren(...BOARD.flat().map(([key, wide, group, does]) => {
  const k = document.createElement("span");
  k.style.gridColumn = "span " + wide;
  if (group) {
    k.className = group;
    const name = document.createElement("b");
    name.textContent = key;
    k.append(name, does);
  }
  return k;
}));

// The ring of what beats what: each points at the one it beats.
const RING = [["Ice", "#d0f0ff"], ["Water", "#58a8ff"], ["Fire", "#ff7848"], ["Gas", "#80e888"], ["Electric", "#ffec60"]];
{
  const make = (kind, has, words) => {
    const e = document.createElementNS("http://www.w3.org/2000/svg", kind);
    for (const [k, v] of Object.entries(has)) e.setAttribute(k, v);
    if (words) e.textContent = words;
    $("ring").append(e);
  };
  const round = (n, r) => [140 + r * Math.sin(n * 2 * Math.PI / 5), 165 - r * Math.cos(n * 2 * Math.PI / 5)];
  make("text", { x: 140, y: 18 }, "Each beats the next");
  RING.forEach(([name, colour], n) => {
    const [x, y] = round(n, 98), [tx, ty] = round(n + .64, 98);
    const [ax, ay] = round(n + .37, 98), [mx, my] = round(n + .5, 104), angle = (n + .64) * 72 + 6;
    make("path", { class: "arc", d: `M${ax} ${ay}Q${mx} ${my} ${tx} ${ty}` });
    make("path", { class: "tip", d: "M-8 -7L8 0L-8 7Z", transform: `translate(${tx} ${ty}) rotate(${angle})` });
    make("circle", { cx: x, cy: y, r: 39, fill: colour });
    make("text", { class: "on", x, y: y + 6 }, name);
  });
  make("circle", { cx: 140, cy: 165, r: 32, fill: "#e890f8" });
  make("text", { class: "on", x: 140, y: 171 }, "Slop");
}

// Which screen shows. Back goes to the one before.
const SCREENS = ["home", "paused", "help", "settings"];
let screen = "home", before = "home";
function open(name) {
  if (name === "help" || name === "settings") before = screen === "help" || screen === "settings" ? before : screen;
  screen = name;
  for (const s of SCREENS) $(s).hidden = s !== name;
  $("panel").hidden = false;
  const first = { home: $("play"), paused: $("on") }[name] || $(name).querySelector(".back");
  first.focus();
}
for (const b of document.querySelectorAll(".help")) b.addEventListener("click", () => open("help"));
for (const b of document.querySelectorAll(".settings")) b.addEventListener("click", () => open("settings"));
for (const b of document.querySelectorAll(".back")) b.addEventListener("click", () => open(before));

// What's held.
let weapon = kept.get("weapon", 1);
if (![1, 2, 3, 4].includes(weapon)) weapon = 1;
function wield(n) {
  weapon = n;
  kept.set("weapon", n);
  for (const c of document.querySelectorAll(".card")) c.setAttribute("aria-pressed", Number(c.dataset.weapon) === n);
}
for (const c of document.querySelectorAll(".card")) c.addEventListener("click", () => wield(Number(c.dataset.weapon)));
wield(weapon);

for (const id of ["speed", "rate", "hints", "turns"]) {
  const box = $(id), of = box.type === "checkbox" ? "checked" : "value";
  box[of] = kept.get(id, box[of]);
  box.addEventListener("change", () => { kept.set(id, box[of]); tips.show(); });
}
if (!$("rate").value) $("rate").value = "60";

// The arrows go to the nearest thing that way.
const WAYS = { ArrowUp: [0, -1], ArrowDown: [0, 1], ArrowLeft: [-1, 0], ArrowRight: [1, 0] };
function arrow(e) {
  const way = WAYS[e.code], at = document.activeElement;
  if (!way || way[0] && at.matches("input:not([type=checkbox])") || at.matches("select")) return false;
  const middle = (el) => { const r = el.getBoundingClientRect(); return [r.x + r.width / 2, r.y + r.height / 2]; };
  const from = $("panel").contains(at) ? middle(at) : [innerWidth / 2, 0];
  let best = null, least = Infinity;
  for (const el of $(screen).querySelectorAll("button, input, select")) {
    if (el === at || el.disabled || !el.offsetParent) continue;
    const to = middle(el), dx = to[0] - from[0], dy = to[1] - from[1];
    const along = dx * way[0] + dy * way[1], aside = Math.abs(dx * way[1]) + Math.abs(dy * way[0]);
    if (along > 4 && (way[1] || aside < 30) && along + aside * .4 < least) [best, least] = [el, along + aside * .4];
  }
  if (best) best.focus();
  e.preventDefault();
  return true;
}

// Tips: the first time each thing matters, one line for a few seconds.
const TIPS = {
  cast: "Hold the right button to throw spells at a slop. They use up your shield. Left button: hit it up close",
  guard: "You've been hit! Hold V or the wheel button to guard. Your shield comes back faster",
  shield: "Your shield is low. Press F to drink a shield potion",
  health: "Your health is low. Press R to drink a health potion",
  change: "Each magic beats another. Press 1 to 5, or Z, to change yours",
  bounce: "Jump as you land to bounce higher, again and again. Race into a wall and it throws you back",
  explore: "The way on is hidden somewhere. Nothing marks it, so look about",
};
const tips = {
  seen: new Set(kept.get("tips", [])), now: "", until: 0,
  show(words = "") {
    this.now = words;
    $("hint").textContent = words;
    $("hint").hidden = !words;
  },
  // Say shows a tip if it's new and nothing else is being said, or it can't wait.
  say(name, urgent) {
    if (this.now && !urgent || this.seen.has(name) || !$("hints").checked) return;
    this.seen.add(name);
    kept.set("tips", [...this.seen]);
    this.until = performance.now() + 6000;
    this.show(TIPS[name]);
  },
  look({ faces, struck, health, shield, mostShield, red, blue, beaten, played }) {
    if (this.now && performance.now() > this.until) this.show();
    if (health <= 5 && red) this.say("health", true);
    if (struck) this.say("guard");
    if (mostShield && shield <= 3 && blue) this.say("shield");
    if (faces) this.say("cast");
    if (beaten) this.say("change");
    if (played > 12) this.say("bounce");
    if (played > 25) this.say("explore");
  },
};
$("again").addEventListener("click", () => {
  tips.seen.clear();
  kept.set("tips", []);
  $("hints").checked = true;
  kept.set("hints", true);
  $("again").textContent = "They'll show again";
});
