// SPDX-License-Identifier: GPL-3.0-or-later
// Which key or button does what. Players set these on the Controls page, and
// everything on the screen that names a key asks here. The game itself never
// hears of keys, only of what they do.
"use strict";

// What can be done: its name in the page, what it's called, and the keys it has
// to begin with. The groups are the columns of the Controls page.
const DOES = {
  Move: [["forward", "Forward", "KeyW"], ["back", "Back", "KeyS"], ["left", "Left", "KeyA"], ["right", "Right", "KeyD"], ["sprint", "Sprint on or off", "KeyX"],
    ["jump", "Jump, fly up", "Space"], ["duck", "Duck, fly down", "ShiftLeft", "ShiftRight"], ["sneak", "Sneak on or off", "CapsLock"], ["dodge", "Dodge", "KeyC"]],
  Magic: [["cast", "Cast", "Mouse2"], ["power", "Your magic's power", "KeyE"], ["next", "Next magic", "KeyQ"], ["fire", "Fire", "Digit1"], ["water", "Water", "Digit2"], ["ice", "Ice", "Digit3"],
    ["electric", "Electric", "Digit4"], ["gas", "Gas", "Digit5"], ["slop", "Slop", "KeyZ"]],
  "Fight and drink": [["hit", "Hit", "Mouse0"], ["guard", "Guard", "Mouse1", "KeyV"], ["health", "Drink health", "KeyR"], ["shield", "Drink shield", "KeyF"]],
};
const CALLED = Object.fromEntries(Object.values(DOES).flat().map(([id, name]) => [id, name.replace(/,.*| on or off/, "")]));
const FIRST = () => Object.fromEntries(Object.values(DOES).flat().map(([id, , ...keys]) => [id, keys]));
const KINDS_OF = { fire: 1, water: 2, ice: 3, electric: 4, gas: 5, slop: 6 };

const CODE = /^(Key[A-Z]|Digit\d|Numpad\w+|Arrow(Up|Down|Left|Right)|Shift(Left|Right)|Mouse\d{1,2}|Wheel(Up|Down)|Space|Enter|Tab|CapsLock|Backspace|Insert|Delete|Home|End|Page(Up|Down)|Minus|Equal|Bracket(Left|Right)|Backslash|Semicolon|Quote|Backquote|Comma|Period|Slash|Intl\w+)$/;
// sound says whether what was kept can be used: every action has a key or two,
// and no key does two things.
function sound(binds) {
  if (!binds || typeof binds !== "object") return false;
  const ids = Object.keys(CALLED), all = ids.map((id) => binds[id]);
  if (!all.every((keys) => Array.isArray(keys) && keys.length > 0 && keys.length < 3 && keys.every((k) => typeof k === "string" && CODE.test(k)))) return false;
  return new Set(all.flat()).size === all.flat().length;
}
let binds = kept.get("controls", null);
if (!sound(binds)) binds = FIRST();
let whose = {}; // What each key does.

// How a key is called, by what's printed on this keyboard where the browser says.
let printed = null;
const NAMES = { Mouse0: "Left button", Mouse1: "Wheel button", Mouse2: "Right button", Mouse3: "Side button, back", Mouse4: "Side button, front", WheelUp: "Wheel up", WheelDown: "Wheel down",
  Space: "Space", CapsLock: "Caps Lock", ShiftLeft: "Shift", ShiftRight: "Right Shift", ArrowUp: "Up arrow", ArrowDown: "Down arrow", ArrowLeft: "Left arrow", ArrowRight: "Right arrow",
  PageUp: "Page Up", PageDown: "Page Down", Minus: "-", Equal: "=", BracketLeft: "[", BracketRight: "]", Backslash: "\\", Semicolon: ";", Quote: "'", Backquote: "`", Comma: ",", Period: ".", Slash: "/" };
function keyName(code) {
  const own = printed && printed.get(code);
  if (own && own.trim()) return own.toUpperCase();
  return NAMES[code] || code.replace(/^Key|^Digit/, "").replace(/^Mouse/, "Mouse button ").replace(/^Numpad/, "Keypad ");
}
const keysOf = (id) => binds[id].filter((k) => k !== "ShiftRight" || !binds[id].includes("ShiftLeft"));
const key = (id) => keyName(binds[id][0]); // The one that prompts say.
const bothKeys = (id) => keysOf(id).map(keyName).join(" or ");

// told puts the keys as they are now wherever the page names them.
function told() {
  whose = {};
  for (const [id, keys] of Object.entries(binds)) for (const k of keys) whose[k] = id;
  for (const el of document.querySelectorAll("[data-key]")) el.textContent = key(el.dataset.key);
  for (const el of document.querySelectorAll("[data-pick]")) {
    el.textContent = bothKeys(el.dataset.pick);
    el.setAttribute("aria-label", CALLED[el.dataset.pick] + ": " + el.textContent + ". Change it");
  }
  drawKeys();
}
function keep() {
  kept.set("controls", binds);
  told();
}

const bindSays = (words) => { $("bound").textContent = words; };
for (const [group, actions] of Object.entries(DOES)) {
  const column = document.createElement("div"), head = document.createElement("h3");
  head.textContent = group;
  column.append(head);
  for (const [id, name] of actions) {
    const row = document.createElement("p"), label = document.createElement("span"), pick = document.createElement("button");
    row.className = "bind";
    label.textContent = name;
    pick.dataset.pick = id;
    pick.addEventListener("click", () => ask(id, pick));
    row.append(label, pick);
    column.append(row);
  }
  $("binds").append(column);
}

// ask waits for the key or button that's to do something. Esc leaves it as it was.
let asking = null;
function ask(id, button) {
  stopAsking();
  asking = { id, button };
  button.textContent = "Press a key…";
  button.classList.add("asking");
  bindSays("Press a key or a mouse button for " + CALLED[id] + ". Esc leaves it as it is.");
}
function stopAsking(words = "") {
  if (!asking) return;
  asking.button.classList.remove("asking");
  asking.button.focus();
  asking = null;
  bindSays(words);
  told();
}
// take gives a key to what was asked about. Whatever had it before gets the old
// key in exchange, so nothing is ever left without one.
function take(code) {
  const { id } = asking, had = whose[code], old = binds[id];
  if (!CODE.test(code)) {
    bindSays("The browser or the computer needs that key. Press another, or Esc.");
    return;
  }
  let words = CALLED[id] + " is now " + keyName(code) + ".";
  if (had && had !== id) {
    const left = binds[had].filter((k) => k !== code);
    binds[had] = left.length ? left : old;
    words = keyName(code) + " was " + CALLED[had] + ", so " + CALLED[had] + " is now " + bothKeys(had) + ". " + words;
  }
  binds[id] = [code];
  keep();
  stopAsking(words);
}
addEventListener("keydown", (e) => {
  if (!asking) return;
  e.preventDefault();
  e.stopImmediatePropagation();
  if (e.repeat) return;
  if (e.code === "Escape") stopAsking("Left as it was.");
  else take(e.code);
}, true);
// The press that's taken isn't a click on anything as well.
let swallow = false;
addEventListener("mousedown", (e) => {
  swallow = false;
  if (!asking) return;
  e.preventDefault();
  e.stopImmediatePropagation();
  swallow = true;
  take("Mouse" + e.button);
}, true);
for (const kind of ["mouseup", "click", "auxclick", "contextmenu"]) {
  addEventListener(kind, (e) => {
    if (!swallow) return;
    e.preventDefault();
    e.stopImmediatePropagation();
    if (kind !== "mouseup") swallow = false;
  }, true);
}
addEventListener("wheel", (e) => {
  if (!asking || !e.deltaY) return;
  e.preventDefault();
  take(e.deltaY < 0 ? "WheelUp" : "WheelDown");
}, { capture: true, passive: false });
addEventListener("blur", () => stopAsking());

$("swap").addEventListener("click", () => {
  [binds.hit, binds.cast] = [binds.cast, binds.hit];
  keep();
  bindSays("Hit is now " + bothKeys("hit") + ", and Cast is " + bothKeys("cast") + ".");
});
$("reset").addEventListener("click", () => {
  binds = FIRST();
  keep();
  for (const id of ["speed", "invert", "turns"]) {
    const box = $(id);
    if (box.type === "checkbox") box.checked = box.defaultChecked; else box.value = box.defaultValue;
    box.dispatchEvent(new Event("change"));
  }
  bindSays("They're all as they were to begin with.");
});

told();
if (navigator.keyboard && navigator.keyboard.getLayoutMap) navigator.keyboard.getLayoutMap().then((map) => { printed = map; told(); }, () => {});
