-- SPDX-License-Identifier: CC0-1.0
-- Building days, when neighbours come to help (internal/simulation/building_day.go), in our own words.
INSERT INTO pattern(id, body) VALUES
 ('build-day-set','You pin a note to the post: building here {when}, from ten, all hands welcome. Now it''s up to them.'),
 ('build-day-tomorrow','tomorrow'),
 ('build-day-two','the day after tomorrow'),
 ('build-day-three','in three days'),
 ('build-day-hands','{Names} {have} come to help.'),
 ('build-day-more','{Names} and others have their sleeves rolled up.'),
 ('build-day-alone','Nobody''s come, so far.'),
 ('build-heard-sound','{Name} gets another piece in, straight and solid.'),
 ('build-heard-flawed','{Name} gets another piece in, and gives it a doubtful sort of pat.'),
 ('build-heard-undone','{Name} steps back just in time, and a whole load comes down where they''d been standing.'),
 ('fail-build-day','One building day at a time, and no more than three days off: “build day 1” is tomorrow.'),
 ('build-lunch','You hand the food round. For a while there''s only the sound of eating, and somebody laughs with their mouth full.'),
 ('build-lunch-short','You hand round what you''ve got. It doesn''t stretch to everybody, and those who have some pretend not to notice.'),
 ('fail-build-lunch','For that you''d want food on you, and somebody here helping who hasn''t had any.'),
 ('build-tired','Your back would like you to sit down.');
INSERT INTO pattern(id, body) VALUES
 ('fail-build-take','For that you''d need to be at a site that''s been left a good while, with no house of your own on the go.'),
 ('build-taken-over','You pull the weeds out of the footings and stack what''s lying about. Somebody began this. You''ll finish it.'),
 ('build-idle-open','Grass has come up through it. Whoever it was isn''t coming back to it, and nobody would mind if somebody else did.'),
 ('build-idle','Nobody''s touched it for days.');
INSERT INTO pattern(id, body) VALUES
 ('build-game-fittings','the door'),
 ('build-game-ground','the footing'),
 ('build-game-walls','the course'),
 ('build-game-roof','the beam'),
 ('build-game-auto','Type “build up”, “build down” or “build hold”, or “build auto” to leave it to your hands.');
INSERT INTO pattern(id, body) VALUES
 ('fit-lacks','There''s {things} here yet.'),
 ('fit-cold','You can see your breath, indoors.'),
 ('fail-fit-there','You''d need to be at a house you''ve built yourself, with the roof on and the door hung.'),
 ('fail-fit-done','It''s got that already.'),
 ('fail-fit-loads','There''s nothing to make it from. The council sends a load of a morning, or you could bring something of your own.'),
 ('fit-not-yet','You get it half in, see what''s wrong with it, and take it out again. Nothing''s lost but the hour.'),
 ('fit-lost','It splits as you''re setting it, and that''s a load gone.'),
 ('fit-stove-done','You light the stove. The smoke goes up and out, and the whole room comes round to it.'),
 ('fit-water-done','It spits, coughs up something brown, and then runs clear. You''ve got water.'),
 ('fit-drain-done','You pour a bucket down it and listen to it go. You''ve got a {toilet} of your own.'),
 ('fit-lacks-stove','no stove'),
 ('fit-lacks-water','no water laid on'),
 ('fit-lacks-drain','no drain'),
 ('fail-wash-dry','There''s no water laid on here yet.');
INSERT INTO command_hint(prefix,hint) VALUES
 ('build day 1','ask everybody to come and help, tomorrow from ten'),
 ('build day 2','ask everybody to come and help, the day after tomorrow'),
 ('build day 3','ask everybody to come and help, in three days'),
 ('build lunch','hand your food round to everybody helping'),
 ('build game','play this go as a short game of keeping it level'),
 ('build up','push it up'),
 ('build down','push it down'),
 ('build hold','leave it as it is'),
 ('build undo','take the last one back'),
 ('build stove','put a stove in your new house, for the winter'),
 ('build water','lay water on, to wash at home'),
 ('build drain','dig a drain, for a toilet of your own'),
 ('build take over','carry on a house somebody else left');
