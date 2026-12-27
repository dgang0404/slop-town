-- SPDX-License-Identifier: GPL-3.0-or-later
-- The town council and its hall (docs/plans/council-and-care.md; roadmap
-- step 12, owner, 14 and 17 December 2026). The base game's council is the
-- town's own people, chosen at open meetings. Each setting has its own words
-- for the body and the hall it meets in: a seeded pick, kept with the town.
INSERT INTO pattern VALUES
 ('words-council_name-present-day','the town council|the community council'),
 ('words-council_hall-present-day','town hall|community hall'),
 ('words-council_name-twenties','the town council|the borough council|the parish council'),
 ('words-council_hall-twenties','town hall|meeting house|assembly rooms'),
 ('words-council_name-fifties','the town council|the borough council|the parish council'),
 ('words-council_hall-fifties','town hall|co-operative hall|meeting house'),
 ('words-council_name-colony','the colony assembly|the settlers'' council'),
 ('words-council_hall-colony','assembly dome|common hall|meeting house'),
 ('words-council_name-after-the-floods','the rebuilding council|the town assembly'),
 ('words-council_hall-after-the-floods','meeting house|common hall'),
 ('words-council_name-garden-town','the co-operative|the common council|the town assembly'),
 ('words-council_hall-garden-town','co-operative hall|common house|meeting house'),
 ('words-council_name','the town council'),
 ('words-council_hall','town hall');

-- The meetings (council_meeting.go).
INSERT INTO pattern VALUES
 ('council-open','{chair} opens the meeting of {council}.'),
 ('council-close','The meeting is closed, and chairs {~c_scrape} back.'),
 ('council-raise','{chair} puts it to the meeting: {matter}.'),
 ('council-matter-carrier','another carrier for {place}, whose deliveries keep going wrong'),
 ('council-matter-wages-up','raising the town''s wages a step'),
 ('council-matter-wages-down','lowering the town''s wages a step, to keep within the council''s budget'),
 ('council-matter-taxes-up','raising taxes a little, to fill the council''s budget'),
 ('council-matter-taxes-down','lowering taxes a little, since the council''s budget can manage'),
 ('council-matter-help','help for {place}, which is short of money to pay its staff'),
 ('trouble-short-sign','A card in the window says it closes early, for now.'),
 ('trouble-closed-sign','A card in the window says it''s closed for a few days.'),
 ('council-voice-for','{name} stands and speaks for it.'),
 ('council-voice-against','{name} stands and speaks against it.'),
 ('council-carried','Hands go up, {yes} to {no}. It''s carried.'),
 ('council-lost','Hands go up, {yes} to {no}. It falls.'),
 ('council-no-hands','Too few of the council are here to decide it. It waits for {~cn_night}.'),
 ('council-say-for','Speak for it'),
 ('council-say-against','Speak against it'),
 ('council-sit','You find a {~c_seat} and listen.'),
 ('council-now','They''re on {matter}.'),
 ('council-you-for','You stand and speak for it. {~c_heads}.'),
 ('council-you-against','You stand and speak against it. {~c_heads}.'),
 ('fail-council','There''s no meeting here just now.'),
 ('fail-council-speak','It isn''t the time to speak to that.'),
 ('council-command-note','sit in on the council''s meeting, or speak for or against what''s put to it');
INSERT INTO command_hint(prefix,hint) SELECT 'council',body FROM pattern WHERE id='council-command-note';

-- Standing for a seat (council_seat.go).
INSERT INTO pattern VALUES
 ('council-matter-seat','the seat {holder} holds, with {standing} standing'),
 ('council-matter-seat-empty','the seat {holder} held, with nobody standing'),
 ('council-raise-seat','{chair} says the seat {holder} holds has come up. Standing for it: {standing}.'),
 ('council-raise-seat-none','{chair} says the seat {holder} holds has come up, and nobody stands for it.'),
 ('council-tally','Hands go up: {tally}.'),
 ('council-raise-own','{chair} says their own seat has come up. Standing for it: {standing}.'),
 ('council-raise-own-none','{chair} says their own seat has come up, and nobody stands for it.'),
 ('council-stands-says','{name} stands and says why the seat should be theirs.'),
 ('council-say-self','Say why the seat should be yours'),
 ('council-you-self','You stand and say why the seat should be yours. {~c_heads}.'),
 ('council-seat-gone','The seat was {~cn_settled} already.'),
 ('council-seat-empty','Nobody stands for it, and the seat {~cn_empty}.'),
 ('council-seat-kept','Nobody stands against {name}, who keeps the seat.'),
 ('council-seat-you','The seat is yours{~cn_yours}'),
 ('council-seat-held','{name} keeps the seat.'),
 ('council-seat-won','{name} takes the seat.'),
 ('council-seat-you-lost','Your seat is someone else''s {~cn_now}.'),
 ('council-stand','You put your name down to stand for the council. When a seat comes up, {~cs_decide}.'),
 ('fail-council-standing','Your name is down already.'),
 ('fail-council-stand','Names are put down at the hall, while it''s open.');

-- The free kitchen and rations (council_kitchen.go). Nothing here is meat,
-- so a vegan-only town's kitchen reads the same.
INSERT INTO pattern VALUES
 ('kitchen-meal','You''re handed a bowl of {~kitchen_meal} and {~kitchen_side}, and find a seat at the long table.'),
 ('kitchen-ration','You''re handed the day''s ration: {~kitchen_ration}. It fills you, and that''s all it does.'),
 ('kitchen-seen','{name} sits down to a plate at the long table.'),
 ('fail-kitchen','The kitchen at the hall isn''t serving just now.'),
 ('fail-kitchen-out','The day''s rations have all gone. There''ll be more tomorrow.'),
 ('fail-kitchen-fed','You''ve eaten here already.'),
 ('kitchen-command-note','sit down to the free kitchen''s meal at the hall, when it''s serving'),
 ('words-kitchen_meal','vegetable soup|lentil stew|barley broth|bean stew|leek and potato soup|pea soup'),
 ('words-kitchen_side','a heel of bread|a hunk of bread|two slices of bread|a bread roll'),
 ('words-kitchen_ration','a dry oatcake and a cup of thin soup|a heel of yesterday''s bread and a boiled potato|a hard biscuit and a cup of weak tea|a cold boiled potato and a spoonful of beans');
INSERT INTO command_hint(prefix,hint) SELECT 'kitchen',body FROM pattern WHERE id='kitchen-command-note';
