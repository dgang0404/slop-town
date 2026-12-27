-- SPDX-License-Identifier: CC0-1.0
-- The swimming baths (docs/plans/pastimes.md, "Swimming baths"; swimming.go),
-- in our own words. No pronouns, so the lines fit anyone.
INSERT INTO street_business(list_order,kind,place,job,name,job_name,opens,closes) VALUES
 (75,'baths','swimming_bath','lifeguard','swimming baths','pool attendant',7,21);
INSERT INTO place_in_setting VALUES
 ('present-day','baths','swimming pool','lifeguard'),('twenties','baths','public baths','bath attendant'),('fifties','baths',NULL,NULL),
 ('colony','baths','pool deck',NULL),('after-the-floods','baths','tide pool',NULL),('garden-town','baths','warm pool',NULL);
INSERT INTO place_role VALUES ('baths',1,'swimming teacher',1,2);
INSERT INTO street_station VALUES ('baths','bench');
INSERT INTO choice VALUES
 ('station-baths','noun','bench'),('station-baths','noun','diving_board'),
 ('tool-baths','noun','whistle'),('tool-baths','noun','thermometer');
INSERT INTO room_fixture(location,fixture_order,fixture_id,entity_kind,noun_role,detail_pattern,name_pattern,placement) VALUES
 ('*shop/baths',1,'station','bench','station-baths','station-detail','fixture-name','station'),
 ('*shop/baths',2,'supplies','container','supply-container','container-detail','fixture-name','shop-supplies'),
 ('*shop/baths',3,'tool','item','tool-baths','utensil-detail','fixture-name','shop-tool');
INSERT INTO workplace_stock VALUES ('baths','bundle of clean towels',1,2,3,6);
INSERT INTO task_words VALUES
 ('baths','watch','keep an eye on','keeping an eye on','kept an eye on','the deep end','You keep an eye on the deep end, and most of the other one on the clock.','You keep an eye on the deep end, and nobody goes in it who shouldn''t.',5,10,40,60),
 ('baths','make','sweep','sweeping','swept','the side of the pool','You sweep the side of the pool, and push most of the water back where people walk.','You sweep the side of the pool dry from one end to the other.',4,7,40,60);
INSERT INTO role_work(kind,role,action) VALUES ('baths','','make'),('baths','swimming teacher','watch');
INSERT INTO task_sort VALUES ('baths','make');
INSERT INTO task_moment VALUES
 ('baths','watch',1,'Somebody''s been under for a good while.','lean over and look','start counting','They come up grinning, with a coin in their hand.','You get to eleven, and they come up behind you.'),
 ('baths','watch',2,'A beginner has drifted out past the rope.','walk along beside them, talking','blow the whistle','They kick back to the side without noticing they were ever out of their depth.','They stop dead, and go under, and you have to fish them out.'),
 ('baths','watch',3,'The steam''s so thick you can''t see the far side.','walk round to it','listen for splashing','There''s nobody there, and now you know.','It''s all splashing.'),
 ('baths','make',1,'Two children are running along the wet side.','ask them to walk','let them find out','They walk, very fast.','One of them sits down hard, and then they both walk.'),
 ('baths','make',2,'The water''s colder than it was this morning.','turn the heat up a little','say it''s bracing','People stop gasping when they get in.','You hear every one of them get in.'),
 ('baths','make',3,'Somebody has left a ring by the showers.','keep it at the desk','leave it where it is','Its owner comes back pink in the face and very glad.','It''s gone by the time anyone asks.');
INSERT INTO slot_word VALUES
 ('phrase','motto','Walk, don''t run.','{"place":"baths"}'),
 ('phrase','motto','It''s warm once you''re in.','{"place":"baths"}'),
 ('phrase','keepsake','a cork float with a bite out of it','{"place":"baths"}'),
 ('phrase','keepsake','a row of ribbons from an old swimming race','{"place":"baths"}');
INSERT INTO activity VALUES ('swim','turn',0,0,0,30),('race','turn',0,0,0,24);
INSERT INTO skill VALUES ('swimming','swimming','["strength","coordination"]');
INSERT INTO pattern VALUES
 ('words-swim_lengths','You swim lengths, slowly at first. By the end you''ve lost count and stopped minding.|Up and down you go, one stroke after another, with nothing to hear but water.|You swim until your arms are heavy, then float on your back and look at the ceiling.|You find a quiet lane and keep to it, length after length, until your breath and your arms agree.'),
 ('words-swim_dive_well','You stand on the edge, lean, and go. The water closes over you with hardly a splash.|You go in hands first, straight and clean, and come up halfway down the pool.|One bounce, and you''re in the air, then under. It feels as good as it must have looked.'),
 ('words-swim_dive_badly','You mean to go in hands first. You go in stomach first. Everybody hears it.|Your foot slips as you jump, and you go in sideways with one leg still on its way.|You change your mind halfway down, which is no place to change it. The splash reaches the benches.'),
 ('words-race_won','{Name} is on. You go off level, and stay level until the last few strokes, when your hand gets there first.|“Two lengths,” says {name}. You''re ahead at the turn, and still ahead at the end.|{Name} goes off like a cork from a bottle. You catch up at the turn and touch first.'),
 ('words-race_lost','{Name} is on. You''re level at the turn, but {name} touches first.|“Two lengths,” says {name}, and swims them. You''re a good second.|You swallow some water on the turn, and by the time you''ve finished coughing {name} is holding on to the far end.'),
 ('words-race_no','“Not today,” says {name}. “I''ve only just got warm.”|{Name} laughs and says no, thank you.|“You''d win,” says {name}, “or I would, and then where would we be?” It''s a no.'),
 ('words-swim_seen','{One} is swimming lengths.|{One} goes by, up the pool and back again.|{One} swims past, not hurrying.'),
 ('words-dive_seen','{One} dives in with hardly a splash.|{One} goes in hands first, very neatly.'),
 ('words-dive_seen_badly','{One} dives in stomach first. It sounds as if it hurt.|{One} dives, more or less, and the splash gets everybody.'),
 ('words-race_seen','{One} and {other} race two lengths, and {One} touches first.|{One} and {other} are racing. It''s {One}, by a hand.'),
 ('fail-swim','There''s nowhere to swim here just now.'),
 ('fail-race','There''s nowhere to race here just now.'),
 ('fail-race-again','You''ve asked {name} once today. Leave it till tomorrow.'),
 ('fail-race-far','{Name} can''t race you just now.');
UPDATE pattern SET body=json_patch(body,(SELECT json_group_object(id,json_object(
 'Leave',leave_at,'Cover',json('false'),'FarFood',json('false'),'FarToilet',json('false'),'Exertion',exertion))
 FROM activity WHERE id IN ('swim','race'))) WHERE id='activity-data';
UPDATE pattern SET body=json_patch(body,(SELECT json_group_object(id,json_object('Subject',subject,'Stats',json(stats))) FROM skill WHERE id='swimming')) WHERE id='skill-data';
