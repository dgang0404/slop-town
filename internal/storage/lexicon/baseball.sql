-- SPDX-License-Identifier: GPL-3.0-or-later
-- Baseball, one against one (baseball.go).
INSERT INTO activity VALUES ('baseball','turn',0,0,0,18);
INSERT INTO skill VALUES ('baseball','baseball','["coordination","strength"]');
UPDATE pattern SET body=json_patch(body,(SELECT json_group_object(id,json_object(
 'Leave',leave_at,'Cover',json('false'),'FarFood',json('false'),'FarToilet',json('false'),'Exertion',exertion))
 FROM activity WHERE id='baseball')) WHERE id='activity-data';
UPDATE pattern SET body=json_patch(body,(SELECT json_group_object(id,json_object('Subject',subject,'Stats',json(stats))) FROM skill WHERE id='baseball')) WHERE id='skill-data';
INSERT INTO pattern VALUES
 ('sport-baseball','Baseball, one against one, {count} innings. Three strikes and you''re out, four balls and you walk, three out and the sides change. You can''t see what the other has in mind.'),
 ('words-bat_looked','{Who} — watching {pitch} go by, and it''s a strike.|{Who} — bat on the shoulder. {Other} — {pitch}, right over the plate. Strike.|{Who} — not a twitch, and {pitch} catches the corner. Strike.'),
 ('words-bat_missed','{Who} — a swing at {pitch}, and nothing but air. Strike.|{Who} — a big swing, well after {pitch} has gone. Strike.|{Who} — fooled by {pitch}. Strike.|{Who} — a swing over the top of {pitch}. Strike.'),
 ('words-bat_ball','{Who} — letting {pitch} go. It''s wide. Ball.|{Who} — a good eye. It''s off the plate. Ball.|{Who} — no swing, and it''s low. Ball.'),
 ('words-bat_struck_out','{Who} — struck out by {pitch}.|{Who} — that''s three strikes. Out.|{Other} — {pitch}, and that''s strike three. Out.'),
 ('words-bat_walk','{Who} — four balls, and a stroll to first.|{Other} — four balls. The batter walks.'),
 ('words-bat_caught','{Who} — high, high up, and down into the hands of {other}. Out.|{Who} — a tower of a hit, and not far enough. Caught by {other}.|{Who} — all of it up and none of it out. Caught.'),
 ('words-bat_grounded','{Who} — along the ground, picked up by {other} and thrown to first. Out.|{Who} — a hard bouncer, straight to {other}. Out at first.|{Who} — a dribbler down the line. Out by a step.'),
 ('words-bat_single','{Who} — a clean hit past {other}. Safe on first.|{Who} — a neat one over the infield. A single.|{Who} — just enough of {pitch} to get to first.'),
 ('words-bat_double','{Who} — into the gap, and all the way to second.|{Who} — off the far fence. A double.|{Who} — it keeps rolling, and that''s second base.'),
 ('words-bat_homer','{Who} — up, out and over the fence. A home run.|{Who} — the crack of it says everything. Home run.|{Who} — {pitch}, and it''s still going. A home run.'),
 ('bat-run','One run in.'),
 ('bat-runs','{n} runs in.'),
 ('bat-change','Three out, and the sides change. {left} to {right}.'),
 ('bat-count','Strikes {strikes}, balls {balls}, out {outs}.');
INSERT INTO command_hint(prefix,hint) VALUES
 ('baseball','play a short game of baseball on the field'),
 ('throw hard','a fast one at the plate: easiest to place'),
 ('throw a curve','harder to place, and harder to hit'),
 ('throw off the plate','tempt a swing at one they can''t reach: a ball if they let it go'),
 ('swing for the fence','harder to hit, for a double or a home run, or a catch'),
 ('meet the ball','the surest way to a hit'),
 ('let it go','no swing: good if it''s off the plate, a strike if it isn''t');
