-- SPDX-License-Identifier: CC0-1.0
-- The market hall (docs/plans/workplaces-and-economy.md, "Places a town is
-- still missing"; internal/simulation/market.go), in our own words.
INSERT INTO street_business(list_order,kind,place,job,name,job_name,opens,closes) VALUES
 (79,'market-hall','marketplace','caretaker','market hall','market keeper',8,17);
INSERT INTO place_in_setting VALUES
 ('present-day','market-hall',NULL,NULL),('twenties','market-hall','covered market',NULL),('fifties','market-hall',NULL,NULL),
 ('colony','market-hall','trading deck','deck keeper'),('after-the-floods','market-hall','raft market',NULL),('garden-town','market-hall','barter barn',NULL);
INSERT INTO place_role VALUES ('market-hall',1,'stallholder',1,2);
INSERT INTO street_station VALUES ('market-hall','bench');
INSERT INTO choice VALUES
 ('station-market-hall','noun','trestle_table'),('station-market-hall','noun','bench'),
 ('tool-market-hall','noun','broom'),('tool-market-hall','noun','key_ring');
INSERT INTO room_fixture(location,fixture_order,fixture_id,entity_kind,noun_role,detail_pattern,name_pattern,placement) VALUES
 ('*shop/market-hall',1,'station','bench','station-market-hall','station-detail','fixture-name','station'),
 ('*shop/market-hall',2,'supplies','container','supply-container','container-detail','fixture-name','shop-supplies'),
 ('*shop/market-hall',3,'tool','item','tool-market-hall','utensil-detail','fixture-name','shop-tool');
INSERT INTO workplace_stock VALUES ('market-hall','bundle of paper bags',2,4,3,6);
INSERT INTO shop_ware(kind,list_order,name,least,most,food,use) VALUES
 ('market-hall',1,'willow basket',3,5,0,''),('market-hall',2,'string bag',1,3,0,''),('market-hall',3,'bar of plain soap',1,3,0,''),
 ('market-hall',4,'odd teacup',1,2,0,''),('market-hall',5,'patched blanket',3,6,0,''),('market-hall',6,'jar of pickled onions',2,3,1,'treat'),
 ('market-hall',7,'paper of roast nuts',1,3,1,'treat'),('market-hall',8,'bundle of kindling',1,2,0,'');
INSERT INTO task_words VALUES
 ('market-hall','carry','carry','carrying','carried','the trestles out','You carry the trestles out, and one of the stalls ends up on a slope.','You carry the trestles out, and every stall stands level.',4,7,40,60),
 ('market-hall','serve','serve','serving','served','whoever''s next','You serve whoever''s next, and give them somebody else''s bag.','You serve whoever''s next, and they''re away with the right bag and the right change.',3,6,30,50);
INSERT INTO role_work(kind,role,action) VALUES ('market-hall','','carry'),('market-hall','stallholder','serve');
INSERT INTO task_moment VALUES
 ('market-hall','carry',1,'Two people say it''s their pitch.','look it up in the book','let them share it','The book settles it, and nobody argues with the book.','They share it, with a line chalked down the middle.'),
 ('market-hall','carry',2,'One trestle''s missing a leg.','prop it on a crate','use it as it is','The crate''s better than the leg was.','It holds till somebody leans on it.'),
 ('market-hall','carry',3,'There''s a puddle where the end stall goes.','sweep it out first','put the stall over it','Dry by the time they''ve unpacked.','Somebody''s paper bags find it before noon.'),
 ('market-hall','serve',1,'They want half of what''s in the bag.','weigh it out again','guess','Half to the last one.','They count it, and look at you.'),
 ('market-hall','serve',2,'The queue''s gone crooked, and nobody knows who''s next.','ask who was first','serve the nearest','Everybody points at the same person.','Everybody else had a different idea.'),
 ('market-hall','serve',3,'You''re out of small change.','ask the next stall for some','round it up','They''ve a jar of it.','They notice.');
INSERT INTO slot_word VALUES
 ('phrase','motto','It''s only fresh once.','{"place":"market-hall"}'),
 ('phrase','motto','If you don''t ask, you''ll pay full price.','{"place":"market-hall"}'),
 ('phrase','keepsake','a slate with yesterday''s prices still on it','{"place":"market-hall"}'),
 ('phrase','keepsake','a brass weight that nobody''s sure of','{"place":"market-hall"}');
INSERT INTO pattern(id, body) VALUES
 ('market-today','It''s market day, and there isn''t an empty stall in the place.'),
 ('market-soon','A few stalls are open. Market day is {day}, says the board.'),
 ('market-crops','What''s just been picked is at the front, and it won''t last.');

-- A stall of your own (market_stall.go).
INSERT INTO pattern(id, body) VALUES
 ('words-stall_rented','You count out {price}, and the keeper chalks your name on the end of a stall. It''s yours for the day.|“That''ll be {price},” and there''s a stall with your name on it till closing.|You pay {price}, and get a stall, a cloth to put on it, and the wobbly end to yourself.'),
 ('words-stall_put','You put the {item} out, and write {price} on a ticket.|You find the {item} a good spot near the front. The ticket says {price}.|The {item} goes on the stall, at {price}.'),
 ('words-stall_sold','{Name} picks up the {thing}, turns it round, and buys it. That''s {price} to you.|“I''ll have the {thing},” says {name}, and you''re {price} better off.|{Name} walks past the {thing}, stops, comes back, and buys it. {price}.'),
 ('stall-mine','On your stall: {wares}.'),
 ('stall-mine-empty','Your stall''s bare.'),
 ('stall-mine-took','Sold today: {n}, for {price} after tax.'),
 ('stall-sold-several','{n} things go from your stall, for {price}.'),
 ('stall-kept','Kept behind the counter for you: {things}.'),
 ('stall-of','On {name}''s stall: {wares}.'),
 ('stall-free','There''s a stall going, {price} for the day.'),
 ('fail-stall','You can rent a stall at the market hall, while it''s open.'),
 ('fail-stall-had','You''ve a stall for today already.'),
 ('fail-stall-none','Every stall''s taken today.'),
 ('fail-stall-nobody','There''s nobody here to rent one from.'),
 ('fail-stall-dear','A stall is {price} for the day, and you have only {money}.'),
 ('fail-stall-first','Rent a stall at the market hall first.'),
 ('fail-stall-yours','That isn''t yours to sell.'),
 ('fail-stall-full','There''s no room left on your stall.'),
 ('fail-stall-own','That''s yours already. Take it back if you want it.'),
 ('fail-stall-take','That''s on somebody''s stall. Buy it instead.');
INSERT INTO command_hint(prefix,hint) VALUES
 ('rent a stall','at the market hall, for the day, to sell things of your own');
UPDATE command_hint SET hint='offer it for sale: on your stall at the market, cheap or dear if you like, or to somebody' WHERE prefix='sell the';
