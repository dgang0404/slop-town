-- SPDX-License-Identifier: CC0-1.0
-- The allotments (owner, 25 December 2026, by the question tool: "farms on
-- the trail, plots in town"; growing.md). Shared plots on the street, kept
-- by the allotment secretary and the plot stewards, where anyone, player or
-- townsperson, can take a plot and grow the town's own crops (allotments.go).
INSERT INTO street_business(list_order,kind,place,job,name,job_name,opens,closes) VALUES
 (58,'allotments','allotment','gardener','allotments','allotment secretary',7,19);
INSERT INTO place_in_setting VALUES
 ('present-day','allotments',NULL,NULL),('twenties','allotments',NULL,NULL),('fifties','allotments',NULL,NULL),
 ('colony','allotments','grow plots','plot keeper'),('after-the-floods','allotments','raised beds','bed keeper'),('garden-town','allotments','community garden','garden keeper');
INSERT INTO place_role VALUES ('allotments',1,'plot steward',1,2);
INSERT INTO street_station VALUES ('allotments','bench');
INSERT INTO choice VALUES
 ('station-allotments','noun','bench'),('station-allotments','noun','shed'),
 ('tool-allotments','noun','spade'),('tool-allotments','noun','trowel'),('tool-allotments','noun','watering_can');
INSERT INTO room_fixture(location,fixture_order,fixture_id,entity_kind,noun_role,detail_pattern,name_pattern,placement) VALUES
 ('*shop/allotments',1,'station','bench','station-allotments','station-detail','fixture-name','station'),
 ('*shop/allotments',2,'supplies','container','supply-container','container-detail','fixture-name','shop-supplies'),
 ('*shop/allotments',3,'tool','item','tool-allotments','utensil-detail','fixture-name','shop-tool');
INSERT INTO workplace_stock VALUES ('allotments','sack of seed potatoes',3,6,5,10);
INSERT INTO work_task VALUES ('dig-beds','bench','making');
INSERT INTO task_practice VALUES ('dig-beds','strength'),('dig-beds','perception');
INSERT INTO task_words VALUES
 ('allotments','dig-beds','dig','digging','dug','the empty beds','You dig the empty beds, but leave the couch grass roots in.','You dig the empty beds a spade deep and pick out every root.',6,10,40,60),
 ('allotments','carry','carry','carrying','carried','the watering cans','You carry the watering cans, but slop half of them down your legs.','You carry the watering cans round every plot, full to the brim.',4,7,40,60);
INSERT INTO role_work(kind,role,action) VALUES ('allotments','','dig-beds'),('allotments','plot steward','carry');
INSERT INTO task_moment VALUES
 ('allotments','dig-beds',1,'Your spade hits something hard.','dig round it to see what it is','lever it out','It''s an old bottle, whole, and you set it on the shed shelf.','The spade''s edge bends.'),
 ('allotments','dig-beds',2,'The soil is heavy with yesterday''s rain.','leave this bed till it dries','dig on regardless','You come back to it crumbly and easy.','You turn it into slabs of mud.'),
 ('allotments','dig-beds',3,'A neighbour leans on the fence to chat.','stop for a word','nod and keep digging','You hear who''s winning the marrow race.','They wander off, a little put out.'),
 ('allotments','carry',1,'The water butt is nearly empty.','fill the cans from the tap','scrape the last of the butt','Every plot gets a good soak.','Half the plots get a sprinkle.'),
 ('allotments','carry',2,'A path is blocked with someone''s barrow.','go the long way round','squeeze past','Nothing spilt.','You tip a can over their seedlings.'),
 ('allotments','carry',3,'The cans are heavier than you thought.','carry one at a time','take both','You never stagger.','You stop to rest every few yards.');
INSERT INTO slot_word VALUES
 ('phrase','motto','One for the rook, one for the crow, one to rot and one to grow.','{"place":"allotments"}'),
 ('phrase','motto','Close the gate, mind the beans.','{"place":"allotments"}'),
 ('phrase','keepsake','a seed tin with faded labels','{"place":"allotments"}'),
 ('phrase','keepsake','a show ribbon pinned inside the shed door','{"place":"allotments"}');
