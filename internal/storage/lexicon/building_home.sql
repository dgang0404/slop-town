-- SPDX-License-Identifier: CC0-1.0
-- Moving into a house somebody's built (internal/simulation/building_home.go), in our own words.
INSERT INTO pattern(id, body) VALUES
 ('moved-in','You carry the last of it over, and put your key in your own door. The old place goes back to the council, for somebody who needs it.'),
 ('moved-in-household','You all carry the last of it over between you, and argue about who''s having which corner. The old place goes back to the council, for somebody who needs it.'),
 ('fail-move-in-none','You''ve no new house to move into.'),
 ('fail-move-in-there','You''d have to be at the door of it.'),
 ('fail-move-in-already','You live there already.');
INSERT INTO command_hint(prefix,hint) VALUES
 ('move in','live in the house you''ve built; your old home goes back to the council');
