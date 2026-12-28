-- SPDX-License-Identifier: CC0-1.0
-- The dentist's, and toothache (docs/plans/workplaces-and-economy.md;
-- internal/simulation/teeth.go), in our own words.
INSERT INTO street_business(list_order,kind,place,job,name,job_name,opens,closes) VALUES
 (81,'dentist','dentist','dentist','dentist''s','dentist',9,17);
INSERT INTO place_in_setting VALUES
 ('present-day','dentist',NULL,NULL),('twenties','dentist','dental parlour',NULL),('fifties','dentist',NULL,NULL),
 ('colony','dentist','tooth bay','tooth tech'),('after-the-floods','dentist',NULL,'tooth mender'),('garden-town','dentist','tooth house','tooth mender');
INSERT INTO place_in_region VALUES ('midwest','dentist','dentist''s office',NULL);
INSERT INTO place_role VALUES ('dentist',1,'dental nurse',1,1);
INSERT INTO street_station VALUES ('dentist','bench');
INSERT INTO choice VALUES
 ('station-dentist','noun','chair'),('station-dentist','noun','desk'),
 ('tool-dentist','noun','mirror'),('tool-dentist','noun','lamp');
INSERT INTO room_fixture(location,fixture_order,fixture_id,entity_kind,noun_role,detail_pattern,name_pattern,placement) VALUES
 ('*shop/dentist',1,'station','bench','station-dentist','station-detail','fixture-name','station'),
 ('*shop/dentist',2,'supplies','container','supply-container','container-detail','fixture-name','shop-supplies'),
 ('*shop/dentist',3,'tool','item','tool-dentist','utensil-detail','fixture-name','shop-tool');
INSERT INTO workplace_stock VALUES ('dentist','box of cotton wool',1,2,4,7);
INSERT INTO shop_ware(kind,list_order,name,least,most,food,use) VALUES
 ('dentist',1,'new toothbrush',1,2,0,''),('dentist',2,'tin of tooth powder',1,3,0,''),('dentist',3,'reel of tooth thread',1,2,0,'');
INSERT INTO task_words VALUES
 ('dentist','make','fill','filling','filled','a tooth','You fill a tooth, and have to take it out and start again.','You fill a tooth, and the tongue can''t find where it was.',6,10,40,60),
 ('dentist','serve','settle','settling','settled','whoever''s next','You settle whoever''s next, and they ask twice if it''s too late to go home.','You settle whoever''s next, and they''re in the chair before they''ve thought about it.',3,6,30,50);
INSERT INTO role_work(kind,role,action) VALUES ('dentist','','make'),('dentist','dental nurse','serve');
INSERT INTO task_moment VALUES
 ('dentist','make',1,'They''ve gripped the arms of the chair white.','stop, and tell them what comes next','get it over with','Their hands come loose, one finger at a time.','It''s over quickly. They walk home the long way round.'),
 ('dentist','make',2,'The lamp''s in their eyes.','tilt it down','carry on','They can see your face now, and it helps.','They keep their eyes shut, and their mouth nearly.'),
 ('dentist','make',3,'They''re trying to tell you something round your fingers.','take your hands out and ask','say “nearly done”','It was the other side.','It was the other side. You find that out at the end.'),
 ('dentist','serve',1,'Somebody''s come in, looked round, and turned to go.','ask if they''d like the window seat','let them','They sit. They stay.','The bell over the door says goodbye for them.'),
 ('dentist','serve',2,'Two people have the same time written down.','ask which of them aches','take whoever came first','One of them says “her” before you''ve finished asking.','The other one holds a cheek at you.'),
 ('dentist','serve',3,'A child wants to know what everything''s for.','show them the little mirror','say it''s all for grown-ups','They count everybody''s teeth in the waiting room.','They decide it''s worse than it is.');
INSERT INTO slot_word VALUES
 ('phrase','motto','Open wide, and think of something nice.','{"place":"dentist"}'),
 ('phrase','motto','You''ll be glad you came.','{"place":"dentist"}'),
 ('phrase','keepsake','a plaster model of a very large set of teeth','{"place":"dentist"}'),
 ('phrase','keepsake','a jar of stickers for the brave','{"place":"dentist"}');
INSERT INTO pattern(id, body) VALUES
 ('tooth-starts','One of your teeth has started to ache. The dentist''s will see to it, and there''s nothing to pay.'),
 ('tooth-aches','One of your teeth aches.'),
 ('tooth-chew','You keep it all to the one side.'),
 ('tooth-look','{Name} has a hand to one cheek.'),
 ('tooth-look-scared','{Name} has a hand to one cheek, and takes it away when anyone looks. Somebody''s putting off the dentist''s.'),
 ('tooth-mended','It''s over sooner than you''d thought. The ache''s gone, and there''s a numb place where it was. There''s nothing to pay.'),
 ('tooth-check','“All sound,” says the dentist, after a long quiet look. That''s {price}, and it''s good to know.'),
 ('tooth-check-free','“All sound,” says the dentist, after a long quiet look. It''s good to know.'),
 ('tooth-together','{Name} comes out with half a smile, the half that works. “Thanks for coming.”'),
 ('tooth-open','A card on the desk says a check-up is {price}, and that nobody pays to be out of pain.'),
 ('tooth-company-yes','“Would you? Right,” says {name}. “Now, then, before I think about it.” You''ll meet at the dentist''s.'),
 ('tooth-company-no','“It''s nothing,” says {name}, holding it. “It''ll go off by itself.”'),
 ('tooth-company-wait','You''re going to the dentist''s with {name}.'),
 ('long-keep-in-the-chair','You look at the picture on the ceiling.'),
 ('long-finish-in-the-chair','You rinse, and get out of the chair.'),
 ('long-stop-in-the-chair','You get out of the chair.'),
 ('fail-tooth-shut','You can do that at the dentist''s, while it''s open.'),
 ('fail-tooth-fine','You''ve had a check-up not long ago, and nothing aches.'),
 ('fail-tooth-dear','A check-up is {price}, and you have only {money}.'),
 ('fail-tooth-along','{Name} doesn''t need anybody to go to the dentist''s with them just now.'),
 ('fail-tooth-asked','{Name} has been asked once today. Try tomorrow.');
INSERT INTO command_hint(prefix,hint) VALUES
 ('see the dentist','a toothache is free to see to, and a check-up makes one less likely'),
 ('go to the dentist with','they''re scared to go alone: it helps them, and brings you closer');
