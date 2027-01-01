// SPDX-License-Identifier: GPL-3.0-or-later
// The start screen (cmd/sloptown/start_form.go): which game, the choices for a
// new town, and a look at the town the seed made. The game says what's on the
// form and what's ticked; each box, slider and button sends the same command a
// player could type, then the form is read again.

const start = document.getElementById("start");
let drawn = ""; // The form on the screen now, to leave it alone when nothing changed.
let page = "";
let held = false; // A slider is being moved.
const tops = new Map(); // How far down each page was, to come back to.
const open = new Set(); // The folded choices the player has opened.

function make(tag, props = {}, ...inside) {
  const node = Object.assign(document.createElement(tag), props);
  node.append(...inside);
  return node;
}

function numberRow(n, send) {
  const says = value => n.unit ? `${Number(value).toLocaleString()} ${n.unit}` : value;
  if (!n.max) { // Any whole number, such as a seed: typed.
    const input = make("input", {type: "number", step: "1", value: n.now, name: n.command});
    input.dataset.key = n.command + " number";
    input.onchange = () => { if (/^-?\d+$/.test(input.value)) send(`${n.command} ${input.value}`); };
    return make("label", {className: "start-number"}, n.label, input);
  }
  const input = make("input", {type: "range", min: n.min, max: n.max, step: 1, value: n.now, name: n.command});
  input.dataset.key = n.command + " slider";
  const now = make("output", {}, says(n.now));
  input.setAttribute("aria-valuetext", says(n.now));
  let later;
  const pick = () => { clearTimeout(later); held = false; send(`${n.command} ${input.value}`); };
  input.oninput = () => {
    held = true;
    now.textContent = says(input.value);
    input.setAttribute("aria-valuetext", says(input.value));
    clearTimeout(later);
    later = setTimeout(pick, 400); // Sent once it rests, not at every step.
  };
  input.onchange = () => { clearTimeout(later); later = setTimeout(pick, 150); };
  return make("label", {className: "start-number" + (n.on ? "" : " off")}, n.label, input, now);
}

function textRow(t, send) {
  const input = make("input", {type: "text", value: t.now, name: t.command, maxLength: 40, autocomplete: "off"});
  input.dataset.key = t.command + " text";
  input.onchange = () => { if (input.value.trim()) send(`${t.command} ${input.value.trim()}`); };
  return make("label", {className: "start-number"}, t.label, input);
}

// slotRow has the words in a ticked line that can be flipped, each between
// arrows for the word before and after it in its list.
function slotRow(field, slots, send) {
  const row = make("div", {className: "start-slots"});
  slots.forEach((slot, i) => {
    const turn = (which, mark, command) => {
      const button = make("button", {type: "button", onclick: () => send(command)}, mark);
      button.setAttribute("aria-label", `${which} word for “${slot.word}”, of ${slot.of}`);
      button.dataset.key = `${field.title} slot ${i} ${which}`;
      return button;
    };
    row.append(make("span", {className: "start-slot"}, turn("Previous", "‹", slot.back), make("span", {className: "word"}, slot.word), turn("Next", "›", slot.on)));
  });
  return row;
}

// hearButton plays a piece of music before it's picked, one at a time.
const sample = new Audio();
let sampling = "";
function hearButton(option) {
  const button = make("button", {type: "button"});
  const show = () => {
    const on = sampling === option.hear;
    button.textContent = on ? "■" : "▶";
    button.setAttribute("aria-label", (on ? "Stop " : "Hear ") + option.label);
  };
  button.dataset.key = option.hear;
  button.dataset.hear = "";
  button.show = show;
  button.onclick = () => {
    if (sampling === option.hear) hush();
    else {
      sampling = option.hear;
      sample.src = option.hear;
      sample.play().catch(() => hush());
    }
    for (const other of document.querySelectorAll("[data-hear]")) other.show();
  };
  show();
  return button;
}
export function hush() {
  sampling = "";
  sample.pause();
}
sample.onended = () => { hush(); for (const other of document.querySelectorAll("[data-hear]")) other.show(); };

function fieldBox(field, send) {
  if (field.fields) { // Folded until it's wanted: there can be a lot in it.
    const fold = make("details", {className: "start-fold", open: open.has(field.title)});
    const title = make("summary", {}, field.title + ": ", make("span", {}, field.says));
    title.dataset.key = field.title;
    fold.append(title);
    if (field.note) fold.append(make("p", {className: "start-explain"}, field.note));
    fold.append(...field.fields.map(inner => fieldBox(inner, send)));
    fold.ontoggle = () => fold.open ? open.add(field.title) : open.delete(field.title);
    return fold;
  }
  const set = make("fieldset", {className: "start-field" + (field.number && !field.number.max ? " one-row" : "")});
  set.append(make("legend", {}, field.title + ": ", make("span", {}, field.says)));
  if (field.note) set.append(make("p", {className: "start-explain"}, field.note));
  const boxes = make("div", {className: "start-boxes"});
  for (const option of field.options || []) {
    if (option.action) {
      const button = make("button", {type: "button", onclick: () => send(option.value)}, option.label);
      button.dataset.key = option.value;
      boxes.append(button);
      continue;
    }
    const input = make("input", {type: field.many ? "checkbox" : "radio", name: field.title, checked: !!option.ticked});
    input.dataset.key = option.value;
    input.onchange = () => send(option.value);
    const label = make("label", {}, input);
    if (option.image) { // A figure on the map, drawn as the map draws you.
      const picture = make("span", {className: "start-picture"});
      picture.style.setProperty("--image", `url("${option.image}")`);
      picture.setAttribute("aria-hidden", "true");
      label.append(picture);
    }
    label.append(option.label);
    boxes.append(option.hear ? make("div", {className: "start-hear"}, hearButton(option), label) : label);
    if (option.slots?.length) boxes.append(slotRow(field, option.slots, send));
  }
  set.append(boxes);
  if (field.number) set.append(numberRow(field.number, send));
  if (field.text) set.append(textRow(field.text, send));
  return set;
}

// drawStart shows the form. It keeps the place and the focus when the same
// page is drawn again, and reads out a new page from its heading.
export function drawStart(form, send) {
  const text = JSON.stringify(form);
  if (held || text === drawn) return;
  drawn = text;
  const answer = send;
  // A choice that's turned down twice gives the same form twice, and the box the
  // browser ticked has to be cleared all the same (owner, 28 December 2026).
  send = command => { drawn = ""; answer(command); };
  const focused = document.activeElement?.dataset?.key;
  const old = document.getElementById("start-body");
  if (old) tops.set(page, {top: old.scrollTop, key: old.contains(document.activeElement) ? focused : "", at: document.activeElement?.getBoundingClientRect().top});
  const body = make("div", {id: "start-body"});
  for (const line of form.lines || []) body.append(make("p", {}, line));
  let group = "";
  for (const field of form.fields || []) {
    if (field.group && field.group !== group) body.append(make("h2", {}, field.group));
    group = field.group;
    body.append(fieldBox(field, send));
  }
  const buttons = make("div", {id: "start-buttons"});
  for (const option of form.buttons || []) {
    const button = make("button", {type: "button", className: option.main ? "main" : "", onclick: () => send(option.value)}, option.label);
    button.dataset.key = option.value;
    buttons.append(button);
  }
  const typing = make("button", {type: "button", className: "typing"});
  typing.setAttribute("aria-controls", "terminal");
  function showTerminal(open) {
    typing.setAttribute("aria-expanded", String(open));
    typing.textContent = open ? "Hide terminal" : "Show terminal";
  }
  showTerminal(document.body.classList.contains("typing"));
  typing.onclick = () => {
    const open = document.body.classList.toggle("typing");
    showTerminal(open);
    if (open) document.getElementById("command").focus();
  };
  buttons.append(typing);
  const title = make("h1", {id: "start-title", tabIndex: -1}, form.title);
  start.replaceChildren(title, body, make("p", {id: "start-note", role: "status"}, form.note || ""), buttons);
  const was = tops.get(form.page) || {top: 0}, turned = page !== form.page;
  page = form.page;
  body.scrollTop = was.top; // Back from a question too, where you were.
  // What was picked stays under the pointer, whatever grew or shrank above it.
  const find = key => key && [...start.querySelectorAll("[data-key]")].find(node => node.dataset.key === key);
  const picked = find(was.key);
  if (picked && body.contains(picked)) body.scrollTop += picked.getBoundingClientRect().top - was.at;
  if (turned) title.focus({preventScroll: true});
  else find(focused)?.focus({preventScroll: true});
}

// waitStart says what's happening while the game answers.
export function waitStart(on, message) {
  start.classList.toggle("waiting", on);
  const note = document.getElementById("start-note");
  if (note && message) { note.textContent = message; drawn = ""; }
}
