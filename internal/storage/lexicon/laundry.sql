-- SPDX-License-Identifier: CC0-1.0
-- The laundry, and clean and dirty clothes (docs/plans/workplaces-and-economy.md;
-- internal/simulation/laundry.go), in our own words.
INSERT INTO street_business(list_order,kind,place,job,name,job_name,opens,closes) VALUES
 (80,'laundry','laundry','washer','laundry','launderer',8,18);
INSERT INTO place_in_setting VALUES
 ('present-day','laundry','launderette','launderette keeper'),('twenties','laundry','steam laundry',NULL),('fifties','laundry','washeteria','washeteria keeper'),
 ('colony','laundry','wash bay','wash hand'),('after-the-floods','laundry','rainwater laundry',NULL),('garden-town','laundry','wash house',NULL);
INSERT INTO place_in_region VALUES ('midwest','laundry','laundromat','laundromat keeper');
INSERT INTO place_role VALUES ('laundry',1,'presser',1,2);
INSERT INTO street_station VALUES ('laundry','bench');
INSERT INTO choice VALUES
 ('station-laundry','noun','ironing_board'),('station-laundry','noun','table'),
 ('tool-laundry','noun','iron'),('tool-laundry','noun','clothespin');
INSERT INTO room_fixture(location,fixture_order,fixture_id,entity_kind,noun_role,detail_pattern,name_pattern,placement) VALUES
 ('*shop/laundry',1,'station','bench','station-laundry','station-detail','fixture-name','station'),
 ('*shop/laundry',2,'supplies','container','supply-container','container-detail','fixture-name','shop-supplies'),
 ('*shop/laundry',3,'tool','item','tool-laundry','utensil-detail','fixture-name','shop-tool');
INSERT INTO workplace_stock VALUES ('laundry','box of soap flakes',2,4,3,6);
INSERT INTO shop_ware(kind,list_order,name,least,most,food,use) VALUES
 ('laundry',1,'box of soap flakes',1,3,0,''),('laundry',2,'bag of clothes pegs',1,2,0,''),('laundry',3,'coil of washing line',1,3,0,''),
 ('laundry',4,'wicker washing basket',3,5,0,'');
INSERT INTO task_words VALUES
 ('laundry','make','fold','folding','folded','the clean sheets','You fold the clean sheets, and the last one comes out a shape nobody''s named.','You fold the clean sheets till every corner meets its own kind.',5,8,40,60),
 ('laundry','carry','press','pressing','pressed','the shirts','You press the shirts, and press a crease into one it''ll have for life.','You press the shirts, and they could stand up without anybody in them.',5,8,40,60);
INSERT INTO role_work(kind,role,action) VALUES ('laundry','','make'),('laundry','presser','carry');
INSERT INTO task_moment VALUES
 ('laundry','make',1,'There''s an odd sock at the bottom of the basket.','pin it up by the door','put it in with the nearest bundle','Somebody claims it before noon.','Somebody''s going to have three.'),
 ('laundry','make',2,'One sheet''s come out faintly pink.','wash it again by itself','fold it with the pink side in','White, or as near as anybody checks.','It''ll be found at bedtime.'),
 ('laundry','make',3,'Two bundles have lost their tickets.','open them and look for a name','guess which is which','There''s a name in a collar. There nearly always is.','You''ll know by who comes back.'),
 ('laundry','carry',1,'The iron''s spitting.','let it cool and wipe it','press on regardless','It goes over the next one like a boat.','It leaves a mark the shape of itself.'),
 ('laundry','carry',2,'A button''s hanging by a thread.','stitch it back on','leave it, and say nothing','They''ll never know, and that''s all right.','It''s on the floor by the next shirt.'),
 ('laundry','carry',3,'There''s a letter in the top pocket.','put it by, unread','read the first line','You hand it back with the shirt. They go red, and thank you.','You wish you hadn''t. You put it back exactly as it was.');
INSERT INTO slot_word VALUES
 ('phrase','motto','It all comes out in the wash.','{"place":"laundry"}'),
 ('phrase','motto','Check your pockets.','{"place":"laundry"}'),
 ('phrase','keepsake','a jar of buttons that came off in the wash','{"place":"laundry"}'),
 ('phrase','keepsake','a line of odd socks pegged up by the door','{"place":"laundry"}');
INSERT INTO pattern(id, body) VALUES
 ('laundry-home','You wash your clothes in the sink, and hang them up. They''ll be dry by {time}.'),
 ('laundry-own','You put your washing in, for {price}, and find a place on the bench. It''ll be done by {time}.'),
 ('laundry-own-free','You put your washing in, and find a place on the bench. It''ll be done by {time}.'),
 ('laundry-left','You hand your bundle over. It''ll be ready by {time}, they say. That''s {price}.'),
 ('laundry-left-free','You hand your bundle over. It''ll be ready by {time}, they say.'),
 ('laundry-fresh','You put on something clean, and stand a little straighter in it.'),
 ('laundry-ready','Your washing''s ready.'),
 ('laundry-wait','Your washing will be done by {time}.'),
 ('laundry-told','Your washing''s done.'),
 ('laundry-dirty','Your clothes have got past brushing off. They could do with a wash.'),
 ('laundry-open','A card says {own} to do it yourself, and {left} to leave it.'),
 ('laundry-looks-fresh','{Name} smells of clean washing.'),
 ('laundry-looks-dirty','There''s a week of mud and dinners down {name}''s front.'),
 ('fail-laundry-where','You can wash your clothes at home, or at the laundry while it''s open.'),
 ('fail-laundry-clean','Your clothes are clean.'),
 ('fail-laundry-already','Your washing''s on already.'),
 ('fail-laundry-dear','That''s {price}, and you have only {money}.'),
 ('fail-laundry-not-here','Your washing isn''t here. It''s where you left it, at home or at the laundry.'),
 ('fail-laundry-not-ready','It isn''t done yet.'),
 ('fail-laundry-none','You''ve no washing to collect.');
INSERT INTO command_hint(prefix,hint) VALUES
 ('wash my clothes','free at home, and hours to dry; a coin at the laundry, and done while you wait'),
 ('leave my clothes','with the laundry, for a bit more, and collect them later'),
 ('collect my clothes','clean and dry: they help your charm for a day');
