-- SPDX-License-Identifier: CC0-1.0
-- Original Slop Town places, tasks and words.
INSERT INTO street_business(list_order,kind,place,job,name,job_name,opens,closes) VALUES
 (47,'fire-station','station','firefighter','fire station','fire chief',7,19),
 (48,'builders-yard','workshop','builder','builder''s yard','builder',7,17);
INSERT INTO place_in_setting VALUES
 ('present-day','fire-station',NULL,NULL),('twenties','fire-station','fire brigade','brigade captain'),
 ('fifties','fire-station','fire station','station officer'),('garden-town','fire-station','bucket shed','brigade leader'),
 ('colony','fire-station','fire post','fire officer'),('after-the-floods','fire-station','brigade shed','brigade leader'),
 ('present-day','builders-yard',NULL,NULL),('twenties','builders-yard',NULL,NULL),
 ('fifties','builders-yard',NULL,NULL),('garden-town','builders-yard','builders'' court','master builder'),
 ('colony','builders-yard','construction yard','site builder'),('after-the-floods','builders-yard','repair yard','builder');
INSERT INTO place_role VALUES
 ('fire-station',1,'firefighter',1,5),
 ('builders-yard',1,'roofer',1,1),('builders-yard',2,'glazier',1,1),
 ('builders-yard',3,'plumber',1,1),('builders-yard',4,'electrician',1,1);
INSERT INTO street_station VALUES ('fire-station','bench'),('builders-yard','bench');
INSERT INTO choice VALUES ('station-brigade','noun','bench'),('station-brigade','noun','workbench'),
 ('tool-brigade','noun','bucket'),('tool-brigade','noun','rope');
INSERT INTO room_fixture(location,fixture_order,fixture_id,entity_kind,noun_role,detail_pattern,name_pattern,placement) VALUES
 ('*shop/fire-station',1,'station','bench','station-brigade','station-detail','fixture-name','station'),
 ('*shop/fire-station',2,'supplies','container','supply-container','container-detail','fixture-name','shop-supplies'),
 ('*shop/fire-station',3,'tool','item','tool-brigade','utensil-detail','fixture-name','shop-tool'),
 ('*shop/builders-yard',1,'station','bench','station-carpenter','station-detail','fixture-name','station'),
 ('*shop/builders-yard',2,'supplies','container','supply-container','container-detail','fixture-name','shop-supplies'),
 ('*shop/builders-yard',3,'tool','item','tool-carpenter','utensil-detail','fixture-name','shop-tool');
INSERT INTO workplace_stock VALUES ('fire-station','coil of rope',2,5,3,6),('builders-yard','stack of boards',5,9,3,6);
INSERT INTO shop_ware(kind,list_order,name,least,most) VALUES
 ('builders-yard',1,'length of timber',4,8),('builders-yard',2,'block of stone',5,9),('builders-yard',3,'bag of nails',1,3);
INSERT INTO work_task VALUES ('inspect','bench','making'),('cut-glass','bench','making'),('solder','bench','making');
INSERT INTO task_practice VALUES ('inspect','perception'),('inspect','coordination'),('cut-glass','coordination'),('cut-glass','perception'),('solder','coordination'),('solder','intellect');
INSERT INTO task_words VALUES
 ('fire-station','inspect','fit','fitting','fitted','the buckets','You fit the buckets to their hooks, but one hangs crooked and won''t come free.','You fit the buckets to their hooks, each ready to snatch down.',5,9,40,60),
 ('fire-station','watch','keep','keeping','kept','the fire watch','You keep the fire watch, but your eyes drift from the rooftops.','You keep the fire watch, and not a wisp of smoke gets past you.',5,15,40,70),
 ('builders-yard','plane','plane','planing','planed','the frame','You plane the frame but leave a ridge at the joint.','You plane the frame until the joint sits flush.',5,9,35,60),
 ('builders-yard','carry','carry','carrying','carried','the slates','You carry the slates, but one cracks on the way.','You carry the slates, stacked on edge and not one cracked.',4,7,40,60),
 ('builders-yard','solder','solder','soldering','soldered','the pipe joint','You solder the pipe joint, but the seam is lumpy and weeps.','You solder the pipe joint smooth and tight.',5,9,40,60),
 ('builders-yard','cut-glass','cut','cutting','cut','the pane','You cut the pane, but the score runs off at the corner.','You cut the pane clean along the score.',5,9,35,60);
INSERT INTO role_work(kind,role,action) VALUES
 ('fire-station','','inspect'),('fire-station','firefighter','watch'),
 ('builders-yard','','plane'),('builders-yard','roofer','carry'),('builders-yard','glazier','cut-glass'),
 ('builders-yard','plumber','solder'),('builders-yard','electrician','plane');
INSERT INTO task_moment VALUES
 ('fire-station','inspect',1,'A handle rattles.','check the rivets and tighten them','hang it up anyway','It holds firm.','The handle comes away in your hand.'),
 ('fire-station','inspect',2,'A bucket leaves a wet ring.','turn it over and look for the leak','wipe the floor','There''s a pinhole, and it goes for mending.','It leaks all the way to the next fire.'),
 ('fire-station','inspect',3,'Two buckets stick together.','ease them apart gently','yank them','They come apart with a clank.','One dents on the floor.'),
 ('builders-yard','solder',1,'The pipe is still wet inside.','drain it and dry it first','solder it now','The solder flows round clean.','It spits and won''t take.'),
 ('builders-yard','solder',2,'The flux tin is nearly empty.','fetch a new tin','spread what''s left thin','The joint takes evenly.','One side stays bare.'),
 ('builders-yard','solder',3,'The joint''s too close to a wooden beam.','put a tile behind it','work quickly','The beam is only warm.','A dark scorch mark spreads up the beam.'),
 ('fire-station','watch',1,'Something grey rises over the roofs.','look again, and longer','call it in at once','It''s only someone''s chimney, drawing.','The crew turns out for a chimney.'),
 ('fire-station','watch',2,'A child is playing with matches by the wall.','go and have a word','shout from the door','The matches are handed over, sheepishly.','They run off, matches and all.'),
 ('fire-station','watch',3,'The wind is getting up.','tell the crew to be ready','carry on watching','The buckets are filled and by the door.','A gust slams the door, and nobody is ready.'),
 ('builders-yard','plane',1,'The grain turns at a knot.','reverse the board','push harder','The blade skims the knot.','A chip tears away.'),
 ('builders-yard','plane',2,'The joint rocks.','mark the high spot','trim both ends','One shaving does it.','The gap widens.'),
 ('builders-yard','plane',3,'The timber shifts.','tighten the clamp','carry on','The next pass runs true.','The plane leaves a track.'),
 ('builders-yard','carry',1,'The barrow tips on the cobbles.','steady it and slow down','push on through','Nothing slides off.','Two slates go down and crack.'),
 ('builders-yard','carry',2,'The stack is taller than you can see over.','take half and come back','carry it all at once','Two trips, and every slate whole.','You walk into the gatepost.'),
 ('builders-yard','carry',3,'Rain starts as you load up.','cover the load','hurry and leave it bare','The slates stay dry and clean.','They''re slick and hard to hold.'),
 ('builders-yard','cut-glass',1,'There''s a bubble near the edge.','cut around it','cut straight through','The pane comes out clear.','It cracks along the bubble.'),
 ('builders-yard','cut-glass',2,'The cutter skips on the glass.','oil the wheel and score again','press harder','The new score runs true.','The glass chips at the skip.'),
 ('builders-yard','cut-glass',3,'The measure doesn''t match the frame.','measure the frame again','trust the order slip','The frame was a hair smaller.','The pane is too big by a finger.');
INSERT INTO slot_word VALUES
 ('phrase','motto','Every bucket in its place.','{"place":"fire-station"}'),
 ('phrase','motto','Keep the doorway clear.','{"place":"fire-station"}'),
 ('phrase','keepsake','a brass bell pull','{"place":"fire-station"}'),
 ('phrase','keepsake','a dented helmet','{"place":"fire-station"}'),
 ('phrase','motto','A good fit lasts.','{"place":"builders-yard"}'),
 ('phrase','motto','Leave a clean edge.','{"place":"builders-yard"}'),
 ('phrase','keepsake','a folding rule','{"place":"builders-yard"}'),
 ('phrase','keepsake','a worn marking gauge','{"place":"builders-yard"}');

INSERT INTO pattern VALUES
 ('bucket-drill-bell','The practice bell {~b_rings}. The bucket drill is {~b_outside} the station.'),
 ('bucket-drill-start','You {~bk_ring} the practice bell for a bucket drill outside.'),
 ('bucket-drill-ready','Buckets {~b_stand} in a line outside for the drill.'),
 ('bucket-drill-pass','You pass a {~b_full} bucket down the line.'),
 ('bucket-drill-slip','Water {~b_sloshes} over your cuffs. Try that pass again.'),
 ('bucket-drill-done','The last bucket {~b_reaches} the far end. The drill is over.'),
 ('bucket-drill-watch','You watch how the buckets change hands, {~bk_handle}.'),
 ('bucket-drill-seen','Someone {~b_passes} a bucket along the practice line.'),
 ('bucket-drill-shaken','The sudden {~b_clang} leaves you a little shaky.'),
 ('bucket-drill-wait','There is no drill for you to do here {~wa_now}.');
INSERT INTO command_hint(prefix,hint) VALUES
 ('drill start','ring the practice bell while on shift'),
 ('drill respond','go out to the bucket line'),
 ('drill pass','try passing a bucket down the line'),
 ('drill watch','watch the bucket drill outside the station');

INSERT INTO pattern VALUES
 ('yard-roofer','a leaking roof'),('yard-glazier','a broken window'),
 ('yard-plumber','a leaking pipe'),('yard-electrician','a faulty porch light'),
 ('yard-builder','a loose door frame'),
 ('yard-order','The yard has a job at {address}. The note mentions {fault}.'),
 ('yard-step','You head towards the repair at {address}.'),
 ('yard-site','At {address} you can see {fault}.'),
 ('yard-mend','You fit another piece into place. There is still {~y_work} to do.'),
 ('yard-slip','The piece sits {~y_crooked}. You take it off to try again.'),
 ('yard-fixed','The last piece fits. The repair at {address} is finished.'),
 ('yard-seen','Someone from the yard {~y_fits} a piece into place.'),
 ('yard-wait','There is no yard work for you here {~wa_now}.'),
 ('yard-lesson','“Watch the corner as I bring the edges together. {~ls_go}”'),
 ('yard-refuse','“I can’t give you a lesson {~yd_today}.”'),
 ('yard-known','“You know that joint {~yd_well}.”');
INSERT INTO command_hint(prefix,hint) VALUES
 ('yard learn','ask someone at the yard to show you a joint'),
 ('yard take','read the repair order while on shift'),
 ('yard go','take one step towards the repair'),
 ('yard mend','work on the repair for a minute');

-- Each trade has its own opening, work in progress and final check.
INSERT INTO pattern VALUES
 ('yard-fit-roofer','You {~yf_lift} the cracked tiles clear.|You slide a sound tile under the row above.|You line up another tile with its neighbours.|You {~yf_look} the edge where the rain got in.'),
 ('yard-fit-glazier','You {~yf_clear} the last of the old putty from the frame.|You work a strip of putty along the edge of the pane.|You smooth the putty into the corner.|You {~yf_check} the pane sits snug against the frame.'),
 ('yard-fit-builder','You {~yf_mark} where the frame has pulled away.|You tap a thin wedge into a gap.|You bring the edge of the frame back into line.|You swing the door to {~yf_check} it clears the sill.'),
 ('yard-fit-plumber','You {~yf_find} the joint where the water is seeping through.|You turn the collar a little further.|You ease the pipe into its support.|You wipe the joint dry and watch for a bead of water.'),
 ('yard-fit-electrician','You {~yf_take} the faulty porch light.|You seat a fitting against the wall.|You tighten a screw on the lamp housing.|You {~yf_check} the cover sits firmly on the light.'),
 ('yard-last','One last check and the job at {address} is done.'),
 ('bucket-drill-hand','You {~b_catch} the handle and swing the bucket on.'),
 ('bucket-drill-steady','You steady the rim and pass the bucket {~b_along}.'),
 ('bucket-drill-splash','A splash lands on your {~b_shoes}. You reach for the handle again.');
