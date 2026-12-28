-- SPDX-License-Identifier: CC0-1.0
-- A day spent a part at a time (internal/simulation/day_blocks.go), in our own words.
INSERT INTO pattern(id, body) VALUES
 ('block-hungry','You''re hungry, and you''ve nothing with you to eat.'),
 ('block-no-work','You aren''t due at work today.'),
 ('block-work-done','That''s work over for the day.'),
 ('block-no-plot','You''ve no house to be getting on with.'),
 ('block-nobody','You''ve had a word with everybody you''d go looking for today.'),
 ('block-no-friends','There''s nobody here you''d go looking for yet.'),
 ('spot-larder','You go to see what there is to eat.'),
 ('block-hobby-none','There''s no more you can do at it for now.'),
 ('spot-plot','You head for your plot.'),
 ('spot-plot-there','You reach your plot.'),
 ('spot-post','You go over to where you work.'),
 ('spot-post-there','You get to your place.'),
 ('fail-spot-larder','Your cupboard''s at home.'),
 ('fail-spot-plot','You''ve no plot of your own.'),
 ('fail-spot-post','There''s nowhere here that''s yours to work at.'),
 ('fail-spot-there','You''re there already.');
INSERT INTO command_hint(prefix,hint) VALUES
 ('plan','say what today''s for, and it plays by itself until something needs you'),
 ('pace','how fast a planned day goes by'),
 ('pace easy','a planned day takes about 15 minutes'),
 ('pace steady','a planned day takes about 10 minutes'),
 ('pace quick','a planned day takes about 5 minutes'),
 ('pace flat out','a planned day goes as fast as the computer can'),
 ('carry on with the day','go back to what you''d planned'),
 ('go to my plot','walk to the house you''re building'),
 ('go to my larder','over to the cupboard where you keep food'),
 ('go to my post','over to where you do your work');
