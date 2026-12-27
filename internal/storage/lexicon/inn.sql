-- SPDX-License-Identifier: CC0-1.0
-- The inn (docs/plans/workplaces-and-economy.md, "Places a town is still
-- missing"; internal/simulation/inn.go), in our own words. The clubs pack's
-- own inn is another place, of kind "inn".
INSERT INTO street_business(list_order,kind,place,job,name,job_name,opens,closes) VALUES
 (78,'town-inn','inn','innkeeper','inn','innkeeper',7,22);
INSERT INTO place_in_setting VALUES
 ('present-day','town-inn',NULL,NULL),('twenties','town-inn','coaching inn',NULL),('fifties','town-inn','inn','landlady'),
 ('colony','town-inn','bunkhouse','steward'),('after-the-floods','town-inn','stilt inn',NULL),('garden-town','town-inn','guest house','host');
INSERT INTO place_role VALUES ('town-inn',1,'chambermaid',1,2),('town-inn',2,'porter',0,1),('town-inn',3,'cook',0,1);
INSERT INTO street_station VALUES ('town-inn','bench');
INSERT INTO choice VALUES
 ('station-town-inn','noun','settle'),('station-town-inn','noun','sideboard'),
 ('tool-town-inn','noun','tray'),('tool-town-inn','noun','key_ring');
INSERT INTO room_fixture(location,fixture_order,fixture_id,entity_kind,noun_role,detail_pattern,name_pattern,placement) VALUES
 ('*shop/town-inn',1,'station','bench','station-town-inn','station-detail','fixture-name','station'),
 ('*shop/town-inn',2,'supplies','container','supply-container','container-detail','fixture-name','shop-supplies'),
 ('*shop/town-inn',3,'tool','item','tool-town-inn','utensil-detail','fixture-name','shop-tool');
INSERT INTO workplace_stock VALUES ('town-inn','bundle of clean sheets',2,4,3,6);
INSERT INTO shop_ware(kind,list_order,name,least,most,food,drink) VALUES
 ('town-inn',1,'pint of ale',3,5,1,1),('town-inn',2,'bowl of bean stew',4,7,1,0),('town-inn',3,'bread and pickles',2,4,1,0),('town-inn',4,'pot of tea',2,4,1,1);
INSERT INTO task_words VALUES
 ('town-inn','serve','serve','serving','served','the supper tables','You serve the supper tables, and two of them get each other''s.','You serve the supper tables, and nobody waits long enough to notice.',4,7,40,60),
 ('town-inn','make','make up','making up','made up','the rooms','You make up the rooms, but one bed has two pillows and one has none.','You make up the rooms, with the sheets turned down and a clean glass by each bed.',4,7,40,60),
 ('town-inn','carry','carry','carrying','carried','the coal up','You carry the coal up, and leave a trail of it on the stairs.','You carry the coal up to every room, and there isn''t a crumb on the stairs.',5,8,40,60),
 ('town-inn','cook','stir','stirring','stirred','the bean stew','You stir the bean stew, but it catches at the bottom.','You stir the bean stew until the whole house can smell it.',4,7,40,60);
INSERT INTO role_work(kind,role,action) VALUES ('town-inn','','serve'),('town-inn','chambermaid','make'),('town-inn','porter','carry'),('town-inn','cook','cook');
INSERT INTO task_moment VALUES
 ('town-inn','serve',1,'Two tables both say they were first.','send bread to both while they wait','serve whoever''s loudest','They''re friends by the time the stew comes.','The quiet table remembers.'),
 ('town-inn','serve',2,'The fire''s sulking.','give it a turn with the poker','leave it to sort itself out','It catches, and the whole room leans in.','It goes out, and everyone looks at you.'),
 ('town-inn','serve',3,'Somebody''s fallen asleep over their bowl.','move the bowl, and let them sleep','wake them up to pay','They wake up warm, and tip you.','They wake up with a shout, and a sleeve full of stew.'),
 ('town-inn','make',1,'Somebody''s left a watch under the pillow.','take it down to the desk','leave it where it is','They''re back for it within the hour.','Tonight''s guest finds it, at midnight, ticking.'),
 ('town-inn','make',2,'The window won''t shut.','wedge it with folded paper','pull the curtain over it','Not a draught all night.','The curtain waves at whoever''s in bed.'),
 ('town-inn','make',3,'There''s one clean sheet too few.','borrow one from the linen press','turn a used one over','It smells of lavender, and nobody''s the wiser.','Somebody is the wiser.'),
 ('town-inn','carry',1,'The bucket''s fuller than it looked.','make two trips','go up in one','Two easy trips, and clean stairs.','You find out which step''s the loose one.'),
 ('town-inn','carry',2,'A guest is coming down as you''re going up.','wait on the landing','squeeze past','“After you,” you both say.','They''ve got coal dust down one side now.'),
 ('town-inn','carry',3,'One of the grates is still warm.','use the metal pail for the ash','tip it in with the rest','It smokes a little, and goes out in the yard.','The rest starts smoking too.'),
 ('town-inn','cook',1,'It''s thin.','leave it on a while longer','stir in flour by the handful','It thickens on its own.','It thickens in lumps.'),
 ('town-inn','cook',2,'It wants something.','add a pinch of salt, and taste','add everything on the shelf','That was it.','Now it wants less of everything.'),
 ('town-inn','cook',3,'There''s one more for supper than there are bowls.','use the big mug','ask somebody to share','They like the mug better.','They share it in silence.');
INSERT INTO slot_word VALUES
 ('phrase','motto','Mind your head, and the step after it.','{"place":"town-inn"}'),
 ('phrase','motto','There''s always room by the fire.','{"place":"town-inn"}'),
 ('phrase','keepsake','a room key on a wooden pear','{"place":"town-inn"}'),
 ('phrase','keepsake','a visitors'' book with the same four names in it','{"place":"town-inn"}');
INSERT INTO pattern(id, body) VALUES
 ('inn-look','There''s a fire going, a pot on it, and a row of keys behind the bar. A room is {price} for the night, with breakfast.'),
 ('inn-look-summer','The windows are open, supper''s chalked on a board, and there''s a row of keys behind the bar. A room is {price} for the night, with breakfast.'),
 ('inn-full','Every hook behind the bar is empty. They''re full tonight.'),
 ('inn-lodger','{Name} lodges upstairs, and has a chair of their own by the fire.'),
 ('inn-taken','You take a room upstairs for {price}. It''s yours until the morning, and breakfast is part of it.'),
 ('inn-taken-with','You take a room upstairs for you and {name}, for {price}. The door shuts on the rest of the town, and the evening''s your own.'),
 ('inn-with-no','{Name} smiles, but it isn''t the night for it.'),
 ('inn-breakfast','Breakfast is waiting downstairs, and somebody else has cooked it.'),
 ('fail-inn-here','There are no rooms to take here.'),
 ('fail-inn-already','You''ve a room for tonight already.'),
 ('fail-inn-full','Every room is taken tonight.'),
 ('fail-inn-dear','A room is {price}, and you have only {money}.'),
 ('fail-inn-who','You can share a room with somebody you''re together with, if they''re here.'),
 ('fail-inn-args','Use take a room, or take a room with NAME.');
INSERT INTO command_hint(prefix,hint) VALUES
 ('take a room with','for a couple: a room at the inn for the two of you, if they''d like that'),
 ('take a room','a bed at the inn for tonight, with breakfast; then go up, and sleep');
