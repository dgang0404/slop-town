-- SPDX-License-Identifier: CC0-1.0
-- The ice-cream parlour (docs/plans/pastimes.md; ice_cream.go), in our own
-- words. An "ice" fits a town that keeps no cows.
INSERT INTO street_business(list_order,kind,place,job,name,job_name,opens,closes) VALUES
 (77,'ice-cream-parlour','milk_bar','confectioner','ice-cream parlour','ice-cream maker',11,20);
INSERT INTO place_in_setting VALUES
 ('present-day','ice-cream-parlour',NULL,NULL),('twenties','ice-cream-parlour','ices shop',NULL),('fifties','ice-cream-parlour','milk bar',NULL),
 ('colony','ice-cream-parlour','cold bar',NULL),('after-the-floods','ice-cream-parlour','ice hut',NULL),('garden-town','ice-cream-parlour','ice garden',NULL);
INSERT INTO place_in_region VALUES ('midwest','ice-cream-parlour','ice cream parlor',NULL);
INSERT INTO place_role VALUES ('ice-cream-parlour',1,'shop assistant',1,2);
INSERT INTO street_station VALUES ('ice-cream-parlour','bench');
INSERT INTO choice VALUES
 ('station-ice-cream-parlour','noun','table'),('station-ice-cream-parlour','noun','slab'),
 ('tool-ice-cream-parlour','noun','scoop'),('tool-ice-cream-parlour','noun','ladle');
INSERT INTO room_fixture(location,fixture_order,fixture_id,entity_kind,noun_role,detail_pattern,name_pattern,placement) VALUES
 ('*shop/ice-cream-parlour',1,'station','bench','station-ice-cream-parlour','station-detail','fixture-name','station'),
 ('*shop/ice-cream-parlour',2,'supplies','container','supply-container','container-detail','fixture-name','shop-supplies'),
 ('*shop/ice-cream-parlour',3,'tool','item','tool-ice-cream-parlour','utensil-detail','fixture-name','shop-tool');
INSERT INTO workplace_stock VALUES ('ice-cream-parlour','bag of sugar',2,4,3,6);
INSERT INTO shop_ware(kind,list_order,name,least,most,food) VALUES
 ('ice-cream-parlour',1,'vanilla ice',1,3,1),('ice-cream-parlour',2,'strawberry ice',1,3,1),('ice-cream-parlour',3,'chocolate ice',1,3,1),
 ('ice-cream-parlour',4,'lemon ice',1,3,1),('ice-cream-parlour',5,'mint ice',1,3,1);
INSERT INTO task_words VALUES
 ('ice-cream-parlour','make','churn','churning','churned','the next tub','You churn the next tub, but stop too soon, and it sets full of splinters.','You churn the next tub until it''s as smooth as a pebble.',5,8,40,60),
 ('ice-cream-parlour','serve','serve','serving','served','the queue','You serve the queue, and drop one down your own front.','You serve the queue, and nobody''s drips before they''ve paid.',4,7,40,60);
INSERT INTO role_work(kind,role,action) VALUES ('ice-cream-parlour','','make'),('ice-cream-parlour','shop assistant','serve');
INSERT INTO task_moment VALUES
 ('ice-cream-parlour','make',1,'The salt''s nearly gone from round the tub.','pack in more before you go on','turn it faster','It stiffens as you watch.','You turn it faster, and it stays soup.'),
 ('ice-cream-parlour','make',2,'It tastes of nearly nothing.','add a little more fruit','add a lot more sugar','Now it tastes of July.','Now it tastes of sugar.'),
 ('ice-cream-parlour','make',3,'Somebody''s asked for a flavour you''ve never made.','try a small one first','make a whole tub','It''s awful, and there''s only a spoonful of it.','It''s awful, and there''s a whole tub.');
INSERT INTO slot_word VALUES
 ('phrase','motto','Eat it before it eats you.','{"place":"ice-cream-parlour"}'),
 ('phrase','motto','One more won''t hurt.','{"place":"ice-cream-parlour"}'),
 ('phrase','keepsake','a tin sign of a very large cone','{"place":"ice-cream-parlour"}'),
 ('phrase','keepsake','a jar of small wooden spoons','{"place":"ice-cream-parlour"}');
INSERT INTO pattern VALUES
 ('words-ice_best','It''s the one you''d always pick.|That''s your favourite, and it''s gone too soon.|You make it last as long as it''ll let you.'),
 ('words-ice_given_best','“My favourite,” says {name}. “How did you know?”|{Name} lights up. It''s the very one they''d have picked.|{Name} looks at it, and then at you, and grins.'),
 ('ice-shut','The chairs are up on the tables, and a card by the till says: back in the spring.'),
 ('ice-summer','There''s a queue, and everyone in it is reading the flavours aloud.'),
 ('ice-open','The flavours are chalked up behind the counter, and there''s no queue to speak of.');
