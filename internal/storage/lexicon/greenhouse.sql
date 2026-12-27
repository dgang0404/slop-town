-- SPDX-License-Identifier: CC0-1.0
-- The greenhouse (owner, 15 December 2026: "glasshouses that grow out of
-- season", hydroponics bays in future towns; 25 December: on the street, so
-- townsfolk drop in; growing.md). Benches under glass where anyone can grow
-- the town's own crops at any time of year (plots.go).
INSERT INTO street_business(list_order,kind,place,job,name,job_name,opens,closes) VALUES
 (59,'greenhouse','greenhouse','gardener','greenhouse','glasshouse keeper',7,19);
INSERT INTO place_in_setting VALUES
 ('present-day','greenhouse',NULL,NULL),('twenties','greenhouse','glasshouse',NULL),('fifties','greenhouse',NULL,NULL),
 ('colony','greenhouse','hydroponics bay','bay keeper'),('after-the-floods','greenhouse','salvaged glasshouse',NULL),('garden-town','greenhouse','winter garden','winter gardener');
INSERT INTO place_role VALUES ('greenhouse',1,'potting hand',1,2);
INSERT INTO street_station VALUES ('greenhouse','bench');
INSERT INTO choice VALUES
 ('station-greenhouse','noun','bench'),('station-greenhouse','noun','trestle'),
 ('tool-greenhouse','noun','trowel'),('tool-greenhouse','noun','watering_can'),('tool-greenhouse','noun','brush');
INSERT INTO room_fixture(location,fixture_order,fixture_id,entity_kind,noun_role,detail_pattern,name_pattern,placement) VALUES
 ('*shop/greenhouse',1,'station','bench','station-greenhouse','station-detail','fixture-name','station'),
 ('*shop/greenhouse',2,'supplies','container','supply-container','container-detail','fixture-name','shop-supplies'),
 ('*shop/greenhouse',3,'tool','item','tool-greenhouse','utensil-detail','fixture-name','shop-tool');
INSERT INTO workplace_stock VALUES ('greenhouse','sack of potting compost',3,6,5,10);
INSERT INTO work_task VALUES ('pot-seedlings','bench','making');
INSERT INTO task_practice VALUES ('pot-seedlings','coordination'),('pot-seedlings','perception');
INSERT INTO task_words VALUES
 ('greenhouse','pot-seedlings','pot on','potting on','potted on','the seedlings','You pot on the seedlings, but bruise a few of the stems.','You pot on the seedlings, each one held by a leaf and firmed in.',6,10,40,60),
 ('greenhouse','carry','carry','carrying','carried','the trays','You carry the trays, but knock two of them together.','You carry the trays to the light side without spilling a crumb.',4,7,40,60);
INSERT INTO role_work(kind,role,action) VALUES ('greenhouse','','pot-seedlings'),('greenhouse','potting hand','carry');
INSERT INTO task_moment VALUES
 ('greenhouse','pot-seedlings',1,'The air under the glass is stifling.','open the vents first','finish the tray first','The seedlings perk up in the draught.','Half the tray wilts while you work.'),
 ('greenhouse','pot-seedlings',2,'A label has fallen off a tray.','compare the leaves with the next one','guess, and write a new one','The leaves match, and the name goes back.','Somebody''s peas are down as beans for a week.'),
 ('greenhouse','pot-seedlings',3,'There are small green flies under a leaf.','wipe every leaf in the tray','flick them off that one','You catch them before they spread.','They''re on the next tray by the evening.'),
 ('greenhouse','carry',1,'The path between the benches is wet.','take it slowly','keep your pace','Every tray gets there level.','You skid, and compost goes everywhere.'),
 ('greenhouse','carry',2,'A pane is cracked just over the light side.','put the trays further along','put them down where they always go','The drip lands on bare bricks.','The drip lands in the seedlings.'),
 ('greenhouse','carry',3,'Someone''s bench is in the way of the trolley.','ask before you shift it','lift the trays over','They move it for you, and thank you for asking.','You nearly lose the top one.');
INSERT INTO slot_word VALUES
 ('phrase','motto','Mind the glass. Shut the door.','{"place":"greenhouse"}'),
 ('phrase','motto','Summer all year, by the bench.','{"place":"greenhouse"}'),
 ('phrase','keepsake','a brass thermometer green at the edges','{"place":"greenhouse"}'),
 ('phrase','keepsake','a row of painted flowerpots','{"place":"greenhouse"}');
-- A bench of your own (plots.go).
INSERT INTO pattern VALUES
 ('bench-take','The keeper chalks your name on bench {number}. It''s yours, and warm even now.'),
 ('bench-give-up','You wipe bench {number} down and hand it back for whoever has it next.'),
 ('bench-rest','Bench {number} is bare and swept, ready for the next sowing.'),
 ('bench-beds','Under the glass, people have {crops} growing.'),
 ('bench-pick-last','You pick a {bag}, the last of them, and clear the bench.'),
 ('bench-watch','Someone is busy at a bench of {crop}.'),
 ('hydro-sow','You set {crop} into the tray, one to each cup, and open the feed.'),
 ('hydro-water','You top up the tank under the {crop} until the pipes run quiet.'),
 ('hydro-dry','The tank under your {crop} is nearly empty.'),
 ('hydro-seeds','A row of cups with your name on. No sign of the {crop} yet.');
