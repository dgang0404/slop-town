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

// The town's own sounds (internal/simulation/sounds.go): what goes on does so until
// it's out of hearing, fading in and out, and a bark is heard once. They're under any
// music, and what's heard is said in words too.
const around = new Map();
const under = [0, .15, .35, .7];

function fade(one, to, then) {
  clearInterval(one.fading);
  one.fading = setInterval(() => {
    const by = to - one.audio.volume;
    one.audio.volume = Math.min(1, Math.max(0, Math.abs(by) < .04 ? to : one.audio.volume + Math.sign(by) * .04));
    if (one.audio.volume === to) { clearInterval(one.fading); then?.(); }
  }, 50);
}

export function hearSounds(heard, says) {
  const sounds = on ? heard || [] : [];
  says.hidden = !sounds.length;
  says.textContent = sounds.length ? "You hear: " + sounds.map(h => h.words).join(" ") : "";
  const music = playing.size ? .5 : 1;
  const now = new Set();
  for (const h of sounds) {
    const address = `/sound/${encodeURIComponent(h.kind)}?seed=${h.seed}`, loud = (under[h.near] || under[1]) * music;
    now.add(h.kind);
    let one = around.get(h.kind);
    if (one?.address !== address) {
      one?.audio.pause();
      one = {address, audio: new Audio(address)};
      one.audio.loop = !!h.loops;
      one.audio.volume = h.loops ? 0 : loud;
      around.set(h.kind, one);
      one.audio.play().catch(() => h.loops && addEventListener("pointerdown", () => around.get(h.kind) === one && one.audio.play().catch(() => {}), {once: true}));
    }
    if (h.loops) fade(one, loud);
  }
  for (const [kind, one] of around) {
    if (now.has(kind)) continue;
    around.delete(kind);
    if (one.audio.loop) fade(one, 0, () => one.audio.pause());
  }
}

export function silence() {
  for (const one of around.values()) { clearInterval(one.fading); one.audio.pause(); }
  around.clear();
  for (const one of playing.values()) one.audio.pause();
  playing.clear();
}
