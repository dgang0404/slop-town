-- SPDX-License-Identifier: CC0-1.0
-- The observatory (docs/plans/pastimes.md, "Observatory"; night_sky.go), in
-- our own words. What's in the sky are plain facts, true of any evening in
-- that season from England or the Midwest.
INSERT INTO street_business(list_order,kind,place,job,name,job_name,opens,closes) VALUES
 (76,'observatory','observatory','astronomer','observatory','astronomer',17,22);
INSERT INTO place_in_setting VALUES
 ('present-day','observatory',NULL,NULL),('twenties','observatory',NULL,NULL),('fifties','observatory',NULL,NULL),
 ('after-the-floods','observatory','star tower',NULL),('garden-town','observatory','star dome',NULL);
INSERT INTO place_role VALUES ('observatory',1,'assistant',0,1);
INSERT INTO street_station VALUES ('observatory','bench');
INSERT INTO choice VALUES
 ('station-observatory','noun','telescope'),
 ('tool-observatory','noun','star_chart'),('tool-observatory','noun','lens');
INSERT INTO room_fixture(location,fixture_order,fixture_id,entity_kind,noun_role,detail_pattern,name_pattern,placement) VALUES
 ('*shop/observatory',1,'station','bench','station-observatory','station-detail','fixture-name','station'),
 ('*shop/observatory',2,'supplies','container','supply-container','container-detail','fixture-name','shop-supplies'),
 ('*shop/observatory',3,'tool','item','tool-observatory','utensil-detail','fixture-name','shop-tool');
INSERT INTO workplace_stock VALUES ('observatory','box of soft cloths',1,2,3,6);
INSERT INTO task_words VALUES
 ('observatory','watch','watch','watching','watched','the sky for cloud','You watch the sky for cloud, and don''t see the one that''s overhead.','You watch the sky for cloud, and call the gaps before they come.',5,10,40,60),
 ('observatory','make','clean','cleaning','cleaned','the big lens','You clean the big lens, and leave a thumbprint on the moon.','You clean the big lens until it isn''t there.',4,7,40,60);
INSERT INTO role_work(kind,role,action) VALUES ('observatory','','make'),('observatory','assistant','watch');
INSERT INTO task_sort VALUES ('observatory','make');
INSERT INTO task_moment VALUES
 ('observatory','watch',1,'A bank of cloud is coming up in the west.','tell them to look in the east first','say nothing yet','They get a good half hour out of it.','It''s over the lot of them before anyone has had a turn.'),
 ('observatory','watch',2,'There''s one gap in the cloud, and it''s moving.','call out where it''s going','wait for a bigger one','They swing the telescope round and catch it.','There isn''t a bigger one.'),
 ('observatory','watch',3,'Somebody at the door wants to know if it''s worth the climb.','tell them what''s up tonight','say it might clear','They take the stairs two at a time.','They go home, and it clears.'),
 ('observatory','make',1,'Somebody''s left the lamp on by the telescope.','turn it down and wait','carry on, it''s only a lamp','Your eyes get used to the dark, and there they all are.','All anyone can see is the lamp.'),
 ('observatory','make',2,'The roof sticks halfway open.','ease it back and try again','give it a good shove','It slides the rest of the way without a sound.','It opens. It won''t shut.'),
 ('observatory','make',3,'A visitor has found a new star, and it''s moving.','ask them to follow it','tell them it''s nothing','It''s a moth on the glass, and you both laugh.','It was a moth. They go home thinking you''re keeping something from them.');
INSERT INTO slot_word VALUES
 ('phrase','motto','Please mind the dark.','{"place":"observatory"}'),
 ('phrase','motto','It was all there last night, too.','{"place":"observatory"}'),
 ('phrase','keepsake','a brass model of the planets with one missing','{"place":"observatory"}'),
 ('phrase','keepsake','a drawing of the moon, done by hand','{"place":"observatory"}');
INSERT INTO activity VALUES ('stargaze','turn',0,0,0,0);
INSERT INTO skill VALUES ('stars','the stars','["perception","intellect"]');
UPDATE pattern SET body=json_patch(body,(SELECT json_group_object(id,json_object(
 'Leave',leave_at,'Cover',json('false'),'FarFood',json('false'),'FarToilet',json('false'),'Exertion',exertion))
 FROM activity WHERE id='stargaze')) WHERE id='activity-data';
UPDATE pattern SET body=json_patch(body,(SELECT json_group_object(id,json_object('Subject',subject,'Stats',json(stats))) FROM skill WHERE id='stars')) WHERE id='skill-data';
INSERT INTO pattern VALUES
 ('words-sky_moon','The moon fills the glass. Along the edge of the dark the mountains catch the light before the ground does.|You find the moon, and it''s so bright you have to look away and come back. The flat grey parts were called seas before anyone knew better.|The moon. You can see where things hit it, one ring on top of another.'),
 ('words-sky_pole','You find the Pole Star. It isn''t the brightest, but everything else goes round it, and it stays where it is.|The Pole Star sits still over the north. Sailors steered by that one small light.'),
 ('words-sky_jupiter','It''s Jupiter, a small striped ball, with four bright specks in a line beside it. Those are its moons.|Jupiter. There are four little lights next to it, and tomorrow they''ll have changed places.'),
 ('words-sky_saturn','It''s Saturn, and it really does have rings. It looks like something somebody drew.|Saturn hangs there, tiny and perfect, with its ring tipped to one side.'),
 ('words-sky_mars','Mars is a small orange dot that won''t twinkle. Stars twinkle. Planets mostly don''t.|You find Mars, the colour of a brick. Rust, says the card by the telescope, the whole world over.'),
 ('words-sky_comet','There''s a smudge where there shouldn''t be one, with a tail like breath on a window. It''s a comet. It may not come back while anyone here''s alive.|You take it for a mark on the glass, and wipe the glass, and it''s still there. It''s a comet, and its tail points away from the sun.'),
 ('words-sky_orion','You find Orion by the three stars in a row that make the belt. One shoulder is red and one foot is blue.|There''s Orion, standing over the roofs. The red star at the shoulder is so big that nobody quite knows where it stops.'),
 ('words-sky_sirius','It''s Sirius, the brightest star of the whole night, low down and flashing every colour.|You follow Orion''s belt down to the left and there''s Sirius, brighter than all the rest.'),
 ('words-sky_twins','Two bright stars, side by side: Castor and Pollux, the twins. Pollux is a little the yellower.|You find the twins, Castor and Pollux. Look long enough and Castor turns out to be more than one star itself.'),
 ('words-sky_pleiades','You find the Pleiades, a little huddle of blue stars. People count six without the telescope. With it there are dozens.|The Pleiades: a small cold handful of stars, all born together.'),
 ('words-sky_orion-cloud','Below Orion''s belt, one of the stars isn''t a star. It''s a cloud, faint and green-grey, and new stars are being made in it.|You find the cloud in Orion''s sword. It glows like breath with a lamp behind it.'),
 ('words-sky_geminids','A white line crosses the sky, then another. They''re the Geminids, the shooting stars that come before midwinter. You stop looking through the telescope and just look up.|Shooting stars, one after another, slow and bright. The Geminids, says the card, and you count until you lose count.'),
 ('words-sky_plough','You find the Plough, seven stars in the shape of a pan with a bent handle. The two at the end of the pan point to the Pole Star.|There''s the Plough, high up. The middle star of the handle has a faint one riding beside it.'),
 ('words-sky_lion','You find the Lion by its head, which is a question mark the wrong way round. The bright star at the bottom is its heart.|There''s the Lion, lying down, with a bright star at its heart called Regulus.'),
 ('words-sky_arcturus','You follow the curve of the Plough''s handle, and it brings you to Arcturus, big and orange.|Arcturus. The light you''re looking at left it more than thirty years ago.'),
 ('words-sky_beehive','What looked like a misty patch comes apart into stars, dozens of them. It''s called the Beehive, and you can see why.|You find the Beehive, a swarm of small stars, all keeping together.'),
 ('words-sky_lyrids','A quick bright scratch across the dark, and then a long wait, and then another. They''re the Lyrids, the shooting stars of spring.|You see one shooting star, and stay for the next. The Lyrids. People have written them down for more than two thousand years.'),
 ('words-sky_vega','It''s Vega, blue-white and nearly overhead. One day, a very long way off, it will be the Pole Star.|You find Vega, the bright one high up, so sharp it looks as if it would prick.'),
 ('words-sky_swan','You find the Swan, wings out, flying down the Milky Way.|There''s the Swan. Behind it the sky isn''t black at all, but thick with stars too small to count.'),
 ('words-sky_albireo','At the Swan''s head there''s one star that turns out to be two, a gold one and a blue one. It''s called Albireo.|You find Albireo. One star to look at, and in the glass a gold one with a blue one beside it.'),
 ('words-sky_antares','Low in the south there''s a red one, Antares, the heart of the Scorpion. The rest of the Scorpion''s mostly behind the roofs.|You find Antares just over the chimneys, red as a coal.'),
 ('words-sky_perseids','They come so fast you can''t say look. They''re the Perseids, the shooting stars of high summer, and every one is a crumb off an old comet.|A shooting star, and before you''ve finished pointing, another. The Perseids are here.'),
 ('words-sky_pegasus','You find the Great Square of Pegasus, four stars with a big empty field between them. It''s meant to be a horse.|Four stars make a square, nearly empty in the middle. That''s Pegasus, the horse with wings, or a quarter of it.'),
 ('words-sky_cassiopeia','You find Cassiopeia, five stars in a crooked W. She''s a queen on a chair, and half the night she''s upside down.|There''s the crooked W of Cassiopeia, across the pole from the Plough.'),
 ('words-sky_andromeda','It''s only a faint long smudge, but it''s the Andromeda galaxy. That light set out more than two million years ago to get here.|You find the Andromeda galaxy. It isn''t much to look at until you think what it is: another whole sky of stars, seen from outside.'),
 ('words-sky_orionids','A thin fast streak, gone at once, and a trail that glows a moment after it. They''re the Orionids, crumbs from Halley''s comet.|You see three shooting stars, quick as sparks. The Orionids. They''re what Halley''s comet left behind.'),
 ('words-stars_blank','You turn the wheel one way and then the other. Dark. A different piece of dark. A chimney.|You get something bright at last, and it''s the street lamp at the corner.|By the time you''ve found the place, it has slid out of the glass. The sky doesn''t wait.|You see your own eyelashes, very large.'),
 ('words-stars_again','You know this one now.|You''ve met before.|It''s good to see it still there.'),
 ('words-stars_with','You and {name} take turns at the glass, and say very little.|{Name} has the next look, and goes quiet.|“Budge up,” says {name}, and looks for a long time.'),
 ('words-stars_no','“Not tonight,” says {name}. “My neck won''t stand it.”|{Name} thanks you, and says no.|“You look,” says {name}. “Tell me if anything''s moved.”'),
 ('words-stars_seen','{One} is at the telescope, keeping very still.|{One} looks through the telescope, and lets out a breath.'),
 ('words-stars_seen_two','{One} and {other} are taking turns at the telescope.|{One} moves over to let {other} look.'),
 ('stars-list','Through the telescope you''ve seen {list}.'),
 ('stars-none','You haven''t seen anything through a telescope yet.'),
 ('fail-stars','There''s no telescope to look through here just now.'),
 ('fail-stars-light','It''s too light yet. Come back when it''s dark.'),
 ('fail-stars-cloud','There''s nothing up there tonight but weather.'),
 ('fail-stars-with','{Name} can''t look with you just now.');

-- News from an outing, told to somebody who wasn't there (outing_news.go):
-- each follows "I saw".
INSERT INTO pattern VALUES
 ('observed-race','{who} {~outing_race}'),
 ('observed-dive','{who} {~outing_dive}'),
 ('observed-flop','{who} {~outing_flop}'),
 ('observed-dancing','{who} {~outing_dancing}'),
 ('observed-rare-sky','{who} {~outing_rare}'),
 ('words-outing_race','beat {other} in a race at the baths|race {other} two lengths and win|get to the wall just ahead of {other} at the baths'),
 ('words-outing_dive','dive in at the baths with hardly a splash|go in head first at the baths, as neat as you like|do a dive at the baths that made people look up'),
 ('words-outing_flop','dive in stomach first at the baths|slip off the edge at the baths and go in sideways|make a splash at the baths that soaked the benches'),
 ('words-outing_dancing','dancing with {other} at the hall|on the floor with {other} at the dance|taking the floor with {other} at the dance'),
 ('words-outing_rare','find {thing} through the telescope|get {thing} in the telescope, first go or near it|looking through the telescope at {thing}');
