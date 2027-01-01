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
export function replyOnly(text, tree = [], previous = "") {
  // A poll can contain the end of one turn and the start of another.
  // Only the terminal keeps both. A button and a typed line echo alike.
  const plain = s => s.replace(/\x1b\[[0-9;]+m/g, "");
  const lines = text.split("\n");
  const command = lines.findLastIndex(s => plain(s).startsWith("> "));
  if (command >= 0) lines.splice(0, command + 1);
  else if (previous) lines.unshift(...previous.split("\n"));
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
  for (const raw of lines) {
    const line = plain(raw);
    // The board has its own accessible window. Its terminal drawing
    // arrives one row at a time and would push the answer out of sight.
    if (/^(┌─.*┐|│.*│|└─+┘)$/.test(line) || line === "The game window closes.") continue;
    if (line.trim() === "(“carry on” goes back to work.)" && tree.some(i => i.value === "carry on with the day")) continue;
    if (line.trim() === "Enter a number, or type bye to end the conversation. Any other command ends it too." ||
        line.trim() === "Enter a number or type cancel.") continue;
    if (line.trim() === "What do you say?") { choices = true; continue; }
    if (/^\s*\d+\. /.test(line) && (choices || labels.has(key(line)))) continue;
    if (line.trim()) choices = false;
    out.push(tree.some(i => i.value === "pitch in") ? raw.replace(" (Type pitch in to help.)", "") : raw);
  }
  // A shift can run for hours on one command. Start the reply at
  // the interruption when the fresh buttons are ready to answer it.
  if (tree.some(item => item.ends || item.value === "carry on with the day")) {
    const stop = out.findLastIndex(row => stopped.test(plain(row)) || plain(row) === "You stop waiting.");
    if (stop >= 0) out.splice(0, stop);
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

const stopped = /^(Someone wants a word|Watch out|You're needed|You’re needed|For you|On the stage):/;

// Mirror only a live prompt or exchange in Around you. Keep the colour
// and expression from the original line, even when the menu arrives later.
export function currentExchange(text, tree) {
  if (tree[0]?.shiftTitle) return "";
  const talking = tree.some(item => item.ends);
  const helping = tree.some(item => item.value === "pitch in");
  const paused = tree.some(item => item.value === "carry on with the day");
  if (!talking && !helping && !paused) return "";
  return text.split("\n").findLast(raw => {
    const line = raw.replace(/\x1b\[[0-9;]+m/g, "");
    return (talking && line.includes("“")) ||
      (helping && line.includes("asks you for a hand")) ||
      stopped.test(line);
  }) || "";
}

// The live reply stays separate so later lines from a long action extend it.
// Opening a menu never starts a turn.
export class PlayHistory {
  earlier = [];
  command = "";

  begin(command, reply) {
    if (this.command || reply) {
      this.earlier.push({command:this.command, reply});
      if (this.earlier.length > 2) this.earlier.shift();
    }
    this.command = command;
  }

  // Commands typed at the terminal can arrive together in a single poll.
  read(text, tree, reply) {
    for (const part of text.split(/(?=^(?:\x1b\[[0-9;]+m)*> )/m)) {
      const echo = part.replace(/\x1b\[[0-9;]+m/g, "").match(/^> (.+)/);
      if (echo) {
        this.begin(echo[1], reply);
        reply = "";
      }
      reply = replyOnly(part, tree, reply);
    }
    return reply;
  }
}
