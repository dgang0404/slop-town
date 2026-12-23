-- SPDX-License-Identifier: CC0-1.0
-- Original fictional shop and growing calendar. The pack uses another kind.
INSERT INTO street_business(list_order,kind,place,job,name,job_name,opens,closes)
 VALUES(46,'herb-shop','shop','apothecary','herb shop','herbalist',8,18);
INSERT INTO place_in_setting VALUES
 ('present-day','herb-shop',NULL,NULL),
 ('twenties','herb-shop','apothecary''s','apothecary'),
 ('fifties','herb-shop','apothecary''s','apothecary'),
 ('garden-town','herb-shop','apothecary''s','apothecary'),
 ('colony','herb-shop','herb room','herb grower'),
 ('after-the-floods','herb-shop','herb stall','herb seller');
INSERT INTO street_station VALUES ('herb-shop','bench');
INSERT INTO room_fixture(location,fixture_order,fixture_id,entity_kind,noun_role,detail_pattern,name_pattern,placement) VALUES
 ('*shop/herb-shop',1,'station','bench','station-pharmacy','station-detail','fixture-name','station'),
 ('*shop/herb-shop',2,'supplies','container','supply-container','container-detail','fixture-name','shop-supplies'),
 ('*shop/herb-shop',3,'tool','item','tool-pharmacy','utensil-detail','fixture-name','shop-tool');
INSERT INTO workplace_stock VALUES ('herb-shop','bag of leaves',2,4,3,6);
INSERT INTO task_words VALUES
 ('herb-shop','compound','grind','grinding','ground','the herbs','You grind the herbs but leave a few tough stalks.','You grind the herbs to a fine powder.',4,8,35,60),
 ('herb-shop','serve','wrap','wrapping','wrapped','the herbs','You wrap the herbs but the paper tears.','You wrap the herbs in a neat little packet.',2,5,25,45);
INSERT INTO place_role VALUES ('herb-shop',1,'herbal assistant',1,2);
INSERT INTO role_work(kind,role,action) VALUES ('herb-shop','','compound'),('herb-shop','herbal assistant','serve');
INSERT INTO task_moment VALUES
 ('herb-shop','compound',1,'A twig sticks out of the leaves.','pick it out','grind it in','Only leaves go into the bowl.','The twig splinters.'),
 ('herb-shop','compound',2,'The mortar is damp.','dry it first','tip the leaves in','The powder pours out easily.','The powder sticks.'),
 ('herb-shop','compound',3,'Two bundles have lost their labels.','set them aside','guess by colour','The grower sorts them out.','The whole batch has to go.');
INSERT INTO slot_word VALUES
 ('phrase','motto','A little of the garden in every bag.','{"place":"herb-shop"}'),
 ('phrase','motto','From the bed to the bench.','{"place":"herb-shop"}'),
 ('phrase','keepsake','a paper twist full of leaves','{"place":"herb-shop"}'),
 ('phrase','keepsake','a string of drying herbs','{"place":"herb-shop"}');
INSERT INTO pattern VALUES
 ('herb-crops','mint chamomile lavender nettle'),
 ('garden-mint','spring summer autumn winter|mint sprig'),
 ('garden-chamomile','spring summer autumn|bundle of chamomile'),
 ('garden-lavender','spring summer|bundle of lavender'),
 ('garden-nettle','spring summer autumn|bundle of nettle');
INSERT INTO shop_ware(kind,list_order,name,least,most) VALUES
 ('herb-shop',1,'mint sprig',1,3),
 ('herb-shop',2,'bundle of chamomile',2,4),
 ('herb-shop',3,'bundle of lavender',2,4),
 ('herb-shop',4,'bundle of nettle',1,3);
INSERT INTO pattern VALUES
 ('herb-recipes','tea draught tonic'),
 ('herb-tea','calming tea|mint chamomile'),
 ('herb-draught','sleeping draught|lavender'),
 ('herb-tonic','herbal tonic|nettle'),
 ('herb-missing','You do not have what you need for that.'),
 ('herb-quiet','The warmth {~h_eases}.'),
 ('herb-still','You finish the {item}. Nothing feels different.'),
 ('herb-drowsy','You finish the draught. Your eyelids feel {~h_heavy}.'),
 ('herb-sip','The last sip leaves a {~h_bitter} taste.'),
 ('herb-lift','For a moment the {~h_weight} of the loss feels lighter.');
INSERT INTO command_hint(prefix,hint) VALUES
 ('herbs','ask about herbs or use a preparation you carry'),
 ('herbs drink','drink a preparation from your belongings');
INSERT INTO shop_ware(kind,list_order,name,least,most) VALUES
 ('herb-shop',5,'calming tea',3,6),
 ('herb-shop',6,'sleeping draught',4,7),
 ('herb-shop',7,'herbal tonic',5,8);
INSERT INTO pattern VALUES
 ('herb-brew','You strain the leaves and pour the {item} into a stoppered bottle.'),
 ('herb-spill','The cloth slips. The leaves and liquid {~h_spill} across the bench.'),
 ('herb-lesson','“Watch the fold in the cloth. Hold it here while you pour. Now have a go.”'),
 ('herb-refuse','“I cannot show you {~yd_today}.”'),
 ('herb-taught','“You already know {~hb_much} about that.”');
INSERT INTO command_hint(prefix,hint) VALUES
 ('herbs brew','use the herbs you carry at a nearby bench'),
 ('herbs learn','ask the herbalist for a lesson'),
 ('herbs prepare','make stock from the shop’s own herbs while on duty');
-- Original Slop Town folklore. No historical or medicinal claims.
INSERT INTO pattern VALUES
 ('lore-mint','“The old tale here is that a mint leaf in your shoe remembers the way home.”'),
 ('lore-chamomile','“Our story goes that the moon left little white buttons behind. Those became the first chamomile flowers.”'),
 ('lore-lavender','“There is an old saying here that a lost dream sleeps in the lavender until you brush past.”'),
 ('lore-nettle','“In the story I grew up with, the nettles stand guard over a gate that only opens in winter.”');
INSERT INTO command_hint(prefix,hint) VALUES ('herbs ask','ask about the old stories of a herb');
