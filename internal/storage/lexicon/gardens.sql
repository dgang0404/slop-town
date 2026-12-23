-- SPDX-License-Identifier: GPL-3.0-or-later
INSERT INTO pattern VALUES
 ('garden-crops','cress parsley radish lettuce'),
 ('garden-cress','spring summer autumn winter|bunch of cress'),
 ('garden-parsley','spring summer autumn|sprig of parsley'),
 ('garden-radish','spring autumn|radish'),
 ('garden-lettuce','spring summer|lettuce'),
 ('garden-box','window box'),('garden-yard','little garden'),
 ('garden-sow','You sow {crop} in your {plot} and dampen the soil.'),
 ('garden-water','You water the {crop} at the roots.'),
 ('garden-weed','You tease the weeds out from around the {crop}.'),
 ('garden-wet','The rain has watered your {crop}.'),
 ('garden-dry','The soil around your {crop} is dry.'),
 ('garden-weedy','Weeds crowd the {crop}.'),
 ('garden-small','The first small leaves of {crop} are showing.'),
 ('garden-seeds','Nothing has broken the surface of your {plot} yet.'),
 ('garden-ripe','Your {crop} is ready to pick.'),
 ('garden-pick','You pick a {yield} from your {plot}.'),
 ('garden-slow','You stop before you {~gs_harm} the seedlings. They need another try.'),
 ('garden-wait','Your {crop} is out of season. Growth has stopped for now.'),
 ('garden-fail','That is not something you can do in your garden {~wa_now}.'),
 ('garden-watch','Someone tends a little patch of {crop}.'),
 ('garden-watch-pick','Someone picks a {yield}.');
INSERT INTO command_hint(prefix,hint) VALUES
 ('garden','tend your plants at home'),
 ('garden sow','start a crop in your own soil'),
 ('garden check','inspect the soil and leaves'),
 ('garden tend','let your character do the next job'),
 ('garden pick','pick something to eat, put away or give to someone');
