-- SPDX-License-Identifier: CC0-1.0
-- The goods yard (roadmap step 12; workplaces-and-economy.md: "a dispatcher
-- who keeps the supply chains coordinated"). On the street, with a
-- dispatcher who sees when a round is held up or a shop would go short, and
-- carters to send (goods_yard.go).
INSERT INTO street_business(list_order,kind,place,job,name,job_name,opens,closes) VALUES
 (60,'goods-yard','depot','dispatcher','goods yard','dispatcher',7,18);
INSERT INTO place_in_setting VALUES
 ('present-day','goods-yard',NULL,NULL),('twenties','goods-yard',NULL,'yard master'),('fifties','goods-yard','goods depot',NULL),
 ('colony','goods-yard','cargo bay','cargo controller'),('after-the-floods','goods-yard','barge landing','landing master'),('garden-town','goods-yard','cargo bike shed','round planner');
INSERT INTO place_in_region VALUES ('midwest','goods-yard','freight yard',NULL);
INSERT INTO place_role VALUES ('goods-yard',1,'carter',2,4);
INSERT INTO role_in_setting(setting,kind,role,name) VALUES
 ('present-day','goods-yard','carter','driver'),('fifties','goods-yard','carter','van driver'),('colony','goods-yard','carter','cargo runner'),
 ('after-the-floods','goods-yard','carter','porter'),('garden-town','goods-yard','carter','cargo rider');
INSERT INTO street_station VALUES ('goods-yard','desk');
INSERT INTO choice VALUES
 ('station-goods-yard','noun','desk'),('station-goods-yard','noun','table'),
 ('tool-goods-yard','noun','clipboard'),('tool-goods-yard','noun','rope'),('tool-goods-yard','noun','crowbar');
INSERT INTO room_fixture(location,fixture_order,fixture_id,entity_kind,noun_role,detail_pattern,name_pattern,placement) VALUES
 ('*shop/goods-yard',1,'station','bench','station-goods-yard','station-detail','fixture-name','station'),
 ('*shop/goods-yard',2,'supplies','container','supply-container','container-detail','fixture-name','shop-supplies'),
 ('*shop/goods-yard',3,'tool','item','tool-goods-yard','utensil-detail','fixture-name','shop-tool');
INSERT INTO workplace_stock VALUES ('goods-yard','stack of empty crates',3,6,3,6);
INSERT INTO task_words VALUES
 ('goods-yard','keep','sort','sorting','sorted','the delivery slips','You sort the delivery slips, but put two on the wrong hooks.','You sort the delivery slips, each on the hook for its own street.',4,7,40,60),
 ('goods-yard','carry','carry','carrying','carried','the crates','You carry the crates, but stack the first ones needed at the back.','You carry the crates out and stack them in the order they''ll be dropped off.',4,7,40,60);
INSERT INTO role_work(kind,role,action) VALUES ('goods-yard','','keep'),('goods-yard','carter','carry');
INSERT INTO task_sort VALUES ('goods-yard','keep');
INSERT INTO task_moment VALUES
 ('goods-yard','keep',1,'A slip has no street on it.','ask who took the order','hang it on the nearest hook','They remember, and it goes out with the rest.','It comes back in the evening, still on the cart.'),
 ('goods-yard','keep',2,'Two rounds pass the same corner at the same time.','send one of them the other way round','leave them to sort it out','Neither has to wait.','They spend ten minutes backing up.'),
 ('goods-yard','keep',3,'A shopkeeper has written “soon” where the time goes.','go and ask what they mean','put it down for the afternoon','They meant before noon, and it gets there.','They meant before noon, and they tell you so.'),
 ('goods-yard','carry',1,'One crate is marked “this way up”, and it''s upside down.','turn it over before you stack it','it''s come this far like that','Nothing rattles.','Something inside rattles that didn''t before.'),
 ('goods-yard','carry',2,'The rope over the load has a frayed end.','change it for a new one','tie a double knot','The load doesn''t shift all day.','It gives at the first corner.'),
 ('goods-yard','carry',3,'There''s one crate more than there are slips.','check the numbers on the sides','load it with the others','It was tomorrow''s, and it goes back inside.','Somebody gets a crate they never asked for.');
INSERT INTO slot_word VALUES
 ('phrase','motto','Every crate to the right door.','{"place":"goods-yard"}'),
 ('phrase','motto','Late is only late if nobody goes.','{"place":"goods-yard"}'),
 ('phrase','keepsake','a brass whistle on a hook','{"place":"goods-yard"}'),
 ('phrase','keepsake','a street map worn through at the folds','{"place":"goods-yard"}');
INSERT INTO pattern VALUES
 ('yard-board-clear','The day''s rounds are chalked on a board by the door, and none is marked late.'),
 ('yard-board-late','On the board by the door, the {goods} for {place} is marked late, with no name beside it.'),
 ('yard-board-out','On the board by the door, the {goods} for {place} is marked late, with {carter} chalked beside it.'),
 ('yard-late','The {goods} for {place} is late, and I''ve nobody to send for it.'),
 ('yard-sent','The {goods} for {place} was held up, so I''ve sent {carter} for it.'),
 ('yard-redirected','There was nothing to send {place} today, so {carter} is taking them {a} {goods} from {from}.'),
 ('yard-mine','I''m taking the {goods} from {from} to {place}. They''d have gone without.'),
 ('yard-ask','The {goods} for {place} is late. It''s waiting at {from}. Would you take it round?');
