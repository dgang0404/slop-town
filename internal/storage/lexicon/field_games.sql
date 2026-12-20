-- SPDX-License-Identifier: GPL-3.0-or-later
INSERT INTO activity VALUES
 ('archery','turn',0,0,0,30),('rounders','turn',0,0,0,18),('hockey','turn',0,0,0,14);
INSERT INTO skill VALUES
 ('archery','archery','["coordination","perception"]'),('rounders','rounders','["coordination","strength"]'),('hockey','field hockey','["coordination","perception"]');
UPDATE pattern SET body=json_patch(body,(SELECT json_group_object(id,json_object(
 'Leave',leave_at,'Cover',json('false'),'FarFood',json('false'),'FarToilet',json('false'),'Exertion',exertion))
 FROM activity WHERE id IN ('archery','rounders','hockey'))) WHERE id='activity-data';
UPDATE pattern SET body=json_patch(body,(SELECT json_group_object(id,json_object('Subject',subject,'Stats',json(stats))) FROM skill WHERE id IN ('archery','rounders','hockey'))) WHERE id='skill-data';
INSERT INTO pattern VALUES
 ('sport-archery','{count} arrows each in ends of three. The rings score one to ten, with ten at the centre.'),
 ('sport-hockey','Field hockey shoot-out. Five attempts each from the circle, taking turns in goal.'),
 ('sport-rounders','A short game of rounders, {count} balls each. Hit and reach second for half or fourth for a rounder. A catch or a stumped post puts you out.'),
 ('arrow-hit','{who} — the arrow strikes the target for {points}.'),
 ('arrow-miss','{who} — the arrow sails past the target.'),
 ('shot-wide','{who} — the shot goes wide.'),
 ('shot-saved','{who} — the keeper blocks the shot.'),
 ('shot-goal','{who} — the ball skims across the line for a goal.'),
 ('run-caught','{who} — caught before the ball touches the grass.'),
 ('run-out','{who} — the fielder stumps the post first.'),
 ('run-half','{who} — safe for half a rounder.'),
 ('run-full','{who} — all four posts on a single hit, a rounder.'),
 ('run-empty','{who} — safe at second without a hit, no score.'),
 ('field-winner','The win goes to {winner}, with the score at {left} to {right}.'),
 ('field-level','Level at {left} each.'),
 ('field-solo','Final score, {left}.');

INSERT INTO command_hint(prefix,hint) VALUES
 ('rounders','play a short game of rounders on the field'),
 ('hockey','take turns shooting and guarding the goal'),
 ('archery','shoot an end of arrows at the field'),
 ('aim for gold','risk missing for a higher score'),
 ('hold steady','aim for a wider part of the target'),
 ('guard left','cover the left side of the goal'),
 ('guard right','cover the right side of the goal'),
 ('shoot left','aim to the left of the keeper'),
 ('shoot right','aim to the right of the keeper'),
 ('stop at second','try for half a rounder after a hit'),
 ('run for fourth','try to get all the way round'),
 ('throw to second','try to put the runner out at second'),
 ('throw to fourth','try to put the runner out at fourth'),
 ('let my character play','let your character choose this turn');
