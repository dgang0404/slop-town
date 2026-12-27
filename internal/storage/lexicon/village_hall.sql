-- SPDX-License-Identifier: CC0-1.0
-- The village hall (docs/plans/workplaces-and-economy.md, "Places a town is
-- still missing"; village_hall.go), in our own words.
INSERT INTO street_business(list_order,kind,place,job,name,job_name,opens,closes) VALUES
 (74,'village-hall','assembly_hall','caretaker','village hall','hallkeeper',10,22);
INSERT INTO place_in_setting VALUES
 ('present-day','village-hall',NULL,NULL),('twenties','village-hall','parish rooms','caretaker'),('fifties','village-hall',NULL,'caretaker'),
 ('colony','village-hall','common deck',NULL),('after-the-floods','village-hall','raised hall',NULL),('garden-town','village-hall','long barn',NULL);
INSERT INTO place_role VALUES ('village-hall',1,'steward',1,2);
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
 ('village-hall','carry','carry','carrying','carried','the trestle tables','You carry the trestle tables in, and trap a finger in the last one.','You carry the trestle tables in, and every one of them stands level.',4,7,40,60),
 ('village-hall','make','set out','setting out','set out','the chairs for tonight','You set out the chairs for tonight, and find you''re a row short.','You set out the chairs for tonight in straight rows, with room to get by.',4,7,40,60);
INSERT INTO role_work(kind,role,action) VALUES ('village-hall','','make'),('village-hall','steward','carry');
INSERT INTO task_sort VALUES ('village-hall','make');
INSERT INTO task_moment VALUES
 ('village-hall','carry',1,'One of the tables won''t stay folded.','tie it round with string','hold it shut as you go','It goes through the door like a tray.','It opens in the doorway, and there you are.'),
 ('village-hall','carry',2,'Somebody''s left a cake tin on the one you want.','put it in the kitchen first','carry the table with the tin on it','There''s a slice kept for you later.','The tin gets there before the table does.'),
 ('village-hall','carry',3,'There''s one table too few.','use the door that''s kept behind the stage','leave a gap at the end','Nobody knows till somebody tries the handle.','People keep putting plates down on nothing.'),
 ('village-hall','make',1,'Two lots of people have booked the same evening.','give one the small room','let them sort it out','They end up having their tea together.','You can hear them sorting it out from the street.'),
 ('village-hall','make',2,'The floor''s been polished, and it''s like ice.','put the mats down by the door','leave it to shine','Everyone stays on their feet.','The first one in goes the length of the hall.'),
 ('village-hall','make',3,'One of the chairs has a leg going.','put it at the back with a ribbon on it','hope nobody big sits there','Nobody sits on it all night.','Somebody big sits there.');
INSERT INTO slot_word VALUES
 ('phrase','motto','Stack the chairs, and leave it as you found it.','{"place":"village-hall"}'),
 ('phrase','motto','There''s always room for one more.','{"place":"village-hall"}'),
 ('phrase','keepsake','a string of faded paper flags','{"place":"village-hall"}'),
 ('phrase','keepsake','a photograph of a very long table and everyone at it','{"place":"village-hall"}');

-- The weekly dance (hall_dance.go; docs/plans/pastimes.md, "Dance hall"), in
-- our own words. Each era has its own dances. No pronouns, so they fit anyone.
INSERT INTO slot_word(role,list,word,tags) VALUES
 ('phrase','dance-kind','a waltz','{}'),
 ('phrase','dance-kind','a barn dance','{}'),
 ('phrase','dance-kind','a foxtrot','{"era":"historical"}'),
 ('phrase','dance-kind','a polka','{"era":"historical"}'),
 ('phrase','dance-kind','a two-step','{"era":"historical"}'),
 ('phrase','dance-kind','a jive','{"era":"present"}'),
 ('phrase','dance-kind','a disco number','{"era":"present"}'),
 ('phrase','dance-kind','a slow one','{"era":"present"}'),
 ('phrase','dance-kind','a lamp dance','{"era":"future"}'),
 ('phrase','dance-kind','a low-gravity reel','{"era":"future","setting":"colony"}'),
 ('phrase','dance-kind','a long circle dance','{"era":"future"}');
INSERT INTO pattern VALUES
 ('words-dance_well','{Name} says yes, and you take the floor for {dance}. You move off together on the same beat, and stay on it.|“Go on, then,” says {name}. It''s {dance}, and by the second time round neither of you is counting.|{Name} takes your hand for {dance}. People make room, and you use all of it.|{Name} has been hoping somebody would ask. It''s {dance}, and it''s over too soon.'),
 ('words-dance_badly','{Name} says yes to {dance}. You step on a toe, then on the other one, so they match.|It''s {dance}. You go left and {name} goes left, which facing each other is two different ways.|{Name} says yes, and you both try to lead. You end up at the tea table, and pretend that was the plan.|You''re doing {dance}. {Name} seems to be doing another one. You meet in the middle, laughing.'),
 ('words-dance_no','{Name} smiles and says not this one, thank you.|“I''m sitting this one out,” says {name}.|“Not tonight,” says {name}, kindly enough.|“My feet have gone home without me,” says {name}. “Ask somebody with feet.”'),
 ('words-dance_seen','{One} and {other} take the floor for {dance}.|{One} is dancing with {other}. It''s {dance}, more or less.|{One} and {other} go past in {dance}, talking all the way round.'),
 ('dance-name','{phrase:dance-kind}'),
 ('fail-dance','There''s no dance on here just now.'),
 ('fail-dance-again','You''ve asked {name} once tonight. Leave it till next week.'),
 ('fail-dance-far','{Name} can''t dance with you just now.');

-- The weekly jumble sale (hall_jumble.go): what townsfolk have cleared out, a
-- different lot each time, and cheap.
INSERT INTO shop_ware(kind,list_order,name,least,most,use) VALUES
 ('village-hall',1,'box of odd buttons',1,2,'useful'),
 ('village-hall',2,'chipped jug',1,3,'useful'),
 ('village-hall',3,'hand-knitted hat',1,3,'gift'),
 ('village-hall',4,'jigsaw with a piece missing',1,2,'useful'),
 ('village-hall',5,'framed picture of a boat',2,5,'gift'),
 ('village-hall',6,'well-read novel',1,2,'gift'),
 ('village-hall',7,'lampshade with a fringe',1,4,'useful'),
 ('village-hall',8,'bundle of old postcards',1,3,'gift'),
 ('village-hall',9,'set of mismatched spoons',1,2,'useful'),
 ('village-hall',10,'patchwork cushion',2,4,'gift'),
 ('village-hall',11,'china dog',1,4,'gift'),
 ('village-hall',12,'basket with a new handle',2,4,'useful'),
 ('village-hall',13,'tea tray with roses on it',1,3,'useful'),
 ('village-hall',14,'pair of bookends',2,5,'gift');
INSERT INTO pattern VALUES
 ('words-jumble_given','{Name} takes the {item}, turns it over, and pencils {price} on a ticket. “Somebody''ll be glad of that.”|{Name} finds a space on the tables for the {item} and marks it {price}. “Every little helps the hall.”|“For us? Lovely.” {Name} puts the {item} at the front, at {price}.'),
 ('hall-notice','Pinned up by the door: bingo, {bingo}; dancing, {dance}, from half past seven.'),
 ('hall-notice-sale','Jumble sale, {sale}, till one o''clock. Things for the tables gladly taken.'),
 ('fail-jumble','There''s no jumble sale here to give it to.'),
 ('fail-jumble-yours','That isn''t yours to give.'),
 ('fail-jumble-food','They can''t take food or drink for the tables.'),
 ('fail-jumble-full','They''ve enough of those on the tables already.');

-- The weekly evening class (hall_class.go; docs/plans/pastimes.md, "Evening
-- classes"), in our own words. No pronouns, so they fit anyone.
INSERT INTO activity VALUES ('class','turn',0,0,0,0);
UPDATE pattern SET body=json_patch(body,(SELECT json_group_object(id,json_object(
 'Leave',leave_at,'Cover',json('false'),'FarFood',json('false'),'FarToilet',json('false'),'Exertion',exertion))
 FROM activity WHERE id='class')) WHERE id='activity-data';
INSERT INTO pattern VALUES
 ('words-class_start','Tonight it''s {subject}, and you''ve never tried it. By the end of the evening you have, and you want another go.|It''s {subject}. You start with everyone else who''s never done it, and find out you''re all bad at the same bit.|It''s {subject}, from the very beginning. You get it wrong slowly, then less slowly, then nearly right.'),
 ('words-class_on','Tonight it''s {subject}. You''re shown the thing you''ve been doing wrong all this time, and it comes easier at once.|It''s {subject}, and you know enough to ask a good question. The answer''s worth the evening.|It''s {subject}. You go over one small part again and again until your hands have it.'),
 ('words-class_full','Tonight it''s {subject}. There''s nothing in it for you to learn, but it''s warm, and there''s tea.|It''s {subject}. You sit at the side and hold things for people, and have a nice evening of it.'),
 ('words-class_pair','You''re put with {name}, and you muddle along together.|{Name} has the place beside yours. You share the good chair by turns.|You''re paired with {name}, who has worked out the hard part and shows you.'),
 ('hall-notice-class','Evening class, {class}, at seven: {subject}. All welcome, nothing to pay.'),
 ('fail-class','There''s no class on here just now.'),
 ('fail-class-late','It''s too late to join in tonight.'),
 ('fail-class-done','You''ve been to this week''s class.');
