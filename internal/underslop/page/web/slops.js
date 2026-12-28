// SPDX-License-Identifier: GPL-3.0-or-later
// The page of all thirty slops. The game draws them on the canvas, in the places
// these buttons leave for them.
"use strict";

let all = [], picked = 0, went = 0; // The thirty, which is shown large, and seconds so far.
const BEATEN_BY = { 1: 2, 2: 3, 3: 4, 4: 5, 5: 1 }; // The ring, by the numbers of the magics.
const GRADES = ["", "common", "a specialist", "a veteran", "a leader", "a boss"];
const one = () => $("all").querySelector("[aria-pressed=true]");

function foretell(words) { $("one-does").dataset.first = words; if (all.length) pick(picked); }

function pick(n) {
  picked = n;
  const s = all[n], beater = BEATEN_BY[s.magic];
  for (const b of $("all").querySelectorAll("button")) b.setAttribute("aria-pressed", Number(b.dataset.n) === n);
  $("one-name").textContent = s.name;
  $("one-name").style.color = KINDS[s.magic - 1][2];
  $("one-kind").textContent = KINDS[s.magic - 1][1] + " magic. Grade " + s.grade + " of 5, " + GRADES[s.grade] + ".";
  $("one-does").textContent = [$("one-does").dataset.first, s.does].filter(Boolean).join(" ");
  $("one-beaten").textContent = beater ? KINDS[beater - 1][1] + " beats it." : "No magic beats it, and slop magic heals it.";
  if (screen === "slops" && calm.matches) drawAll(0); // Nothing else will.
}

function showAll() {
  all = underslop.slops();
  $("all").replaceChildren(...KINDS.flatMap(([, name, colour], k) => {
    const head = document.createElement("h3");
    head.textContent = name;
    head.style.color = colour;
    head.style.gridArea = "1 / " + (k + 1);
    return [head, ...all.map((s, n) => [s, n]).filter(([s]) => s.magic === k + 1).map(([s, n]) => {
      const b = document.createElement("button");
      b.dataset.n = n;
      b.style.gridArea = (s.grade + 1) + " / " + (k + 1);
      b.style.setProperty("--kind", colour);
      b.append(document.createElement("span"));
      b.firstChild.textContent = s.name;
      b.addEventListener("focus", () => { if (n !== picked) { foretell(""); pick(n); } });
      b.addEventListener("click", () => { if (n === picked && b === document.activeElement && b.dataset.was) $("meet").focus(); else pick(n); b.dataset.was = "1"; });
      b.addEventListener("blur", () => { delete b.dataset.was; });
      return b;
    })];
  }));
  pick(picked);
}

// drawAll draws them all, a bit further on.
function drawAll(seconds) {
  went += seconds;
  const spots = [], w = innerWidth / 2, h = innerHeight / 2;
  const put = (n, el, under, turn) => { // Under is the room its name takes, in pixels.
    const r = el.getBoundingClientRect(), high = r.height - under;
    spots.push(n, (r.x + r.width / 2) / w - 1, 1 - (r.y + high * .97) / h, r.width * .94 / w, high * .92 / h, turn);
  };
  for (const b of $("all").querySelectorAll("button")) put(Number(b.dataset.n), b, b.firstChild.getBoundingClientRect().height, 0);
  put(picked, $("stage"), 0, Math.round(went * 65536 / 9) % 65536);
  const at = underslop.gallery(Math.round(went * 60), canvas.width / canvas.height, spots); // It can move the memory.
  painter.draw(memory.buffer, at, () => memory.buffer, .55);
}
