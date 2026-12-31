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
