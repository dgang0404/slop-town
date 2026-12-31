// SPDX-License-Identifier: GPL-3.0-or-later
import test from "node:test";
import assert from "node:assert/strict";
import {replyOnly, returnPath} from "./web/replies.js";

test("a shift choice returns to the plan even if its label stays the same", () => {
  const path = ["Work", "Plan my shift", "Block 1"];
  for (const value of ["plan effort 1 normal", "plan game 1", "plan game off"]) {
    assert.deepEqual(returnPath({value, stay:true}, path), path.slice(0, -1));
  }
  assert.equal(returnPath({value:"plan work"}, path), undefined);
  assert.deepEqual(returnPath({value:"slots on", stay:true}, path), path);
});

test("numbered results and news after the choices stay in Play", () => {
  const text = "> shift\n  1. Morning\n  2. Evening\nWhat do you say?\n  1. Hello\n  2. Goodbye\nA bell rings.";
  assert.equal(replyOnly(text), "1. Morning\n  2. Evening\nA bell rings.");
});

test("follow-up choices already on buttons stay out of the story", () => {
  const menu = [{label:"1. What's on your mind?"}, {label:"More topics…",items:[]}];
  const text = "  1. Morning shift\nLee answers.\n  1. What’s on your mind?\n  2. More topics…\nA bell rings.";
  assert.equal(replyOnly(text, menu), "1. Morning shift\nLee answers.\nA bell rings.");
});

test("shift replies keep speech colour and omit instructions already on buttons", () => {
  const menu = [{label:"Pitch in",value:"pitch in"}, {label:"Carry on",value:"carry on with the day"}];
  const words = "\x1b[36mSimone\x1b[0m asks for help.";
  const text = words + " (Type pitch in to help.)\n(“carry on” goes back to work.)";
  assert.equal(replyOnly(text, menu), words);
  assert.equal(replyOnly(text), text);
});
