// SPDX-License-Identifier: GPL-3.0-or-later
import test from "node:test";
import assert from "node:assert/strict";
import {PlayHistory, currentExchange, replyOnly, returnPath, squareTalk} from "./web/replies.js";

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

test("an interruption after the work game replaces the old answer across polls", () => {
  const menu = [{label:"Carry on",value:"carry on with the day"}];
  const old = "You serve someone. Stop for a bite to eat or carry on?";
  const question = "\x1b[35mSomeone wants a word:\x1b[39m Vera asks, “Can you help?” (ー_ー゛)";
  const text = replyOnly("The game window closes.\n\x1b[33m> carry on\x1b[39m\n" + question, menu, old);
  assert.equal(text, question);
  assert.equal(currentExchange(text, menu), question);
  assert.equal(currentExchange(text, [{shiftTitle:"Block 3"}]), "");
  assert.equal(replyOnly("> carry on\n", menu, text), "");
});

test("the page keeps the work result and question while the terminal draws a board", () => {
  let reply = "You got it right.";
  for (const row of ["┌─ Round ─┐", "│ @ . . . │", "└─────────┘", "Try the door?"]) {
    reply = replyOnly(row, [], reply);
  }
  assert.equal(reply, "You got it right.\nTry the door?");
});

test("Around you follows a lunch conversation until the player leaves it", () => {
  const tree = [{label:"End the conversation",ends:"Talking with Jarrah"}];
  const reply = "Jarrah replies, “That's all right.”";
  assert.equal(currentExchange("Jarrah says, “Hello.”\n" + reply, tree), reply);
  assert.equal(currentExchange(reply, []), "");
});

test("a conversation that interrupts automatic work starts at the stop", () => {
  const text = "You stop waiting.\nJarrah says, “Hello.”";
  assert.equal(replyOnly(text, [{label:"Bye",ends:"Talking with Jarrah"}], "You spill the sweets."), text);
  assert.equal(replyOnly(text, [], "You spill the sweets."), "You spill the sweets.\n" + text);
});

test("Play keeps two previous replies and extends the current one across polls", () => {
  const history = new PlayHistory();
  history.begin("look", "");
  const reply = history.read("A bell.\n> listen\nMusic.\n\x1b[33m> wait\x1b[39m\nFootsteps.", [], "A street.");
  assert.equal(history.read("Someone arrives.", [], reply), "Footsteps.\nSomeone arrives.");
  assert.deepEqual(history.earlier, [{command:"look", reply:"A street.\nA bell."}, {command:"listen", reply:"Music."}]);
  history.begin("wait", reply);
  assert.deepEqual(history.earlier, [{command:"listen", reply:"Music."}, {command:"wait", reply:"Footsteps."}]);
  assert.equal(history.command, "wait");
});
