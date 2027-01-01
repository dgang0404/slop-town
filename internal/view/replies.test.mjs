// SPDX-License-Identifier: GPL-3.0-or-later
import test from "node:test";
import assert from "node:assert/strict";
import {replyOnly, returnPath, squareTalk} from "./web/replies.js";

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

test("the same group is reachable on your square and beside you, only when offered", () => {
  const group = {value:"talk to the group"}, listen = {value:"listen"};
  const menu = [{act:true, items:[group, listen, {value:"go out"}]}];
  const people = {in_sight:true, things:[{kind:"actor"}]};
  const view = {you:{X:0,Y:0}, squares:[
    [{in_sight:true, things:[{detail:"you"}]}, {in_sight:true, things:[{kind:"door"}]}, people],
    [{...people, in_sight:false}, people],
  ]};
  for (const [x,y] of [[0,0],[1,1]]) assert.deepEqual(squareTalk(menu,view,{x,y}), [group,listen]);
  for (const [x,y] of [[0,1],[1,0],[2,0]]) assert.deepEqual(squareTalk(menu,view,{x,y}), []);
  assert.deepEqual(squareTalk([{act:true,items:[listen]}],view,{x:0,y:0}), []);
});

test("combat actions return to Fight without restoring an attack or a stale target", () => {
  const confirm = ["Combat and magic", "Lee", "Cast at Lee?"];
  assert.deepEqual(returnPath({value:"cast at Lee"}, confirm), ["Fight"]);
  assert.deepEqual(returnPath({value:"attack Lee"}, ["People", "Lee"]), ["Fight"]);
  assert.deepEqual(returnPath({value:"defend"}, ["Fight"]), ["Fight"]);
  assert.deepEqual(returnPath({value:"power", stay:true}, ["Fight", "Magic"]), ["Fight", "Magic"]);
  assert.equal(returnPath({value:"go home"}, ["Go somewhere"]), undefined);
});

test("practice shows the round without duplicating moves under each opponent", () => {
  const tree = [{label:"Bo…", items:[{label:"Strike Bo", value:"1"}]}, {label:"Leave combat sports", value:"leave"}];
  assert.equal(replyOnly("Round 2.\n1. Strike Bo\n2. Leave combat sports", tree), "Round 2.");
});
