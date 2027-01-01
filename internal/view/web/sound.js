// SPDX-License-Identifier: GPL-3.0-or-later
// The music the character can hear, played aloud once sound's turned on
// (cmd/sloptown/songs.go). Each piece starts where the town has got to in it, then
// plays at its own speed to its end however fast the town goes, and is quieter from
// the next room, and quieter still along the street.

const playing = new Map(); // Each player's piece by where it stands.
const loud = [0, .12, .35, .9]; // By how near it is.
let on = false;
let last = [];

export function setSound(wanted) {
  if (on === wanted) return;
  on = wanted;
  if (!on) silence();
  hearMusic(last);
}

// whenTouched waits for a click or a key: a page may make no sound before one.
function whenTouched(then) {
  const go = () => {
    if (navigator.userActivation?.hasBeenActive === false) return; // Shift by itself doesn't count.
    removeEventListener("pointerup", go);
    removeEventListener("keydown", go);
    then();
  };
  addEventListener("pointerup", go);
  addEventListener("keydown", go);
}

// address is where a piece is, played by whoever's playing it.
function address(h) {
  const own = /^(playing|singing)\//.test(h.ref) ? `?on=${encodeURIComponent(h.player)}&slips=${h.slips || 0}&seed=${h.from || 0}${h.hands ? "&hands=" + encodeURIComponent(h.hands) : ""}` : "";
  return "/music/" + encodeURIComponent(h.ID) + own;
}

export function hearMusic(heard) {
  last = heard || [];
  const near = new Set();
  for (const h of on ? last : []) {
    let one = playing.get(h.ref);
    if (one?.id === h.ID && !h.over && (one.hands || "") !== (h.hands || "")) { // Somebody's come in: the same piece from here on, with their part in it.
      const at = one.audio.currentTime;
      one.audio.pause();
      one.hands = h.hands;
      one.audio = new Audio(address(h));
      one.audio.currentTime = at;
      one.audio.play().catch(() => {});
    }
    if (one && h.theirs && !one.audio.ended && !one.audio.error) {
      // A neighbour's next piece waits for the last to finish, however fast the town goes.
    } else if (one?.id !== h.ID || one.over && !h.over) { // Another piece, or the same one put on again.
      if (h.over) continue; // It was over before anybody here heard it.
      one?.audio.pause();
      one = {id: h.ID, hands: h.hands, audio: new Audio(address(h))};
      if (h.in && !h.yours) one.audio.currentTime = h.in * 60; // Your own playing is heard from the first note.
      playing.set(h.ref, one);
      // A page may not play until it's been clicked or typed in.
      one.audio.play().catch(() => whenTouched(() => playing.get(h.ref) === one && one.audio.play().catch(() => {})));
    }
    near.add(h.ref);
    one.over = !!h.over; // Over in the town: what's left of it still plays.
    one.audio.volume = loud[h.near] || loud[1];
  }
  for (const [ref, one] of playing) {
    if (near.has(ref)) continue;
    one.audio.pause();
    playing.delete(ref);
  }
}

// The town's own sounds (internal/simulation/sounds.go): what goes on does so until
// it's out of hearing, fading in and out, and a bark is heard once. They're under any
// music, and what's heard is said in words too.
const around = new Map();
// A bark can outlast its turn and rain can fade after leaving earshot.
// Keep them within reach of mute until playback actually stops.
const audible = new Set();
const under = [0, .15, .35, .7];

function fade(one, to, then) {
  if (one.target === to) return; // Rapid map updates must not restart the fade.
  one.target = to;
  clearInterval(one.fading);
  one.fading = setInterval(() => {
    const by = to - one.audio.volume;
    one.audio.volume = Math.min(1, Math.max(0, Math.abs(by) < .04 ? to : one.audio.volume + Math.sign(by) * .04));
    if (one.audio.volume === to) { clearInterval(one.fading); then?.(); }
  }, 50);
}

// A change of surface or a rush of town turns must not start another
// burst. Time these gaps by the listener's clock, just like music.
const nextBurst = new Map();
function occasional(h) {
  const seed = h.seed >>> 0;
  // Leave room to read, even if more people join the conversation.
  if (h.kind === "voices-few" || h.kind === "voices-many")
    return {group:"voices", duration:4000 + seed % 3001, gap:5000 + (seed >>> 12) % 5001};
  const feet = h.kind.startsWith("steps-");
  if (!feet && h.kind !== "dawn" && h.kind !== "birds") return null;
  return feet
    ? {group:"steps", duration:1200 + seed % 1001, gap:8000 + (seed >>> 10) % 8001}
    : {group:"birds", duration:3000 + seed % 3001, gap:20000 + (seed >>> 12) % 20001};
}

function stopAmbient(one) {
  audible.delete(one);
  clearTimeout(one.stop);
  clearInterval(one.fading);
  one.audio.pause();
}

export function hearSounds(heard, says) {
  const sounds = on ? heard || [] : [];
  says.hidden = !sounds.length;
  says.textContent = sounds.length ? "You hear: " + sounds.map(h => h.words).join(" ") : "";
  const music = [...playing.values()].some(one => !one.audio.ended) ? .5 : 1;
  const now = new Set();
  for (const h of sounds) {
    const address = `/sound/${encodeURIComponent(h.kind)}?seed=${h.seed}`, loud = (under[h.near] || under[1]) * music;
    const burst = occasional(h);
    let one = around.get(h.kind);
    if (burst && one?.address !== address && performance.now() < nextBurst.get(burst.group)) continue;
    now.add(h.kind);
    if (one?.address !== address) {
      if (one) stopAmbient(one);
      one = {address, audio: new Audio(address)};
      if (burst) {
        nextBurst.set(burst.group, performance.now() + burst.duration + burst.gap);
        one.stop = setTimeout(() => {
          if (around.get(h.kind) !== one) return;
          around.delete(h.kind);
          fade(one, 0, () => stopAmbient(one));
        }, burst.duration);
      }
      one.audio.loop = !!h.loops && !burst;
      one.audio.volume = h.loops ? 0 : loud;
      around.set(h.kind, one);
      audible.add(one);
      const finished = () => audible.delete(one);
      one.audio.onended = one.audio.onerror = finished;
      one.audio.play().catch(() => {
        if (!h.loops) return finished();
        whenTouched(() => around.get(h.kind) === one && one.audio.play().catch(finished));
      });
    }
    if (h.loops) fade(one, loud);
  }
  for (const [kind, one] of around) {
    if (now.has(kind)) continue;
    around.delete(kind);
    if (one.stop !== undefined || !on) stopAmbient(one);
    else if (one.audio.loop) fade(one, 0, () => stopAmbient(one));
  }
}

export function silence() {
  for (const one of audible) stopAmbient(one);
  nextBurst.clear();
  around.clear();
  for (const one of playing.values()) one.audio.pause();
  playing.clear();
}
