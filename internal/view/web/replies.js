// SPDX-License-Identifier: GPL-3.0-or-later
// The block label changes with the choice. Return to the four blocks.
export function returnPath(item, path) {
  if (!item.stay) return undefined;
  return /^plan (effort|game) /.test(item.value) ? path.slice(0, -1) : path;
}

// What was told, without the typed line or the choices the buttons already show.
export function replyOnly(text) {
  const out = [];
  let choices = false;
  for (const line of text.split("\n")) {
    if (line === "What do you say?") { choices = true; continue; }
    if (choices && /^\s+\d+\. /.test(line)) continue;
    if (line.trim()) choices = false;
    if (!line.startsWith("> ")) out.push(line);
  }
  return out.join("\n").trim();
}
