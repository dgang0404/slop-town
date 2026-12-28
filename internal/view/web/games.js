// SPDX-License-Identifier: GPL-3.0-or-later
// The game window's drawings (docs/plans/pastimes.md; owner, 27 December
// 2026: "there needs to be some visuals to help"): boards and pieces, cards,
// dominoes and the jobs' mini-games, to press rather than type at. A press
// is the same command the terminal takes, found in the terminal's own menu,
// so nothing can be pressed that couldn't be typed.

const suits = {C: "♣", D: "♦", H: "♥", S: "♠"};
const suitNames = {C: "clubs", D: "diamonds", H: "hearts", S: "spades"};
const rankNames = {A: "ace", K: "king", Q: "queen", J: "jack", T: "ten"};
const plain = label => label.split(" // ")[0].replace(/^\d+\. /, "");

function make(tag, className, text) {
  const node = document.createElement(tag);
  if (className) node.className = className;
  if (text !== undefined) node.textContent = text;
  return node;
}
const svgMake = (tag, attributes) => {
  const node = document.createElementNS("http://www.w3.org/2000/svg", tag);
  for (const [name, value] of Object.entries(attributes)) node.setAttribute(name, value);
  return node;
};
// A button that plays a command, or is only a picture when there's none.
function pressable(className, line, play, name) {
  const b = make(line ? "button" : "span", className);
  if (line) { b.onclick = () => play(line); b.dataset.at = line; } else b.setAttribute("role", "img");
  if (name) b.setAttribute("aria-label", name);
  return b;
}

let chosen = "";       // The piece or tile picked up, waiting for where it goes.
let shownBoard = "";   // The board it was picked up on.

// The parts of the window for a game. items are the commands that answer it
// now, as the menu has them; play sends one; again draws the window afresh.
export function gameParts(game, tree, play, again) {
  const items = tree.filter(item => item.value && !item.items && !item.act && !item.quick);
  const parts = [];
  const shown = JSON.stringify([game.game, game.rows, game.hand]);
  if (shown !== shownBoard) { shownBoard = shown; chosen = ""; }
  if (game.seats?.length) parts.push(seats(game.seats));
  const used = new Set(); // Commands already on the board, not wanted again as buttons.
  if (game.game === "job-arcade") return [arcade(tree, play, !!game.over)];
  if (game.job) return [...parts, ...job(game.job, items, play, used), choices(items, used, play)];
  if (game.game === "chess" || game.game === "draughts") parts.push(...board(game, play, again));
  if (game.game === "rooms") return [plan(game, play), choices(items.filter(i => /^council plan /.test(i.value)), used, play)];
  if (game.game === "dominoes") parts.push(...dominoes(game, items, play, again, used));
  else {
    if (game.table?.length) parts.push(cards("On the table", game.table));
    if (game.dummy?.length) parts.push(cards("Dummy", game.dummy, items, play, used));
    if (game.hand?.length) parts.push(cards("Your hand", game.hand, items, play, used));
  }
  if (game.game === "bingo") parts.push(bingo(game));
  else if (game.game === "sport" && game.rows?.length) parts.push(sport(game));
  else if (game.rows?.length && !["chess", "draughts"].includes(game.game)) {
    const pre = make("pre", "", game.rows.join("\n"));
    pre.setAttribute("aria-label", "How the game stands");
    parts.push(pre);
  }
  const notes = [];
  if (game.trumps) notes.push("Trumps: " + (suitNames[game.trumps] ? suits[game.trumps] + " " + suitNames[game.trumps] : "no trumps"));
  if (game.pot) notes.push("Pot: " + (game.pot_said || game.pot));
  if (game.score?.length === 2) notes.push("Score: " + game.score[0] + " to " + game.score[1]);
  if (notes.length) parts.push(make("p", "game-note", notes.join(" · ")));
  parts.push(choices(items, used, play, game));
  return parts;
}

function seats(list) {
  const row = make("div", "seats");
  for (const seat of list) {
    const s = make("span", "seat" + (seat.turn ? " turn" : "") + (seat.out ? " out" : ""), seat.you ? "You" : seat.name);
    if (seat.turn) s.title = seat.you ? "Your turn" : "Their turn";
    row.append(s);
  }
  return row;
}

// What else can be done, as buttons under the board.
function choices(items, used, play, game) {
  const row = make("div", "game-choices");
  for (const item of items) {
    if (used.has(item.value) || /(^| )say:/.test(item.value)) continue;
    if (game?.moves && (game.moves.includes(item.value.replace(/^\w+ /, "")) || /(more moves…|first moves|position)$/.test(item.value))) continue; // On the board itself.
    const b = make("button", "", plain(item.label));
    b.dataset.at = item.value;
    b.onclick = () => play(item.value);
    row.append(b);
  }
  return row;
}

// ---- Cards ----

function cards(title, codes, items = [], play, used) {
  const block = make("div"), row = make("div", "cards");
  block.append(make("h3", "", title));
  for (const code of codes) {
    const item = items.find(i => new RegExp("(play|discard):" + code + "$").test(i.value));
    if (item) used.add(item.value);
    const rank = code[0] === "T" ? "10" : code[0], name = (rankNames[code[0]] || code[0]) + " of " + (suitNames[code[1]] || code[1]);
    const card = pressable("card" + ("DH".includes(code[1]) ? " red" : ""), item?.value, play, (item ? plain(item.label) : name));
    if (item) card.title = plain(item.label);
    card.append(make("b", "", rank), make("i", "", suits[code[1]] || code[1]));
    row.append(card);
  }
  block.append(row);
  return block;
}

// ---- Dominoes ----

const pips = [[], [4], [0, 8], [0, 4, 8], [0, 2, 6, 8], [0, 2, 4, 6, 8], [0, 2, 3, 5, 6, 8]];
function tile(word, line, play) {
  const t = pressable("domino", line, play, word.replace("-", " and "));
  for (const half of word.split("-")) {
    const box = make("span", "half");
    for (let i = 0; i < 9; i++) box.append(make("i", (pips[half] || []).includes(i) ? "pip" : ""));
    t.append(box);
  }
  return t;
}
function dominoes(game, items, play, again, used) {
  const parts = [], table = make("div"), hand = make("div");
  const chain = make("div", "dominoes chain"), row = make("div", "dominoes");
  for (const word of game.table || []) chain.append(tile(word));
  if (!game.table?.length) chain.append(make("p", "game-note", "Nothing laid yet."));
  table.append(make("h3", "", "On the table"), chain);
  let ends = [];
  for (const word of game.hand || []) {
    const [a, b] = word.split("-"), fits = items.filter(i => new RegExp("(^|[^\\d-])(" + a + "-" + b + "|" + b + "-" + a + ")($|[^\\d-])").test(i.value));
    fits.forEach(i => used.add(i.value));
    const t = tile(word, fits.length === 1 ? fits[0].value : fits.length ? "pick " + word : "", fits.length === 1 ? play : () => { chosen = word; again(); });
    if (chosen === word) { t.classList.add("chosen"); ends = fits; }
    row.append(t);
  }
  hand.append(make("h3", "", "Your tiles"), row);
  parts.push(table, hand);
  if (ends.length) parts.push(choices(ends, new Set(), play)); // It fits both ends: which one?
  return parts;
}

// ---- Bingo ----

function bingo(game) {
  const block = make("div"), grid = make("div", "bingo");
  if (game.called?.length) block.append(make("p", "ball", String(game.called.at(-1))));
  for (const row of game.rows || []) for (const cell of row.split(" ")) {
    const got = cell.startsWith("[");
    grid.append(make("span", cell === "·" ? "blank" : got ? "got" : "", cell === "·" ? "" : cell.replace(/[[\]]/g, "")));
  }
  grid.setAttribute("role", "img");
  grid.setAttribute("aria-label", "Your bingo card: " + (game.rows || []).join("; "));
  block.append(grid);
  if (game.called?.length > 1) block.append(make("p", "game-note", "Called before: " + game.called.slice(0, -1).join(", ")));
  return block;
}

// ---- Chess and draughts ----

const men = {p: "♟", n: "♞", b: "♝", r: "♜", q: "♛", k: "♚"};
const menNames = {p: "pawn", n: "knight", b: "bishop", r: "rook", q: "queen", k: "king", m: "man"};
const squaresIn = words => words.match(/\b[a-h][1-8]\b/g) || [];

// Press a piece, then where it goes. The squares it can reach light up.
function board(game, play, again) {
  const draughts = game.game === "draughts", side = i => draughts ? ["black", "white"][i] : ["white", "black"][i];
  const at = {};
  for (const row of game.rows || []) {
    const [rank, ...cells] = row.trim().split(" ");
    if (/^[1-8]$/.test(rank)) cells.forEach((c, x) => { if (c !== ".") at["abcdefgh"[x] + rank] = c; });
  }
  const king = Object.keys(at).find(s => at[s] === "K");
  const moves = (game.moves || []).map(words => {
    const path = words.startsWith("castle") && king ? [king, (words.includes("queenside") ? "c" : "g") + king[1]] : squaresIn(words);
    return {words, from: path[0], to: path.at(-1)};
  });
  const reach = moves.filter(m => m.from === chosen), last = new Set(squaresIn(game.last || ""));
  const go = words => { chosen = ""; play(game.game + " " + words); };
  const grid = make("div", "board");
  grid.setAttribute("role", "group");
  grid.setAttribute("aria-label", draughts ? "The draughts board" : "The chess board");
  for (let y = 8; y >= 1; y--) for (let x = 0; x < 8; x++) {
    const name = "abcdefgh"[x] + y, piece = at[name], here = reach.filter(m => m.to === name), mine = moves.some(m => m.from === name);
    const s = make(mine || here.length ? "button" : "span", ["square-of", (x + y) % 2 ? "dark" : "light", mine && "mine", here.length && "reach", name === chosen && "chosen", last.has(name) && "last"].filter(Boolean).join(" "));
    s.dataset.at = name;
    if (piece) {
      const kind = piece.toLowerCase(), man = make("span", "man " + side(piece === kind ? 1 : 0) + (draughts ? " round" : ""), draughts ? (kind === "k" ? "♛\uFE0E" : "") : men[kind] + "\uFE0E");
      s.append(man);
      s.setAttribute("aria-label", name + ", " + side(piece === kind ? 1 : 0) + " " + menNames[kind] + (here.length ? ", take it" : ""));
    } else if (here.length) s.setAttribute("aria-label", "to " + name);
    if (here.length === 1) s.onclick = () => go(here[0].words);
    else if (here.length) s.onclick = () => { chosen = "=" + chosen + name; again(); }; // More than one way there: a pawn's new piece, a jump by another route.
    else if (mine) s.onclick = () => { chosen = chosen === name ? "" : name; again(); };
    grid.append(s);
  }
  const parts = [grid];
  if (chosen.startsWith("=")) {
    const ways = moves.filter(m => "=" + m.from + m.to === chosen);
    parts.push(choices(ways.map(m => ({value: game.game + " " + m.words, label: m.words})), new Set(), line => { chosen = ""; play(line); }));
  }
  if (moves.length) parts.push(make("p", "game-note", chosen ? "Now press where it goes." : "Your turn: press one of your pieces, then where it goes."));
  if (game.last) parts.push(make("p", "game-note", "Last move: " + game.last + "."));
  return parts;
}

// The plan of a house: a square for a square, to press walls in and out.
function plan(game, play) {
  const rows = (game.rows || []).map(row => row.split(" ")), free = new Set(game.moves || []);
  const grid = make("div", "rooms-plan");
  grid.style.setProperty("--wide", rows[0]?.length || 1);
  grid.setAttribute("role", "group");
  grid.setAttribute("aria-label", game.title);
  const is = {"#": "wall", ".": "floor", e: "the front door", u: "the stairs"};
  rows.forEach((row, y) => row.forEach((mark, x) => {
    const at = (x + 1) + " " + (y + 1), what = is[mark] || "floor";
    const s = pressable("room-square " + (mark === "#" ? "walled" : "open"), free.has(at) ? "council plan " + at : "", play,
      (x + 1) + " along, " + (y + 1) + " back: " + what + (free.has(at) ? mark === "#" ? ", press to take it out" : ", press for a wall" : ""));
    if (mark === "e") s.textContent = "door";
    if (mark === "u") s.textContent = "stairs";
    grid.append(s);
  }));
  const box = make("div");
  box.append(grid, make("p", "game-note", "Press a square to put up a wall, or to take one out. There's always a way through to every part."));
  return box;
}

// ---- Sports ----

// The simulation lays a sport out as the terminal shows it: a square a mark,
// with the score and the rest in words below. Here each mark is drawn where it
// stands, on that sport's own ground.
const grounds = {basketball: "boards", badminton: "boards", volleyball: "boards", squash: "boards", netball: "boards", skittles: "boards", tennis: "clay",
  hopscotch: "paving", marbles: "paving", skipping: "paving", tag: "paving", "hide-and-seek": "paving"};
const marks = {".": "", "@": "you", "&": "them", "+": "mate", "o": "ball", "=": "net", "-": "chalk", "|": "post", "!": "pin", "(": "hoop left", ")": "hoop right", "[": "goal left", "]": "goal right", "?": "hidden"};
const markOf = token => token in marks || /^([@&+]o|\d+|\[\w+\])$/.test(token);

function sport(game) {
  const block = make("div", "sport"), drawn = [], words = [];
  for (const row of game.rows) {
    const cells = row.trim().split(/\s+/), known = cells.filter(markOf).length;
    if (markOf(cells[0]) && known >= 3 && known >= cells.length - 1) drawn.push(row); else words.push(row);
  }
  if (game.sport === "darts" || game.sport === "archery") block.append(target(game.sport));
  else if (drawn.length) block.append(ground(game.sport, drawn));
  const names = {"@": "You", "&": (game.seats || []).length === 2 ? game.seats.find(s => !s.you)?.name : "The other side", "+": "Your side", "?": "Where they might be"};
  const key = make("div", "sport-key"), all = drawn.join(" ");
  if (!["darts", "archery"].includes(game.sport)) for (const [mark, name] of Object.entries(names)) {
    if (!all.includes(mark) || !name) continue;
    const one = make("span");
    one.append(make("i", "mark-" + marks[mark]), name);
    key.append(one);
  }
  if (key.childElementCount) block.append(key);
  for (const line of words) if (!/^@ you · /.test(line)) block.append(make("p", /^Score|^Left to score/.test(line) ? "sport-score" : "game-note", line.replace("In brackets:", "In gold:")));
  return block;
}

function ground(name, rows) {
  const field = make("div", "field-of " + (grounds[name] || "grass"));
  // The terminal's rows have two characters to a square, a row's first at the left edge.
  const lines = rows.map(row => row.trim().split(/\s+/)), wide = Math.max(...lines.map(l => l.length));
  field.style.setProperty("--wide", wide);
  field.setAttribute("role", "img");
  field.setAttribute("aria-label", "How it stands: " + rows.join("; "));
  for (const line of lines) for (let x = 0; x < wide; x++) {
    const token = line[x] || ".", cell = make("span");
    if (/^\[\d+\]$/.test(token)) cell.append(make("i", "mark-number aim", token.slice(1, -1)));
    else if (/^\d+$/.test(token)) cell.append(make("i", "mark-number", token));
    else if (marks[token]) cell.append(make("i", marks[token].split(" ").map(m => "mark-" + m).join(" ")));
    else if (/^[@&+]o$/.test(token)) cell.append(make("i", "mark-" + marks[token[0]]), make("i", "mark-ball held"));
    else if (token !== ".") cell.append(make("small", "", token.replace(/[[\]]/g, "")));
    field.append(cell);
  }
  return field;
}

function target(name) {
  const face = svgMake("svg", {viewBox: "-50 -50 100 100", class: "target", role: "img", "aria-label": name === "darts" ? "A dartboard" : "An archery target"});
  if (name === "archery") {
    for (const [r, fill] of [[48, "#f4f0e4"], [36, "#26211d"], [24, "#4f86c6"], [15, "#c4372b"], [7, "#ffd34d"]]) face.append(svgMake("circle", {r, fill, stroke: "#0006", "stroke-width": .5}));
    return face;
  }
  const order = [20, 1, 18, 4, 13, 6, 10, 15, 2, 17, 3, 19, 7, 16, 8, 11, 14, 9, 12, 5], at = (r, turn) => (r * Math.sin(turn)).toFixed(2) + " " + (-r * Math.cos(turn)).toFixed(2);
  face.append(svgMake("circle", {r: 49, fill: "#161616"}));
  order.forEach((n, i) => {
    const from = (i - .5) * Math.PI / 10, to = (i + .5) * Math.PI / 10;
    for (const [outer, colours] of [[40, ["#c4372b", "#2f7d46"]], [37, ["#26211d", "#f4f0e4"]], [25, ["#c4372b", "#2f7d46"]], [22, ["#26211d", "#f4f0e4"]]])
      face.append(svgMake("path", {d: `M0 0L${at(outer, from)}A${outer} ${outer} 0 0 1 ${at(outer, to)}Z`, fill: colours[i % 2]}));
    const [x, y] = at(44.5, i * Math.PI / 10).split(" "), label = svgMake("text", {x, y, "text-anchor": "middle", "dominant-baseline": "central"});
    label.textContent = n;
    face.append(label);
  });
  face.append(svgMake("circle", {r: 4, fill: "#2f7d46"}), svgMake("circle", {r: 1.8, fill: "#c4372b"}));
  return face;
}

// ---- The jobs' mini-games ----

function job(j, items, play, used) {
  const parts = [make("p", "game-how", j.how)];
  const line = move => {
    const item = items.find(i => i.value === move || i.value.split(" ").length === 2 && i.value.endsWith(" " + move)); // "work up", "build up"
    if (item) used.add(item.value);
    return item?.value;
  };
  if (j.size) {
    const row = make("div", "goes");
    row.setAttribute("role", "img");
    row.setAttribute("aria-label", "Go " + j.step + " of " + j.size);
    for (let i = 1; i <= j.size; i++) row.append(make("i", i < j.step ? "done" : i === j.step ? "now" : ""));
    parts.push(row);
  }
  if (j.holes) parts.push(...holes(j, line, play));
  if (j.stops) parts.push(...round(j, line, play));
  if (j.line) parts.push(gauge(j, line, play));
  if (j.spots) parts.push(spots(j, line, play));
  parts.push(Object.assign(make("p", "game-ask", j.ask), {id: "game-ask"}));
  return parts;
}

function holes(j, line, play) {
  const hand = make("div", "in-hand"), rack = make("div", "rack");
  hand.append(make("small", "", "In your hand"), make("b", "", String(j.in_hand)));
  for (const h of j.holes) {
    const b = pressable("hole", line(h.move), play, "Pigeonhole " + h.move + ": " + h.low + " to " + h.high);
    b.append(make("span", "slot", h.move), make("b", "", h.low + "–" + h.high));
    rack.append(b);
  }
  return [hand, rack];
}

// The round: streets, the stops, and the way walked so far.
function round(j, line, play) {
  const map = make("div", "round");
  map.style.setProperty("--wide", j.wide);
  map.style.aspectRatio = j.wide + " / " + j.high;
  const lines = svgMake("svg", {viewBox: "0 0 " + j.wide + " " + j.high, "aria-hidden": "true"});
  for (let x = 0; x < j.wide; x++) lines.append(svgMake("path", {class: "street", d: `M${x + .5} .5V${j.high - .5}`}));
  for (let y = 0; y < j.high; y++) lines.append(svgMake("path", {class: "street", d: `M.5 ${y + .5}H${j.wide - .5}`}));
  let way = "M.5 .5";
  for (const n of j.order || []) way += `H${j.stops[n - 1].x + .5}V${j.stops[n - 1].y + .5}`;
  lines.append(svgMake("path", {class: "way", d: way}));
  map.append(lines);
  const put = (node, x, y) => { node.style.gridArea = (y + 1) + " / " + (x + 1); map.append(node); };
  if (j.x || j.y) put(make("span", "start", "S"), 0, 0);
  for (const s of j.stops) {
    const here = s.x === j.x && s.y === j.y, blocks = Math.abs(s.x - j.x) + Math.abs(s.y - j.y);
    if (here) continue;
    const b = pressable("stop-at" + (s.done ? " done" : ""), s.done ? "" : line(s.move), play, (s.name || "Stop " + s.move) + (s.done ? ", done" : ", " + blocks + (blocks === 1 ? " square away" : " squares away")));
    b.textContent = s.done ? "✓" : s.move;
    b.title = b.getAttribute("aria-label");
    put(b, s.x, s.y);
  }
  put(Object.assign(make("span", "you-at", "You"), {title: "You"}), j.x, j.y);
  const parts = [map];
  if (j.stops.some(s => s.name)) {
    const list = make("ol", "addresses");
    for (const s of j.stops) list.append(make("li", s.done ? "done" : "", s.name));
    parts.push(list);
  }
  return parts;
}

// A gauge that fills or drifts, with the right part marked. On easy a mark
// shows where each press would leave it.
function gauge(j, line, play) {
  const block = make("div", "gauge-block"), tube = make("div", "gauge"), buttons = make("div", "gauge-buttons");
  const part = value => Math.max(0, Math.min(100, value / j.line * 100)) + "%";
  const band = make("span", "band"), fill = make("span", "fill");
  band.style.bottom = part(j.from); band.style.height = part(j.to - j.from);
  fill.style.height = part(j.level);
  tube.append(fill, band, Object.assign(make("b", "", String(j.level)), {style: "bottom:" + part(j.level)}));
  tube.setAttribute("role", "img");
  tube.setAttribute("aria-label", "At " + j.level + ". Right from " + j.from + " to " + j.to + ".");
  const lands = push => j.next && Math.max(0, Math.min(j.line, j.level + push + j.next));
  const add = (move, label, end) => {
    const value = line(move);
    if (!value) return;
    const b = pressable("", value, play);
    b.append(label);
    if (end !== undefined && end !== 0 && j.next) b.append(make("small", "", "to " + end));
    buttons.append(b);
  };
  if (j.nudge) {
    add("up", "▲ Up " + j.nudge, lands(j.nudge)); add("hold", "Hold", lands(0)); add("down", "▼ Down " + j.nudge, lands(-j.nudge));
    if (j.trend) buttons.prepend(make("p", "trend", (j.trend.startsWith("falling") ? "↓" : "↑").repeat(j.trend.endsWith("fast") ? 2 : 1) + " " + (j.trend.startsWith("falling") ? "falling" : "rising")));
  } else { add("more", "Add a little", j.next && j.level + j.next); add("stop", "Stop here"); }
  block.append(tube, buttons);
  return block;
}

// The places to look: nearer ones larger and in front, higher ones up the
// wall, the lit ones bright.
function spots(j, line, play) {
  const row = make("div", "spots");
  for (const s of j.spots) {
    const [near, high, lit] = [s.where[0].startsWith("near"), s.where[1].includes("high"), s.where[2].includes("light")];
    const b = pressable("spot" + (lit ? " lit" : ""), line(s.move), play, s.name + ": " + s.where.join(", "));
    const scene = svgMake("svg", {viewBox: "0 0 60 44", "aria-hidden": "true"});
    scene.append(svgMake("path", {class: "wall", d: "M0 0H60V44H0Z"}), svgMake("path", {class: "floor", d: near ? "M0 36H60V44H0Z" : "M0 28H60V44H0Z"}));
    if (lit) scene.append(svgMake("path", {class: "beam", d: "M30 0L10 44H50Z"}));
    const r = near ? 8 : 4;
    scene.append(svgMake("circle", {class: "mark", cx: 30, cy: high ? 4 + r : (near ? 40 : 32) - r, r}));
    b.append(scene, make("b", "", s.name), make("small", "", s.where.join(", ")));
    row.append(b);
  }
  return row;
}

// The job arcade between games: every game with its three difficulties.
function arcade(tree, play, over) {
  const block = make("div", "arcade");
  for (const item of tree) {
    if (item.items) {
      const row = make("div", "arcade-game");
      row.append(make("b", "", plain(item.label)));
      for (const level of item.items) {
        const b = make("button", "", plain(level.label));
        b.dataset.at = level.value;
        b.setAttribute("aria-label", plain(item.label) + ", " + plain(level.label));
        b.onclick = () => play(level.value);
        row.append(b);
      }
      block.append(row);
    }
  }
  const row = choices(tree.filter(i => !i.items && i.value), new Set(), play);
  if (over) block.prepend(row); else block.append(row);
  return block;
}

// What came of a move, for the window: without the drawing the window shows
// itself, the moves that are its buttons, or the marks round filled-in words.
export function gameSaid(reply, game) {
  let text = reply.split("\n").filter(line => !/[┌│└]/.test(line) && !/^(Moves: |\d+\. |Type a number|That game stands)/.test(line) && !/ opens\.$/.test(line)).join("\n");
  for (let was = ""; was !== text;) { was = text; text = text.replace(/\{([^{}]*?)(?: ← [^{}]*)?\}/g, "$1"); }
  const straight = words => words.replaceAll("’", "'"); // The terminal's text has curly ones; the ask below doesn't.
  const again = game?.job ? straight(text).indexOf(straight(game.job.ask)) : -1;
  if (again >= 0) text = text.slice(0, again) + text.slice(again + game.job.ask.length);
  return text.trim();
}
