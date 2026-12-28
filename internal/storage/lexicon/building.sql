-- SPDX-License-Identifier: CC0-1.0
-- Breaking and mending buildings, with the building pack (internal/simulation/building_parts.go), in our own words.
INSERT INTO pattern(id, body) VALUES
 ('part-hit-held','You give the {part} everything you''ve got, and it holds.'),
 ('part-hit-worn','That left a mark on the {part}.'),
 ('part-hit-damaged','Something in the {part} cracks. One more like that would do it.'),
 ('part-hit-broken-door','The door comes off its top hinge and falls in. Half the street must have heard that.'),
 ('part-hit-broken-window','The glass goes, all at once, and the last of it is a while coming down.'),
 ('part-hit-broken-wall','The wall gives. There''s dust everywhere, and daylight where there wasn''t any.'),
 ('part-look-worn','The {part}''s taken a knock.'),
 ('part-look-damaged','The {part}''s cracked, and wouldn''t stand another blow.'),
 ('part-look-broken','The {part}''s broken.'),
 ('part-mended','It takes the best part of an hour, and all of the {stuff}. The {part}''s sound again.'),
 ('part-mend-slip','You take it apart, and put it back, and it''s no better. The {stuff} will do for another go.'),
 ('part-mend-glad','{Name} stops to look, and thanks you for it.'),
 ('part-mend-unasked','{Name} looks at the {part}, and then at you. “I''d have got to that.”'),
 ('part-seen','{Name} goes at the {part} of {place}.'),
 ('part-fault-door','a broken door'),
 ('part-fault-window','a broken window'),
 ('part-fault-wall','a hole in a wall'),
 ('fail-part-where','Go up to a building first, or into it.'),
 ('fail-part-what','It''s a door, a window or a wall you can break, or mend.'),
 ('fail-part-broken','The {part}''s broken already.'),
 ('fail-part-whole','There''s nothing wrong with the {part}.'),
 ('fail-part-stuff','You''d need a {stuff} to mend the {part} with.'),
 ('fail-part-today','The {part}''s been tried once today. Come back to it tomorrow.'),
 ('part-args','Say which part of the building: the door, the window or the wall.');
INSERT INTO command_hint(prefix,hint) VALUES
 ('break the','one blow at it: anyone near will hear, and whoever''s it is will mind'),
 ('mend the door','most of an hour, and a length of timber'),
 ('mend the window','most of an hour, and a sheet of glass'),
 ('mend the wall','most of an hour, and a block of stone');
