-- SPDX-License-Identifier: CC0-1.0
-- The town's dining room, where its restaurant has no building of its own
-- (roadmap step 12; town-places.md, "Where a restaurant can be"): in a manor,
-- or in a park pavilion, open to the air (dining.go).
INSERT INTO street_business(list_order,kind,place,job,name,job_name,opens,closes) VALUES
 (61,'dining-room','restaurant','chef','manor dining room','chef',11,21),
 (62,'park-pavilion','restaurant','cook','park pavilion','cook',11,18);
INSERT INTO place_in_setting VALUES
 ('present-day','dining-room',NULL,NULL),
 ('twenties','dining-room',NULL,NULL),
 ('fifties','dining-room',NULL,NULL),
 ('garden-town','dining-room','great hall kitchen',NULL),
 ('after-the-floods','dining-room','manor hall',NULL),
 ('colony','dining-room','captain''s dining room',NULL),
 ('present-day','park-pavilion',NULL,NULL),
 ('twenties','park-pavilion',NULL,NULL),
 ('fifties','park-pavilion',NULL,NULL),
 ('garden-town','park-pavilion',NULL,NULL),
 ('after-the-floods','park-pavilion',NULL,NULL),
 ('colony','park-pavilion','garden dome',NULL);
INSERT INTO place_in_region VALUES
 ('midwest','dining-room','mansion dining room',NULL);
INSERT INTO place_role VALUES
 ('dining-room',1,'server',1,1),
 ('dining-room',2,'waiter',1,2),
 ('dining-room',3,'dishwasher',0,1),
 ('park-pavilion',1,'waiter',1,2),
 ('park-pavilion',2,'dishwasher',0,1),
 ('park-pavilion',3,'server',1,1);
INSERT INTO street_station VALUES
 ('dining-room','bench'),
 ('park-pavilion','bench');
INSERT INTO choice VALUES
 ('station-dining-room','noun','range'),
 ('station-dining-room','noun','stove'),
 ('station-park-pavilion','noun','stove'),
 ('station-park-pavilion','noun','range'),
 ('tool-dining-room','noun','whisk'),
 ('tool-dining-room','noun','ladle'),
 ('tool-dining-room','noun','platter'),
 ('tool-park-pavilion','noun','whisk'),
 ('tool-park-pavilion','noun','ladle'),
 ('tool-park-pavilion','noun','pitcher');
INSERT INTO room_fixture(location,fixture_order,fixture_id,entity_kind,noun_role,detail_pattern,name_pattern,placement) VALUES
 ('*shop/dining-room',1,'station','bench','station-dining-room','station-detail','fixture-name','station'),
 ('*shop/dining-room',2,'supplies','container','supply-container','container-detail','fixture-name','shop-supplies'),
 ('*shop/dining-room',3,'tool','item','tool-dining-room','utensil-detail','fixture-name','shop-tool'),
 ('*shop/park-pavilion',1,'station','bench','station-park-pavilion','station-detail','fixture-name','station'),
 ('*shop/park-pavilion',2,'supplies','container','supply-container','container-detail','fixture-name','shop-supplies'),
 ('*shop/park-pavilion',3,'tool','item','tool-park-pavilion','utensil-detail','fixture-name','shop-tool');
INSERT INTO workplace_stock VALUES
 ('dining-room','crate of vegetables',5,7,1,2),
 ('park-pavilion','basket of salad',2,4,1,2);
INSERT INTO task_words VALUES
 ('dining-room','make','whisk','whisking','whisked','the gravy','You whisk the gravy, but it goes to lumps.','You whisk the gravy until it pours like silk.',3,6,30,60),
 ('dining-room','restock','polish','polishing','polished','the silver','You polish the silver, and leave thumbprints on the spoons.','You polish the silver until the candles show in it.',4,8,40,70),
 ('dining-room','serve','serve','serving','served','a table','You serve a table, from the wrong side both times.','You serve a table, each plate set down without a sound.',2,5,20,40),
 ('dining-room','wash-up','wash','washing','washed','the pots','You wash the pots, but leave them greasy.','You wash the pots until they squeak.',4,7,40,60),
 ('park-pavilion','make','dress','dressing','dressed','the salads','You dress the salads, and drown the first one.','You dress the salads, each leaf just shining.',3,6,30,60),
 ('park-pavilion','restock','wipe','wiping','wiped','the tables','You wipe the tables, and miss the one the birds like.','You wipe the tables and turn every chair to face the grass.',4,8,40,70),
 ('park-pavilion','serve','serve','serving','served','a table','You serve a table, and the wind takes the napkins.','You serve a table, with a stone on the napkins to hold them down.',2,5,20,40),
 ('park-pavilion','wash-up','wash','washing','washed','the pots','You wash the pots, but leave them greasy.','You wash the pots until they squeak.',4,7,40,60);
INSERT INTO role_work(kind,role,action,front_action,starting_skill) VALUES
 ('dining-room','','make','serve',''),
 ('dining-room','waiter','serve',NULL,''),
 ('dining-room','dishwasher','wash-up',NULL,''),
 ('dining-room','server','restock',NULL,''),
 ('park-pavilion','','make','serve',''),
 ('park-pavilion','waiter','serve',NULL,''),
 ('park-pavilion','dishwasher','wash-up',NULL,''),
 ('park-pavilion','server','restock',NULL,'');
INSERT INTO task_moment VALUES
 ('dining-room','make',1,'The soup is ready, and half the table is still talking in the hall.','hold it back on a low heat','send it out now','It goes out hot, to a full table.','It cools in front of six empty chairs.'),
 ('dining-room','make',2,'There are eleven guests and ten of the good plates.','give yourself the plain one to carry last','put the odd plate in the middle of the table','Nobody notices but the cook.','Everybody asks about it.'),
 ('dining-room','make',3,'The tart has cracked across the top.','cut it before it leaves the kitchen','carry it in whole and hope','In slices, it looks meant.','The whole table watches it come apart.'),
 ('park-pavilion','make',1,'A sparrow has its eye on the bread.','cover the basket with a cloth','leave it, its only one sparrow','The sparrow tries the next table.','It wasn’t only one sparrow.'),
 ('park-pavilion','make',2,'The sky is going dark over the trees.','bring the end tables in under the roof','wait and see','The rain starts as you set the last one down.','You carry four lunches in at a run.'),
 ('park-pavilion','make',3,'Somebody wants a table in the sun, and they’re all taken.','turn a small one round to the open side','tell them to wait','They stay for a second lemonade.','They eat on the grass, somewhere else.');
INSERT INTO shop_ware(kind,list_order,name,least,most,food,drink,use) VALUES
 ('dining-room',1,'plate of roast vegetables',7,12,1,0,'treat'),
 ('dining-room',2,'bowl of onion soup',4,7,1,0,'treat'),
 ('dining-room',3,'slice of treacle tart',3,6,1,0,'treat'),
 ('park-pavilion',1,'plate of salad',4,7,1,0,'treat'),
 ('park-pavilion',2,'cheese sandwich',3,5,1,0,'treat'),
 ('park-pavilion',3,'glass of lemonade',2,4,1,1,'treat');
INSERT INTO slot_word VALUES
 ('phrase','motto','Take your time. The room has been here longer than any of us.','{"place":"dining-room"}'),
 ('phrase','motto','Every guest gets the good plates.','{"place":"dining-room"}'),
 ('phrase','keepsake','a dinner gong with a dent in it','{"place":"dining-room"}'),
 ('phrase','keepsake','a seating plan with one name crossed out','{"place":"dining-room"}'),
 ('phrase','motto','If the sun is out, so are we.','{"place":"park-pavilion"}'),
 ('phrase','motto','Mind the sparrows. They mind you.','{"place":"park-pavilion"}'),
 ('phrase','keepsake','a jar of smooth stones for holding napkins down','{"place":"park-pavilion"}'),
 ('phrase','keepsake','a parasol with one bent rib','{"place":"park-pavilion"}');
INSERT INTO pattern VALUES
 ('dining-hosted','There''s a dining room at the back, open to anyone, with a long table laid for lunch.'),
 ('dining-wet','The chairs are stacked in the middle, out of the wet, and nobody is served until it clears.'),
 ('dining-dry','The sides are open to the air, and every table has a view of the grass.');

-- What a dining room makes of each crop the town grows (dining.go), written
-- by hand: its menu is picked from the crops in season or in store.
CREATE TABLE crop_dish (
    crop TEXT PRIMARY KEY REFERENCES crop(id),
    name TEXT NOT NULL UNIQUE CHECK (length(name) <= 40),
    least INTEGER NOT NULL CHECK (least > 0),
    most INTEGER NOT NULL CHECK (most >= least)
) WITHOUT ROWID;
INSERT INTO crop_dish VALUES
 ('potato','baked potato with butter',3,5),
 ('carrot','bowl of carrot soup',4,6),
 ('turnip','bowl of turnip broth',3,5),
 ('swede','plate of mashed swede',3,5),
 ('beetroot','beetroot salad',4,6),
 ('parsnip','plate of roast parsnips',4,7),
 ('onion','slice of onion tart',4,7),
 ('garlic','plate of garlic mushrooms',5,8),
 ('sweet-potato','baked sweet potato',4,6),
 ('cassava','plate of fried cassava',4,7),
 ('cabbage','plate of stuffed cabbage',5,8),
 ('kale','bowl of kale and bean stew',5,8),
 ('leek','bowl of leek and potato soup',4,7),
 ('pea','bowl of pea soup',4,6),
 ('broad-bean','plate of broad beans and herbs',4,7),
 ('runner-bean','plate of runner beans and mint',4,6),
 ('spinach','slice of spinach pie',5,8),
 ('cauliflower','plate of cauliflower cheese',5,9),
 ('tomato','plate of stuffed tomatoes',5,8),
 ('pumpkin','bowl of pumpkin soup',4,7),
 ('cucumber','cucumber sandwich',3,5),
 ('okra','bowl of okra stew',5,8),
 ('chickpea','bowl of spiced chickpeas',4,7),
 ('apple','slice of apple pie',3,6),
 ('pear','poached pear',3,6),
 ('plum','bowl of plum crumble',3,6),
 ('cherry','slice of cherry tart',4,7),
 ('apricot','slice of apricot tart',4,7),
 ('peach','bowl of baked peaches',4,7),
 ('orange','slice of orange cake',3,6),
 ('lemon','slice of lemon tart',3,6),
 ('fig','plate of baked figs',4,7),
 ('olive','slice of olive bread',3,5),
 ('date','slice of date cake',3,6),
 ('banana','plate of fried bananas',3,6),
 ('grape','plate of grapes and cheese',5,8),
 ('strawberry','bowl of strawberries and cream',4,7),
 ('raspberry','raspberry bun',3,5),
 ('blackcurrant','slice of blackcurrant pie',3,6),
 ('gooseberry','gooseberry fool',3,6),
 ('blueberry','slice of blueberry pie',4,7),
 ('hazelnut','slice of hazelnut cake',4,7),
 ('walnut','slice of walnut loaf',3,6),
 ('almond','almond biscuit',2,4),
 ('barley','bowl of barley broth',3,5),
 ('wheat','plate of dumplings',4,7),
 ('oats','bowl of oat and honey pudding',3,5),
 ('rye','slice of rye bread and butter',2,4),
 ('maize','slice of cornbread',2,4),
 ('rice','bowl of rice pudding',3,5),
 ('millet','bowl of millet porridge',2,4),
 ('sorghum','sorghum flatbread',2,4);
INSERT INTO pattern VALUES
 ('dining-short','Half the board by the kitchen is rubbed out. The {goods} never came, so they''re cooking from what keeps.');
