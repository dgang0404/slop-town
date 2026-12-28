// SPDX-License-Identifier: GPL-3.0-or-later
// The music the character can hear, played aloud once sound's turned on
// (cmd/sloptown/songs.go). Each piece starts where the town has got to in it, and is
// quieter from the next room, and quieter still along the street.

const playing = new Map(); // Each player's piece by where it stands.
const loud = [0, .12, .35, .9]; // By how near it is.
const apart = 100; // Seconds the town may be from the piece before it's moved: an action can run a minute ahead.
let on = false;
let last = [];

export function setSound(wanted) {
  if (on === wanted) return;
  on = wanted;
  hearMusic(last);
}

export function hearMusic(heard, planned = false) {
  last = heard || [];
  const near = new Set();
  for (const h of on ? last : []) {
    near.add(h.ref);
    const at = h.in * 60;
    let one = playing.get(h.ref);
    if (one?.id !== h.ID) {
      one?.audio.pause();
      one = {id: h.ID, audio: new Audio("/music/" + encodeURIComponent(h.ID))};
      if (at) one.audio.currentTime = at;
      playing.set(h.ref, one);
      // A page may not play until it's been clicked or typed in.
      one.audio.play().catch(() => addEventListener("pointerdown", () => playing.get(h.ref) === one && one.audio.play().catch(() => {}), {once: true}));
    } else if (!one.audio.ended && !planned && Math.abs(one.audio.currentTime - at) > apart) {
      one.audio.currentTime = at;
    }
    one.ending = h.in + (planned ? 4 : 1) >= h.Minutes; // A planned day goes by faster than the music.
    one.audio.volume = loud[h.near] || loud[1];
  }
  for (const [ref, one] of playing) {
    if (near.has(ref)) continue;
    // The town can finish a little before the piece does: let the last of it play.
    if (!on || !one.ending) one.audio.pause();
    playing.delete(ref);
  }
}

export function silence() {
  for (const one of playing.values()) one.audio.pause();
  playing.clear();
}
