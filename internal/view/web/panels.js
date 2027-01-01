// SPDX-License-Identifier: GPL-3.0-or-later

// Resize neighbours in the grid's own units. Keep a separate balance for
// each set of panels so opening a game never takes over the usual layout.
export function resizePanels() {
  const main = document.querySelector("main");
  split(main, true);
  split(document.getElementById("maps"), false);
  split(document.getElementById("play"), false);
  for (const pane of document.querySelectorAll(".play-split")) split(pane, false);
}

function split(grid, columns) {
  const track = columns ? "gridTemplateColumns" : "gridTemplateRows";
  const size = columns ? "width" : "height";
  const start = columns ? "left" : "top";
  const point = columns ? "clientX" : "clientY";
  const names = {maps:"Map", game:"Game or belongings", commands:"Play", play:"Play", terminal:"Terminal",
    do:"Actions", "act-dialog":"Actions", around:"Around you"};
  const minimum = columns ? 200 : grid.id === "maps" ? 180 : grid.classList.contains("play-split") ? 64 : 120;
  const handles = [];
  let key, panels, gap, drag;
  const sizes = () => panels.map(p => p.getBoundingClientRect()[size]);
  function apply(parts) {
    const room = grid.getBoundingClientRect()[size] - gap * (panels.length - 1);
    const min = Math.min(minimum, Math.floor(room / panels.length));
    grid.style[track] = parts.map(n => `minmax(${min}px, ${n}fr)`).join(" ");
  }
  function move(i, parts, delta) {
    const total = parts[i] + parts[i+1];
    const min = Math.min(minimum, total / 2);
    const next = parts.slice();
    next[i] = Math.max(min, Math.min(total-min, parts[i]+delta));
    next[i+1] = total-next[i];
    apply(next);
    localStorage.setItem(key, JSON.stringify(next));
    position();
  }
  function reset() {
    localStorage.removeItem(key);
    grid.style[track] = "";
    position();
  }
  function handle(i) {
    const bar = document.createElement("div");
    bar.className = "divider";
    bar.tabIndex = 0;
    bar.setAttribute("role", "separator");
    bar.setAttribute("aria-orientation", columns ? "vertical" : "horizontal");
    const label = p => names[p.id] || p.getAttribute("aria-label");
    bar.setAttribute("aria-label", label(panels[i]) + " and " + label(panels[i+1]));
    bar.title = "Drag or use arrow keys to resize. Double-click or press Home to reset.";
    bar.onpointerdown = e => {
      if (e.button !== 0 || !e.isPrimary) return;
      drag = {id:e.pointerId, at:e[point], parts:sizes()};
      bar.setPointerCapture(e.pointerId);
    };
    bar.onpointermove = e => {
      if (drag?.id === e.pointerId) move(i, drag.parts, e[point]-drag.at);
    };
    bar.onlostpointercapture = () => { drag = null; };
    bar.ondblclick = reset;
    bar.onkeydown = e => {
      if (e.key === "Tab") return;
      e.stopPropagation(); // The arrow keys must never walk the character.
      const arrows = columns ? ["ArrowLeft","ArrowRight"] : ["ArrowUp","ArrowDown"];
      if (e.key === "Home") reset();
      else if (arrows.includes(e.key)) move(i, sizes(), e.key === arrows[0] ? -16 : 16);
      else return;
      e.preventDefault();
    };
    grid.append(bar);
    return bar;
  }
  function position() {
    if (!handles.length) return;
    const parts = sizes();
    let offset = 0;
    handles.forEach((bar,i) => {
      offset += parts[i];
      bar.style[start] = offset + "px";
      bar.style[size] = gap + "px";
      bar.setAttribute("aria-valuenow", Math.round(100*parts[i]/(parts[i]+parts[i+1])));
      offset += gap;
    });
  }
  function update() {
    const style = getComputedStyle(grid);
    const shown = style.display === "grid" && grid.clientWidth ?
      [...grid.children].filter(p => !p.classList.contains("divider") && p.getClientRects().length) : [];
    const layout = "slop-panels-" + (document.querySelector("main").classList.contains("big-map") ? "big-" : "") +
      shown.map(p => p.id === "act-dialog" ? "do" : p.id || p.className).join("-");
    panels = shown;
    gap = parseFloat(columns ? style.columnGap : style.rowGap);
    if (key !== layout) {
      key = layout;
      grid.style[track] = "";
      drag = null;
      handles.splice(0).forEach(h => h.remove());
      for (let i=0; i+1<panels.length; i++) handles.push(handle(i));
    }
    if (!handles.length) return;
    let saved;
    try { saved = JSON.parse(localStorage.getItem(key)); } catch { /* Use the default grid. */ }
    if (Array.isArray(saved) && saved.length === panels.length && saved.every(n => Number.isFinite(n) && n > 0)) apply(saved);
    position();
  }
  const watcher = new ResizeObserver(update);
  watcher.observe(grid);
  for (const panel of grid.children) watcher.observe(panel);
  // A dialog moves between columns, replacing the actions in place.
  new MutationObserver(update).observe(grid, {attributes:true, attributeFilter:["class","hidden"], childList:true});
}
