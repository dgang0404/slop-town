-- SPDX-License-Identifier: CC0-1.0
-- Farms and the mill (owner, 25 December 2026, by the question tool: farms,
-- orchards and the mill on the trail; the mill and a press; growing.md).
-- The farm, the orchard, the mill and the press stand along the trail out of
-- town like the wood and the quarry (trail_sites.go), each with its keeper
-- and hands, shifts and everyday work. Which a town has comes from its crops
-- (crops.go): fields for its grain, roots and vegetables, an orchard for its
-- fruit trees, vines, soft fruit and nuts, a mill for its grain and a press
-- for its apples, pears or grapes.
INSERT INTO street_business(list_order,kind,place,job,name,job_name,opens,closes) VALUES
 (54,'farm','farm','farmer','farm','farmer',6,15),
 (55,'orchard','orchard','fruit_grower','orchard','orchard keeper',7,16),
 (56,'mill','mill','miller','mill','miller',7,16),
 (57,'press','press','vintner','press house','press master',8,16);
INSERT INTO place_in_setting VALUES
 ('present-day','farm',NULL,NULL),('twenties','farm',NULL,NULL),('fifties','farm',NULL,NULL),
 ('colony','farm','growing dome','dome keeper'),('after-the-floods','farm','high fields','field boss'),('garden-town','farm','market garden','head grower'),
 ('present-day','orchard',NULL,NULL),('twenties','orchard',NULL,NULL),('fifties','orchard',NULL,NULL),
 ('colony','orchard','fruit dome','fruit keeper'),('after-the-floods','orchard','hill orchard',NULL),('garden-town','orchard','food forest','forest gardener'),
 ('present-day','mill','flour mill',NULL),('twenties','mill',NULL,NULL),('fifties','mill',NULL,NULL),
 ('colony','mill','grain works','grain tech'),('after-the-floods','mill','water mill',NULL),('garden-town','mill','windmill',NULL),
 ('present-day','press',NULL,NULL),('twenties','press','cider house','cider maker'),('fifties','press',NULL,NULL),
 ('colony','press','juice works','press tech'),('after-the-floods','press',NULL,NULL),('garden-town','press','fruit press',NULL);
INSERT INTO place_role VALUES
 ('farm',1,'farmhand',1,4),
 ('orchard',1,'picker',1,3),
 ('mill',1,'mill hand',1,2),
 ('press',1,'press hand',1,2);
INSERT INTO role_in_setting(setting, kind, role, name) VALUES
 ('colony','farm','farmhand','grow tech'),('colony','orchard','picker','fruit tech'),
 ('garden-town','farm','farmhand','grower'),('after-the-floods','farm','farmhand','field hand');
INSERT INTO street_station VALUES ('farm','bench'),('orchard','bench'),('mill','bench'),('press','bench');
INSERT INTO choice VALUES
 ('station-farm','noun','bench'),('station-farm','noun','trestle'),
 ('tool-farm','noun','hoe'),('tool-farm','noun','rake'),('tool-farm','noun','spade'),
 ('station-orchard','noun','bench'),('station-orchard','noun','ladder'),
 ('tool-orchard','noun','pruning_shears'),('tool-orchard','noun','basket'),('tool-orchard','noun','ladder'),
 ('station-mill','noun','millstone'),('station-mill','noun','hopper'),
 ('tool-mill','noun','scoop'),('tool-mill','noun','sieve'),('tool-mill','noun','brush'),
 ('station-press','noun','vat'),('station-press','noun','bench'),
 ('tool-press','noun','funnel'),('tool-press','noun','bucket'),('tool-press','noun','scoop');
INSERT INTO room_fixture(location,fixture_order,fixture_id,entity_kind,noun_role,detail_pattern,name_pattern,placement) VALUES
 ('*shop/farm',1,'station','bench','station-farm','station-detail','fixture-name','station'),
 ('*shop/farm',2,'supplies','container','supply-container','container-detail','fixture-name','shop-supplies'),
 ('*shop/farm',3,'tool','item','tool-farm','utensil-detail','fixture-name','shop-tool'),
 ('*shop/orchard',1,'station','bench','station-orchard','station-detail','fixture-name','station'),
 ('*shop/orchard',2,'supplies','container','supply-container','container-detail','fixture-name','shop-supplies'),
 ('*shop/orchard',3,'tool','item','tool-orchard','utensil-detail','fixture-name','shop-tool'),
 ('*shop/mill',1,'station','bench','station-mill','station-detail','fixture-name','station'),
 ('*shop/mill',2,'supplies','container','supply-container','container-detail','fixture-name','shop-supplies'),
 ('*shop/mill',3,'tool','item','tool-mill','utensil-detail','fixture-name','shop-tool'),
 ('*shop/press',1,'station','bench','station-press','station-detail','fixture-name','station'),
 ('*shop/press',2,'supplies','container','supply-container','container-detail','fixture-name','shop-supplies'),
 ('*shop/press',3,'tool','item','tool-press','utensil-detail','fixture-name','shop-tool');
INSERT INTO workplace_stock VALUES
 ('farm','crate of vegetables',4,8,3,6),('orchard','basket of fruit',3,6,3,6),
 ('mill','sack of flour',5,8,3,6),('press','jug of juice',3,6,3,6);
INSERT INTO work_task VALUES ('hoe-rows','bench','making'),('prune-trees','bench','making'),('pick-fruit','supplies','carrying'),('grind-grain','bench','making'),('press-fruit','bench','making');
INSERT INTO task_practice VALUES
 ('hoe-rows','strength'),('hoe-rows','coordination'),
 ('prune-trees','perception'),('prune-trees','coordination'),
 ('pick-fruit','coordination'),('pick-fruit','perception'),
 ('grind-grain','strength'),('grind-grain','perception'),
 ('press-fruit','strength'),('press-fruit','coordination');
INSERT INTO task_words VALUES
 ('farm','hoe-rows','hoe','hoeing','hoed','the rows','You hoe the rows, but take out a few seedlings with the weeds.','You hoe the rows clean, every weed out and every seedling standing.',6,10,40,60),
 ('farm','carry','carry','carrying','carried','the crates','You carry the crates, but one splits and spills across the yard.','You carry the crates to the cart and stack them so nothing bruises.',4,7,40,60),
 ('orchard','prune-trees','prune','pruning','pruned','the trees','You prune the trees, but cut off a branch that would have fruited.','You prune the trees open to the light, each cut just above a bud.',6,10,40,60),
 ('orchard','pick-fruit','gather','gathering','gathered','the fruit','You gather the fruit, but bruise half of it dropping it in the basket.','You gather the fruit with a twist, never a pull, and lay it in the basket.',5,9,40,60),
 ('mill','grind-grain','grind','grinding','ground','the grain','You grind the grain, but the flour comes out gritty.','You grind the grain fine and even, soft as dust between your fingers.',5,9,40,60),
 ('mill','carry','carry','carrying','carried','the sacks','You carry the sacks, but one catches on a nail and leaks a white trail.','You carry the sacks up to the loft and stack them dry.',4,7,40,60),
 ('press','press-fruit','press','pressing','pressed','the fruit','You press the fruit, but the cloth slips and pulp gets in the juice.','You press the fruit slowly, and the juice runs clear.',5,9,40,60),
 ('press','watch','watch','watching','watched','the vats','You watch the vats, but miss one frothing over.','You watch the vats and skim each one in turn.',5,12,40,70);
INSERT INTO role_work(kind,role,action) VALUES
 ('farm','','hoe-rows'),('farm','farmhand','carry'),
 ('orchard','','prune-trees'),('orchard','picker','pick-fruit'),
 ('mill','','grind-grain'),('mill','mill hand','carry'),
 ('press','','press-fruit'),('press','press hand','watch');
INSERT INTO task_moment VALUES
 ('farm','hoe-rows',1,'A row of seedlings looks thin and yellow.','pull a few to give the rest room','leave them all to fight it out','The ones left perk up within days.','They all stay thin.'),
 ('farm','hoe-rows',2,'Your blisters are starting to sting.','wrap your hands before you go on','grip harder and carry on','You finish the row without a wince.','You drop the hoe halfway down the row.'),
 ('farm','hoe-rows',3,'A crow is following you down the row.','shoo it off the seed bed','let it have the worms','It flaps off, and the seed stays put.','It takes the seed with the worms.'),
 ('farm','carry',1,'The cart is parked on a slope.','chock the wheels first','load it as it stands','It stays where it is, full.','It rolls a yard, and a crate tips off.'),
 ('farm','carry',2,'The bottom crate is softer than the rest.','move it to the top','stack on it anyway','Nothing gets crushed.','It gives way under the others.'),
 ('farm','carry',3,'The farm dog wants to help.','give it a stick to carry','step round it','It trots ahead, proud of its stick.','You trip over it with a crate in your arms.'),
 ('orchard','prune-trees',1,'Two branches are rubbing together.','cut the weaker one out','leave them both','The tree breathes easier.','The bark wears through by summer.'),
 ('orchard','prune-trees',2,'The ladder stands on soft ground.','set it on a board','climb anyway','It stays steady all the way up.','It sinks and leans, and you come down fast.'),
 ('orchard','prune-trees',3,'There''s a nest in the branch you meant to cut.','leave that branch till the autumn','cut it and move the nest','The birds stay, and so does the branch.','The birds never come back to it.'),
 ('orchard','pick-fruit',1,'The best fruit is right at the top.','fetch the long ladder','reach for it from where you are','You pick it without a mark on it.','You knock it down, and it splits on the grass.'),
 ('orchard','pick-fruit',2,'Wasps are at the windfalls.','pick on the far side of the tree','work round them quickly','Not a sting all morning.','A wasp gets you on the wrist.'),
 ('orchard','pick-fruit',3,'The basket is nearly full.','take it to the store before you fill it','squeeze in a few more','Nothing bruised.','The bottom layer is crushed.'),
 ('mill','grind-grain',1,'The stones are running too close.','lift the top stone a hair','keep grinding','The flour runs soft and cool.','The flour comes out hot and burnt-smelling.'),
 ('mill','grind-grain',2,'A sack of grain smells damp.','set it aside to dry','grind it with the rest','The flour keeps sweet.','The whole batch goes musty.'),
 ('mill','grind-grain',3,'The hopper is nearly empty.','fill it before it runs dry','let it run down','The stones never run empty.','The stones grind on nothing and score each other.'),
 ('mill','carry',1,'The loft stairs are dusty with flour.','sweep them first','carry on up','Your feet never slip.','You skid on the third stair.'),
 ('mill','carry',2,'A mouse runs out of a sack.','check the others for holes','carry on stacking','You find and mend two more.','A week later there are more mice.'),
 ('mill','carry',3,'The stack is leaning a little.','restack the top row','lean the next sack against it','A square stack.','The top row slides off.'),
 ('press','press-fruit',1,'The fruit is too firm to press well.','crush it first in the trough','press it as it is','The juice runs freely.','You get half what you should.'),
 ('press','press-fruit',2,'The press cloth has a tear in it.','change it for a whole one','fold it over the tear','Clear juice.','Pulp everywhere.'),
 ('press','press-fruit',3,'Your arms are aching on the screw.','take turns with someone','push through it','The press comes down steady.','You let go and it springs back.'),
 ('press','watch',1,'A vat is starting to froth.','skim it off','leave it be','It settles down.','It froths over the side.'),
 ('press','watch',2,'The air smells of vinegar.','find the vat that''s turned','open the windows','You find it and empty it before it spreads.','By tomorrow, two more have turned.'),
 ('press','watch',3,'A wasp is in the juice.','fish it out','cover the vat','The juice is clean.','You find it later, drowned.');
INSERT INTO slot_word VALUES
 ('phrase','motto','Make hay while the sun shines.','{"place":"farm"}'),
 ('phrase','motto','Feed the soil, not the plant.','{"place":"farm"}'),
 ('phrase','keepsake','a horseshoe nailed over the door','{"place":"farm"}'),
 ('phrase','keepsake','a prize rosette from a long-ago show','{"place":"farm"}'),
 ('phrase','motto','Plant a tree for your grandchildren.','{"place":"orchard"}'),
 ('phrase','motto','Twist, don''t pull.','{"place":"orchard"}'),
 ('phrase','keepsake','a grafting knife with a horn handle','{"place":"orchard"}'),
 ('phrase','keepsake','a label from the first tree planted here','{"place":"orchard"}'),
 ('phrase','motto','Keep the stones apart.','{"place":"mill"}'),
 ('phrase','motto','No grain, no bread.','{"place":"mill"}'),
 ('phrase','keepsake','a mill bill for dressing the stones','{"place":"mill"}'),
 ('phrase','keepsake','a flour sack from a year long gone','{"place":"mill"}'),
 ('phrase','motto','Good fruit, good juice.','{"place":"press"}'),
 ('phrase','motto','Slow down the screw.','{"place":"press"}'),
 ('phrase','keepsake','a wooden tap worn smooth','{"place":"press"}'),
 ('phrase','keepsake','a stone jar with a cork stopper','{"place":"press"}');

-- Through the year (farms.go): what the fields, the orchard, the mill and
-- the press look like, by the season and the town's own crops.
INSERT INTO pattern VALUES
 ('field-sown','The rows of {crop} have just gone in, and the soil is raked fine.'),
 ('field-growing','The rows of {crop} are coming on well.'),
 ('field-ripe','The rows of {crop} are ripe and ready to bring in.'),
 ('field-bare','The field for the {crop} lies resting until sowing time.'),
 ('orchard-blossom','Blossom is out on the {crop}.'),
 ('orchard-growing','The {crop} are swelling on the branches.'),
 ('orchard-ripe','The {crop} are ripe for picking.'),
 ('orchard-bare','The {crop} stand bare, waiting for their season.'),
 ('mill-store','Sacks of {crop} stand waiting by the hopper.'),
 ('press-store','The air smells sweetly of {crop}.'),
 ('press-idle','The press stands idle until the fruit comes in.');
