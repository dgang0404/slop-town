// SPDX-License-Identifier: GPL-3.0-or-later
// The page round the Underslop. The game itself is Go (internal/underslop):
// this only passes on the keys and mouse, asks for each picture, and pauses.
"use strict";

const canvas = $("view"), painter = makePainter(canvas); // draw.js
const MOST_LINES = 1080; // The tallest picture drawn; a sharper screen stretches it.
const TURN = 65536 / 360; // The game's units in a degree.

const ABOUT = {
  underslop: "Burst the slops and find the way on. Falling never hurts.",
  street: "A made-up street with houses to go into, and slops at the far end. Falling never hurts.",
  room: "A test room with a slop in it. Falling never hurts.",
};
let usual = "", trial = null; // The map to play, and who's being met in the test room instead.

let game = null, memory = null, playing = false, begun = false, locked = false;
let last = 0, look = 0, tilt = 0, running = false, coming = 0, fresh = false;
let state = null, shown = "", chosen = 0, ending = 0, played = 0;
let made = "", making = 0; // The seed of the map that's ready to play or being played.
const held = new Set(), tapped = new Set(); // Down now, and pressed since the last picture.

// The keys in the order the game reads them, and what each kind of magic is called.
const KEYS = ["forward", "back", "right", "left", "sprinting", "jump", "duck", "cast", "hit", "guard", "dodge", "power", "next", "health", "shield", "letgo", "sneaking"];
const KINDS = [["fire", "Fire", "#ff7848"], ["water", "Water", "#58a8ff"], ["ice", "Ice", "#d0f0ff"], ["electric", "Electric", "#ffec60"], ["gas", "Gas", "#80e888"], ["slop", "Slop", "#e890f8"]];

function fit() {
  const scale = Math.min(devicePixelRatio || 1, MOST_LINES / innerHeight);
  canvas.width = Math.max(2, Math.round(innerWidth * scale));
  canvas.height = Math.max(2, Math.round(innerHeight * scale));
  if (screen === "slops") drawAll(0); else if (made && !playing) draw(0);
}

function draw(seconds) {
  // Only whole units go in; what's left of the mouse's movement waits.
  const l = Math.trunc(look), t = Math.trunc(tilt);
  look -= l; tilt -= t;
  let keys = 0;
  KEYS.forEach((does, n) => { if ((binds[does] || [does]).some((k) => held.has(k) || tapped.has(k))) keys |= 1 << n; });
  if ($("turns").checked && !calm.matches) keys |= 1 << KEYS.length;
  const at = underslop.frame(seconds, keys, chosen, l, t, canvas.width / canvas.height);
  tapped.clear();
  chosen = 0;
  painter.draw(memory.buffer, at, () => memory.buffer);
  if (!state || state.buffer !== memory.buffer) state = new Int32Array(memory.buffer, underslop.state(), 26);
  if (begun) tell();
}

// tell shows how the player is doing. The page changes only when something has.
function tell() {
  const [health, mostHealth, shield, mostShield, magic, wait, left, next, red, blue, score, area, beaten, over, drinking, chilled, soaked, sneaking, unseen, noticed, flatOut, flying, faces, struck, dry, named] = state;
  tips.look({ faces, struck, health, shield, mostShield, red, blue, beaten, played });
  const whole = (steps) => Math.ceil(steps / 60);
  const now = [health, shield, mostShield, magic, whole(wait), whole(left), whole(next), red, blue, score, area, over, !!drinking, !!chilled, !!soaked, running, sneaking, !!unseen, noticed, flatOut, flying, !!dry, named].join();
  if (now === shown) return;
  shown = now;
  if (magic !== edged) edge(magic);
  const who = named && $("names").checked ? all[named - 1] : null;
  $("named").hidden = !who;
  if (who) {
    $("named").textContent = who.name + ", " + KINDS[who.magic - 1][1].toLowerCase();
    $("named").style.setProperty("--kind", KINDS[who.magic - 1][2]);
  }
  bar("health", health, mostHealth);
  bar("shield", shield, mostShield);
  $("shield").classList.toggle("dry", !!dry);
  $("health-potions").textContent = "\u00d7" + red;
  $("shield-potions").textContent = "\u00d7" + blue;
  $("score").textContent = "Score " + score + (game.map === "underslop" ? ", area " + area : "");
  $("state").textContent = [sneaking ? "Sneaking" : magic === 1 && left ? (flatOut ? "Flat out" : "Racing") : running ? "Sprinting" : "", unseen && "they never saw you coming", drinking && "drinking", chilled && "chilled", soaked && "soaked"].filter(Boolean).join(", ");
  $("eye").setAttribute("class", ["shut", "half", "wide"][noticed]);
  $("eye-says").textContent = noticed === 2 ? "Noticed" : noticed ? "Something's looking" : sneaking ? "Unnoticed" : "";
  $("kinds").replaceChildren(...KINDS.map(([id, name, colour], n) => {
    const kind = document.createElement("span");
    kind.textContent = key(id) + " " + name;
    kind.className = n + 1 === magic ? "now" : wait ? "not" : "";
    kind.style.setProperty("--kind", colour);
    return kind;
  }));
  const power = { 1: "Fire's speed", 4: "Electric leap", 5: "Gas flight", 6: "Slop blast" }[magic];
  const words = [];
  if (left) words.push(power + ": " + whole(left) + " left");
  else if (power) words.push(power + (next ? ": ready in " + whole(next) : ": " + (magic === 6 ? "guard" : key("power"))));
  if (wait) words.push("Change magic in " + whole(wait));
  $("power").textContent = words.join(" · ");
  // What the power does is said where it can't be missed.
  const E = key("power"), seconds = whole(left) + (whole(left) === 1 ? " second" : " seconds") + " left";
  $("does").textContent = over ? "" : dry ? "No shield left to cast with. Hit them, or keep away until it comes back" + (blue ? ". " + key("shield") + ": drink" : "") : flying ? "Flying, " + seconds + ". " + key("jump") + ": up. " + key("duck") + ": down. " + E + ": drop and bounce"
    : magic === 1 && left ? (flatOut ? "Flat out, " + seconds + ". " + E + ": ease off, to last longer" : "Racing, " + seconds + ". " + E + ": flat out, for a third as long")
    : next ? "" : { 1: E + ": run fast", 4: "Hold " + E + ", look anywhere, even up in the air, and let go: leap there", 5: E + ": fly" }[magic] || "";
  if ((over || trial && beaten) && !ending) {
    ending = setTimeout(() => trial ? met(over ? "It beat you." : "You beat it!") : end(score, area, beaten), 1500);
  }
}

// edge colours the sides of the screen like the magic in hand: a short bright
// flash when it's changed, and then faint. There's no flash for those who ask for
// less motion.
let edged = 0;
function edge(magic) {
  const flash = edged && !calm.matches;
  edged = magic;
  $("edge").style.setProperty("--kind", KINDS[magic - 1][2]);
  for (const a of $("edge").getAnimations()) a.cancel();
  if (flash) $("edge").animate([{ opacity: 1 }, { opacity: getComputedStyle($("edge")).opacity }], { duration: 450, easing: "ease-out" });
}

const had = {}; // What each bar showed last. What's gone since flashes white.
function bar(name, has, most) {
  if (had[name] === has + "/" + most) return;
  const before = parseInt(had[name]) || 0;
  had[name] = has + "/" + most;
  const boxes = Array.from({ length: most }, (_, n) => {
    const box = document.createElement("i");
    if (n < has) box.className = "full";
    else if (n < before) box.className = "gone";
    return box;
  });
  $(name).replaceChildren(...boxes, most ? " " + has : "none");
}

// home is the opening screen, with what to say on it. It makes another map ready
// unless it's told which.
function home(title, about, button, seed, behind) {
  begun = false;
  $("title").textContent = title;
  $("about").textContent = about;
  $("play").dataset.says = button;
  $("land").hidden = game.map !== "underslop";
  if (!behind) open("home");
  ready(seed ?? String(Math.floor(Math.random() * 1e9)));
}

// ready makes a map, which takes about a second, and shows it behind the
// opening. The words change first, so that the wait is explained.
function ready(seed) {
  $("play").disabled = true;
  $("play").textContent = "Making the map…";
  $("seed").value = seed;
  made = "";
  clearTimeout(making);
  making = setTimeout(() => {
    underslop.calm(calm.matches);
    underslop.ready(game.map, seed);
    made = seed;
    $("play").disabled = false;
    $("play").textContent = $("play").dataset.says;
    if (screen === "slops") return; // It's ready for going back.
    if (screen === "home" && (document.activeElement === document.body || document.activeElement === $("play"))) $("play").focus();
    draw(0);
    last = performance.now();
    cancelAnimationFrame(coming);
    coming = requestAnimationFrame(drift);
  }, 30);
}

// drift moves the view behind the opening about, at 30 pictures a second. It
// stays still for those who ask for less motion.
const calm = matchMedia("(prefers-reduced-motion: reduce)");
function drift(now) {
  const thirty = screen === "slops";
  if (playing || !thirty && (begun || !made)) return;
  coming = requestAnimationFrame(drift);
  if (calm.matches || now - last < 31) return;
  const seconds = Math.min(.1, (now - last) / 1000);
  last = now;
  if (thirty) drawAll(seconds); else draw(seconds);
}
opened = (name) => {
  if (playing || !all.length) return;
  if (name === "slops") drawAll(0); else if (made) draw(0);
  cancelAnimationFrame(coming);
  last = performance.now();
  coming = requestAnimationFrame(drift);
};

// meet goes straight into the test room with the slop that's picked, and met comes
// back from it, with another map made ready for the opening.
function meet() {
  if (!painter || !all.length) return;
  clearTimeout(making);
  if (!trial) trial = { seed: begun ? "" : made };
  game.map = "room " + all[picked].name;
  underslop.calm(calm.matches);
  underslop.ready(game.map, String(Math.floor(Math.random() * 1e9)));
  made = "1";
  begun = false;
  $("another").hidden = true;
  $("leave").textContent = "Back to the slops";
  play();
}
function met(words) {
  halt();
  const { seed } = trial;
  trial = null;
  game.map = usual;
  begun = false;
  made = "";
  $("another").hidden = false;
  $("leave").textContent = "Leave the game";
  foretell(words);
  open("slops");
  before = "home";
  home("The Underslop", ABOUT[usual.split(" ")[0]], "Play", seed || undefined, true);
}
$("meet").addEventListener("click", meet);

function end(score, area, beaten) {
  halt();
  home("The go is over", "You scored " + score + ". You burst " + beaten + (beaten === 1 ? " slop" : " slops") + (game.map === "underslop" ? " and got to area " + area : "") + ".", "Play again");
}

function tick(now) {
  if (!playing) return;
  coming = requestAnimationFrame(tick);
  const rate = Number($("rate").value);
  if (rate && now - last < 1000 / rate - 2) return;
  const seconds = Math.max(0, now - last) / 1000;
  last = now;
  played += Math.min(seconds, .25);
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
    if (!made) return;
    underslop.begin(weapon);
    begun = true;
    edged = 0;
    running = false;
    played = 0;
    tips.show();
  }
  shown = "";
  held.clear();
  sneak(sneaks);
  if (running) held.add("sprinting");
  tapped.clear();
  tapped.add("letgo"); // Whatever was held when it paused.
  look = tilt = chosen = 0;
  playing = true;
  cancelAnimationFrame(coming);
  $("panel").hidden = true;
  $("way-out").hidden = $("show").hidden = $("edge").hidden = false;
  last = performance.now();
  coming = requestAnimationFrame(tick);
  hold(); // Before full screen, which uses up the click the browser wants for this.
  try { // Full screen takes the address bar away. Without it the game still plays.
    if (!document.fullscreenElement) await document.documentElement.requestFullscreen({ navigationUI: "hide" });
    // Where it's allowed, Esc then pauses without leaving full screen.
    if (navigator.keyboard && navigator.keyboard.lock) await navigator.keyboard.lock(["Escape"]);
  } catch {}
}

// halt stops the game where it is, and gives the mouse back.
function halt() {
  playing = false;
  cancelAnimationFrame(coming);
  clearTimeout(ending);
  ending = 0;
  held.clear();
  notice("");
  if (document.pointerLockElement) document.exitPointerLock();
  $("way-out").hidden = $("show").hidden = $("edge").hidden = true;
}

function pause() {
  if (!playing) return;
  halt();
  $("this-map").textContent = game.map === "underslop" ? "This is map " + made + "." : "";
  open("paused");
}

function leave() {
  if (trial) return met("");
  if (document.fullscreenElement) document.exitFullscreen();
  home("The Underslop", "The game has ended. It's safe to close this tab.", "Play again");
}

addEventListener("keydown", (e) => {
  if (e.ctrlKey || e.metaKey || e.altKey) return;
  if (!playing) {
    if (e.code === "Escape" && !e.repeat) {
      e.preventDefault();
      if (over(screen)) open(before);
      else if (screen === "paused") play();
    } else arrow(e);
    return;
  }
  if (e.code === "Escape") {
    e.preventDefault();
    pause();
    return;
  }
  if (!whose[e.code]) return;
  e.preventDefault();
  if (!e.repeat) down(e.code);
});
// down is a key or button going down, whatever it's set to do.
function down(code) {
  const does = whose[code];
  if (does === "sprint" && sneaks) {
    say("You're sneaking. Press " + key("sneak") + " to stop, and then " + key("sprint") + " to sprint");
  } else if (does === "sprint") {
    running = !running;
    if (running) held.add("sprinting"); else held.delete("sprinting");
  }
  if (does === "sneak" && code !== "CapsLock") sneak(!sneaks);
  if (KINDS_OF[does]) chosen = KINDS_OF[does];
  press(code);
}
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
    held.delete("sprinting");
  } else held.delete("sneaking");
}
function caps(e) {
  if (whose.CapsLock !== "sneak") return;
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
  if (locked && whose["Mouse" + e.button]) down("Mouse" + e.button); // The click that takes hold of the mouse casts nothing.
});
addEventListener("mouseup", (e) => {
  held.delete("Mouse" + e.button);
  if (playing) e.preventDefault(); // The side buttons would leave the page.
});
// Each notch of the wheel is a press, if it's set to do anything.
addEventListener("wheel", (e) => {
  const code = e.deltaY < 0 ? "WheelUp" : "WheelDown";
  if (!playing || !locked || !e.deltaY || !whose[code]) return;
  down(code);
  held.delete(code);
});
addEventListener("contextmenu", (e) => { if (playing) e.preventDefault(); });
addEventListener("mousemove", (e) => {
  if (!playing || !locked) return;
  if (fresh) { // Taking hold of the mouse can count as one great jump.
    fresh = false;
    return;
  }
  const speed = Number($("speed").value) * 0.025 * TURN;
  look += e.movementX * speed;
  tilt += ($("invert").checked ? 1 : -1) * e.movementY * speed;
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
$("on").addEventListener("click", play);
$("leave").addEventListener("click", leave);
$("another").addEventListener("click", () => home("The Underslop", ABOUT.underslop, "Play"));
$("new").addEventListener("click", () => ready(String(Math.floor(Math.random() * 1e9))));
// typed makes the map whose number has been typed. Anything that isn't a number
// the game can use leaves it as it was.
function typed() {
  const words = $("seed").value.trim();
  if (words !== made && /^-?\d{1,18}$/.test(words)) ready(String(BigInt(words)));
  else $("seed").value = made;
}
$("seed").addEventListener("change", typed);
$("seed").addEventListener("keydown", (e) => {
  if (e.key !== "Enter") return;
  e.preventDefault();
  typed();
  $("play").focus();
});

function failed(why) {
  for (const b of document.querySelectorAll(".slops")) b.hidden = true;
  if (playing) halt();
  open("home");
  made = "";
  $("title").textContent = "The Underslop";
  $("weapons").hidden = $("land").hidden = $("play").disabled = true;
  $("play").textContent = "It can't start here";
  $("about").textContent = "This browser couldn't start the game (" + why + "). A newer browser should.";
}

globalThis.underslopReady = () => { // The game calls this once it has loaded.
  usual = game.map;
  showAll();
  fit();
  home("The Underslop", ABOUT[game.map.split(" ")[0]], "Play", game.seed);
};
if (!painter) {
  failed("it can't draw in 3D: WebGL is off or missing");
} else if (globalThis.WebAssembly && WebAssembly.instantiateStreaming) {
  const go = new Go();
  Promise.all([WebAssembly.instantiateStreaming(fetch("underslop.wasm"), go.importObject),
    fetch("game.json").then((r) => r.json())])
    .then(([made, chosen]) => {
      game = chosen;
      memory = made.instance.exports.mem;
      return go.run(made.instance);
    })
    .then(() => failed("it stopped"), (e) => failed(e.message));
} else {
  failed("it has no WebAssembly");
}
