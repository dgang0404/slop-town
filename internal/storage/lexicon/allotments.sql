-- SPDX-License-Identifier: CC0-1.0
-- The allotments (owner, 25 December 2026, by the question tool: "farms on
-- the trail, plots in town"; growing.md). Shared plots on the street, kept
-- by the allotment secretary and the plot stewards, where anyone, player or
-- townsperson, can take a plot and grow the town's own crops (allotments.go).
INSERT INTO street_business(list_order,kind,place,job,name,job_name,opens,closes) VALUES
 (58,'allotments','allotment','gardener','allotments','allotment secretary',7,19);
INSERT INTO place_in_setting VALUES
 ('present-day','allotments',NULL,NULL),('twenties','allotments',NULL,NULL),('fifties','allotments',NULL,NULL),
 ('colony','allotments','grow plots','plot keeper'),('after-the-floods','allotments','raised beds','bed keeper'),('garden-town','allotments','community garden','garden keeper');
INSERT INTO place_role VALUES ('allotments',1,'plot steward',1,2);
INSERT INTO street_station VALUES ('allotments','bench');
INSERT INTO choice VALUES
 ('station-allotments','noun','bench'),('station-allotments','noun','shed'),
 ('tool-allotments','noun','spade'),('tool-allotments','noun','trowel'),('tool-allotments','noun','watering_can');
INSERT INTO room_fixture(location,fixture_order,fixture_id,entity_kind,noun_role,detail_pattern,name_pattern,placement) VALUES
 ('*shop/allotments',1,'station','bench','station-allotments','station-detail','fixture-name','station'),
 ('*shop/allotments',2,'supplies','container','supply-container','container-detail','fixture-name','shop-supplies'),
 ('*shop/allotments',3,'tool','item','tool-allotments','utensil-detail','fixture-name','shop-tool');
INSERT INTO workplace_stock VALUES ('allotments','sack of seed potatoes',3,6,5,10);
INSERT INTO work_task VALUES ('dig-beds','bench','making');
INSERT INTO task_practice VALUES ('dig-beds','strength'),('dig-beds','perception');
INSERT INTO task_words VALUES
 ('allotments','dig-beds','dig','digging','dug','the empty beds','You dig the empty beds, but leave the couch grass roots in.','You dig the empty beds a spade deep and pick out every root.',6,10,40,60),
 ('allotments','carry','carry','carrying','carried','the watering cans','You carry the watering cans, but slop half of them down your legs.','You carry the watering cans round every plot, full to the brim.',4,7,40,60);
INSERT INTO role_work(kind,role,action) VALUES ('allotments','','dig-beds'),('allotments','plot steward','carry');
INSERT INTO task_moment VALUES
 ('allotments','dig-beds',1,'Your spade hits something hard.','dig round it to see what it is','lever it out','It''s an old bottle, whole, and you set it on the shed shelf.','The spade''s edge bends.'),
 ('allotments','dig-beds',2,'The soil is heavy with yesterday''s rain.','leave this bed till it dries','dig on regardless','You come back to it crumbly and easy.','You turn it into slabs of mud.'),
 ('allotments','dig-beds',3,'A neighbour leans on the fence to chat.','stop for a word','nod and keep digging','You hear who''s winning the marrow race.','They wander off, a little put out.'),
 ('allotments','carry',1,'The water butt is nearly empty.','fill the cans from the tap','scrape the last of the butt','Every plot gets a good soak.','Half the plots get a sprinkle.'),
 ('allotments','carry',2,'A path is blocked with someone''s barrow.','go the long way round','squeeze past','Nothing spilt.','You tip a can over their seedlings.'),
 ('allotments','carry',3,'The cans are heavier than you thought.','carry one at a time','take both','You never stagger.','You stop to rest every few yards.');
INSERT INTO slot_word VALUES
 ('phrase','motto','One for the rook, one for the crow, one to rot and one to grow.','{"place":"allotments"}'),
 ('phrase','motto','Close the gate, mind the beans.','{"place":"allotments"}'),
 ('phrase','keepsake','a seed tin with faded labels','{"place":"allotments"}'),
 ('phrase','keepsake','a show ribbon pinned inside the shed door','{"place":"allotments"}');
-- A plot of your own (plots.go).
INSERT INTO pattern VALUES
 ('plot-take','The secretary writes your name in the book. Plot {number} is yours, and the shed key hangs on the nail.'),
 ('plot-give-up','You hand plot {number} back, dug over for whoever has it next.'),
 ('plot-sow','You put in a row of {crop}, firm the soil down and water it.'),
 ('plot-water','You water the {crop} until the soil turns dark.'),
 ('plot-weed','You weed between the rows of {crop}, down on your knees.'),
 ('plot-pick','You pick a {bag}. There''s more to come.'),
 ('plot-pick-last','You pick a {bag}, the last of them, and fork the bed over.'),
 ('plot-clear','You pull up what''s left of the {crop} for the compost.'),
 ('plot-slow','You take your time over the {crop}, and there''s still work to do.'),
 ('plot-rest','Plot {number} is empty and raked, ready for the next sowing.'),
 ('plot-wet','The rain has watered your {crop}.'),
 ('plot-dry','The soil around your {crop} is dry and cracking.'),
 ('plot-weedy','Weeds have got in among your {crop}.'),
 ('plot-seeds','Your row is marked with string. No sign of the {crop} yet.'),
 ('plot-small','The first leaves of your {crop} are up, small and green.'),
 ('plot-grown','Your row of {crop} is growing well. It''ll be ready to pick in {season}.'),
 ('plot-ripe','Your row of {crop} is ready to pick.'),
 ('plot-over','Your row of {crop} is past its best. The bed wants clearing.'),
 ('plot-fail','That isn''t something you can do on a plot just now.'),
 ('plot-where','Plots are at the allotments, and benches in the greenhouse. Go there first.'),
 ('plot-can-sow','That isn''t something to sow here now. You can sow {crops}.'),
 ('plot-bag','bag of {crop}'),
 ('plot-watch','Someone is busy over a row of {crop}.'),
 ('plot-watch-pick','Someone picks a {bag}.'),
 ('plot-beds','People have {crops} growing on the plots.');
INSERT INTO command_hint(prefix,hint) VALUES
 ('plot','see to your plot at the allotments'),
 ('plot take','a plot of your own, free, to grow what you like'),
 ('plot sow','put in one of the town''s own crops'),
 ('plot check','see how it''s coming on'),
 ('plot tend','let your character do the next job'),
 ('plot water','the soil has dried out'),
 ('plot weed','weeds stop the crop growing'),
 ('plot pick','a bag to eat, take home or give to someone'),
 ('plot clear','what''s past its best, for the compost'),
 ('plot give up','hand it back for someone else');
-- The allotment show (allotment_show.go).
INSERT INTO pattern VALUES
 ('plot-show-enter','You set your {item} on the show table and write your name on the card.'),
 ('plot-show-watch','{who} sets a {item} on the show table and stands back to look.'),
 ('plot-show-first','The secretary taps the table for quiet and goes along the cards. The red rosette goes to {who}, for the {item}.'),
 ('plot-show-second','Second is {who}, with the {item}.'),
 ('plot-show-third','Third is {who}, with the {item}.'),
 ('plot-show-you','you'),
 ('plot-show-none','There''s no card on your {item} this time.'),
 ('plot-show-today','A card on the shed says the allotment show is today. Entries open at {hour}: one each, and it must be your own growing.'),
 ('plot-show-tomorrow','A card on the shed says the allotment show is tomorrow. Entries open at {hour}: one each, and it must be your own growing.'),
 ('plot-show-days','A card on the shed says the allotment show is in {days} days. Entries open at {hour}: one each, and it must be your own growing.'),
 ('plot-show-table','There''s a long table out for the allotment show, with a card for each entry.'),
 ('plot-show-rosette','red rosette'),
 ('plot-show-rosette-waits','Your rosette is by the gate for when you have a hand free.'),
 ('plot-show-fail','Only something you grew yourself can go in the show, one each, while the table is out.');
INSERT INTO command_hint(prefix,hint) VALUES
 ('plot enter','put something you grew in the allotment show');
-- Swaps over the fence (plot_swaps.go).
INSERT INTO pattern VALUES
 ('plot-swap','You hold out your {item}, and {who} hands you a {other} for it. A fair swap.'),
 ('plot-swap-watch','{who} swaps a {item} for a {back} with {other}.');
INSERT INTO command_hint(prefix,hint) VALUES
 ('plot swap','trade something you grew for something they did');
