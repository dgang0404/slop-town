// SPDX-License-Identifier: GPL-3.0-or-later
// Run with node --test internal/view/sound.test.mjs. No audio device needed.
import test from "node:test";
import assert from "node:assert/strict";
import {hearSounds, setSound} from "./web/sound.js";

test("rapid turns leave quiet gaps and mute reaches sounds between turns", t => {
  t.mock.timers.enable({apis: ["setInterval", "setTimeout"]});
  const clips = [];
  globalThis.Audio = class {
    constructor(url) { this.url = url; clips.push(this); }
    async play() { this.paused = false; }
    pause() { this.paused = true; }
  };
  t.after(() => { setSound(false); delete globalThis.Audio; });
  setSound(true);
  const hear = (...kinds) => hearSounds(kinds.map(kind => ({
    kind, seed: 1, near: 3, loops: kind !== "dog", words: kind
  })), {});
  for (let i = 0; i < 100; i++) {
    hear("steps-stone", "dawn", "rain");
    t.mock.timers.tick(10);
  }
  assert.equal(clips.length, 3);
  assert.ok(clips.every(c => c.volume > 0), "updates prevented the fade in");
  hear("steps-soft", "birds", "rain", "dog");
  assert.equal(clips.length, 4, "a new surface or daylight restarted a burst");
  hear();
  setSound(false);
  assert.ok(clips.every(c => c.paused), "rain or bark escaped mute");
});

test("chatter fades while reading and a crowd shares the pause", t => {
  t.mock.timers.enable({apis: ["setInterval", "setTimeout"]});
  const clips = [], caption = {};
  globalThis.Audio = class {
    constructor() { clips.push(this); }
    async play() { this.paused = false; }
    pause() { this.paused = true; }
  };
  t.after(() => { setSound(false); delete globalThis.Audio; });
  let clock = 0;
  t.mock.method(performance, "now", () => clock);
  setSound(true);
  const chat = kind => hearSounds([{kind, seed: 0, near: 3, loops: true, words: kind}], caption);
  chat("voices-few");
  for (; clock < 5500; clock += 50) t.mock.timers.tick(50);
  assert.ok(clips[0].paused);
  chat("voices-many");
  assert.equal(clips.length, 1);
  assert.equal(caption.textContent, "You hear: voices-many");
  clock = 9000;
  chat("voices-many");
  assert.equal(clips.length, 2);
});
