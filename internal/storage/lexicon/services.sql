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
INSERT INTO work_task VALUES ('inspect','bench','making');
INSERT INTO task_practice VALUES ('inspect','perception'),('inspect','coordination');
INSERT INTO task_words VALUES
 ('fire-station','inspect','fit','fitting','fitted','the bucket handles','You fit the bucket handles but one still rattles.','You fit the bucket handles snugly against the rims.',4,8,30,50),
 ('builders-yard','plane','plane','planing','planed','the frame','You plane the frame but leave a ridge at the joint.','You plane the frame until the joint sits flush.',5,9,35,60);
INSERT INTO role_work(kind,role,action) VALUES
 ('fire-station','','inspect'),('fire-station','firefighter','inspect'),
 ('builders-yard','','plane'),('builders-yard','roofer','plane'),('builders-yard','glazier','plane'),
 ('builders-yard','plumber','plane'),('builders-yard','electrician','plane');
INSERT INTO task_moment VALUES
 ('fire-station','inspect',1,'A handle rattles.','check the pin','oil the grip','The pin slips back into place.','The handle still rattles.'),
 ('fire-station','inspect',2,'A bucket leaves a wet ring.','test it over the trough','put it away','A fine trickle gives the split away.','A puddle spreads across the shelf.'),
 ('fire-station','inspect',3,'Two buckets stick together.','ease them apart','tug the handle','They part with a soft pop.','The handle bends.'),
 ('builders-yard','plane',1,'The grain turns at a knot.','reverse the board','push harder','The blade skims the knot.','A chip tears away.'),
 ('builders-yard','plane',2,'The joint rocks.','mark the high spot','trim both ends','One shaving does it.','The gap widens.'),
 ('builders-yard','plane',3,'The timber shifts.','tighten the clamp','carry on','The next pass runs true.','The plane leaves a track.');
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
