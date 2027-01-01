// SPDX-License-Identifier: GPL-3.0-or-later
import {resizePanels} from "./panels.js";
import {PlayHistory, currentExchange, replyOnly, returnPath, squareTalk} from "./replies.js";
import {drawStart, hush, waitStart} from "./start.js";
import {gameParts, gameSaid} from "./games.js";
import {hearMusic, hearSounds, setSound, silence} from "./sound.js";

const el = id => document.getElementById(id);

const keys = {ArrowUp:"north", ArrowDown:"south", ArrowLeft:"west", ArrowRight:"east", w:"north", s:"south", a:"west", d:"east", " ":"wait"};
let tileset;
let gameEnded = false;
let starting = false; // The new-game screen is up and there is no town yet.
let wake = () => {}; // Cuts short the pause between looks at the game.
let busy = true;
let pending = null;
let turns = 0; // The game's turn count when last drawn, to notice turns played elsewhere.

async function request(path, options) {
  const response = await fetch(path, options);
  if (!response.ok) {
    const err = new Error((await response.text()).trim() || "Could not read your view.");
    err.status = response.status;
    if (response.status === 410) leftGame();
    throw err;
  }
  return response;
}

// The game is over: say so plainly, stop asking the game for anything, and
// turn the controls off. Reloading starts over with whatever game is running.
function endGame(message) {
  if (gameEnded) return;
  gameEnded = true;
  silence();
  el("act-dialog").close();
  el("status").textContent = message;
  el("reconnect").hidden = true;
  wake();
  for (const item of document.querySelectorAll("#command-form input, #command-form button, #go-home, #end-talk, #actions :is(button, select), #conversation button")) item.disabled = true;
}

// Leaving, by the button, by typing quit here or in the terminal: a page
// that says plainly whether the game is kept (owner, 26 December 2026).
let saved = false;
function leftGame() {
  if (gameEnded) return;
  endGame("");
  for (const box of document.querySelectorAll("dialog[open]")) box.close();
  el("left-title").textContent = saved ? "Your game is saved" : "You've left the game";
  el("left-text").textContent = (saved ? "Everything is kept, right up to now. " : "") +
    "You can close this page. To play again, start Slop Town again" + (saved ? " and carry on from here." : ".");
  el("left").hidden = false;
  el("left-title").focus();
}
el("leave").onclick = () => {
  el("leave-text").textContent = saved
    ? "Your game is already saved, right up to now. You can carry on from here next time."
    : "This town has no save file, so leaving is the end of it.";
  el("leave-error").textContent = "";
  el("leave-dialog").showModal();
};
el("leave-no").onclick = () => el("leave-dialog").close();
el("leave-yes").onclick = async () => {
  el("leave-yes").disabled = true;
  try {
    await request("/command", {method:"POST", headers:{"Content-Type":"application/json"}, body:JSON.stringify("quit game")});
    leftGame();
  } catch (err) {
    if (!gameEnded) el("leave-error").textContent = "That didn't go through, so you're still playing. " + err.message;
  } finally {
    el("leave-yes").disabled = false;
  }
};

function sprite(key) {
  const down = key.startsWith("down/");
  const tile = tileset.tiles[down ? key.slice(5) : key];
  const icon = document.createElement("span");
  if (tile) {
    icon.className = "sprite";
    if (down) icon.style.transform = "rotate(90deg)";
    icon.style.setProperty("--image", 'url("/' + tileset.directory + tile.image + '")');
    icon.style.setProperty("--tint", tile.color);
  } else {
    icon.textContent = key;
  }
  return icon;
}

// Everyone's own figure (tile-view.md): each person a figure picked by their
// ref, and the player the one they chose, if they did.
let ownFigure = 0;
function figureOf(ref) {
  let h = 0;
  for (const ch of ref) h = (h * 31 + ch.charCodeAt(0)) >>> 0;
  return h % tileset.figures.length;
}

function tileKey(thing) {
  if (thing.kind === "actor" && tileset.figures?.length && thing.state !== "laid_out" && thing.state !== "lying_still") {
    if (thing.detail === "you") return "you." + (ownFigure > 0 && ownFigure <= tileset.figures.length ? ownFigure - 1 : figureOf(thing.ref));
    return "figure." + figureOf(thing.ref);
  }
  if (thing.detail === "gate") return "gate." + thing.state;
  if (thing.detail === "grave") return "grave";
  for (const key of [thing.kind + "." + thing.look, thing.kind + "." + thing.detail, thing.kind + "." + thing.state, thing.kind]) {
    if (Object.hasOwn(tileset.tiles, key)) return named(key, thing);
  }
  return named("item", thing);
}

// Which picture and colour a thing gets by its name (owner, 27 December 2026:
// "these things get these sprites and these things get those"): the rules in
// tileset.json, "named", for its kind of tile. The first rule whose words are
// in the name gives the picture, the first with a colour the colour, and
// where a rule has several, each thing keeps one of its own. A rule without
// words fits anything. In a town with winters, a tree that isn't evergreen
// turns in autumn and stands bare in winter.
const ruleWords = new Map();
function ruleFits(rule, name) {
  if (!rule.is) return true;
  if (!ruleWords.has(rule.is)) ruleWords.set(rule.is, new RegExp("(^|[^a-z])(" + rule.is + ")(s|es)?(?![a-z])"));
  return ruleWords.get(rule.is).test(name);
}
function named(key, thing) {
  const rules = tileset.named?.[key] || tileset.named?.[thing.kind];
  if (!rules?.length) return key;
  const name = String(thing.name || "").toLowerCase().replaceAll("_", " "), n = spread(thing.ref || name);
  let image, color, evergreen = false;
  for (const rule of rules) {
    if ((image || !rule.image) && (color || !rule.color) || !ruleFits(rule, name)) continue;
    if (!image && rule.image) { image = rule.image[n % rule.image.length]; evergreen = !!rule.evergreen; }
    if (!color && rule.color) color = rule.color[(n >>> 8) % rule.color.length];
  }
  const bare = tileset.bare;
  if (key === "plant.tree" && !evergreen && bare?.climates.includes(land.climate || "temperate")) {
    if (land.season === "winter") { image = bare.image; color = bare.color; }
    else color = tileset.lands?.seasons?.[land.season] || color;
  }
  if (!image && !color) return key;
  return landTile(key, image || tileset.tiles[key].image, color || tileset.tiles[key].color);
}

// The ground under a square, by the kind of place: drawn beneath whatever
// stands on it, so a floor doesn't vanish under a chair.
function groundOf(place) {
  if (place !== "street") return place === "graveyard" ? "graveyard.floor" : "floor";
  const paved = tileset.lands?.streets?.[land.setting];
  return paved ? landTile("street.floor", ...paved) : "street.floor";
}

// How the town looks from the street (tileset.json, "lands"): its houses,
// shops and paving by its setting, and its trees, plants and paint by its
// climate and the season. A town with neither gets the usual ones.
let land = {setting: "", climate: "", season: ""};
const spread = words => {
  let n = 0;
  for (const ch of words) n = (n * 31 + ch.charCodeAt(0)) >>> 0;
  n = Math.imul(n ^ (n >>> 15), 0x45d9f3b) >>> 0; // Neighbours' refs differ by one letter: mixed, so their looks don't follow in order.
  return (n ^ (n >>> 13)) >>> 0;
};
function landTile(like, image, color) {
  const key = "land." + like + "." + image + "." + color;
  if (!Object.hasOwn(tileset.tiles, key)) tileset.tiles[key] = {label: tileset.tiles[like]?.label || "", image, color, figure: true};
  return key;
}

// A house or shop seen from the street, behind its front door (owner, 23
// December 2026): its picture on the square behind the door, and its yard
// beside and behind it, with what grows in this climate.
function buildingTile(building, at) {
  const kind = "building." + building.kind, usual = tileset.tiles[kind];
  if (!building.front) {
    const yard = tileset.lands?.yards?.[land.climate] || tileset.lands?.yards?.temperate;
    if (!yard) return "building.roof";
    const [image, color, evergreen] = yard[spread(building.door + "/" + at) % yard.length];
    return landTile("building.roof", image, !evergreen && tileset.lands.seasons?.[land.season] || color);
  }
  const looks = tileset.lands?.buildings?.[land.setting]?.[building.kind] || tileset.buildings?.[building.kind];
  if (tileset.tiles["site." + building.state] && building.state !== "window") return "site." + building.state; // A plot, a house going up, or what's left of one.
  if (!looks?.length) return usual ? kind : "building.roof";
  const n = spread(building.door), paints = tileset.lands?.paint?.[land.climate]?.[building.kind];
  return landTile(kind, looks[n % looks.length], paints?.length ? paints[(n >>> 8) % paints.length] : usual.color);
}

function square(observed, ground, at = "") {
  const cell = document.createElement("div");
  cell.className = "cell";
  cell.setAttribute("role", "cell");
  if (observed.void) { cell.className = "cell void"; cell.setAttribute("aria-hidden", "true"); return cell; } // Past the street, with nothing seen there.
  if (observed.building && !(observed.in_sight && observed.ground === "floor")) {
    const key = buildingTile(observed.building, at);
    const chip = document.createElement("span");
    chip.className = "chip";
    chip.setAttribute("aria-hidden", "true");
    chip.append(sprite(key));
    const state = observed.building.front && tileset.tiles["site." + observed.building.state];
    if (observed.building.front && observed.building.state === "window") {
      const mark = sprite("site.window"); // A corner of it: the house is still a house.
      mark.classList.add("mark");
      chip.append(mark);
    }
    cell.append(chip);
    cell.classList.add("building", "building-" + observed.building.kind);
    cell.classList.toggle("remembered", !!observed.remembered);
    const said = observed.building.name + (state ? ": " + state.label.toLowerCase() : "");
    cell.title = said;
    cell.setAttribute("aria-label", (observed.remembered ? "Remembered: " : "") + said);
    return cell;
  }
  const things = observed.in_sight ? observed.things || [] : [];
  const teams = new Map();
  const counts = new Map();
  const names = new Set();
  const labels = [];
  for (const thing of things) {
    const down = thing.kind === "actor" && thing.state === "down";
    const key = (down ? "down/" : "") + tileKey(thing);
    const team = thing.kind === "actor" && ["opponent", "teammate"].includes(thing.look) ? thing.look : "";
    const slot = team ? thing.ref : key;
    if (team) teams.set(slot, {key, team});
    counts.set(slot, (counts.get(slot) || 0) + 1);
    names.add((team ? team + " " : "") + (thing.detail === "you" ? "You" : thing.name) + (down ? ", down" : ""));
  }
  if (!observed.in_sight) counts.set("unseen", 1);
  else if (observed.ground === "wall") counts.set("wall", 1);
  if (observed.way_out) { counts.set("door.open", 1); labels.push("Way out"); cell.classList.add("way-out"); } // Indoors, the door you came in at.
  if (observed.your_door) { labels.push("Your front door"); cell.classList.add("your-door"); } // Out of doors, your own door in its own colour.
  const floored = observed.in_sight && observed.ground === "floor" && tileset.tiles[ground];
  if (floored) {
    cell.style.setProperty("--ground", 'url("/' + tileset.directory + tileset.tiles[ground].image + '")');
    cell.style.setProperty("--ground-tint", tileset.tiles[ground].color);
    if (!things.length) labels.push(tileset.tiles[ground].label);
  }
  cell.classList.toggle("fog", !observed.in_sight);
  cell.classList.toggle("floored", !!floored);
  cell.classList.toggle("player", things.some(thing => thing.detail === "you"));
  cell.style.gridTemplateColumns = "repeat(" + Math.ceil(Math.sqrt(counts.size)) + ", minmax(0,1fr))";
  for (const [slot, count] of counts) {
    const fighter = teams.get(slot);
    const key = fighter?.key || slot;
    const chip = document.createElement("span");
    chip.className = "chip";
    chip.setAttribute("aria-hidden", "true");
    const figure = sprite(key);
    if (fighter) figure.style.setProperty("--tint", fighter.team === "opponent" ? "var(--amber)" : "var(--who)");
    chip.append(figure);
    const badge = count > 12 ? "12+" : "×" + count;
    if (count > 1) {
      const number = document.createElement("span");
      number.className = "count";
      number.textContent = badge;
      chip.append(number);
    }
    if (!key.startsWith("down/")) labels.push((tileset.tiles[key]?.label || key) + (count > 1 ? " " + badge : ""));
    cell.append(chip);
  }
  if (teams.size) cell.title = [...names].join(", ");
  if (observed.remembered) cell.classList.add("remembered");
  cell.setAttribute("aria-label", (observed.remembered ? "Remembered: " : "") + [...new Set([...labels, ...names])].join(", "));
  return cell;
}

// The map's memory out of doors (owner, 23 December 2026): street seen once
// stays drawn, dimmed, when it's out of sight, with what's fixed there (doors,
// planters, trees) but nobody and nothing that moves. Kept in this browser,
// by town and street.
const moving = new Set(["actor", "item", "animal", "bug"]);
function remembered(view) {
  const outdoors = view.place === "street" || view.squares.some(row => row.some(s => s.building));
  pad = {x: 0, y: 0};
  if (!outdoors || view.standing?.startsWith("Practice ·")) return view.squares;
  const town = (view.plan?.streets || []).map(s => s.name).join("|");
  const key = "slop-seen:" + town + ":" + view.floor;
  let seen = {};
  try { seen = JSON.parse(localStorage.getItem(key) || "{}"); } catch { seen = {}; }
  // A house front seen once stays: from further along, with its door out of
  // sight, the square is only told of as its neighbour's yard.
  const known = (at, now) => now && !now.front && (seen[at]?.building || seen[at])?.front ? seen[at].building || seen[at] : now;
  view.squares.forEach((row, y) => row.forEach((s, x) => {
    if (s.in_sight) seen[x + "," + y] = {ground: s.ground, things: (s.things || []).filter(t => !moving.has(t.kind) && t.detail !== "you"), your_door: s.your_door, building: known(x + "," + y, s.building)};
    else if (s.building) seen[x + "," + y] = {...seen[x + "," + y], building: known(x + "," + y, s.building)};
  }));
  const beyond = new Map();
  for (const [at, old] of Object.entries(seen)) if (at.startsWith("b")) beyond.set(at.slice(1), {building: old, remembered: true});
  for (const b of view.beyond || []) {
    const at = "b" + b.x + "," + b.y, shown = known(at, b);
    seen[at] = shown;
    beyond.set(b.x + "," + b.y, {building: shown, remembered: shown !== b});
  }
  try { localStorage.setItem(key, JSON.stringify(seen)); } catch { /* A full store only forgets. */ }
  const squares = view.squares.map((row, y) => row.map((s, x) => {
    const old = seen[x + "," + y];
    if (s.building && !s.building.front && old?.building?.front) return {...s, building: old.building, remembered: !s.in_sight};
    if (s.in_sight || s.building || !old || old.x !== undefined) return s;
    return {...old, in_sight: !!old.ground, remembered: true};
  }));
  return padded(squares, beyond);
}

// The map grows past the street's own squares for the buildings there,
// remembering where the street's own square (0, 0) is drawn.
let pad = {x: 0, y: 0};
function padded(squares, beyond) {
  const h = squares.length, w = squares[0]?.length || 0;
  let left = 0, top = 0, right = 0, bottom = 0;
  for (const at of beyond.keys()) {
    const [x, y] = at.split(",").map(Number);
    left = Math.max(left, -x); top = Math.max(top, -y); right = Math.max(right, x - w + 1); bottom = Math.max(bottom, y - h + 1);
  }
  pad = {x: left, y: top};
  if (!left && !top && !right && !bottom) return squares;
  const out = [];
  for (let y = -top; y < h + bottom; y++) {
    const row = [];
    for (let x = -left; x < w + right; x++) row.push(squares[y]?.[x] || beyond.get(x + "," + y) || {void: true});
    out.push(row);
  }
  return out;
}
const cellAt = (x, y) => el("map").children[y + pad.y]?.children[x + pad.x];

// How the character is now and what they carry, as they know it themselves.
// What they feel is told in the look below it.
function drawYou(view) {
  const me = view.squares.flat().flatMap(s => s.things || []).find(thing => thing.detail === "you");
  const carried = new Map();
  for (const thing of view.carried || []) carried.set(thing.name, (carried.get(thing.name) || 0) + 1);
  const things = [...carried].map(([name, n]) => name + (n > 1 ? " (×" + n + ")" : ""));
  el("you").textContent = "You're " + (me?.state || "standing").replace("at_table", "at the table").replaceAll("_", " ") + ". " +
    (things.length ? "You're carrying: " + things.join(", ") + "." : "Your hands are empty.");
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

// The small map of the town: the streets, the numbered places the character has
// been into and where they are (simulation.TownPlan). The list under it says the
// same in words. Where fast travel is allowed, choosing a place asks first.
const svgNS = "http://www.w3.org/2000/svg";
function svg(tag, attrs, title) {
  const node = document.createElementNS(svgNS, tag);
  for (const [k, v] of Object.entries(attrs)) node.setAttribute(k, v);
  if (title) {
    const t = document.createElementNS(svgNS, "title");
    t.textContent = title;
    node.append(t);
  }
  return node;
}
function drawPlan(plan, location) {
  const map = el("minimap");
  if (!plan || !plan.rows || !plan.rows.length) {
    el("minimap-field").hidden = true;
    return;
  }
  el("minimap-field").hidden = false;
  map.setAttribute("aria-label", ["Town map.", location].filter(Boolean).join(" "));
  const cell = Math.max(3, Math.min(14, Math.floor(300 / Math.max(plan.width, plan.height))));
  const edge = Math.max(plan.width, plan.height) * cell / 24; // Room for a mark on the town's very edge.
  map.setAttribute("viewBox", `${-edge} ${-edge} ${plan.width * cell + 2 * edge} ${plan.height * cell + 2 * edge}`);
  map.setAttribute("width", plan.width * cell + 2 * edge);
  map.setAttribute("height", plan.height * cell + 2 * edge);
  const nodes = [];
  plan.rows.forEach((row, y) => {
    for (let x = 0; x < row.length; x++) {
      if (row[x] === " ") continue;
      nodes.push(svg("rect", {x: x * cell, y: y * cell, width: cell, height: cell, class: row[x] === ":" ? "plan-street faint" : "plan-street"}));
    }
  });
  for (const s of plan.streets || []) {
    nodes.push(svg("rect", {x: s.x * cell, y: s.y * cell, width: cell, height: cell, class: "plan-street-name"}, s.name));
  }
  const size = Math.max(plan.width, plan.height) * cell / 24; // Readable in a town of any size.
  const spots = [], places = plan.places || [];
  const travel = plan.travel && !el("terminal").hidden; // The trip is asked for through the game's terminal.
  for (const p of places) {
    let cx = p.x * cell + cell / 2, cy = p.y * cell + cell / 2;
    while (spots.some(s => Math.hypot(s[0] - cx, s[1] - cy) < size * 1.2)) cx += size * .7; // Neighbours stay apart.
    spots.push([cx, cy]);
    const mark = svg("g", {class: "plan-place " + p.kind.replace(" ", "-")}, p.name);
    mark.append(svg("circle", {cx, cy, r: size * .75}));
    const label = svg("text", {x: cx, y: cy, "font-size": size, "text-anchor": "middle", "dominant-baseline": "central"});
    label.textContent = p.tag || (p.kind === "field" ? "F" : "H");
    mark.append(label);
    if (p.tag && travel && !p.here) {
      mark.classList.add("goes");
      mark.onclick = () => askTravel(p);
    }
    nodes.push(mark);
  }
  el("minimap-list").replaceChildren(...places.map(p => {
    const item = document.createElement("li");
    const words = `${p.tag || (p.kind === "field" ? "F" : "H")} ${p.name}${p.here ? " (you're here)" : ""}`;
    if (p.tag && travel && !p.here) {
      const go = document.createElement("button");
      go.textContent = words;
      go.onclick = () => askTravel(p);
      item.append(go);
    } else item.textContent = words;
    return item;
  }));
  if (plan.you && plan.you.x >= 0) {
    nodes.push(svg("circle", {cx: plan.you.x * cell + cell / 2, cy: plan.you.y * cell + cell / 2, r: Math.max(2.5, cell * .55), class: "plan-you"}, "you"));
  }
  map.replaceChildren(...nodes);

}

// A stray click can't spend the player's time: it asks before setting off.
function askTravel(place) {
  if (blocked() || !mapCanSelect()) return;
  clearSquare();
  ++actRevision;
  el("act-ask").hidden = true;
  showStory(playText);
  actLevel(`Travel to ${place.name.replace(/^home: /, "")}?`, [{label: "Travel there", value: "travel to " + place.tag}]);
  showMenu();
}

// The big map fits its squares to the room it has, so a small room fills the
// panel and a street shows as much as will fit; zoom still works on top.
function fitMap() {
  const map = el("map"), field = el("field");
  const big = document.querySelector("main").classList.contains("big-map");
  if (!map.children.length || !field.clientWidth) { map.style.removeProperty("--fit"); return; }
  const rows = map.children.length, cols = Math.max(...[...map.children].map(row => row.children.length), 1);
  const across = (field.clientWidth - 22) / cols, down = (field.clientHeight - 22) / rows;
  // Out of doors the squares stay big, as indoors, and the map scrolls with you;
  // the town map underneath gets you around (owner, 22 December 2026).
  const fit = map.classList.contains("outdoors") ? (big ? 72 : 46) : Math.floor(Math.min(across, down));
  map.style.setProperty("--fit", Math.max(28, Math.min(big ? 112 : 46, fit)) + "px");
}
resizePanels();
new ResizeObserver(() => { if (el("field").clientWidth) centerPlayer(); }).observe(el("field"));

function centerPlayer() {
  fitMap();
  const field = el("field");
  const player = field.querySelector(".player");
  if (player) {
    const outer = field.getBoundingClientRect(), inner = player.getBoundingClientRect();
    const near = Math.min(2 * inner.width, field.clientWidth / 4, field.clientHeight / 4); // Never right at the edge: what's ahead shows.
    if (inner.top < outer.top + near || inner.bottom > outer.bottom - near) field.scrollTop += inner.top - outer.top - (field.clientHeight - inner.height) / 2;
    if (inner.left < outer.left + near || inner.right > outer.right - near) field.scrollLeft += inner.left - outer.left - (field.clientWidth - inner.width) / 2;
  }
}

// The game window: opens when the character sits at a card game, closes
// after. The page's columns make room for it. The words in "Around you"
// still tell every move; the window only shows the table.
const gameNames = {poker: "Poker table", euchre: "Euchre table", bridge: "Bridge table", chess: "Chess board", draughts: "Draughts board", dominoes: "Dominoes table", bingo: "Bingo card"};
// A sport or a job's mini-game brings its own name.
function gameName(game) {
  return gameNames[game.game] || (game.title || "Game").replace(/^The (.)/, (_, c) => c.toUpperCase());
}
// The small window (docs/plans/pastimes.md): the game the character sits
// at, and their things (owner, 24 December 2026: "the window will be used
// for the mini games like chess and cards"). One window, a tab for each when
// both are open; a game starting comes to the front.
let thingsOpen = false, windowTab = "game", hadGame = false, windowView = null, chosenThing = "", drawings = {};
function drawWindow(view) {
  windowView = view;
  const game = view.game, panel = el("game"), main = document.querySelector("main");
  if (game && !hadGame) windowTab = "game";
  hadGame = !!game;
  if (!game) windowTab = "things";
  if (!game && !thingsOpen) {
    if (panel.hidden || panel.classList.contains("closing")) return;
    panel.classList.add("closing");
    el("menu-say").textContent = "The window closes.";
    setTimeout(() => { panel.hidden = true; panel.classList.remove("closing"); main.classList.remove("with-game"); }, matchMedia("(prefers-reduced-motion: reduce)").matches ? 0 : 250);
    return;
  }
  if (panel.hidden || panel.classList.contains("closing")) {
    el("menu-say").textContent = windowTab === "game" ? "The " + gameName(game).toLowerCase() + " opens." : "Your things open.";
    panel.classList.remove("closing");
    panel.hidden = false;
    main.classList.add("with-game");
  }
  for (const [tab, board] of [["game", "game-board"], ["things", "things-board"]]) {
    el("tab-" + tab).hidden = !game;
    el("tab-" + tab).setAttribute("aria-selected", windowTab === tab);
    el(board).hidden = windowTab !== tab;
  }
  el("close-things").hidden = !thingsOpen;
  el("things").setAttribute("aria-expanded", thingsOpen);
  el("game-title").textContent = windowTab === "things" ? "Your things" : gameName(game);
  if (game) drawGame(game);
  if (windowTab === "things") drawThings(view.things || []);
}
function openThings(open = !thingsOpen) {
  thingsOpen = open;
  windowTab = open ? "things" : "game";
  if (windowView) drawWindow(windowView);
  if (open) el("things-board").querySelector("[aria-pressed=true]")?.focus();
}
el("things").onclick = () => openThings();
el("close-things").onclick = () => { openThings(false); el("things").focus(); };
el("tab-game").onclick = () => { windowTab = "game"; drawWindow(windowView); };
el("tab-things").onclick = () => { thingsOpen = true; windowTab = "things"; drawWindow(windowView); };

const keptWords = {"in hand": "In your hand", "in the jar": "In your bug jar", "kept for good": "Kept at home, for good", carried: "Carried", "at home": "At home"};
// Your things: a list, and the one chosen drawn large: a bug by an old
// drawing where the game has one, with its credit, else by its map picture.
function drawThings(things) {
  const board = el("things-board");
  if (!things.length) {
    const p = document.createElement("p");
    p.className = "game-note";
    p.textContent = "Nothing to look at yet. A bug you catch and keep, a book or a pack of cards you carry, or the things you keep at home show here.";
    board.replaceChildren(p);
    return;
  }
  if (!things.some(t => t.ref === chosenThing)) chosenThing = things[0].ref;
  const list = document.createElement("div");
  list.className = "thing-list";
  list.setAttribute("aria-label", "Your things");
  for (const thing of things) {
    const b = document.createElement("button");
    b.className = "thing";
    b.setAttribute("aria-pressed", thing.ref === chosenThing);
    b.append(sprite(thing.kind === "bug" ? "bug" : tileset.tiles["item." + thing.kind] ? "item." + thing.kind : "item"), thing.name);
    b.onclick = () => { chosenThing = thing.ref; drawThings(things); board.querySelector("[aria-pressed=true]")?.focus(); };
    list.append(b);
  }
  const thing = things.find(t => t.ref === chosenThing);
  const figure = document.createElement("figure");
  figure.className = "thing-view";
  const drawing = thing.bug && drawings.bugs?.[thing.bug];
  if (drawing) {
    const img = document.createElement("img");
    img.src = "/" + drawings.directory + drawing.image;
    img.alt = "An old drawing of a " + thing.name.split(" ").slice(1).join(" ");
    figure.append(img);
  } else {
    const big = sprite(thing.kind === "bug" ? "bug" : tileset.tiles["item." + thing.kind] ? "item." + thing.kind : "item");
    big.classList.add("big");
    figure.append(big);
  }
  const caption = document.createElement("figcaption");
  const name = document.createElement("strong");
  name.textContent = thing.name[0].toUpperCase() + thing.name.slice(1);
  const where = document.createElement("span");
  where.textContent = keptWords[thing.where] || thing.where;
  caption.append(name, where);
  if (drawing) {
    const credit = document.createElement("small");
    credit.textContent = drawing.credit;
    caption.append(credit);
  }
  figure.append(caption);
  board.replaceChildren(figure, list);
}

// drawGame draws the game window's game (games.js), keeping the reader's
// place on the board. What the last press came to is said under it.
let gameTree = [];
function drawGame(game) {
  const board = el("game-board"), at = board.contains(document.activeElement) ? document.activeElement.dataset.at || "" : null;
  const parts = gameParts(game, gameTree, line => { if (!blocked()) run(line); }, () => drawGame(game));
  const said = gameSaid(uncoloured(playText), game);
  if (said) {
    const p = document.createElement("p");
    p.className = "game-said";
    p.setAttribute("role", "status");
    p.textContent = said;
    parts.splice(game.job ? 1 : 0, 0, p);
  }
  board.replaceChildren(...parts);
  if (at !== null) ([...board.querySelectorAll("button")].find(b => b.dataset.at === at) || board.querySelector("button"))?.focus({preventScroll: true});
}

let listedAt = -1, replied = false; // The turn the docked commands were listed on, and whether one of them has just answered.
let clockAt = -1;
// The menu can already be planning the next minute. While working,
// keep both headings on the step reported with the clock.
let clockShift = "";
function workHeading(items) {
  return items[0]?.shiftTitle && (clockShift || items[0].shiftTitle);
}
function drawClock(view) {
  if (view.turns < clockAt) return; // A map requested before a newer clock reading.
  clockAt = view.turns;
  if (view.shiftTitle) {
    clockShift = view.shiftTitle;
    if (actDialog.classList.contains("on-shift")) el("act-title").textContent = view.shiftTitle;
    if (gameTree[0]?.shiftTitle) el("do-title").textContent = view.shiftTitle;
  }
  const clock = el("clock");
  clock.textContent = [view.clock, view.time_of_day, view.weather].filter(Boolean).join(" · ");
  clock.hidden = !clock.textContent;
}

function draw(view, walking = false) {
  if (chosen && chosen.floor !== view.floor) clearSquare();
  el("fight-standing").hidden = !view.standing;
  el("fight-standing").textContent = view.standing || "";
  el("teleport").hidden = !view.electric;
  hush(); // A piece tried out while picking songs.
  hearMusic(view.music);
  hearSounds(view.sounds, el("hearing"));
  drawWindow(view);
  if (filledAt !== null && filledAt !== view.turns) clearFill(); // Things have moved on since that click.
  applyBeside();
  if (docked && view.turns !== listedAt) { // What can be done has changed; a reply just given stays.
    listedAt = view.turns;
    if (!walking && !replied && el("act-ask").hidden) showCommands(true);
    replied = false;
  }
  const location = view.text.split("\n", 1)[0];
  // A village observation may just say "the street". Its plan names that one street.
  const street = view.place === "street" && view.plan?.streets?.length === 1 ? view.plan.streets[0].name : "";
  drawPlan(view.plan, street ? "You are on " + street + "." : location);
  drawClock(view);
  const you = view.about_you || {};
  el("about-you").textContent = [[you.name, you.age].filter(Boolean).join(", "), you.today ? "your birthday today" : you.birthday && "birthday " + you.birthday, you.address].filter(Boolean).join(" · ");
  el("about-you").hidden = !el("about-you").textContent;
  land = {setting: view.setting || "", climate: view.climate || "", season: view.season || ""};
  const ground = groundOf(view.place);
  ownFigure = view.figure || 0;
  const rows = remembered(view).map((squares, y) => {
    const row = document.createElement("div");
    row.className = "row";
    row.setAttribute("role", "row");
    squares.forEach((observed, x) => row.append(square(observed, ground, (x - pad.x) + "," + (y - pad.y))));
    return row;
  });
  el("map").replaceChildren(...rows); // Squares are found by cellAt, past any margin.
  el("map").classList.toggle("outdoors", view.place === "street"); // Out of sight is grey out of doors, dark indoors.
  document.querySelector("main").classList.toggle("out-of-doors", view.place === "street"); // The big map shows the town map too, out of doors.
  mouseOverMap(rows, view.mouse ? view.looks || [] : []);
  view.squares.forEach((squares, y) => squares.forEach((observed, x) => {
    const cell = cellAt(x, y), here = x === view.you.X && y === view.you.Y;
    if (here && chosen?.walking && chosen.x === x && chosen.y === y) { chosen = null; mapHint(""); } // Arrived.
    if (observed.in_sight && observed.ground === "floor" && !here) {
      // A click picks the square, shaded with a note to press Enter; Enter
      // walks there, so a stray click never moves anyone (owner, 26
      // December 2026, keeping 23 December's click then Enter).
      cell.addEventListener("pointerdown", () => { if (!cell.onclick) pickSquare(x, y); }); // With something on it, the click is for that.
      if (chosen && chosen.x === x && chosen.y === y && chosen.floor === view.floor) cell.classList.add("chosen");
    }
    const stairs = (observed.things || []).find(t => t.kind === "stairs");
    if (stairs && hasTerminal && !here) {
      // From further off, the stairs offer both: walk up (or down), or walk
      // over to them (owner, 23 December 2026).
      cell.classList.add("closer");
      cell.title = stairs.name + ": click to walk " + stairs.detail + " or over";
      cell.onclick = () => { if (!blocked() && mapCanSelect()) stairsChoice(x, y, stairs); };
      return;
    }
    if (stairs && hasTerminal && (observed.things || []).some(t => t.detail === "you")) {
      // Standing on the stairs, one click takes them: walk there, then click (owner, 22 December 2026).
      cell.classList.add("closer");
      cell.title = stairs.name + ": click to take them";
      cell.onclick = () => { if (!blocked() && mapCanSelect()) run(stairs.detail); };
      return;
    }
    if (!hasTerminal) return;
    if (observed.way_out) {
      // Picked with a click and done with Enter, like everything on the map
      // (owner, 26 December 2026), so a stray click never leaves the house.
      cell.classList.add("closer");
      cell.title = "Way out: click, then Enter, to go out";
      const look = (view.looks || []).find(l => l.x === x && l.y === y) || {text: "Way out", things: []};
      cell.onclick = () => { if (!blocked() && mapCanSelect()) fillCommand(look, [{label: "go out // step outside", value: "go out"}]); };
    } else if (observed.building) buildingClick(view, cell, observed.building);
  }));
  for (const b of view.beyond || []) { // Fronts and roofs past the street's own squares.
    const cell = cellAt(b.x, b.y);
    if (cell && hasTerminal) buildingClick(view, cell, b);
  }
  centerPlayer();
  drawYou(view);
  const paragraphs = [];
  const lines = groupEggs((view.marked || view.text).split("\n").filter(line => line && !/^You carry (?:the|an?) /.test(line))); // What's carried is told above.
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
  el("observation").scrollTop = el("around").scrollTop = 0;
}

// A house or shop is clicked as its front door is.
function buildingClick(view, cell, building) {
  let look;
  view.squares.forEach((row, y) => row.forEach((s, x) => {
    if ((s.things || []).some(t => t.ref === building.door)) look = (view.looks || []).find(l => l.x === x && l.y === y);
  }));
  if (!look) return;
  cell.classList.add("closer");
  cell.onclick = () => { if (!blocked() && mapCanSelect()) fillCommand(look); };
}

// The mouse: resting on a square says what's plainly there, in one line that's
// replaced as the pointer moves and costs no time. A click opens what can be
// done with it, from the terminal's own menu, and opening costs no time either.
// "What's near me" does the same without a mouse.
let resting = 0;
function mouseOverMap(rows, looks) {
  const line = el("map-look");
  clearTimeout(resting);
  line.hidden = true;
  for (const look of looks) {
    const cell = cellAt(look.x, look.y);
    if (!cell) continue;
    cell.onpointerenter = event => {
      if (event.pointerType !== "mouse") return;
      clearTimeout(resting);
      resting = setTimeout(() => { line.textContent = look.text; line.hidden = false; }, 500);
    };
    cell.onpointerleave = () => { clearTimeout(resting); line.hidden = true; };
    if (hasTerminal && look.things?.length) {
      cell.classList.add("closer");
      cell.onclick = () => { if (mapCanSelect()) fillCommand(look); };
      continue;
    }
    const closer = look.examine || []; // Without a terminal there's only looking closer.
    if (!closer.length) continue;
    cell.classList.add("closer");
    const examine = c => startTurn("examine", c.target, undefined, "examine " + c.label);
    cell.onclick = () => {
      if (busy || pending || menuUpFront()) return;
      if (closer.length === 1) return examine(closer[0]);
      // Several things share the square, so ask which. Asking costs nothing.
      showStory(playText);
      actLevel("Look closer at", []);
      for (const c of closer) {
        const button = document.createElement("button");
        button.textContent = [c.tag, c.label].filter(Boolean).join(" ");
        button.onclick = () => { actDialog.close(); examine(c); };
        actList.append(button);
      }
      showMenu();
      actList.firstElementChild?.focus({preventScroll: true});
    };
  }
}

function showConversation(option) {
  const menu = el("conversation");
  menu.replaceChildren();
  if (!option) return;
  const heading = document.createElement("strong");
  heading.textContent = "Talk to " + option.label;
  menu.append(heading);
  // Lines in a submenu, such as “Tell them about…”, fold under its name.
  const groups = new Map();
  for (const choice of option.lines) {
    const button = document.createElement("button");
    button.textContent = choice.Words;
    button.onclick = () => startTurn("speak", option.target, choice.Line, "say “" + choice.Words + "” to " + option.label);
    if (!choice.Group || option.lines.filter(c => c.Group === choice.Group).length < 2) {
      menu.append(button);
      continue;
    }
    if (!groups.has(choice.Group)) {
      const details = document.createElement("details");
      const summary = document.createElement("summary");
      summary.textContent = choice.Group;
      details.append(summary);
      menu.append(details);
      groups.set(choice.Group, details);
    }
    groups.get(choice.Group).append(button);
  }
  const close = document.createElement("button");
  close.textContent = "Leave conversation";
  close.onclick = () => menu.replaceChildren();
  menu.append(close);
}

// What each control is for, shown when the mouse rests on it.
const tips = {
  approach: "Walk to something or someone you can see",
  go_into: "Walk to a place in town and go inside",
  speak: "Talk to someone close by",
};
let hasTerminal = false;
let lastView = null;
let menuShown = "";   // The menu as last drawn: drawn again only when it has changed, so an open list stays open.
let menuRead = 0;

const plain = label => label.split(" // ")[0].replace(/^\d+\. /, ""); // No typing hints or numbers: a press is enough.

function blocked() {
  if (gameEnded || starting) return true;
  if (!busy && !pending) return false;
  el("status").textContent = pending && !busy ? "The last turn didn't go through: retry it first." : "One moment: the last turn is still going.";
  return true;
}

function picker(title, tip, choices, pick) {
  const select = document.createElement("select");
  select.setAttribute("aria-label", title);
  select.title = tip;
  select.add(new Option(title, ""));
  choices.forEach((c, i) => select.add(new Option(c, String(i))));
  select.onchange = () => {
    const picked = select.value;
    select.value = ""; // Back to its title, whether or not the turn can go now.
    if (picked && !blocked()) pick(Number(picked));
  };
  return select;
}

function drawActions(view, walking = false) {
  lastView = view;
  const home = (view.options || []).some(o => o.key === "go_home");
  el("go-home").disabled = !home || gameEnded;
  if (hasTerminal) {
    if (!walking) return refreshMenu(true, sideMenu); // The next step would replace these choices immediately.
    return;
  }
  drawWalks(view);
  // The standalone page has no terminal menu for one step or a wait.
  const steps = ["north", "east", "south", "west", "wait"];
  el("actions").append(picker("One step or wait…", "Move one square or wait here",
    steps.map(key => key === "wait" ? "Wait" : "Walk " + key), i => act(steps[i])));
  const options = view.options || [], people = options.filter(o => o.key === "speak");
  if (people.length) el("actions").append(picker("Talk to…", tips.speak, people.map(o => o.label), i => showConversation(people[i])));
  showConversation(options.find(o => o.key === "speak" && o.target === view.listener));
}
el("go-home").onclick = () => { if (!blocked()) startTurn("go_home", undefined, undefined, "go home"); };

function drawWalks(view) {
  const panel = el("actions");
  panel.replaceChildren();
  for (const [key, title, said] of [["approach", "Walk to…", "walk to "], ["go_into", "Go into…", "go into "]]) {
    const choices = (view.options || []).filter(o => o.key === key);
    if (!choices.length) continue;
    panel.append(picker(title, tips[key], choices.map(o => o.count > 1 ? o.label + " ×" + o.count : o.label),
      i => startTurn(key, choices[i].target, undefined, said + choices[i].label)));
  }
}

// The panel is the terminal's own menu, read again after every turn and
// whenever the terminal prints something. What can be done is worked out in one
// place, so the two never offer different things or hold different
// conversations (the owner's playtest, 19 December 2026).
async function refreshMenu(turned, path, tree) {
  if (!hasTerminal || gameEnded || starting) return;
  const reading = ++menuRead;
  try {
    tree ??= await (await request("/menu")).json();
  } catch (err) {
    return; // The main loop says when the game has stopped answering.
  }
  if (reading !== menuRead) return; // A later look draws its own.
  const wasWorking = !!gameTree[0]?.shiftTitle;
  if (!tree[0]?.shiftTitle) clockShift = "";
  gameTree = tree;
  playText = replyOnly(playText, tree);
  showExchange(tree);
  if (wasWorking && !tree[0]?.shiftTitle && docked && !busy && actDialog.classList.contains("on-shift")) {
    showStory(playText);
    showAct(tree, true);
  }
  if (windowView?.game && windowTab === "game") drawGame(windowView.game);
  // A walk can finish before the map catches up. The buttons already
  // reflect the new position. A late map update must not close their list.
  const shown = JSON.stringify(tree);
  if (shown === menuShown) return;
  menuShown = shown;
  if (!docked && !busy && (wasWorking || !turned || !el("end-talk").hidden || tree.some(item => item.ends))) showStatus(playText);
  drawMenu(tree, path);
}

// The list at path in a fresh menu, shown as if it had been opened step by
// step: after a setting is changed, there may be another to change.
function reopen(items, path, show, title = "", back, gone = []) {
  const item = items.find(i => i.items && titleOf(i) === path[0]);
  if (!item) return show(title, items, back, gone);
  reopen(item.items, path.slice(1), show, item.sure || titleOf(item), () => show(title, items, back, gone), [...gone, path[0]]);
}

function playChoices(tree) {
  if (!tree.some(item => item.quick)) return tree;
  // The terminal owns the order. The page already has Settings in its header.
  return tree.filter(item => titleOf(item) !== "Settings");
}

function drawMenu(tree, path = []) {
  const ends = tree.find(item => item.ends);
  const asked = ends && !tree.some(item => item.act);
  const wasHere = el("conversation").contains(document.activeElement) || el("end-talk") === document.activeElement;
  const talking = !el("end-talk").hidden;
  el("do-title").textContent = workHeading(tree) || (asked ? ends.ends : "Go, talk, do");
  el("end-talk").hidden = !asked;
  el("conversation").replaceChildren();
  el("talk-reply").replaceChildren();
  if (asked) {
    el("end-talk").textContent = ends.label;
    el("end-talk").onclick = () => run(ends.value);
    el("actions").replaceChildren();
    for (const item of tree) if (item !== ends) el("conversation").append(asButton(item));
    if (!talking) el("do-title").scrollIntoView({block: "nearest"});
    if (wasHere || !talking && document.activeElement === document.body) el("do-title").focus({preventScroll: true});
    return;
  }
  if (wasHere) el("do-title").focus({preventScroll: true});
  if (!tree.some(item => item.quick)) { // A hand of cards, a match, a job's next step: only these answer it.
    el("actions").replaceChildren();
    // Preserve the same order as the large map, especially Leave last.
    for (const item of tree) {
      const button = item.items
        ? noteButton(item.label, () => panelLevel(titleOf(item), item.items, () => drawMenu(tree)))
        : asButton(item);
      el("actions").append(button);
    }
    return;
  }
  reopen(playChoices(tree), path, panelLevel);
}

// One level of the menu as buttons, each with a few words on what it does.
// Opening an entry shows what's in it, with the way back first.
function panelLevel(title, items, back, path = []) {
  sideMenu = powersPath(path);
  const goBack = () => {
    back();
    el("actions").firstElementChild?.focus({preventScroll: true});
  };
  const buttons = items.map(item => item.value === "back" && back ? noteButton(item.label, goBack) : item.items || item.ask ? noteButton(item.label, () => {
    if (item.items) panelLevel(item.sure || plain(item.label).replace(/…$/, ""), item.items, () => panelLevel(title, items, back, path), [...path, titleOf(item)]);
    else { showMenu(); askWords(item, () => actDialog.close()); }
    if (item.items) el("actions").firstElementChild?.focus({preventScroll: true});
  }) : noteButton(item.label, () => choose(item.value, returnPath(item, path))));
  buttons.forEach((button, i) => shiftCue(button, items[i]));
  const cancel = items.findIndex(item => item.value === "back");
  if (back && cancel >= 0) buttons[cancel].dataset.back = "";
  if (back && cancel < 0) {
    const button = noteButton("← Back", goBack);
    button.className = "back";
    buttons.unshift(button);
  }
  el("do-title").textContent = title || "Go, talk, do";
  el("actions").replaceChildren(...buttons);
  el("actions").parentElement.scrollTop = 0;
  el("do-title").scrollIntoView({block: "nearest"});
}

function buttonInk(button, item) {
  const role = colourNames[item.ink];
  if (role) button.classList.add("t-" + role);
  return button;
}

function shiftCue(button, item) {
  buttonInk(button, item);
  if (!item.reminder) return;
  button.dataset.shift = item.reminder;
  if (item.quick) {
    button.append(Object.assign(document.createElement("span"), {className: "shift-note", textContent: "Shift due"}));
  }
}

function noteButton(label, press) {
  const button = document.createElement("button"), note = label.split(" // ")[1];
  button.append(withFaces(plain(label)));
  if (note) button.append(Object.assign(document.createElement("small"), {textContent: "// " + note}));
  button.onclick = press;
  return button;
}

function walkFor(line) {
  const said = {approach: "walk to ", go_into: "go into ", go_home: "go home"};
  const bare = words => words.replace(/\bthe /g, "");
  const offered = (lastView?.options || []).find(o => said[o.key] && bare(said[o.key] + (o.key === "go_home" ? "" : o.label)) === bare(line));
  if (offered) return offered;
  // A place known from before, out of sight: walked a step at a time too, so
  // the map follows and the walk stops for what happens on the way (owner,
  // 23 December 2026). The same reference the terminal's go into gives it.
  const place = /^(?:go into|enter) (?:the )?(.+)$/.exec(line.trim())?.[1];
  if (!place || !hasTerminal) return undefined;
  const id = ({"shop": "workplace"})[place] || place.replace(/ /g, "-").replace(/['’]/g, "");
  return {key: "go_into", target: "town/" + id, label: place};
}

// A walk goes a step at a time here, so the map follows it and it can be
// stopped. Anything else is the terminal's command.
function choose(line, stay) {
  if (blocked()) return;
  const walk = walkFor(line);
  if (walk) startTurn(walk.key, walk.target, undefined, line);
  else run(line, stay);
}

function asButton(item) {
  if (item.items) { // Lines in a submenu, such as “Tell them about…”, fold under its name.
    const details = document.createElement("details"), summary = document.createElement("summary");
    summary.textContent = plain(item.label);
    details.append(buttonInk(summary, item), ...item.items.map(asButton));
    return details;
  }
  if (item.back) { // A word to flip: the button flips it on, ‹ back.
    const back = noteButton("‹", () => run(item.back));
    back.setAttribute("aria-label", "The word before");
    const row = document.createElement("span");
    row.className = "flip";
    row.append(back, buttonInk(noteButton(item.label, () => run(item.value)), item));
    return row;
  }
  return buttonInk(noteButton(item.label, () => run(item.value)), item);
}

// One command, as if typed. It gives back what the terminal printed, once the
// command is finished: the loop answers for the menu only then.
async function command(line, label) {
  const after = (await (await request("/terminal?after=" + transcriptEnd)).json()).end;
  const choice = gameTree.find(item => item.value === line);
  beginPlayReply(after, label || (choice ? plain(choice.label) : line));
  await request("/command", {method:"POST", headers:{"Content-Type":"application/json"}, body:JSON.stringify(line)});
  const tree = await (await request("/menu")).json();
  const chunk = await (await request("/terminal?after=" + after)).json();
  playText = replyOnly(chunk.text, tree);
  const reply = uncoloured(playText);
  playEnd = chunk.end;
  return {tree, reply};
}

// What came of a command. An answer about how to play stays by the buttons it
// speaks of; a long one otherwise is in the terminal beside them.
function tell(line, reply) {
  if (line.startsWith("how to play")) {
    el("talk-reply").textContent = reply;
    el("talk-reply").scrollIntoView({block: "nearest"});
  } else showStatus(playText);
}

// Keep old choices as text only and outside the live region. While a
// long action runs, keep the reader's place if they scrolled back.
function beforeReply(target) {
  const pane = target.parentElement;
  const at = pane.scrollTop;
  const follow = at + pane.clientHeight >= pane.scrollHeight - 2;
  const fresh = pane.turn !== recent.earlier.at(-1);
  pane.turn = recent.earlier.at(-1);
  const label = command => command ? "> " + command : "";
  if (fresh) pane.querySelector(".earlier").replaceChildren(...recent.earlier.map(({command, reply}) => {
    const turn = document.createElement("div");
    const heading = document.createElement("div");
    heading.className = "past-command";
    heading.textContent = label(command);
    turn.append(heading, coloured(reply, false));
    for (const link of turn.querySelectorAll("a")) link.replaceWith(link.textContent);
    return turn;
  }));
  const heading = pane.querySelector(".current-command");
  heading.textContent = label(recent.command);
  return top => {
    if (top) pane.scrollTop = heading.offsetTop;
    else if (fresh || follow) pane.scrollTop = pane.scrollHeight;
    else pane.scrollTop = at;
  };
}

function showStatus(text, top = false) {
  const status = el("status");
  const finish = beforeReply(status);
  status.replaceChildren(coloured(text, false));
  finish(top);
}

async function run(line, stay) {
  if (blocked()) return;
  busy = true;
  el("status").textContent = "One moment…"; // Straight away, so a second's work never looks like nothing happening.
  // A long wait in a full town takes a while to play out. Say so, and don't
  // let anything be pressed meanwhile.
  const fight = stay?.[0] === "Fight";
  const fromActions = stay && el("actions").contains(document.activeElement);
  const slow = setTimeout(() => { el("status").textContent = "Time is passing…"; }, 1500);
  for (const b of document.querySelectorAll("#actions button, #conversation button")) b.disabled = true;
  try {
    const {tree, reply} = await command(line);
    const asked = tree.some(item => item.ends);
    menuShown = ""; // Draw it whatever it was: the same lines can follow a new reply.
    const scroll = el("actions").parentElement;
    const at = scroll.scrollTop;
    await refreshMenu(true, stay || undefined, tree);
    if (stay) scroll.scrollTop = fight ? 0 : at; // The same place in the same list.
    // Replacing the buttons drops keyboard focus on the map. Keep Escape
    // and the arrows in the list unless the player has moved on.
    if (fromActions && !asked && document.activeElement === document.body) {
      const next = fight ? el("do-title") : el("actions").querySelector("button:enabled");
      next?.focus({preventScroll:true});
    }
    clearTimeout(slow);
    el("status").textContent = "";
    if (!asked && fight) {
      showStatus(playText, true);
    } else tell(line, reply);
  } catch (err) {
    el("status").textContent = err.message;
    menuShown = "";
    refreshMenu(true);
  } finally {
    clearTimeout(slow);
    busy = false;
  }
  wake();
}

let stopWalking = false;
let letGo = false; // Something stopped a held key's walk: it has to be pressed again.
el("stop").onclick = () => { stopWalking = true; };

function startTurn(key, target, line, label) {
  if (!busy && !pending) submit({id:crypto.randomUUID(), key, target, line, label});
}

async function submit(turn) {
  replied = false; // A walk moves on from what a command said.
  if (busy) return;
  busy = true;
  if (turn !== pending) beginPlayReply(transcriptEnd, turn.label || turn.key.replaceAll("_", " "));
  stopWalking = false;
  let met = "", paused = false;
  const journey = ["approach","go_into","go_home"].includes(turn.key);
  el("retry").hidden = true;
  el("keep-going").hidden = true;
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
      const walking = journey && view.continue && !view.listener && !stopWalking;
      draw(view, walking);
      drawActions(view, walking);
      if (!hasTerminal) playText = view.message || "";
      showStatus(playText || view.message || "");
      if (docked && view.message && !playText) showStory(view.message);
      pending = null;
      if (view.listener) {
        letGo = true;
        // They're playing on the map, so the one who came up is answered there.
        if (hasTerminal && el("field").contains(document.activeElement)) met = view.message || " ";
      }
      paused = journey && (view.paused || (stopWalking && view.continue && !view.listener));
      if (!journey || !view.continue || view.listener || stopWalking) break;
      turn = {...turn, id:crypto.randomUUID(), after:view.turns};
    }
  } catch (err) {
    letGo = true;
    el("status").textContent = err.message;
    if (docked && turn.key === "teleport") showStory(err.message);
    el("retry").hidden = !pending;
  } finally {
    busy = false;
    el("stop").hidden = true;
  }
  if (paused) { // Stopped for something on the way: go on, or stay (owner, 23 December 2026).
    el("keep-going").hidden = false;
    el("keep-going").onclick = () => { el("keep-going").hidden = true; startTurn(turn.key, turn.target, undefined, turn.label); };
  }
  if (met && !menuUpFront()) openAct(undefined, undefined, met.trim());
}

// The square picked on the map, to walk to with Enter.
let chosen = null;
el("teleport").onclick = () => {
  if (blocked() || !mapCanSelect() || !lastView?.electric) return;
  if (!chosen || chosen.walking) {
    mapHint("Pick a clear square in sight, then choose Teleport here.");
    return;
  }
  const {x, y} = chosen;
  clearSquare();
  startTurn("teleport", "square/" + x + "/" + y, undefined, "Teleport here");
};
function clearSquare() {
  el("teleport").textContent = "Teleport";
  chosen = null;
  for (const old of document.querySelectorAll("#map .chosen")) old.classList.remove("chosen");
  mapHint("");
}
function pickSquare(x, y) {
  if (blocked() || !mapCanSelect()) return;
  if (actDialog.open && (!docked || actLook)) closeMenu();
  fills++;
  clearFill(); // Whatever was clicked before is let go.
  chosen = {x, y, floor: lastView?.floor};
  for (const old of document.querySelectorAll("#map .chosen")) old.classList.remove("chosen");
  cellAt(x, y)?.classList.add("chosen");
  el("teleport").textContent = "Teleport here";
  mapHint(lastView?.electric ? "Choose Teleport here or press Enter to walk." :
    lastView?.flying ? "Press Enter to fly there." : "Square picked. Press Enter to walk to it.");
  el("field").focus({preventScroll: true});
}
// fillCommand puts what can be done with a clicked person or thing into the
// command box, unsent (owner, 26 December 2026): Tab goes to the next choice,
// Shift+Tab back, Enter sends it, and Escape or another click clears it, so
// nothing has to be deleted by hand. Typing replaces it. Every level alike.
let filledAt = null; // The turn a click filled the box on, while it's still there.
function clearFill() {
  filledAt = null;
  const input = el("command");
  if (menu && menu[menuAt] && input.value === menu[menuAt].label) {
    input.value = "";
    stopBrowsing();
  }
  if (!chosen) mapHint("");
}
// What someone clicking most likely wants comes first: a word with a person,
// the way into a place, then the rest as the menu has it. A closer look, and a
// fight, are never the first thing Enter does if there's anything else.
function likely(choice) {
  const order = [/^talk to /, /^(go into|enter|go home|go out)\b/, /^introduce yourself/, /^(open|take|pick up) /, /^(go to the|wash)\b/i];
  const at = order.findIndex(o => o.test(choice.value || choice.label));
  if (at >= 0) return at;
  return /^attack /.test(choice.value || choice.label) ? 9 : /^examine /.test(choice.value || "") ? 7 : /^discreetly /.test(choice.value || "") ? 8 : 6;
}
const bareWords = words => (words || "").toLowerCase().replace(/\bthe /g, "");
let fills = 0; // Of clicks close together, only the last fills the box.
async function fillCommand(look, first = []) {
  if (blocked()) return;
  clearSquare();
  if (!el("command").offsetParent || besideMap !== "terminal") {
    openAct(undefined, {...look, first}); // The command box is away, so what can be done is listed instead.
    return;
  }
  const input = el("command"), mine = ++fills;
  clearFill();
  let tree = [];
  try {
    tree = await (await request("/menu")).json();
  } catch (err) {
    tree = [];
  }
  if (mine !== fills) return;
  // Others on the square before oneself, and only what can be done now.
  const others = look.things.filter(name => name !== "you");
  const choices = [];
  const add = more => {
    for (const c of more) if (!choices.some(have => c.value && bareWords(have.value) === bareWords(c.value))) choices.push(c);
  };
  for (const name of others) {
    const about = aboutThings(tree, [name]).flatMap(a => a.items);
    const near = lastView?.squares[lastView.you.Y]?.[lastView.you.X]?.things?.some(t => t.name === name);
    if (!near && !about.some(c => bareWords(c.value) === bareWords("walk to " + name))) about.push({label: "walk to " + name, value: "walk to " + name});
    add(about.map((c, i) => [likely(c), i, c]).sort((a, b) => a[0] - b[0] || a[1] - b[1]).map(c => c[2]));
  }
  add(squareTalk(tree, lastView, look));
  // The way out, after a word with whoever is standing in it.
  let at = 0;
  while (/^talk to /.test(choices[at]?.value || "")) at++;
  choices.splice(at, 0, ...first);
  if (look.things.includes("you")) add(aboutThings(tree, ["you"]).flatMap(a => a.items));
  // Never prefill a gift under a walking key, even with the terminal visible.
  if (choices.some(c => /^(give|gift) .+ to /i.test(c.sure || ""))) {
    openAct(undefined, {...look, first});
    return;
  }
  if (!choices.length) {
    clearFill();
    mapHint("There's nothing to do with that just now.");
    return;
  }
  menu = choices, menuAt = 0, menuUp = [];
  draft = "";
  filledAt = turns;
  sayChoice(input);
  input.focus({preventScroll: true});
  input.select();
}
// mapHint shows a line under the map, or hides it with none.
function mapHint(text) {
  const hint = el("map-hint");
  if (!hint) return;
  hint.textContent = text || "";
  hint.hidden = !text;
}
function walkToSquare(x, y, label = "walk over there", mark = false) {
  chosen = null;
  el("teleport").textContent = "Teleport";
  if (lastView?.flying) label = label.replace(/^walk /, "fly ");
  mapHint(mark ? (lastView?.flying ? "Flying to the picked square." : "Walking to the picked square.") : "");
  if (mark) {
    // The square walked to stays outlined until they get there (owner, 26
    // December 2026).
    chosen = {x, y, floor: lastView?.floor, walking: true};
    for (const old of document.querySelectorAll("#map .chosen")) old.classList.remove("chosen");
    cellAt(x, y)?.classList.add("chosen");
  }
  return submit({id: crypto.randomUUID(), key: "approach", target: "square/" + x + "/" + y, label});
}
function stairsChoice(x, y, stairs) {
  clearSquare();
  ++actRevision;
  showStory(playText);
  actLevel(stairs.name, []);
  const way = stairs.detail === "up" ? "Walk up" : "Walk down";
  for (const [label, press] of [[way, async () => {
    await walkToSquare(x, y, "walk to the " + stairs.name);
    const you = lastView?.you;
    if (you && you.X === x && you.Y === y) run(stairs.detail);
  }], ["Walk over", () => walkToSquare(x, y, "walk to the " + stairs.name)]]) {
    const button = document.createElement("button");
    button.textContent = label;
    button.onclick = () => { closeMenu(); press(); };
    actList.append(button);
  }
  showMenu();
  actList.firstElementChild?.focus({preventScroll: true});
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
    if (busy || pending || view.turns < turns) return;
    turns = view.turns;
    applyStyle();
    draw(view);
    drawActions(view);
  } catch (err) {
    if (err.status !== 410) lostTouch(err);
    return;
  }
  inTouch();
}

// When the game stops, closed or quit in the terminal, every look fails.
// Say so once, look again less and less often, and after a while stop and
// offer a button, instead of asking twice a second for ever.
let failures = 0;
function lostTouch(err) {
  failures++;
  el("status").textContent = failures >= givingUp
    ? "The game has stopped: its terminal was probably closed. Start the game again, then press Reconnect."
    : "The game isn't answering. Trying again…";
  el("reconnect").hidden = failures < givingUp;
}
function inTouch() {
  if (failures) el("status").textContent = "";
  failures = 0;
  el("reconnect").hidden = true;
}
const givingUp = 6;
function pause() { // 0.7 seconds while in touch; then 1, 2, 4, 8 and 15.
  return failures ? Math.min(15000, 1000 * 2 ** (failures - 1)) : 700;
}

el("retry").onclick = () => { if (pending) submit(pending); };
// Act reads the terminal menu on opening and after each choice. The next
// prompt can be a reply, a clarification, or a fresh set of actions.
const actDialog = el("act-dialog");
// Beside the big map the commands stand in the page, docked: always there,
// and never in the way of the map, so closing one goes back to the whole list.
let docked = false;
const menuUpFront = () => actDialog.open && !docked;
// Play sits beside or below the map. Another click can change its subject,
// but never discard words being written or a question awaiting an answer.
const mapCanSelect = () => !actDialog.open || (el("act-ask").hidden && !actEnds);
function closeMenu() {
  if (docked) showCommands();
  else actDialog.close();
}
const actList = el("act-list");
const actReply = el("act-reply");
let actRevision = 0;
let mapMenu = [], sideMenu = [];
// Only carry the powers list across map moves, never a target or confirmation.
function powersPath(path) {
  const end = path.findIndex(t => t === "Combat and magic" || t === "Movement powers" || t === "Fight");
  return end < 0 ? [] : path.slice(0, end + 1);
}
const titleOf = item => plain(item.label).replace(/…$/, ""); // Without its hint.
const actBack = back => { el("act-back").hidden = !back; el("act-back").onclick = back; };
el("act-close").onclick = () => closeMenu();
// On smaller layouts the same controls live inside Play, in document flow.
actDialog.onclose = () => { if (!actDialog.open) ++actRevision; };
function showMenu() {
  if (hasTerminal && main.classList.contains("big-map") && matchMedia("(min-width: 901px)").matches && !main.classList.contains("no-menu")) {
    setBeside("commands", false);
    return;
  }
  el("play").prepend(actDialog);
  if (!actDialog.open) actDialog.show();
  if (matchMedia("(max-width: 900px)").matches) document.querySelector('.sections [aria-controls="play"]').click();
  actDialog.scrollIntoView({block:"nearest"});
}
actDialog.onkeydown = event => {
  if (event.key === "Escape") { // A dialog in the page doesn't do this by itself.
    event.preventDefault();
    if (el("act-back").hidden) closeMenu();
    else el("act-back").click();
    return;
  }
  browseButtons(event, actDialog);
};

// The small Play panel and the big map use the same keys. Once a menu has
// focus, an arrow must never send a walking command to the town.
el("do").onkeydown = event => {
  if (event.key === "Escape") {
    const back = el("actions").querySelector(".back") || el("actions").querySelector("button[data-back]");
    if (back) {
      event.preventDefault();
      back.click();
    }
    return;
  }
  browseButtons(event, el("do"));
};

function browseButtons(event, panel) {
  if (!["ArrowUp","ArrowDown"].includes(event.key) || event.altKey || event.ctrlKey || event.metaKey ||
      event.target.closest("textarea,input,select,.recent")) return;
  event.preventDefault();
  const buttons = [...panel.querySelectorAll("button:enabled,summary")].filter(b => b.offsetWidth && b.getClientRects().length);
  if (!buttons.length) return;
  const at = buttons.indexOf(document.activeElement);
  const down = event.key === "ArrowDown";
  const next = at < 0 ? (down ? 0 : buttons.length - 1) : (at + (down ? 1 : -1) + buttons.length) % buttons.length;
  buttons[next].focus();
}

function actLevel(title, choices, back, path = [], quiet = false) {
  mapMenu = powersPath(path);
  el("act-title").textContent = workHeading(choices) || title;
  const finishing = actDialog.classList.contains("on-shift") && !choices[0]?.shiftTitle;
  const readingEnd = actReply.parentElement.scrollTop + actReply.parentElement.clientHeight >= actReply.parentElement.scrollHeight - 2;
  actDialog.classList.toggle("on-shift", !!choices[0]?.shiftTitle);
  if (finishing && readingEnd) actReply.parentElement.scrollTop = actReply.parentElement.scrollHeight;
  actList.replaceChildren();
  const add = (label, select) => actList.append(noteButton(label, select));
  const here = () => actLevel(title, choices, back, path);
  el("act-ask").hidden = true;
  for (const item of choices) {
    add(item.label, () => {
      if (item.ask) askWords(item, here);
      else if (item.items) actLevel(item.sure || titleOf(item), item.items, here, [...path, titleOf(item)]);
      else if (item.value === "back" && back) back();
      else if (walkFor(item.value)) { closeMenu(); choose(item.value); } // To be watched on the map.
      else openAct(item.value, actLook, "", returnPath(item, path), plain(item.label));
    });
  }
  [...actList.children].forEach((button, i) => shiftCue(button, choices[i]));
  actBack(back || (docked && actLook ? closeMenu : null));
  if (docked) el("commands").scrollTop = 0;
  actList.parentElement.scrollTop = 0;
  if (!quiet) actList.firstElementChild?.focus({preventScroll:true}); // Quietly, the keys stay with the map.
}

// Only the player's own words are typed, such as a letter: a box opens for them.
function askWords(item, back) {
  el("act-title").textContent = titleOf(item);
  showStory(playText);
  actList.replaceChildren();
  actBack(back);
  el("act-ask-label").textContent = item.ask;
  el("act-words").value = "";
  el("act-ask").hidden = false;
  el("act-ask").onsubmit = event => {
    event.preventDefault();
    const words = el("act-words").value.replace(/\s+/g, " ").trim();
    if (!words) return;
    el("act-ask").hidden = true;
    openAct(item.value + words, actLook);
  };
  el("act-words").focus();
}
el("act-words").onkeydown = event => { // Enter sends, as at the terminal.
  if (event.key === "Enter" && !event.shiftKey && !event.isComposing) { event.preventDefault(); el("act-ask").requestSubmit(); }
};

// The pop-up shows everything nearby, or, opened by a click on the map, what
// can be done with the things on that square. Both are parts of the terminal's
// menu, so whatever is chosen happens there, and is told there too.
let actLook = null;   // The square clicked, or null.
let actEnds = "";     // What ends the question shown, if one is.
async function openAct(line, look, said = "", path = [], label = "") {
  if (blocked()) return;
  if (typeof line === "string" && look?.first?.length) look = look.things.length ? {...look, first: []} : null; // The way out's been taken.
  const revision = ++actRevision, at = path.length ? actList.parentElement.scrollTop : 0;
  actLook = look || null;
  actList.replaceChildren();
  actBack(null);
  el("act-ask").hidden = true;
  if (line === undefined) el("act-title").textContent = look ? look.text : "What's near me";
  else if (path[0] === "Fight") el("act-title").textContent = "Fight";
  actReply.textContent = line === undefined && said ? said : "One moment…"; // Never a blank box while it loads.
  if (!actDialog.open || !docked) showMenu();
  try {
    let tree;
    if (typeof line === "string") {
      busy = true;
      replied = true;
      const done = await command(line, label).finally(() => { busy = false; });
      wake();
      menuShown = "";
      refreshMenu(true, undefined, done.tree);
      if (revision !== actRevision) return;
      if (line === actEnds && !done.tree.some(item => item.ends)) {
        closeMenu();
        showStatus(playText);
        return;
      }
      tree = done.tree;
      showStory(playText || (line === "pause shift" ? "Shift paused." : ""), false);
      if (playText.includes("Someone wants a word")) actReply.parentElement.scrollTop = actReply.parentElement.scrollHeight;
      if (look) await follow(); // What's there now, not before the turn.
    } else {
      tree = await (await request("/menu")).json();
      if (revision === actRevision) showStory(said || playText);
    }
    if (revision !== actRevision) return;
    showAct(tree, typeof line !== "string" && !look && said !== "", path);
    if (path[0] === "Fight" && !actEnds && !actLook) {
      el("act-title").focus({preventScroll:true});
    } else if (at) actList.parentElement.scrollTop = at;
  } catch (err) {
    if (revision === actRevision) actReply.textContent = err.message;
  }
}

function showAct(tree, unasked, path = []) {
  const ends = tree.find(item => item.ends);
  actEnds = ends ? ends.value : "";
  if (ends) { // A conversation, or which of several is meant: only these answer it.
    actLevel(ends.ends, [...tree.filter(item => item !== ends), ends]);
    if (unasked) el("act-title").focus(); // A key meant for walking mustn't answer.
    return;
  }
  const local = tree.find(item => item.act);
  const whole = tree.some(item => item.quick); // Not a hand of cards or a job's next step.
  if (actLook && whole) {
    const about = aboutThings(tree, actLook.things);
    const first = [...(actLook.first || []), ...squareTalk(tree, lastView, actLook)]; // The way out, over whatever's in it.
    if (first.length) actLevel(actLook.text, [...first, ...about]);
    else if (about.length === 1) actLevel(titleOf(about[0]), about[0].items);
    else if (about.length) actLevel("Which one?", about);
    else {
      actLevel(actLook.text, []);
      actReply.textContent = "There's nothing you can do with that from here.";
      el("act-close").focus();
    }
    return;
  }
  if (docked && path[0] !== "Settings") {
    reopen(playChoices(tree), path, actLevel, "Play");
    return;
  }
  const choices = local ? [...local.items, {label: "All commands…", items: tree.filter(item => !item.act)}] : tree;
  reopen(choices, path, actLevel, local ? "What's near me" : "Choose");
}

// The menu's entries for these things, wherever they stand in it. The one
// thing in reach has its choices listed without a name over them.
function aboutThings(tree, things) {
  const found = new Map();
  const visit = items => {
    for (const item of items) {
      if (things.includes(item.of)) {
        // Only unwrap the target itself. An action such as sharing a song
        // needs its verb above the titles, even with one person in reach.
        const group = item.items && !item.sure && (item.of === "you" || item.items.every(child => child.of === item.of));
        if (!found.has(item.of)) found.set(item.of, {label: group ? item.label : item.of, ink: item.ink, items: []});
        found.get(item.of).items.push(...(group ? item.items : [item]));
      } else if (item.items) visit(item.items);
    }
  };
  visit(tree);
  return things.map(name => found.get(name)).filter(Boolean);
}

document.addEventListener("keydown", event => {
  if (event.defaultPrevented || menuUpFront() || event.target.closest?.("#act-dialog, #do")) return;
  if (event.target.closest("select,input,textarea,#scrollback") || el("credits").open || event.altKey || event.ctrlKey || event.metaKey) return;
  if (event.key.toLowerCase() === "e" && !event.repeat && hasTerminal) { event.preventDefault(); openAct(); return; }
  if (event.key.toLowerCase() === "i" && !event.repeat) { event.preventDefault(); openThings(); return; }
  if (event.key === " " && event.target.closest("button,summary")) return;
  const key = event.key.length === 1 ? event.key.toLowerCase() : event.key;
  if (Object.hasOwn(keys, key)) {
    event.preventDefault();
    if (!event.repeat) letGo = false;
    if (!event.repeat || keys[key] !== "wait" && !letGo) act(keys[key]); // Held down, it walks on.
  }
});
el("show-credits").onclick = () => el("credits").showModal();

// Zoom and the big map (tile-view.md, "Everything seen gets a tile", 4), for
// players who live on the map. The browser keeps them: they're how this page
// is shown, not part of the game.
const zooms = [0.5, 0.75, 1, 1.25, 1.5, 2, 2.5];
let zoom = zooms.indexOf(Number(localStorage.getItem("slop-map-zoom"))) >= 0 ? Number(localStorage.getItem("slop-map-zoom")) : 1;
function setZoom(step) {
  const at = zooms.indexOf(zoom);
  zoom = zooms[Math.max(0, Math.min(zooms.length - 1, at + step))];
  el("map").style.setProperty("--zoom", zoom);
  el("zoom-out").disabled = zoom === zooms[0];
  el("zoom-in").disabled = zoom === zooms[zooms.length - 1];
  localStorage.setItem("slop-map-zoom", String(zoom));
  centerPlayer();
}
function setBigMap(on) {
  document.querySelector("main").classList.toggle("big-map", on);
  el("big-map").setAttribute("aria-pressed", String(on));
  el("big-map").textContent = on ? "Small map" : "Big map"; // Says which it would give (owner, 23 December 2026).
  el("big-map").title = on ? "Give the terminal its half of the page back" : "Give the map most of the page";
  localStorage.setItem("slop-big-map", on ? "1" : "");
  applyBeside();
  centerPlayer();
}
// Beside the big map there's room for one of three: the terminal, the menu or
// every command. These buttons say which (owner, 26 December 2026: "it needs
// to switch between all 3").
const besides = ["commands", "terminal"];
let besideMap = localStorage.getItem("slop-beside") === "terminal" ? "terminal" : "commands";
function setBeside(which, refresh = true) {
  besideMap = which;
  localStorage.setItem("slop-beside", which);
  applyBeside(refresh);
  if (which === "terminal") el("scrollback").scrollTop = el("scrollback").scrollHeight;
}
function applyBeside(refresh = true) {
  const main = document.querySelector("main");
  for (const which of besides) {
    main.classList.toggle("beside-" + which, besideMap === which);
    el("beside-" + which).setAttribute("aria-pressed", String(besideMap === which));
  }
  // The commands stand in the page only where the buttons can be seen.
  const dock = besideMap === "commands" && hasTerminal && main.classList.contains("big-map") && !main.classList.contains("no-menu") && matchMedia("(min-width: 901px)").matches;
  if (dock === docked) return;
  if (actDialog.open) actDialog.close();
  docked = dock;
  if (!dock) showStatus(playText);
  el("commands").hidden = !dock;
  if (dock) {
    el("commands").append(actDialog);
    actDialog.show();
    if (refresh) showCommands(true);
  } else {
    actList.replaceChildren();
    actLook = null;
    document.body.append(actDialog);
  }
}
for (const which of besides) el("beside-" + which).onclick = () => { clearFill(); setBeside(which); };
matchMedia("(min-width: 901px)").addEventListener("change", applyBeside);
el("zoom-out").onclick = () => setZoom(-1);
el("zoom-in").onclick = () => setZoom(1);
el("big-map").onclick = () => setBigMap(el("big-map").getAttribute("aria-pressed") !== "true");
// Every command from the map: the terminal's whole menu, as "All commands…"
// in What's near me, opened in one press.
el("all-commands").onclick = () => { if (!blocked()) showCommands(); };
// Settings, in one press from the top of the page (owner, 28 December 2026).
el("settings").onclick = async () => {
  if (blocked()) return;
  const tree = await (await request("/menu")).json();
  const settings = tree.find(item => titleOf(item) === "Settings");
  if (!settings?.items) return;
  showMenu();
  ++actRevision;
  actLook = null;
  showStory(playText);
  actLevel("Settings", settings.items, closeMenu, ["Settings"]);
};
async function showCommands(quiet = false) {
  const revision = ++actRevision;
  actLook = null;
  if (!quiet || !actList.childElementCount) {
    actList.replaceChildren();
    actBack(null);
    el("act-ask").hidden = true;
    el("act-title").textContent = "Play";
    if (!playText && !recent.command) actReply.textContent = "One moment…";
  }
  if (!actDialog.open) showMenu();
  if (playText || recent.command) showStory(playText);
  try {
    const tree = await (await request("/menu")).json();
    if (revision !== actRevision) return;
    playText = replyOnly(playText, tree);
    showStory(playText);
    if (tree.some(item => item.ends)) { showAct(tree, false); return; } // A question waiting comes first.
    actEnds = "";
    if (quiet && mapMenu.length) {
      reopen(playChoices(tree), mapMenu, (title, choices, back, path) =>
        actLevel(title, choices, back, path, true), "Play");
    } else actLevel("Play", playChoices(tree), undefined, [], quiet);
  } catch (err) {
    if (revision === actRevision) actReply.textContent = err.message;
  }
}
el("field").addEventListener("keydown", event => {
  if (event.altKey || event.ctrlKey || event.metaKey) return;
  if (event.target.closest("button")) return;
  if (event.key === "Enter" && chosen && !blocked() && !menuUpFront()) { event.preventDefault(); walkToSquare(chosen.x, chosen.y, "walk over there", true); return; }
  if (event.key === "-" || event.key === "_") { event.preventDefault(); setZoom(-1); }
  if (event.key === "+" || event.key === "=") { event.preventDefault(); setZoom(1); }
});
setZoom(0);
setBigMap(localStorage.getItem("slop-big-map") === "1");
applyBeside();

const main = document.querySelector("main");
document.querySelector(".sections").onclick = event => {
  const button = event.target.closest("button");
  if (!button) return;
  main.dataset.panel = button.getAttribute("aria-controls");
  for (const tab of button.parentElement.children) tab.setAttribute("aria-pressed", String(tab === button));
  if (main.dataset.panel === "terminal") {
    el("scrollback").scrollTop = el("scrollback").scrollHeight;
    el("command").focus();
  }
  if (main.dataset.panel === "maps") centerPlayer();
};

// The transcript keeps to its end until the player scrolls away from it, even
// when it was filled while hidden or its letters change size.
let following = true;
function followEnd() {
  const log = el("scrollback");
  if (following) log.scrollTop = log.scrollHeight;
}
el("scrollback").onscroll = event => {
  const log = event.target;
  if (log.clientHeight) following = log.scrollHeight - log.scrollTop - log.clientHeight < 5;
};
new ResizeObserver(followEnd).observe(el("scrollback"));

// The font, text size and tips chosen in Settings (cmd/sloptown/font.go, tips.go).
const tipped = [...document.querySelectorAll("[title]")].map(button => [button, button.title]);
async function applyStyle() {
  try {
    const style = await (await request("/style")).json();
    setSound(style.sound === "on");
    document.documentElement.dataset.font = style.font || "usual";
    document.documentElement.dataset.size = style.size || "normal";
    document.documentElement.dataset.palette = style.palette || "kawaii"; // view.css
    for (const [button, tip] of tipped) style.tips === "off" ? button.removeAttribute("title") : button.title = tip;
    followEnd(); // Once now, and again when the new letters arrive.
    await document.fonts.ready;
    followEnd();
  } catch { /* A page with no terminal keeps the usual font. */ }
}

// A map printed in the terminal keeps letters of one width, whatever the font,
// or its squares wouldn't line up. Its lines are short marks with spaces
// between them, or have wide gaps.
const gridLine = line => /\S {3,}\S/.test(line) || /^\s*(\S{1,2}|\S*\*{3,}\S*)( +(\S{1,2}|\S*\*{3,}\S*)){2,}\s*$/.test(line); // A square holding many things runs longer: “****c”.
// The game's colours for names, speech and the rest (cmd/sloptown/paint.go)
// arrive as a terminal's codes. The words are the same without them.
const colourCode = /\x1b\[(\d+)m/;
const uncoloured = text => text.replace(/\x1b\[\d+m/g, "");
const colourNames = {32:"said", 33:"stop", 35:"type", 36:"who", 94:"where"};
// A face drawn in signs, such as a table being thrown, ends its line and has no
// words in it. It's kept in one piece, whatever the width: split over two lines
// it's only a scatter of signs (owner, 28 December 2026).
const drawnFace = /(^|[.!?…”}]) (?=\S)((?:(?!\p{L}*(?!oo)[a-z]{2}|\d\.)[^\n]){3,})$/gmu;
function withFaces(text) {
  const out = document.createDocumentFragment();
  let at = 0;
  for (const m of text.matchAll(drawnFace)) {
    if (!/[^\x20-\x7e]|[_^:;=<>]/.test(m[2])) continue;
    const from = m.index + m[1].length + 1;
    out.append(text.slice(at, from), Object.assign(document.createElement("span"), {className: "face", textContent: m[2]}));
    at = from + m[2].length;
  }
  out.append(text.slice(at));
  return out;
}
function coloured(text, plain) {
  const out = document.createDocumentFragment();
  const parts = text.split(colourCode);
  for (let i = 0; i < parts.length; i += 2) {
    const name = i && colourNames[parts[i - 1]];
    if (!parts[i]) continue;
    if (!name) { out.append(plain ? parts[i] : withFaces(parts[i])); continue; }
    const typed = name === "type" && /^\s*“([^”]+)”$/.exec(parts[i]);
    if (typed) { // Something the game says to type, such as “sights 1”: a click types it (owner, 23 December 2026).
      const link = Object.assign(document.createElement("a"), {className: "t-type t-run", href: "#", textContent: parts[i], title: "Do this"});
      link.onclick = event => { event.preventDefault(); run(typed[1]); };
      out.append(link);
      continue;
    }
    const span = document.createElement("span");
    span.className = "t-" + name;
    span.append(plain ? parts[i] : withFaces(parts[i]));
    out.append(span);
  }
  return out;
}
let unfinished = null; // The last line, while more of it may come.
function appendTranscript(log, text) {
  if (unfinished?.parentNode === log && unfinished === log.lastChild) {
    text = unfinished.raw + text;
    unfinished.remove();
  }
  const lines = text.split("\n"), last = lines.pop();
  let run = [], grid = false;
  const flush = () => {
    if (!run.length) return;
    const node = coloured(run.join("\n") + "\n", grid);
    if (grid) {
      const span = document.createElement("span");
      span.className = "grid";
      span.append(node);
      log.append(span);
    } else log.append(node);
    run = [];
  };
  for (const line of lines) {
    if (gridLine(uncoloured(line)) !== grid) { flush(); grid = !grid; }
    run.push(line);
  }
  flush();
  unfinished = document.createElement("span");
  unfinished.raw = last;
  unfinished.append(coloured(last));
  log.append(unfinished);
}

// The numbered lines of the question open now can be clicked, not only typed
// (owner, 26 December 2026: "I like the links in the terminal"). Only a number
// the game would take this moment is a link, and an older list's stop being.
async function linkChoices(log) {
  for (const old of log.querySelectorAll(".t-pick")) old.replaceWith(...old.childNodes);
  let tree;
  try { tree = await (await request("/menu")).json(); } catch { return; }
  if (!tree.some(item => item.ends)) return;
  const open = new Set(), visit = items => { for (const i of items) i.items ? visit(i.items) : open.add(i.value); };
  visit(tree);
  const numbers = [...log.querySelectorAll(".t-type")].slice(-60).filter(n => /^ +\d+\. $/.test(n.textContent));
  const linked = new Set();
  for (const number of numbers.reverse()) { // The latest line with a number is the one it means.
    const n = number.textContent.trim().replace(".", "");
    if (linked.has(n)) break;
    linked.add(n);
    const heading = tree.some(i => i.items) && /…\s*$/.test(lineOf(number));
    if (!open.has(n) && !heading) continue;
    const pick = Object.assign(document.createElement("span"), {className: "t-pick", tabIndex: 0, title: "Choose this"});
    pick.setAttribute("role", "button");
    const line = restOf(number);
    number.before(pick);
    pick.append(number, ...line);
    pick.onclick = () => run(n);
    pick.onkeydown = event => { if (event.key === "Enter") { event.preventDefault(); run(n); } };
  }
}
// restOf is what follows a number on its line, cut from the text after it.
function restOf(number) {
  const out = [];
  for (let node = number.nextSibling; node; node = node.nextSibling) {
    const text = node.textContent, at = text.indexOf("\n");
    if (at < 0) { out.push(node); continue; }
    if (node.nodeType === Node.TEXT_NODE && at > 0) { node.splitText(at); out.push(node); }
    break;
  }
  return out;
}
const lineOf = number => {
  let text = "";
  for (let node = number.nextSibling; node; node = node.nextSibling) {
    const at = node.textContent.indexOf("\n");
    if (at >= 0) return text + node.textContent.slice(0, at);
    text += node.textContent;
  }
  return text;
};

// Map turns and waits also write to the terminal. Keep their words in
// Play as they arrive, even while the prompt is busy building choices.
// The terminal counts bytes. A final command reply can overtake a poll.
let playText = "", playEnd = 0;
function showExchange(tree) {
  const line = currentExchange(playText, tree);
  const exchange = el("exchange");
  exchange.hidden = !line;
  exchange.replaceChildren(coloured(line, false));
}
const recent = new PlayHistory();
function beginPlayReply(after, command) {
  recent.begin(command, playText);
  el("exchange").hidden = true;
  playText = "";
  playEnd = after;
}
// Keep each event together and leave scrollback alone while someone
// reads earlier lines. A long new event starts at its first line.
function showStory(text, follow = true) {
  const finish = beforeReply(actReply);
  const lines = text.split("\n").filter(line => line.trim());
  const rows = lines.map(line => {
    const row = document.createElement("div");
    row.append(coloured(line, false));
    return row;
  });
  actReply.replaceChildren(...rows);
  finish(!follow);
}
function readPlayReply(chunk, start) {
  if (!chunk.text || chunk.end <= playEnd) return;
  // A save can reopen in the middle of a question. Leave the welcome
  // and map in Terminal, but take the line that its buttons answer.
  if (!start) {
    const lines = chunk.text.split("\n");
    const ask = lines.findLastIndex(line => uncoloured(line).trim() === "What do you say?");
    if (ask > 0 && !lines.slice(ask).some(line => uncoloured(line).startsWith("> "))) {
      playText = lines.slice(0, ask).findLast(line => line.trim()) || "";
    }
    return;
  }
  let text = chunk.text;
  if (chunk.reset) playText = "";
  else if (start < playEnd) text = new TextDecoder().decode(new TextEncoder().encode(text).slice(playEnd - start));
  playEnd = chunk.end;
  if (!el("act-ask").hidden) return;
  // Button and map commands already called beginPlayReply.
  const words = busy ? replyOnly(text, gameTree, playText) : recent.read(text, gameTree, playText);
  if (words === playText && !uncoloured(text).match(/^> /m)) return;
  playText = words;
  showExchange(gameTree);
  if (docked || actDialog.open) {
    showStory(playText);
  } else {
    showStatus(playText);
  }
}

let transcriptEnd = 0;
async function readTerminal() {
  const chunk = await (await request("/terminal?after=" + transcriptEnd)).json();
  const progress = chunk.progress;
  if (progress && (progress.turns > turns ||
      (progress.turns === turns && progress.shiftTitle && progress.shiftTitle !== clockShift))) drawClock(progress);
  const log = el("scrollback");
  if (chunk.reset) log.replaceChildren();
  if (chunk.text) appendTranscript(log, chunk.text);
  readPlayReply(chunk, transcriptEnd);
  if (!transcriptEnd) following = true;
  if (chunk.text) followEnd();
  transcriptEnd = chunk.end;
  if (chunk.text && !starting) linkChoices(log);
  if (chunk.over) leftGame(); // Quit there, or typed here.
  return chunk.text !== "";
}

const history = [];
let historyAt = 0, draft = "";
// Up and Down browse the choices the game offers at its prompt now, as in the
// terminal, and Enter sends the one shown; Esc goes back to typing. With no
// choices to offer, they step through the commands sent before
// (docs/plans/terminal.md, step 2).
// The menu is a tree, as in the terminal: Enter on a kind ("People…")
// opens it, "back" or Esc goes up a level, and Enter on a command sends it.
// Where the player is in it is said aloud to a screen reader.
let menu = null, menuAt = -1, menuUp = [];
const goesBack = choice => choice.value === "back" || choice.label === "back" && !choice.value;
function stopBrowsing() { menu = null; menuAt = -1; menuUp = []; }
function sayChoice(input) {
  input.value = menu[menuAt].label;
  el("menu-say").textContent = `${menu[menuAt].label}, ${menuAt + 1} of ${menu.length}`;
  if (filledAt === null || menuUp.length) return;
  // Under the map, what Enter would do now.
  const others = menu.length - 1;
  mapHint(`Press Enter to: ${menu[menuAt].label.split(" // ")[0].replace(/…$/, "")}.` +
    (others ? ` Tab for ${others === 1 ? "the other choice" : others + " more choices"}.` : "") + " Esc to cancel.");
}
function openChoice(input) {
  const choice = menu && menu[menuAt];
  if (!choice || input.value !== choice.label) return false;
  if (choice.ask) { // Typed the rest of the way.
    stopBrowsing();
    input.value = choice.value;
    el("menu-say").textContent = choice.ask + ", then Enter.";
    return true;
  }
  if (choice.items) {
    menuUp.push([menu, menuAt]);
    menu = choice.items.some(goesBack) ? choice.items : [...choice.items, {label: "back"}];
    menuAt = 0;
  } else if (goesBack(choice) && menuUp.length) {
    [menu, menuAt] = menuUp.pop();
  } else return false;
  sayChoice(input);
  return true;
}
el("command").oninput = () => { stopBrowsing(); mapHint(""); };
el("command").onkeydown = async event => {
  const input = event.target;
  if (event.key === "Tab" && menu && menu.length) { // The choices of a click on the map, or the menu.
    event.preventDefault();
    menuAt = (menuAt + (event.shiftKey ? menu.length - 1 : 1)) % menu.length;
    sayChoice(input);
    input.select();
    return;
  }
  if (event.key === "Escape" && menu && !menuUp.length) mapHint("");
  if (event.key === "Escape" && menu) {
    event.preventDefault();
    if (menuUp.length) {
      [menu, menuAt] = menuUp.pop();
      sayChoice(input);
      return;
    }
    input.value = draft;
    stopBrowsing();
    el("menu-say").textContent = "Back to typing.";
    return;
  }
  if (!["ArrowUp","ArrowDown"].includes(event.key)) return;
  event.preventDefault();
  const down = event.key === "ArrowDown";
  if (!menu) {
    draft = input.value;
    try {
      menu = await (await request("/menu")).json();
    } catch (err) {
      menu = [];
    }
    menuAt = -1;
  }
  if (menu.length) {
    menuAt = menuAt < 0 ? 0 : (menuAt + (down ? 1 : menu.length - 1)) % menu.length;
    sayChoice(input);
    return;
  }
  stopBrowsing();
  if (!history.length) return;
  if (historyAt === history.length) draft = input.value;
  historyAt = Math.max(0, Math.min(history.length, historyAt + (down ? 1 : -1)));
  input.value = history[historyAt] ?? draft;
};
el("command-form").onsubmit = async event => {
  event.preventDefault();
  const input = el("command");
  // A walk sends one turn at a time. Never slip a command between its
  // steps or clear what the player typed while they were walking.
  if (pending) {
    el("command-error").textContent = !busy ? "Retry the last turn first." :
      el("stop").hidden ? "Wait for this turn to finish, then send again." :
      "Stop walking or wait until you arrive, then send again.";
    return;
  }
  if (openChoice(input)) return; // Opened a kind, or went back up.
  const line = menu && menuAt >= 0 && input.value === menu[menuAt].label ? menu[menuAt].value : input.value; // A browsed choice sends its command.
  stopBrowsing();
  mapHint("");
  el("menu-say").textContent = ""; // The reply comes in the transcript, which is read out as it arrives.
  if (input.readOnly || !line.trim()) return;
  input.readOnly = true;
  try {
    await request("/command", {method:"POST", headers:{"Content-Type":"application/json"}, body:JSON.stringify(line)});
    history.push(line);
    historyAt = history.length;
    input.value = draft = "";
    el("command-error").textContent = "";
  } catch (err) {
    el("command-error").textContent = err.message;
  } finally {
    input.readOnly = false;
    input.focus();
  }
};

// The start screen (start.js), until a town has been made or opened. The
// game answers only once it's ready for more, so a town being made is waited for.
async function startGame() {
  starting = true;
  document.body.classList.add("starting");
  el("terminal").hidden = el("start").hidden = false;
  let sending = false;
  let sent = 0, onPage = "";
  const waiting = []; // Picked while the last one was being answered: each in its turn.
  const read = async () => {
    const asked = sent;
    const form = await (await request("/start")).json();
    if (!form || asked !== sent) return; // One from before the last pick.
    if (form.page !== onPage) waiting.length = 0; // The next picks were for the page before.
    onPage = form.page;
    if (!waiting.length) drawStart(form, send);
  };
  const send = async command => {
    if (gameEnded) return;
    if (sending) {
      waiting.push(command);
      return;
    }
    sending = true;
    sent++;
    waitStart(true, /^(see the town|surprise me|regenerate|begin|new|\d+)$/.test(command) ? "One moment: getting the town ready…" : "");
    try {
      await request("/command", {method:"POST", headers:{"Content-Type":"application/json"}, body:JSON.stringify(command)});
      if (command === "quit") {
        endGame("");
        el("start").replaceChildren(Object.assign(document.createElement("h1"), {textContent: "You've left the game. You can close this page."}));
        return;
      }
      await read();
      applyStyle(); // Its settings change the page at once (start_settings.go).
    } catch (err) {
      waiting.length = 0;
      waitStart(false, err.message);
    } finally {
      sending = false;
      waitStart(false);
      if (waiting.length) send(waiting.shift());
      else wake();
    }
  };
  let view = {starting: true};
  while (view.starting) {
    if (!sending) await read();
    await readTerminal();
    await new Promise(resolve => { wake = resolve; setTimeout(resolve, 700); });
    if (gameEnded) throw new Error("The game has ended.");
    view = await (await request("/view")).json();
  }
  starting = false;
  document.body.classList.remove("starting", "typing");
  el("start").hidden = true;
  return view;
}

try {
  let [config, credits, first, pictures] = await Promise.all([
    request("/assets/tileset.json").then(r => r.json()),
    request("/assets/credits.txt").then(r => r.text()),
    request("/view").then(r => r.json()),
    request("/assets/drawings/drawings.json").then(r => r.json()).catch(() => ({}))
  ]);
  tileset = config;
  drawings = pictures;
  for (const [kind, looks] of Object.entries(tileset.buildings || {})) { // Each house and shop by its door; the key lists one.
    const like = tileset.tiles["building." + kind];
    looks.forEach((image, i) => { tileset.tiles["building." + kind + "." + i] = {label: like.label, image, color: like.color, figure: true}; });
  }
  for (const [i, image] of (tileset.figures || []).entries()) { // Drawn as tiles, not listed in the legend.
    tileset.tiles["figure." + i] = {label: "Someone", image, color: tileset.tiles.actor.color, figure: true};
    tileset.tiles["you." + i] = {label: "You", image, color: tileset.tiles["actor.you"].color, figure: true};
  }
  el("credit-text").textContent = credits.trim();
  applyStyle();
  for (const [key, tile] of Object.entries(tileset.tiles)) {
    if (tile.figure) continue;
    const item = document.createElement("span");
    item.className = "legend-item" + (key === "unseen" ? " fog" : "");
    item.append(sprite(key), tile.label);
    el("legend").append(item);
  }
  if (first.starting) first = await startGame();
  turns = first.turns;
  hasTerminal = !!first.terminal;
  if (first.terminal) {
    el("terminal").hidden = false;
    document.querySelector('[aria-controls="terminal"]').hidden = false;
    document.querySelector("main").classList.add("with-terminal");
    await readTerminal();
  }
  draw(first);
  drawActions(first);
  busy = false;
  el("all-commands").hidden = el("settings").hidden = el("leave").hidden = el("beside").hidden = !first.terminal;
  saved = !!first.saved;
  el("reconnect").onclick = () => { failures = givingUp - 1; el("reconnect").hidden = true; wake(); };
  let checking = false, printedSinceCheck = false;
  while (!gameEnded) {
    await new Promise(resolve => { wake = resolve; setTimeout(resolve, pause()); });
    if (gameEnded) break;
    if (failures >= givingUp) {
      await new Promise(resolve => { wake = resolve; }); // Until Reconnect is pressed.
    }
    let printed = false;
    if (first.terminal) {
      try {
        printed = await readTerminal();
        if (!pending) el("command-error").textContent = "";
      } catch (err) {
        if (err.status !== 410) lostTouch(err);
        continue;
      }
    }
    // The game answers map requests at the prompt. Let the clock and
    // transcript keep moving during a wait, with only one map check queued.
    if (printed && !busy) printedSinceCheck = true;
    if (!checking && !busy && !pending) {
      checking = true;
      follow().finally(() => {
        checking = false;
        if (printedSinceCheck && !busy && !gameEnded) refreshMenu(false);
        printedSinceCheck = false;
      });
    }
  }
} catch (err) {
  el("status").textContent = "Could not load the town. Reload to try again. " + err.message;
}
