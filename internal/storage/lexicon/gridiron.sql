-- SPDX-License-Identifier: GPL-3.0-or-later
-- American football, one against one (gridiron.go).
INSERT INTO activity VALUES ('american-football','turn',0,0,0,28);
INSERT INTO skill VALUES ('american-football','American football','["strength","coordination"]');
UPDATE pattern SET body=json_patch(body,(SELECT json_group_object(id,json_object(
 'Leave',leave_at,'Cover',json('false'),'FarFood',json('false'),'FarToilet',json('false'),'Exertion',exertion))
 FROM activity WHERE id='american-football')) WHERE id='activity-data';
UPDATE pattern SET body=json_patch(body,(SELECT json_group_object(id,json_object('Subject',subject,'Stats',json(stats))) FROM skill WHERE id='american-football')) WHERE id='skill-data';
INSERT INTO pattern VALUES
 ('sport-american-football','American football, one against one. {count} turns each with the ball, from fifty yards out. Four downs to make every ten yards. Six for carrying it over the line and one for the kick after, or three for a kick at goal.'),
 ('words-grid_gain','{Who} — {play}, good for {yards}.|{Who} — {play}, and {yards} yards before {other} drags it down.|{Who} — {play}. {yards} yards.|{Who} — {play}, and it makes {yards} before the tag.'),
 ('words-grid_none','{Who} — {play}, straight into {other}. Nothing gained.|{Who} — {play}, and no way through.|{Who} — {play}. Not a yard in it.'),
 ('words-grid_loss','{Who} — {play}, and {yards} yards back the wrong way.|{Who} — {play}, caught behind the line for a loss of {yards}.|{Who} — {play}, and it goes backwards by {yards}.'),
 ('words-grid_dropped','{Who} — {play}, and it drops to the grass.|{Who} — {play}, just past the fingertips.|{Who} — {play}, batted down by {other}.'),
 ('words-grid_taken','{Who} — {play}, and it''s picked out of the air by {other}.|{Who} — {play}, right into the arms of {other}.|{Who} — {play}, and {other} had it read all along. It''s taken.'),
 ('words-grid_over','{Who} — {play}, and over the line. Touchdown.|{Who} — {play}, all the way in. Touchdown, for six.|{Who} — {play}, and nobody''s stopping that. Touchdown.'),
 ('words-grid_kick_good','{Who} — a kick from {yards} yards, and it sails between the posts. Three.|{Who} — a kick from {yards} yards. High, straight and good for three.'),
 ('words-grid_kick_wide','{Who} — a kick from {yards} yards, and it drifts wide.|{Who} — a kick from {yards} yards, and it drops short.'),
 ('grid-extra','The kick after goes over for one more.'),
 ('grid-extra-missed','The kick after goes wide.'),
 ('grid-first','That''s the ten: four more downs.'),
 ('grid-downs','Out of downs.'),
 ('grid-where','Down {down}, {need} to make, {line} to the line.'),
 ('grid-change','The ball changes hands. {left} to {right}.');
INSERT INTO command_hint(prefix,hint) VALUES
 ('american-football','play American football, one against one, on the field'),
 ('run up the middle','a few yards, most times'),
 ('throw it short','a bit further, and it may be dropped'),
 ('throw it long','a long way if it''s caught, which is a lot harder'),
 ('kick for goal','three points, easier from nearer, and it ends your turn with the ball'),
 ('crowd the line','be ready for a run'),
 ('cover the short throw','be ready for a short one'),
 ('hang back for the long one','be ready for a long one');
