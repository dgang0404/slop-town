-- SPDX-License-Identifier: CC0-1.0
-- The village hall (docs/plans/workplaces-and-economy.md, "Places a town is
-- still missing"; village_hall.go), in our own words.
INSERT INTO street_business(list_order,kind,place,job,name,job_name,opens,closes) VALUES
 (74,'village-hall','assembly_hall','caretaker','village hall','hallkeeper',10,22);
INSERT INTO place_in_setting VALUES
 ('present-day','village-hall',NULL,NULL),('twenties','village-hall','parish rooms','caretaker'),('fifties','village-hall',NULL,'caretaker'),
 ('colony','village-hall','common deck',NULL),('after-the-floods','village-hall','raised hall',NULL),('garden-town','village-hall','long barn',NULL);
INSERT INTO street_station VALUES ('village-hall','bench');
INSERT INTO choice VALUES
 ('station-village-hall','noun','trestle_table'),('station-village-hall','noun','stage'),
 ('tool-village-hall','noun','broom'),('tool-village-hall','noun','key_ring');
INSERT INTO room_fixture(location,fixture_order,fixture_id,entity_kind,noun_role,detail_pattern,name_pattern,placement) VALUES
 ('*shop/village-hall',1,'station','bench','station-village-hall','station-detail','fixture-name','station'),
 ('*shop/village-hall',2,'supplies','container','supply-container','container-detail','fixture-name','shop-supplies'),
 ('*shop/village-hall',3,'tool','item','tool-village-hall','utensil-detail','fixture-name','shop-tool');
INSERT INTO workplace_stock VALUES ('village-hall','tin of floor polish',1,2,3,6);
INSERT INTO task_words VALUES
 ('village-hall','make','set out','setting out','set out','the chairs for tonight','You set out the chairs for tonight, and find you''re a row short.','You set out the chairs for tonight in straight rows, with room to get by.',4,7,40,60);
INSERT INTO role_work(kind,role,action) VALUES ('village-hall','','make');
INSERT INTO task_sort VALUES ('village-hall','make');
INSERT INTO task_moment VALUES
 ('village-hall','make',1,'Two lots of people have booked the same evening.','give one the small room','let them sort it out','They end up having their tea together.','You can hear them sorting it out from the street.'),
 ('village-hall','make',2,'The floor''s been polished, and it''s like ice.','put the mats down by the door','leave it to shine','Everyone stays on their feet.','The first one in goes the length of the hall.'),
 ('village-hall','make',3,'One of the chairs has a leg going.','put it at the back with a ribbon on it','hope nobody big sits there','Nobody sits on it all night.','Somebody big sits there.');
INSERT INTO slot_word VALUES
 ('phrase','motto','Stack the chairs, and leave it as you found it.','{"place":"village-hall"}'),
 ('phrase','motto','There''s always room for one more.','{"place":"village-hall"}'),
 ('phrase','keepsake','a string of faded paper flags','{"place":"village-hall"}'),
 ('phrase','keepsake','a photograph of a very long table and everyone at it','{"place":"village-hall"}');
