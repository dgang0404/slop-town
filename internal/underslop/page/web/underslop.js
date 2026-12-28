// SPDX-License-Identifier: GPL-3.0-or-later
// The page round the Underslop. The game itself is Go (internal/underslop):
// this only passes on the keys and mouse, asks for each picture, and pauses.
"use strict";

const $ = (id) => document.getElementById(id);
const canvas = $("view"), painter = makePainter(canvas); // draw.js
const MOST_LINES = 1080; // The tallest picture drawn; a sharper screen stretches it.
const TURN = 65536 / 360; // The game's units in a degree.

const ABOUT = {
  underslop: "Burst the slops and find the way on. There's always another area further in, and falling never hurts.",
  street: "A made-up street with houses to go into, and slops at the far end. Falling never hurts.",
  room: "A test room with a slop in it. Falling never hurts.",
};

let game = null, memory = null, playing = false, begun = false, locked = false;
let last = 0, look = 0, tilt = 0, running = false, coming = 0, fresh = false;
let state = null, shown = "", goes = 0, chosen = 0, ending = 0;
const held = new Set(), tapped = new Set(); // Down now, and pressed since the last picture.

// The keys in the order the game reads them, and what each kind of magic is called.
const KEYS = [["KeyW"], ["KeyS"], ["KeyD"], ["KeyA"], ["running"], ["Space"], ["ShiftLeft", "ShiftRight"], ["Mouse0"], ["Mouse2"],
  ["Mouse1", "KeyV"], ["KeyC"], ["KeyE"], ["KeyQ"], ["KeyR"], ["KeyF"], ["letgo"], ["sneaking"]];
const PICKS = { Digit1: 1, Digit2: 2, Digit3: 3, Digit4: 4, Digit5: 5, KeyZ: 6 };
const KINDS = [["1", "Fire", "#ff7848"], ["2", "Water", "#58a8ff"], ["3", "Ice", "#d0f0ff"], ["4", "Electric", "#ffec60"], ["5", "Gas", "#80e888"], ["Z", "Slop", "#e890f8"]];
const USED = new Set([...KEYS.flat(), ...Object.keys(PICKS), "KeyX", "CapsLock"]);

function fit() {
  const scale = Math.min(devicePixelRatio || 1, MOST_LINES / innerHeight);
  canvas.width = Math.max(2, Math.round(innerWidth * scale));
  canvas.height = Math.max(2, Math.round(innerHeight * scale));
  if (begun && !playing) draw(0);
}

function draw(seconds) {
  // Only whole units go in; what's left of the mouse's movement waits.
  const l = Math.trunc(look), t = Math.trunc(tilt);
  look -= l; tilt -= t;
  let keys = 0;
  KEYS.forEach((names, n) => { if (names.some((k) => held.has(k) || tapped.has(k))) keys |= 1 << n; });
  const at = underslop.frame(seconds, keys, chosen, l, t, canvas.width / canvas.height);
  tapped.clear();
  chosen = 0;
  painter.draw(memory.buffer, at, () => memory.buffer);
  if (!state || state.buffer !== memory.buffer) state = new Int32Array(memory.buffer, underslop.state(), 22);
  tell();
}

// tell shows how the player is doing. The page changes only when something has.
function tell() {
  const [health, mostHealth, shield, mostShield, magic, wait, left, next, red, blue, score, area, beaten, over, drinking, chilled, soaked, sneaking, unseen, noticed, flatOut, flying] = state;
  const whole = (steps) => Math.ceil(steps / 60);
  const now = [health, shield, mostShield, magic, whole(wait), whole(left), whole(next), red, blue, score, area, over, !!drinking, !!chilled, !!soaked, running, sneaking, !!unseen, noticed, flatOut, flying].join();
  if (now === shown) return;
  shown = now;
  bar("health", health, mostHealth);
  bar("shield", shield, mostShield);
  $("health-potions").textContent = "\u00d7" + red;
  $("shield-potions").textContent = "\u00d7" + blue;
  $("score").textContent = "Score " + score + (game.map === "underslop" ? ", area " + area : "");
  $("state").textContent = [sneaking ? "Sneaking" : magic === 1 && left ? (flatOut ? "Flat out" : "Racing") : running ? "Sprinting" : "", unseen && "they never saw you coming", drinking && "drinking", chilled && "chilled", soaked && "soaked"].filter(Boolean).join(", ");
  $("eye").setAttribute("class", ["shut", "half", "wide"][noticed]);
  $("eye-says").textContent = noticed === 2 ? "Noticed" : noticed ? "Something's looking" : sneaking ? "Unnoticed" : "";
  $("kinds").replaceChildren(...KINDS.map(([key, name, colour], n) => {
    const kind = document.createElement("span");
    kind.textContent = key + " " + name;
    kind.className = n + 1 === magic ? "now" : wait || n === 5 && shield < mostShield ? "not" : "";
    kind.style.setProperty("--kind", colour);
    return kind;
  }));
  const power = { 1: "Fire's speed", 4: "Electric leap", 5: "Gas flight", 6: "Slop blast" }[magic];
  const words = [];
  if (left) words.push(power + ": " + whole(left) + " left");
  else if (power) words.push(power + (next ? ": ready in " + whole(next) : ": " + (magic === 6 ? "guard" : "E")));
  if (wait) words.push("Change magic in " + whole(wait));
  $("power").textContent = words.join(" · ");
  // What E does is said where it can't be missed.
  const seconds = whole(left) + (whole(left) === 1 ? " second" : " seconds") + " left";
  $("does").textContent = over ? "" : flying ? "Flying, " + seconds + ". Space: up. Shift: down. E: drop and bounce"
    : magic === 1 && left ? (flatOut ? "Flat out, " + seconds + ". E: ease off, to last longer" : "Racing, " + seconds + ". E: flat out, for a third as long")
    : next ? "" : { 1: "E: run fast", 4: "Hold E, look anywhere, even up in the air, and let go: leap there", 5: "E: fly" }[magic] || "";
  if (over && !ending) {
    ending = setTimeout(() => end(score, area, beaten), 1500);
  }
}

function bar(name, has, most) {
  const boxes = Array.from({ length: most }, (_, n) => {
    const box = document.createElement("i");
    if (n < has) box.className = "full";
    return box;
  });
  $(name).replaceChildren(...boxes, most ? " " + has : "none");
}

function end(score, area, beaten) {
  pause();
  begun = false;
  $("title").textContent = "The go is over";
  $("about").textContent = "You scored " + score + ". You burst " + beaten + (beaten === 1 ? " slop" : " slops") + (game.map === "underslop" ? " and got to area " + area : "") + ".";
  $("play").textContent = "Play again";
  $("leave").hidden = false;
}

function tick(now) {
  if (!playing) return;
  coming = requestAnimationFrame(tick);
  const rate = Number($("rate").value);
  if (rate && now - last < 1000 / rate - 2) return;
  const seconds = Math.max(0, now - last) / 1000;
  last = now;
  draw(seconds);
}

function notice(words) {
  $("notice").textContent = words;
  $("notice").hidden = !words;
}

async function hold() { // Take hold of the mouse.
  // The browser can say no for a moment just after Esc, so ask a few times
  // before asking the player to click.
  for (let tries = 0; tries < 8 && playing && !document.pointerLockElement; tries++) {
    try {
      await canvas.requestPointerLock();
      return;
    } catch {}
    await new Promise((done) => setTimeout(done, 200));
  }
  if (playing && !document.pointerLockElement) notice("Click to look around with the mouse");
}

async function play() {
  if (playing) return;
  if (!begun) {
    // Each go is a new Underslop. The first is the one the program named.
    underslop.begin(game.map, String(BigInt.asIntN(64, BigInt(game.seed) + BigInt(goes++))));
    underslop.calm(matchMedia("(prefers-reduced-motion: reduce)").matches);
    begun = true;
    running = false;
  }
  shown = "";
  held.clear();
  sneak(sneaks);
  if (running) held.add("running");
  tapped.clear();
  tapped.add("letgo"); // Whatever was held when it paused.
  look = tilt = chosen = 0;
  playing = true;
  $("panel").hidden = true;
  $("way-out").hidden = $("show").hidden = false;
  last = performance.now();
  coming = requestAnimationFrame(tick);
  hold(); // Before full screen, which uses up the click the browser wants for this.
  try { // Full screen takes the address bar away. Without it the game still plays.
    if (!document.fullscreenElement) await document.documentElement.requestFullscreen({ navigationUI: "hide" });
    // Where it's allowed, Esc then pauses without leaving full screen.
    if (navigator.keyboard && navigator.keyboard.lock) await navigator.keyboard.lock(["Escape"]);
  } catch {}
}

function pause() {
  if (!playing) return;
  playing = false;
  cancelAnimationFrame(coming);
  clearTimeout(ending);
  ending = 0;
  held.clear();
  notice("");
  if (document.pointerLockElement) document.exitPointerLock();
  $("title").textContent = "Paused";
  $("about").textContent = "The game waits for you.";
  $("play").textContent = "Carry on";
  $("leave").hidden = $("panel").hidden = false;
  $("way-out").hidden = $("show").hidden = true;
  $("play").focus();
}

function leave() {
  begun = false;
  if (document.fullscreenElement) document.exitFullscreen();
  painter.wipe();
  $("title").textContent = "The Underslop";
  $("about").textContent = "The game has ended. It's safe to close this tab.";
  $("play").textContent = "Play again";
  $("leave").hidden = true;
}

addEventListener("keydown", (e) => {
  if (!playing || e.ctrlKey || e.metaKey || e.altKey) return;
  if (e.code === "Escape") {
    e.preventDefault();
    pause();
    return;
  }
  if (!USED.has(e.code)) return;
  e.preventDefault();
  if (e.repeat) return;
  if (e.code === "KeyX" && sneaks) {
    say("You're sneaking. Press Caps Lock to stop, and then X to sprint");
  } else if (e.code === "KeyX") {
    running = !running;
    if (running) held.add("running"); else held.delete("running");
  }
  if (PICKS[e.code]) chosen = PICKS[e.code];
  press(e.code);
});
// Caps Lock switches sneaking on and off, and its light says which. Browsers
// tell of it in different ways: most send a press and a letting go each time, a
// Mac only a press for on and only a letting go for off, and the state sent with
// the press can be the old one. So the press switches it, a letting go with no
// press just before it means off, and anything else that's pressed or moved a
// moment later says how it really is.
let sneaks = false, capsAt = -1e9, capsDown = false;
function sneak(on) {
  sneaks = on;
  if (on) {
    held.add("sneaking");
    running = false; // Starting to sneak cancels a sprint.
    held.delete("running");
  } else held.delete("sneaking");
}
function caps(e) {
  if (e.code === "CapsLock") {
    if (e.type === "keydown") {
      if (e.repeat) return;
      sneak(!sneaks);
      capsDown = true;
    } else {
      if (!capsDown || performance.now() - capsAt > 1000 && !e.getModifierState("CapsLock")) sneak(false);
      capsDown = false;
    }
    capsAt = performance.now();
  } else if (performance.now() - capsAt > 400 && e.getModifierState) {
    const on = e.getModifierState("CapsLock");
    if (on !== sneaks) sneak(on);
  }
}
for (const kind of ["keydown", "keyup", "mousemove", "mousedown"]) addEventListener(kind, caps, true);

// A few words over the view for a moment.
let saying = 0;
function say(words) {
  notice(words);
  clearTimeout(saying);
  saying = setTimeout(() => notice(""), 3000);
}

// A press counts however quick it is.
function press(key) { held.add(key); tapped.add(key); }
addEventListener("keyup", (e) => { held.delete(e.code); });
addEventListener("mousedown", (e) => {
  if (!playing) return;
  e.preventDefault();
  if (locked) press("Mouse" + e.button); // The click that takes hold of the mouse casts nothing.
});
addEventListener("mouseup", (e) => { held.delete("Mouse" + e.button); });
addEventListener("contextmenu", (e) => { if (playing) e.preventDefault(); });
addEventListener("mousemove", (e) => {
  if (!playing || !locked) return;
  if (fresh) { // Taking hold of the mouse can count as one great jump.
    fresh = false;
    return;
  }
  const speed = Number($("speed").value) * 0.025 * TURN;
  look += e.movementX * speed;
  tilt -= e.movementY * speed;
});
canvas.addEventListener("click", () => { if (playing && !locked) hold(); });
document.addEventListener("pointerlockchange", () => {
  const had = locked;
  locked = document.pointerLockElement === canvas;
  fresh = locked;
  if (locked) notice("");
  if (had && !locked) pause();
});
document.addEventListener("fullscreenchange", () => { if (!document.fullscreenElement) pause(); });
document.addEventListener("visibilitychange", () => { if (document.hidden) pause(); });
addEventListener("blur", pause);
addEventListener("resize", fit);
$("play").addEventListener("click", play);
$("leave").addEventListener("click", leave);

function failed(why) {
  pause();
  $("title").textContent = "The Underslop";
  $("leave").hidden = $("play").disabled = true;
  $("play").textContent = "It can't start here";
  $("about").textContent = "This browser couldn't start the game (" + why + "). A newer browser should.";
}

globalThis.underslopReady = () => { // The game calls this once it has loaded.
  fit();
  $("play").disabled = false;
  $("play").textContent = "Play";
  $("play").focus();
};
if (!painter) {
  failed("it can't draw in 3D: WebGL is off or missing");
} else if (globalThis.WebAssembly && WebAssembly.instantiateStreaming) {
  const go = new Go();
  Promise.all([WebAssembly.instantiateStreaming(fetch("underslop.wasm"), go.importObject),
    fetch("game.json").then((r) => r.json())])
    .then(([made, chosen]) => {
      game = chosen;
      $("about").textContent = ABOUT[game.map.split(" ")[0]];
      memory = made.instance.exports.mem;
      return go.run(made.instance);
    })
    .then(() => failed("it stopped"), (e) => failed(e.message));
} else {
  failed("it has no WebAssembly");
}
