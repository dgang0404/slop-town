// SPDX-License-Identifier: GPL-3.0-or-later
// The page round the Underslop. The game itself is Go (internal/underslop):
// this only passes on the keys and mouse, asks for each picture, and pauses.
"use strict";

const $ = (id) => document.getElementById(id);
const canvas = $("view"), paint = canvas.getContext("2d", { alpha: false });
const MOST_LINES = 1080; // The tallest picture drawn; a sharper screen stretches it.
const TURN = 65536 / 360; // The game's units in a degree.

const ABOUT = {
  underslop: "Find the way on. There's always another area further in, and falling never hurts.",
  street: "A made-up street with houses to go into. Falling never hurts.",
  room: "A test room to try walking, jumping and bouncing in. Falling never hurts.",
};

let game = null, memory = null, picture = null, playing = false, begun = false, locked = false;
let last = 0, look = 0, tilt = 0, running = false, hopped = false, coming = 0, areas = 0, fresh = false;
const held = new Set();

function fit() {
  const scale = Math.min(devicePixelRatio || 1, MOST_LINES / innerHeight);
  canvas.width = Math.max(2, Math.round(innerWidth * scale));
  canvas.height = Math.max(2, Math.round(innerHeight * scale));
  picture = null;
  if (memory) underslop.size(canvas.width, canvas.height);
  if (begun && !playing) draw(0);
}

function draw(seconds) {
  const way = (more, less) => (held.has(more) ? 1 : 0) - (held.has(less) ? 1 : 0);
  // Only whole units go in; what's left of the mouse's movement waits.
  const l = Math.trunc(look), t = Math.trunc(tilt);
  look -= l; tilt -= t;
  const at = underslop.frame(seconds, way("KeyW", "KeyS"), way("KeyD", "KeyA"), running,
    hopped || held.has("Space"), held.has("ShiftLeft") || held.has("ShiftRight"), l, t);
  // The picture is read straight from the game's memory, which moves if it grows.
  if (!picture || picture.data.buffer !== memory.buffer || picture.data.byteOffset !== at) {
    const dots = new Uint8ClampedArray(memory.buffer, at, canvas.width * canvas.height * 4);
    picture = new ImageData(dots, canvas.width, canvas.height);
  }
  hopped = false;
  paint.putImageData(picture, 0, 0);
  if (underslop.reached() !== areas) pace();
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
    underslop.begin(game.map, game.seed);
    begun = true;
    running = false;
  }
  held.clear();
  look = tilt = 0;
  hopped = false;
  playing = true;
  $("panel").hidden = true;
  $("way-out").hidden = $("pace").hidden = false;
  pace();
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
  held.clear();
  notice("");
  if (document.pointerLockElement) document.exitPointerLock();
  $("title").textContent = "Paused";
  $("about").textContent = "The game waits for you. There's nothing to save yet.";
  $("play").textContent = "Carry on";
  $("leave").hidden = $("panel").hidden = false;
  $("way-out").hidden = $("pace").hidden = true;
  $("play").focus();
}

function leave() {
  begun = false;
  if (document.fullscreenElement) document.exitFullscreen();
  paint.clearRect(0, 0, canvas.width, canvas.height);
  $("title").textContent = "The Underslop";
  $("about").textContent = "You've left. You can close this page, or play again.";
  $("play").textContent = "Play";
  $("leave").hidden = true;
}

function pace() {
  areas = underslop.reached();
  const area = game.map === "underslop" ? ", area " + areas : "";
  $("pace").textContent = (running ? "Running" : "Walking") + area;
}

addEventListener("keydown", (e) => {
  if (!playing || e.ctrlKey || e.metaKey || e.altKey) return;
  if (e.code === "Escape") {
    e.preventDefault();
    pause();
    return;
  }
  if (!["KeyW", "KeyA", "KeyS", "KeyD", "KeyX", "Space", "ShiftLeft", "ShiftRight"].includes(e.code)) return;
  e.preventDefault();
  if (e.repeat) return;
  if (e.code === "KeyX") {
    running = !running;
    pace();
  }
  if (e.code === "Space") hopped = true; // However quick the tap.
  held.add(e.code);
});
addEventListener("keyup", (e) => { held.delete(e.code); });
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
if (globalThis.WebAssembly && WebAssembly.instantiateStreaming) {
  const go = new Go();
  Promise.all([WebAssembly.instantiateStreaming(fetch("underslop.wasm"), go.importObject),
    fetch("game.json").then((r) => r.json())])
    .then(([made, chosen]) => {
      game = chosen;
      $("about").textContent = ABOUT[game.map];
      memory = made.instance.exports.mem;
      return go.run(made.instance);
    })
    .then(() => failed("it stopped"), (e) => failed(e.message));
} else {
  failed("it has no WebAssembly");
}
