// SPDX-License-Identifier: GPL-3.0-or-later
// The block label changes with the choice. Return to the four blocks.
export function returnPath(item, path) {
  // Reopen only the fresh Fight list. Never restore an attack confirmation.
  // If the fight ends, reopen falls back to the ordinary menu.
  if (/^(attack |cast at )/.test(item.value) || (path[0] === "Fight" && !item.stay)) return ["Fight"];
  if (!item.stay) return undefined;
  return /^plan (effort|game) /.test(item.value) ? path.slice(0, -1) : path;
}

// What was told, without the typed line or the choices the buttons already show.
export function replyOnly(text, tree = []) {
  // Follow-up questions print only the numbered lines. Compare with the
  // current buttons so a numbered list in the story survives.
  const key = s => s.trim().replace(/^\d+\.\s+/, "").replaceAll("’", "'").replaceAll("...", "…");
  const labels = new Set(tree.map(item => key(item.label.split(" // ")[0])));
  // Arcade moves print with their numbers in the terminal. The page
  // groups those same buttons by opponent.
  if (tree.some(item => item.value === "leave")) {
    for (const item of tree) for (const move of item.items || []) {
      if (/^\d+$/.test(move.value)) labels.add(key(move.label));
    }
  }
  const out = [];
  let choices = false;
  for (const raw of text.split("\n")) {
    const line = raw.replace(/\x1b\[\d+m/g, "");
    if (line.trim() === "(“carry on” goes back to work.)" && tree.some(i => i.value === "carry on with the day")) continue;
    if (line.trim() === "Enter a number, or type bye to end the conversation. Any other command ends it too." ||
        line.trim() === "Enter a number or type cancel.") continue;
    if (line.trim() === "What do you say?") { choices = true; continue; }
    if (/^\s*\d+\. /.test(line) && (choices || labels.has(key(line)))) continue;
    if (line.trim()) choices = false;
    if (!line.startsWith("> ")) out.push(tree.some(i => i.value === "pitch in") ? raw.replace(" (Type pitch in to help.)", "") : raw);
  }
  return out.join("\n").trim();
}

// The group belongs to the whole neighbourhood. Show its existing choices
// on your own square and on the people beside you, including diagonals.
export function squareTalk(tree, view, look) {
  const local = tree.find(item => item.act)?.items;
  if (!local?.some(item => item.value === "talk to the group") || !view?.you) return [];
  const {x, y} = look;
  if (Math.max(Math.abs(x - view.you.X), Math.abs(y - view.you.Y)) > 1) return [];
  const square = view.squares[y]?.[x];
  if (!square?.in_sight || !square.things?.some(t => t.kind === "actor" || t.detail === "you")) return [];
  return local.filter(item => item.value === "talk to the group" || item.value === "listen");
}
