-- SPDX-License-Identifier: GPL-3.0-or-later
-- Tennis, badminton and one-against-one basketball (court_sports.go).
INSERT INTO activity VALUES
 ('tennis','turn',0,0,0,22),('badminton','turn',0,0,0,20),('basketball','turn',0,0,0,24);
INSERT INTO skill VALUES
 ('tennis','tennis','["coordination","strength"]'),('badminton','badminton','["coordination","perception"]'),('basketball','basketball','["coordination","strength"]');
UPDATE pattern SET body=json_patch(body,(SELECT json_group_object(id,json_object(
 'Leave',leave_at,'Cover',json('false'),'FarFood',json('false'),'FarToilet',json('false'),'Exertion',exertion))
 FROM activity WHERE id IN ('tennis','badminton','basketball'))) WHERE id='activity-data';
UPDATE pattern SET body=json_patch(body,(SELECT json_group_object(id,json_object('Subject',subject,'Stats',json(stats))) FROM skill WHERE id IN ('tennis','badminton','basketball'))) WHERE id='skill-data';
INSERT INTO pattern VALUES
 ('sport-tennis','A tie-break at tennis. First to seven points, two clear. One serve, and then two each by turns.'),
 ('sport-badminton','One game of badminton. First to eleven, two clear. Whoever wins the point serves the next.'),
 ('sport-basketball','One against one at a single hoop. A basket is one point, or two from distance. First to eleven. The ball changes hands after every go.'),
 ('words-court_point','{Who} — {play}. There''s no reaching it.|{Who} — {play}, and it lands clean.|{Who} — {play}. It''s past {other} and gone.|{Who} — {play}. It bounces twice before {other} can get there.'),
 ('words-court_fault','{Who} — {play}, straight into the net.|{Who} — {play}, and it lands well out.|{Who} — {play}, or it would have been. It clips the net and drops back.|{Who} — {play}, and out by a hand''s width.'),
 ('words-court_back','{Who} — {play}. Back it comes from {other}.|{Who} — {play}, and it''s returned.|{Who} — {play}. A long arm from {other} keeps it going.|{Who} — {play}. It''s dug out, and it''s still in play.'),
 ('words-hoop_score','{Who} — {play}, and in it drops.|{Who} — {play}. Off the board and through.|{Who} — {play}, and it hardly touches the rim.'),
 ('words-hoop_miss','{Who} — {play}, and it rolls round the rim and out.|{Who} — {play}. It comes down short.|{Who} — {play}, and it bounces off the board.'),
 ('words-hoop_stop','{Who} — {play}, and it''s blocked by {other}.|{Who} — {play}. The ball''s knocked away by {other}.|{Who} — {play}, straight into the hands of {other}.'),
 ('court-score','{left} to {right}.');
INSERT INTO command_hint(prefix,hint) VALUES
 ('tennis','play a tie-break of tennis on the field'),
 ('badminton','play a game of badminton on the field'),
 ('basketball','play one against one at the hoop on the field'),
 ('serve wide','serve to the outside: a little harder, and hard to reach'),
 ('serve down the middle','serve hard down the middle: it goes by strength too'),
 ('stand out wide','be ready for a serve out wide'),
 ('stand in the middle','be ready for a serve down the middle'),
 ('drive it deep','hit it hard to the back line'),
 ('drop it short','drop it just over the net'),
 ('stay back','be ready for one hit deep'),
 ('come forward','be ready for a drop shot'),
 ('serve long','a high serve to the back'),
 ('serve short','a serve that just clears the net: a little harder'),
 ('stand back','be ready for a long serve'),
 ('stand in','be ready for a short serve'),
 ('smash it','hit it down hard: a little harder to land'),
 ('tip it over','tip it softly over the net'),
 ('stay low for a smash','be ready for a smash'),
 ('move up to the net','be ready for a tip over the net'),
 ('drive to the basket','run in for one point'),
 ('shoot from distance','a harder shot, for two points'),
 ('hang back','be ready for a run at the basket'),
 ('press close','be ready for a long shot');
