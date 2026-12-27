-- SPDX-License-Identifier: CC0-1.0
-- Stories and songs by the inn's fire (docs/plans/workplaces-and-economy.md;
-- internal/simulation/fireside.go), in our own words. {about} is a tale or a
-- song from the two lists; none of them is anybody's real title or words.
INSERT INTO activity VALUES ('tell_story','turn',0,0,0,0),('sing_song','turn',0,0,0,0);
INSERT INTO skill VALUES ('storytelling','telling a story','["charm","intellect"]'),('singing','singing','["charm"]');
UPDATE pattern SET body=json_patch(body,(SELECT json_group_object(id,json_object(
 'Leave',leave_at,'Cover',json('false'),'FarFood',json('false'),'FarToilet',json('false'),'Exertion',exertion))
 FROM activity WHERE id IN ('tell_story','sing_song'))) WHERE id='activity-data';
UPDATE pattern SET body=json_patch(body,(SELECT json_group_object(id,json_object('Subject',subject,'Stats',json(stats))) FROM skill WHERE id IN ('storytelling','singing'))) WHERE id='skill-data';
INSERT INTO pattern(id, body) VALUES
 ('words-fire_tale','the ferryman who wouldn''t take money|the two sisters and the one good coat|the dog that walked home over the hills|the man who sold the same horse twice|the light nobody would own up to leaving on|the tailor''s boy and the bishop''s hat|the well that answered back|the winter the river froze to the bottom|the woman who won an argument with the sea|the clock that was right once a year|the thief who came back to mend the window|the wedding where everyone lost a shoe|the giant who was afraid of geese|the letter that took forty years to arrive|the cat who had three names and three suppers|the night the bridge moved'),
 ('words-fire_song','a sailor who''s home at last|a girl who''d sooner have the fiddle than the ring|the long road and the short summer|a hill the singer can''t see any more|a goat that ate the wedding dress|two people waiting at two different gates|the last boat of the year|a kettle, a cold morning and somebody still asleep|an old soldier who only wants his garden|the rain, and who it''s raining on|a blackbird that knows everybody''s business|a love that went to live by the sea'),
 ('words-fire_story_well','You tell them about {about}, and by the middle nobody''s touched their drink.|You tell the one about {about}. You leave the ending hanging a breath longer than you should, and it''s worth it.|You do all the voices, telling them about {about}, and the whole room leans in.'),
 ('words-fire_story_fair','You tell them about {about}. You lose your place once, and find it again before it matters.|You tell the one about {about}. It gets a laugh, though not where you meant it to.|You rush a little, telling them about {about}, but they clap when it''s done.'),
 ('words-fire_story_flat','You tell them about {about}, and remember halfway through that you''ve left out the important part. They clap all the same.|You tell the one about {about}. The end arrives before anyone''s ready for it, you included.|You tell them about {about}. Somebody asks if there''s more, and there isn''t. They clap all the same.'),
 ('words-fire_song_well','You sing the one about {about}, and the talk stops table by table until there''s only the song.|You sing about {about}. They have the chorus by the second time round, and by the third they''re louder than you are.|You keep it quiet, the one about {about}, and nobody wants to be the first to clap.'),
 ('words-fire_song_fair','You sing the one about {about}. You start too high, and come down to where the tune is.|You sing about {about}, and a few of them hum along.|You miss out a verse of the one about {about}, and get a good clap for the rest.'),
 ('words-fire_song_flat','You sing the one about {about}, and your voice gives out on the high part. They clap all the same.|You sing about {about}. The tune goes one way and you go the other, and you meet at the end.|You forget the third verse of the one about {about}, so you sing the first again. They clap all the same.'),
 ('words-fire_liked','{One} asks you for another.|{One} claps the longest.|{One} is still smiling at the fire.'),
 ('words-fire_liked_two','{One} and {other} both want another.|{One} claps the longest, and {other} isn''t far behind.|{One} is smiling at the fire, and {other} says that was a good one.'),
 ('words-fire_story_alone','You tell the fire about {about}. It doesn''t interrupt.|There''s nobody else here, so you tell yourself the one about {about}, and take your time over it.'),
 ('words-fire_song_alone','You sing to an empty room, about {about}, and it sounds better than you expected.|There''s nobody else here, so you sing as loudly as you like, the one about {about}.'),
 ('words-fire_seen_story','{One} turns a chair round to face the room, and tells the one about {about}.|{One} has everyone''s attention by the fire, telling them about {about}.|By the fire, {One} is telling a story about {about}.'),
 ('words-fire_seen_song','{One} stands up by the fire and sings, a song about {about}.|{One} starts to sing, about {about}, and the talk drops away.|By the fire, {One} is singing about {about}.'),
 ('fail-fire','Stories and songs are for the inn, by the fire, of an evening.'),
 ('fail-fire-again','You''ve had your turn tonight. Let somebody else have the fire.'),
 ('observed-fireside-story','{who} hold the whole inn still with a story'),
 ('observed-fireside-song','{who} sing at the inn, and sing well');
INSERT INTO command_hint(prefix,hint) VALUES
 ('tell a story','at the inn of an evening, by the fire; once a night, and practice helps'),
 ('sing a song','at the inn of an evening, by the fire; once a night, and practice helps');
