-- SPDX-License-Identifier: CC0-1.0
-- Places to learn a hobby (docs/plans/money.md, step 6: "jobs that are
-- hobbies"): a music teacher's, a dance teacher's and a sports coach's
-- (teaching_places.go), in our own words.
INSERT INTO street_business(list_order,kind,place,job,name,job_name,opens,closes) VALUES
 (71,'music-room','music_school','music_teacher','music room','music teacher',13,21),
 (72,'dance-studio','dance_school','dance_master','dance studio','dance teacher',13,21),
 (73,'sports-club','clubhouse','coach','sports club','sports coach',13,21);
INSERT INTO place_in_setting VALUES
 ('present-day','music-room',NULL,NULL),('twenties','music-room',NULL,NULL),('fifties','music-room',NULL,NULL),
 ('colony','music-room','music bay',NULL),('after-the-floods','music-room','music loft',NULL),('garden-town','music-room','music house',NULL),
 ('present-day','dance-studio',NULL,NULL),('twenties','dance-studio','dancing school',NULL),('fifties','dance-studio','dancing school',NULL),
 ('colony','dance-studio','dance deck',NULL),('after-the-floods','dance-studio','dance loft',NULL),('garden-town','dance-studio','dance barn',NULL),
 ('present-day','sports-club',NULL,NULL),('twenties','sports-club','athletic club','trainer'),('fifties','sports-club',NULL,NULL),
 ('colony','sports-club','sports deck',NULL),('after-the-floods','sports-club','sports shed',NULL),('garden-town','sports-club','games pavilion',NULL);
INSERT INTO street_station VALUES ('music-room','bench'),('dance-studio','bench'),('sports-club','bench');
INSERT INTO choice VALUES
 ('station-music-room','noun','piano'),('station-music-room','noun','music_stand'),
 ('station-dance-studio','noun','rail'),('station-dance-studio','noun','mirror'),
 ('station-sports-club','noun','bench'),('station-sports-club','noun','table'),
 ('tool-music-room','noun','metronome'),('tool-music-room','noun','tuning_fork'),
 ('tool-dance-studio','noun','gramophone'),('tool-dance-studio','noun','fan'),
 ('tool-sports-club','noun','whistle'),('tool-sports-club','noun','ball');
INSERT INTO room_fixture(location,fixture_order,fixture_id,entity_kind,noun_role,detail_pattern,name_pattern,placement) VALUES
 ('*shop/music-room',1,'station','bench','station-music-room','station-detail','fixture-name','station'),
 ('*shop/music-room',2,'supplies','container','supply-container','container-detail','fixture-name','shop-supplies'),
 ('*shop/music-room',3,'tool','item','tool-music-room','utensil-detail','fixture-name','shop-tool'),
 ('*shop/dance-studio',1,'station','bench','station-dance-studio','station-detail','fixture-name','station'),
 ('*shop/dance-studio',2,'supplies','container','supply-container','container-detail','fixture-name','shop-supplies'),
 ('*shop/dance-studio',3,'tool','item','tool-dance-studio','utensil-detail','fixture-name','shop-tool'),
 ('*shop/sports-club',1,'station','bench','station-sports-club','station-detail','fixture-name','station'),
 ('*shop/sports-club',2,'supplies','container','supply-container','container-detail','fixture-name','shop-supplies'),
 ('*shop/sports-club',3,'tool','item','tool-sports-club','utensil-detail','fixture-name','shop-tool');
INSERT INTO workplace_stock VALUES
 ('music-room','sheaf of music paper',1,2,3,6),('dance-studio','box of chalk',1,2,3,6),('sports-club','bundle of practice bibs',1,3,3,6);
INSERT INTO task_words VALUES
 ('music-room','make','copy out','copying out','copied out','a tune for a beginner','You copy out a tune for a beginner, but leave a bar out of the middle.','You copy out a tune for a beginner, large and clear, with the hard bar marked.',4,7,40,60),
 ('dance-studio','make','chalk','chalking','chalked','the steps on the floor','You chalk the steps on the floor, and end up one foot short.','You chalk the steps on the floor so that anyone could follow them.',4,7,40,60),
 ('sports-club','make','set out','setting out','set out','the practice course','You set out the practice course, too tight for anyone to get through.','You set out the practice course, each turn a little harder than the last.',4,7,40,60);
INSERT INTO role_work(kind,role,action) VALUES ('music-room','','make'),('dance-studio','','make'),('sports-club','','make');
INSERT INTO task_sort VALUES ('music-room','make'),('dance-studio','make'),('sports-club','make');
INSERT INTO task_moment VALUES
 ('music-room','make',1,'The next pupil''s hands are small for this one.','leave out the lowest note','write it as it is','They reach every note, and grin.','They stop at the same place every time.'),
 ('music-room','make',2,'A string has gone a shade flat.','tune it before anyone comes','leave it for tonight','The first note rings true.','Everyone tunes to it, and everyone is flat.'),
 ('music-room','make',3,'Somebody has pencilled fingerings over the page.','rub out the ones that are wrong','rub them all out','The good ones save an hour.','It turns out they were good ones.'),
 ('dance-studio','make',1,'There''s a loose board where the turn comes.','move the turn along','chalk over it','Nobody notices, or trips.','It squeaks on every turn.'),
 ('dance-studio','make',2,'The class is an odd number tonight.','add a part for one alone','leave somebody sitting out','It''s the part they all want.','They watch the clock.'),
 ('dance-studio','make',3,'The tune is quicker than the feet will be.','count it at half the speed','trust them to keep up','They have it by the third time round.','They finish well after the music does.'),
 ('sports-club','make',1,'It rained, and one end is slippery.','turn the course the other way','sweep the water off it','Nobody goes over.','The water comes straight back.'),
 ('sports-club','make',2,'The ball has gone soft.','pump it up first','use it as it is','It runs true.','It stops dead at every pass.'),
 ('sports-club','make',3,'Two of tonight''s pupils have never played.','put in an easy way round','start them with everyone else','They finish it, and ask to go again.','They stand at the side and clap.');
INSERT INTO slot_word VALUES
 ('phrase','motto','Slowly first. Fast comes by itself.','{"place":"music-room"}'),
 ('phrase','motto','Every wrong note is on the way to a right one.','{"place":"music-room"}'),
 ('phrase','motto','Everybody has two left feet to begin with.','{"place":"dance-studio"}'),
 ('phrase','motto','Listen, then step.','{"place":"dance-studio"}'),
 ('phrase','motto','Again, and a little better.','{"place":"sports-club"}'),
 ('phrase','motto','Look up before you pass.','{"place":"sports-club"}'),
 ('phrase','keepsake','a tin whistle with a dent in it','{"place":"music-room"}'),
 ('phrase','keepsake','a programme from a concert long ago','{"place":"music-room"}'),
 ('phrase','keepsake','a pair of worn dancing shoes on a nail','{"place":"dance-studio"}'),
 ('phrase','keepsake','a paper fan, faded pink','{"place":"dance-studio"}'),
 ('phrase','keepsake','a team photograph with one face missing','{"place":"sports-club"}'),
 ('phrase','keepsake','a cup for coming second','{"place":"sports-club"}');
INSERT INTO pattern VALUES
 ('lesson-first','You pay {name} {amount} and say you''ve never done it before. “Good,” they say. “Nothing to unlearn.” By the end you''ve made a start on {subject}.'),
 ('fail-lesson-full','You''ve three hobbies already, and no time for {subject} as well.');
-- Who else works there, so a helper has a job title (roles.go).
INSERT INTO place_role VALUES ('music-room',1,'accompanist',1,2),('dance-studio',1,'dance partner',1,2),('sports-club',1,'coach',1,2);
INSERT INTO role_work(kind,role,action) VALUES ('music-room','accompanist','make'),('dance-studio','dance partner','make'),('sports-club','coach','make');
