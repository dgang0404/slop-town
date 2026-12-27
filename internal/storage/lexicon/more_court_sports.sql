-- SPDX-License-Identifier: GPL-3.0-or-later
-- Volleyball, squash and netball, one against one (court_sports.go).
INSERT INTO activity VALUES
 ('volleyball','turn',0,0,0,22),('squash','turn',0,0,0,26),('netball','turn',0,0,0,18);
INSERT INTO skill VALUES
 ('volleyball','volleyball','["coordination","strength"]'),('squash','squash','["coordination","strength"]'),('netball','netball','["coordination","perception"]');
UPDATE pattern SET body=json_patch(body,(SELECT json_group_object(id,json_object(
 'Leave',leave_at,'Cover',json('false'),'FarFood',json('false'),'FarToilet',json('false'),'Exertion',exertion))
 FROM activity WHERE id IN ('volleyball','squash','netball'))) WHERE id='activity-data';
UPDATE pattern SET body=json_patch(body,(SELECT json_group_object(id,json_object('Subject',subject,'Stats',json(stats))) FROM skill WHERE id IN ('volleyball','squash','netball'))) WHERE id='skill-data';
INSERT INTO pattern VALUES
 ('sport-volleyball','Volleyball, one a side. First to eleven, two clear. Whoever wins the point serves the next.'),
 ('sport-squash','Squash against the old wall by the field. First to nine, two clear. Whoever wins the point serves the next.'),
 ('sport-netball','A shooting match at the netball ring, one against one. A goal is one. First to seven. The ball changes hands after every shot.'),
 ('words-wall_point','{Who} — {play}. There''s no getting to it.|{Who} — {play}, and it bounces twice.|{Who} — {play}. It''s dead before {other} can reach it.|{Who} — {play}, and nothing but air for {other}.'),
 ('words-wall_fault','{Who} — {play}, or meant for it. It hits the ground before the wall.|{Who} — {play}, and it flies over the top of the wall.|{Who} — {play}, and it goes wide of the line.'),
 ('words-wall_back','{Who} — {play}. It comes back off the wall from {other}.|{Who} — {play}, and it''s scraped up off the ground.|{Who} — {play}. Back off the wall it comes from {other}.'),
 ('words-ring_score','{Who} — {play}, and it drops through the ring.|{Who} — {play}. Clean through.|{Who} — {play}, once round the ring and in.'),
 ('words-ring_miss','{Who} — {play}, and it bounces off the ring.|{Who} — {play}. It falls short.|{Who} — {play}, and it goes over the ring altogether.'),
 ('words-ring_stop','{Who} — {play}, tipped away by {other}.|{Who} — {play}, and off the fingertips of {other}.|{Who} — {play}, straight into the hands of {other}.');
INSERT INTO command_hint(prefix,hint) VALUES
 ('volleyball','play volleyball, one a side, on the field'),
 ('squash','play squash against the wall by the field'),
 ('netball','a shooting match at the netball ring on the field'),
 ('serve it hard','a hard serve: it goes by strength too, and it''s a little harder to land'),
 ('float the serve','a slow serve that''s easy to land'),
 ('wait near the back','be ready for a hard serve'),
 ('wait halfway','be ready for a slow serve'),
 ('spike it','hit it down hard: a little harder to land'),
 ('push it over the top','push it softly over the net'),
 ('jump to block','be ready for a spike'),
 ('hang back to dig','be ready for a soft one'),
 ('lob the serve','serve high into the corner: a little harder'),
 ('serve it low and hard','a hard low serve: it goes by strength too'),
 ('watch the corner','be ready for a high serve into the corner'),
 ('stand off the wall','be ready for a hard low serve'),
 ('hit it down the wall','hard and close to the side'),
 ('play it soft at the front','a soft one that drops by the wall: a little harder'),
 ('cover the side','be ready for one down the side'),
 ('move up the court','be ready for a soft one at the front'),
 ('step in and shoot','the easier shot, and the easier to reach'),
 ('lean back and shoot','a harder shot over their hands'),
 ('stand tall under the ring','be ready for a step in'),
 ('reach over the shot','be ready for one leaning back');
