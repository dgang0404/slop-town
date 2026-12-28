-- SPDX-License-Identifier: CC0-1.0
-- The parts of a supply chain and what there is to do on a shift (internal/simulation/chain_parts.go, shift_list.go), in our own words.
INSERT INTO pattern(id, body) VALUES
 ('chain-pack-well','Packed tight, with straw in the gaps. The {goods} could go down a flight of stairs.'),
 ('chain-pack-badly','It''s all in, but something shifts when you lift the {goods}.'),
 ('chain-put-well','You put the {goods} where the light falls, and stand back. You''d buy it.'),
 ('chain-put-badly','The {goods} is out, more or less where there was room.'),
 ('fail-chain-part','There''s nothing of yours to do with that just now. “shift” says what''s yours today.'),
 ('chain-part-pack','Pack up the {goods} for {place}'),
 ('chain-part-carry','Take the {goods} to {place}'),
 ('chain-part-put-out','Put out the {goods} from {from}'),
 ('shift-packed','The {goods} for {place}: packed'),
 ('shift-carried','The {goods} for {place}: taken round'),
 ('shift-put','The {goods} from {from}: put out'),
 ('shift-later',' (hand it to somebody who works there)'),
 ('shift-away',' (back at work)'),
 ('shift-left',' (not ready yet)'),
 ('shift-game','Play {work} as a game'),
 ('shift-game-again','Another game of {work}'),
 ('shift-talk','Have a word with {name}'),
 ('shift-rest','Get on with it, and let the rest of the shift go by');
INSERT INTO command_hint(prefix,hint) VALUES
 ('pack the goods','a few minutes: yours to do today, and packed well there''s more to sell'),
 ('put the goods out','a few minutes: yours to do today, and done well there''s more on show');
