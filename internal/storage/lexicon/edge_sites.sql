-- SPDX-License-Identifier: CC0-1.0
-- The sites at the edge of town (owner, 25 December 2026, by the question
-- tool: "workers now, gathering later"; travel.md, gathering.md). The wood,
-- the quarry, the mine and the clay pit stand along the trail out of town
-- (trail.go), each with its keeper and hands, shifts and everyday work. The
-- gathering itself and what it gives wait for step 13's shared systems.
-- Which a town has comes from why nobody leaves it (closed_in_site).
INSERT INTO street_business(list_order,kind,place,job,name,job_name,opens,closes) VALUES
 (50,'wood','wood','forester','wood','forester',7,16),
 (51,'quarry','quarry','quarryman','quarry','quarry master',7,16),
 (52,'mine','mine','miner','mine','mine captain',6,15),
 (53,'clay-pit','pit','digger','clay pit','clay master',7,16);
INSERT INTO place_in_setting VALUES
 ('present-day','wood',NULL,NULL),('twenties','wood',NULL,NULL),('fifties','wood',NULL,NULL),
 ('colony','wood','tree belt','tree keeper'),('after-the-floods','wood','salvage wood','wood warden'),('garden-town','wood','woodland','woodland keeper'),
 ('present-day','quarry',NULL,NULL),('twenties','quarry',NULL,NULL),('fifties','quarry',NULL,NULL),
 ('colony','quarry','rock cut','cut boss'),('after-the-floods','quarry','stone pit','stone boss'),('garden-town','quarry','stone yard','stone keeper'),
 ('present-day','mine',NULL,NULL),('twenties','mine','pit','pit captain'),('fifties','mine','colliery','colliery manager'),
 ('colony','mine','ore dig','dig boss'),('after-the-floods','mine','old workings','workings boss'),
 ('present-day','clay-pit',NULL,NULL),('twenties','clay-pit',NULL,NULL),('fifties','clay-pit',NULL,NULL),
 ('colony','clay-pit','clay cut','clay boss'),('after-the-floods','clay-pit','clay bank','clay boss'),('garden-town','clay-pit','clay bed','clay keeper');
INSERT INTO place_role VALUES
 ('wood',1,'woodcutter',1,3),
 ('quarry',1,'quarryman',1,3),
 ('mine',1,'miner',1,4),
 ('clay-pit',1,'clay digger',1,2);
INSERT INTO role_in_setting(setting, kind, role, name) VALUES
 ('colony','quarry','quarryman','rock cutter'),('colony','mine','miner','ore digger'),
 ('garden-town','wood','woodcutter','coppicer'),('after-the-floods','mine','miner','tunneller');
INSERT INTO street_station VALUES ('wood','bench'),('quarry','bench'),('mine','bench'),('clay-pit','bench');
INSERT INTO choice VALUES
 ('station-wood','noun','chopping_block'),('station-wood','noun','sawhorse'),
 ('tool-wood','noun','axe'),('tool-wood','noun','saw'),('tool-wood','noun','wedge'),
 ('station-quarry','noun','bench'),('station-quarry','noun','block'),
 ('tool-quarry','noun','chisel'),('tool-quarry','noun','sledgehammer'),('tool-quarry','noun','pick'),
 ('station-mine','noun','bench'),('station-mine','noun','table'),
 ('tool-mine','noun','pickaxe'),('tool-mine','noun','lamp'),('tool-mine','noun','shovel'),
 ('station-clay-pit','noun','bench'),('station-clay-pit','noun','table'),
 ('tool-clay-pit','noun','spade'),('tool-clay-pit','noun','sieve'),('tool-clay-pit','noun','bucket');
INSERT INTO room_fixture(location,fixture_order,fixture_id,entity_kind,noun_role,detail_pattern,name_pattern,placement) VALUES
 ('*shop/wood',1,'station','bench','station-wood','station-detail','fixture-name','station'),
 ('*shop/wood',2,'supplies','container','supply-container','container-detail','fixture-name','shop-supplies'),
 ('*shop/wood',3,'tool','item','tool-wood','utensil-detail','fixture-name','shop-tool'),
 ('*shop/quarry',1,'station','bench','station-quarry','station-detail','fixture-name','station'),
 ('*shop/quarry',2,'supplies','container','supply-container','container-detail','fixture-name','shop-supplies'),
 ('*shop/quarry',3,'tool','item','tool-quarry','utensil-detail','fixture-name','shop-tool'),
 ('*shop/mine',1,'station','bench','station-mine','station-detail','fixture-name','station'),
 ('*shop/mine',2,'supplies','container','supply-container','container-detail','fixture-name','shop-supplies'),
 ('*shop/mine',3,'tool','item','tool-mine','utensil-detail','fixture-name','shop-tool'),
 ('*shop/clay-pit',1,'station','bench','station-clay-pit','station-detail','fixture-name','station'),
 ('*shop/clay-pit',2,'supplies','container','supply-container','container-detail','fixture-name','shop-supplies'),
 ('*shop/clay-pit',3,'tool','item','tool-clay-pit','utensil-detail','fixture-name','shop-tool');
INSERT INTO workplace_stock VALUES
 ('wood','bundle of firewood',4,8,3,6),('quarry','block of stone',6,10,3,6),
 ('mine','sack of ore',5,9,3,6),('clay-pit','bucket of clay',4,8,3,6);
INSERT INTO work_task VALUES ('split-logs','bench','making'),('dress-stone','bench','making'),('sort-ore','bench','making'),('wedge-clay','bench','making');
INSERT INTO task_practice VALUES
 ('split-logs','strength'),('split-logs','coordination'),
 ('dress-stone','strength'),('dress-stone','perception'),
 ('sort-ore','perception'),('sort-ore','intellect'),
 ('wedge-clay','strength'),('wedge-clay','coordination');
INSERT INTO task_words VALUES
 ('wood','split-logs','split','splitting','split','the logs','You split the logs, but half of them come apart in splinters.','You split the logs clean down the grain, each one in two.',5,9,40,60),
 ('wood','carry','carry','carrying','carried','the cordwood','You carry the cordwood, but the stack leans and comes down.','You carry the cordwood and stack it square, bark side up.',4,7,40,60),
 ('quarry','dress-stone','dress','dressing','dressed','the stone','You dress the stone, but a corner flakes away.','You dress the stone until its faces sit true.',5,9,40,60),
 ('quarry','carry','carry','carrying','carried','the blocks','You carry the blocks, but one slips and chips on the ground.','You carry the blocks on the barrow, not one of them marked.',4,7,40,60),
 ('mine','sort-ore','sort','sorting','sorted','the ore','You sort the ore, but plenty of waste rock goes in with it.','You sort the ore, the good pieces in one heap and the waste in the other.',5,9,40,60),
 ('mine','watch','check','checking','checked','the props','You check the props, but walk past one that''s cracked.','You check the props one by one and mark the one that needs changing.',5,12,40,70),
 ('clay-pit','wedge-clay','wedge','wedging','wedged','the clay','You wedge the clay, but leave air in it.','You wedge the clay until it''s smooth all through.',5,9,40,60),
 ('clay-pit','carry','carry','carrying','carried','the clay','You carry the clay, but a bucket tips over in the mud.','You carry the clay up from the pit, every bucket full.',4,7,40,60);
INSERT INTO role_work(kind,role,action) VALUES
 ('wood','','split-logs'),('wood','woodcutter','carry'),
 ('quarry','','dress-stone'),('quarry','quarryman','carry'),
 ('mine','','watch'),('mine','miner','sort-ore'),
 ('clay-pit','','wedge-clay'),('clay-pit','clay digger','carry');
INSERT INTO task_moment VALUES
 ('wood','split-logs',1,'The axe sticks fast in a knot.','work it free and try from the other end','heave on the handle','It splits from the end, sweetly.','The handle cracks.'),
 ('wood','split-logs',2,'This log is green and wet.','set it aside to season','split it anyway','It''ll burn well next winter.','It splits ragged, and won''t burn for months.'),
 ('wood','split-logs',3,'A robin lands on the block to watch.','wait for it to hop off','swing anyway','It flits off with a worm, and you swing.','It flies off in a flurry, and so does your aim.'),
 ('wood','carry',1,'The path is slick with leaves.','go slowly and carry less','keep the load as it is','Every log arrives.','You slip, and the logs go everywhere.'),
 ('wood','carry',2,'A branch hangs low over the way.','duck and go round','push through it','You come out with the load and no scratches.','The branch knocks half the load off.'),
 ('wood','carry',3,'The stack is getting tall.','start a new stack beside it','pile it higher','Two tidy stacks.','The top of the pile slides off.'),
 ('quarry','dress-stone',1,'A thin seam runs through the block.','turn it so the seam''s at the back','dress it as it lies','The seam hides at the back, out of sight.','The block splits along the seam.'),
 ('quarry','dress-stone',2,'Grit gets in your eye.','stop and rinse it out','blink and carry on','You see clearly again.','Your next blow goes wide.'),
 ('quarry','dress-stone',3,'The chisel''s edge has gone dull.','sharpen it on the stone','keep at it','The edge bites cleanly again.','It skids and scars the face.'),
 ('quarry','carry',1,'The barrow''s wheel squeals.','grease it before the next load','push on','It runs quiet and easy.','The wheel jams halfway up the slope.'),
 ('quarry','carry',2,'The block''s heavier than it looks.','fetch someone to help','lift it alone','Two of you set it down gently.','Your back twinges for the rest of the day.'),
 ('quarry','carry',3,'Loose stones roll under your feet.','kick a path clear first','pick your way across','The way is clear for the next load.','You turn an ankle on the scree.'),
 ('mine','sort-ore',1,'A piece glitters more than ore should.','look at it more closely','toss it in with the rest','It''s fool''s gold, and you laugh.','Someone else finds it later and makes a fuss.'),
 ('mine','sort-ore',2,'The lamp is getting dim.','trim the wick','sort by feel','The light comes back.','Waste goes in with the ore.'),
 ('mine','sort-ore',3,'The heaps are starting to run together.','rake a line between them','carry on sorting','Two clean heaps.','The waste and the ore mix again.'),
 ('mine','watch',1,'A prop creaks louder than the rest.','wedge it and mark it for changing','listen a while longer','It''s changed before the next shift.','It''s still creaking tomorrow.'),
 ('mine','watch',2,'Water is dripping where it didn''t before.','follow it back to where it comes from','note it for later','A small leak, caught early.','The puddle''s twice the size by evening.'),
 ('mine','watch',3,'A miner is working without a lamp.','hand them a spare','tell them to fetch one','They work in the light.','They grumble off and don''t come back for an hour.'),
 ('clay-pit','wedge-clay',1,'A stone turns up in the clay.','pick it out','work round it','The clay''s clean.','It''ll crack in the kiln.'),
 ('clay-pit','wedge-clay',2,'The clay''s too wet to hold its shape.','leave it to stiffen on a board','wedge it as it is','It''s firm by the afternoon.','It slumps as soon as you let go.'),
 ('clay-pit','wedge-clay',3,'Your hands are getting cold.','warm them before you go on','keep working','Your hands are steady again.','The clay comes out lumpy.'),
 ('clay-pit','carry',1,'The pit''s side is slippery after the rain.','cut steps in the bank','scramble up','You go up and down steadily.','You slide back down, bucket and all.'),
 ('clay-pit','carry',2,'A bucket handle is coming loose.','bind it with twine','carry it carefully','It holds all day.','It gives way halfway up.'),
 ('clay-pit','carry',3,'The pile at the top is spreading.','shovel it back into a heap','tip the next one beside it','A neat heap for the potters.','It spreads into the path.');
INSERT INTO slot_word VALUES
 ('phrase','motto','Fell one, plant two.','{"place":"wood"}'),
 ('phrase','motto','Split with the grain.','{"place":"wood"}'),
 ('phrase','keepsake','a whetstone worn to a curve','{"place":"wood"}'),
 ('phrase','keepsake','a slice of oak with the rings counted on it','{"place":"wood"}'),
 ('phrase','motto','Read the stone first.','{"place":"quarry"}'),
 ('phrase','motto','Every block has a face.','{"place":"quarry"}'),
 ('phrase','keepsake','a fossil shell found in the face','{"place":"quarry"}'),
 ('phrase','keepsake','a mason''s mark cut in a pebble','{"place":"quarry"}'),
 ('phrase','motto','Mind the props.','{"place":"mine"}'),
 ('phrase','motto','Everyone up by the end of the shift.','{"place":"mine"}'),
 ('phrase','keepsake','a brass tally token','{"place":"mine"}'),
 ('phrase','keepsake','a lamp with a dented hood','{"place":"mine"}'),
 ('phrase','motto','Good clay, good pots.','{"place":"clay-pit"}'),
 ('phrase','motto','Take out the stones.','{"place":"clay-pit"}'),
 ('phrase','keepsake','a thumb pot fired by accident','{"place":"clay-pit"}'),
 ('phrase','keepsake','a wooden paddle smoothed by years of clay','{"place":"clay-pit"}');

-- Which sites a town has, by why nobody leaves it (closed_in.go): an island
-- has a wood and a clay pit and no mine; a crater a quarry and a mine.
CREATE TABLE closed_in_site (
    closed_in TEXT NOT NULL REFERENCES closed_in(id),
    kind TEXT NOT NULL REFERENCES street_business(kind),
    PRIMARY KEY (closed_in, kind)
) WITHOUT ROWID;
INSERT INTO closed_in_site(closed_in, kind) VALUES
 ('island','wood'),('island','clay-pit'),
 ('walled-city','quarry'),('walled-city','clay-pit'),
 ('valley','wood'),('valley','quarry'),('valley','mine'),
 ('oasis','quarry'),('oasis','clay-pit'),
 ('forest','wood'),('forest','clay-pit'),
 ('lake','wood'),('lake','clay-pit'),
 ('crater','quarry'),('crater','mine'),
 ('end-of-the-line','wood'),('end-of-the-line','quarry'),('end-of-the-line','mine'),('end-of-the-line','clay-pit');
