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

// The keyboard picture: each row's keys, by the code the browser gives them, how
// wide each is, and what's printed on it if that isn't what it's called.
const BOARD = [["Escape", "Digit1", "Digit2", "Digit3", "Digit4", "Digit5"], ["Tab", "KeyQ", "KeyW", "KeyE", "KeyR", "KeyT"], ["CapsLock", "KeyA", "KeyS", "KeyD", "KeyF", "KeyG"],
  ["ShiftLeft", "KeyZ", "KeyX", "KeyC", "KeyV", "KeyB"], ["", "Space", ""]];
const SHORT = { Escape: "Esc", CapsLock: "Caps", Tab: "Tab", Space: "Space", ShiftLeft: "Shift" };
const DO = { sprint: "sprint", sneak: "sneak", jump: "jump", duck: "duck", dodge: "dodge", power: "power", next: "next", health: "health", shield: "shield" };
const GROUP = (id) => ["hit", "guard"].includes(id) ? "fight" : ["health", "shield"].includes(id) ? "drink" : DOES.Move.some(([k]) => k === id) ? "move" : "spell";
function drawKeys() {
  const drawn = new Set(["Mouse0", "Mouse1", "Mouse2", "ShiftRight"]);
  $("keys").replaceChildren(...BOARD.flat().map((code) => {
    const k = document.createElement("span"), id = whose[code];
    drawn.add(code);
    if (code === "Space") k.style.gridColumn = "span 4";
    if (id || code === "Escape") {
      k.className = id ? GROUP(id) : "move";
      const name = document.createElement("b");
      name.textContent = SHORT[code] || keyName(code);
      k.append(name, id ? DO[id] || id : "pause");
    }
    return k;
  }));
  $("keys").setAttribute("aria-label", Object.keys(CALLED).map((id) => CALLED[id] + ": " + bothKeys(id)).join(". ") + ". Pause: Esc.");
  for (const n of [0, 1, 2]) {
    const id = whose["Mouse" + n];
    $("button" + n).setAttribute("class", id ? GROUP(id) : "none");
    $("does" + n).textContent = id || "";
  }
  // Whatever is on a key that isn't in the picture.
  const others = Object.entries(whose).filter(([code]) => !drawn.has(code)).map(([code, id]) => keyName(code) + ": " + CALLED[id].toLowerCase());
  $("others").textContent = others.length ? "Also, " + others.join(". ") + "." : "";
}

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
const SCREENS = ["home", "paused", "help", "settings", "controls", "slops"];
let opened = () => {}; // What else happens when a screen opens (underslop.js).
const over = (name) => name !== "home" && name !== "paused";
let screen = "home", before = "home";
function open(name) {
  if (over(name) && !over(screen)) before = screen;
  screen = name;
  for (const s of SCREENS) $(s).hidden = s !== name;
  $("panel").hidden = false;
  $("panel").classList.toggle("bare", name === "slops");
  opened(name);
  const first = { home: $("play"), paused: $("on"), slops: one() }[name] || $(name).querySelector(".back");
  first.focus();
}
for (const b of document.querySelectorAll(".help")) b.addEventListener("click", () => open("help"));
for (const b of document.querySelectorAll(".slops")) b.addEventListener("click", () => { foretell(""); open("slops"); });
for (const b of document.querySelectorAll(".settings")) b.addEventListener("click", () => open("settings"));
for (const b of document.querySelectorAll(".controls")) b.addEventListener("click", () => { $("bound").textContent = "Pick one, and press the new key or mouse button."; open("controls"); });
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

for (const id of ["speed", "rate", "hints", "names", "turns", "invert"]) {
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
  cast: () => `Hold ${key("cast")} to throw spells at a slop. They use up your shield. ${key("hit")}: hit it up close`,
  guard: () => `You've been hit! Hold ${bothKeys("guard")} to guard. Your shield comes back faster`,
  shield: () => `Your shield is low. Press ${key("shield")} to drink a shield potion`,
  health: () => `Your health is low. Press ${key("health")} to drink a health potion`,
  change: () => `Each magic beats another. Press ${key("next")} for the next, or ${["fire", "water", "ice", "electric", "gas", "slop"].map(key).join(", ")} to pick`,
  bounce: () => `Press ${key("jump")} as you land to bounce higher, again and again. Race into a wall and it throws you back`,
  explore: () => "The way on is hidden somewhere. Nothing marks it, so look about",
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
    this.show(TIPS[name]());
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
