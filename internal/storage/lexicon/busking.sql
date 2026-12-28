-- SPDX-License-Identifier: GPL-3.0-or-later
-- Playing in the street (internal/simulation/busking.go): what passers-by do about it.
INSERT INTO pattern VALUES
 ('busk-dance','{Name} {phrase:busk-dance}'),
 ('busk-join','{Name} {phrase:busk-join}'),
 ('busk-grumble','{Name} {phrase:busk-grumble}'),
 ('busk-tip','{Name} {phrase:busk-tip}'),
 ('busk-over','{phrase:busk-over} {amount}, after tax.'),
 ('busk-over-none','{phrase:busk-over-none}');
INSERT INTO slot_word VALUES
 ('phrase','busk-dance','starts to dance.','{}'),
 ('phrase','busk-dance','does a turn on the spot, and then another.','{}'),
 ('phrase','busk-dance','puts everything down and dances.','{}'),
 ('phrase','busk-dance','has started dancing without quite meaning to.','{}'),
 ('phrase','busk-join','hums along, a little under the tune.','{}'),
 ('phrase','busk-join','claps in time, and nearly keeps it.','{}'),
 ('phrase','busk-join','joins in, singing the bits everybody knows.','{}'),
 ('phrase','busk-join','finds a harmony, and looks surprised.','{}'),
 ('phrase','busk-grumble','sighs. “Must you?”','{}'),
 ('phrase','busk-grumble','mutters something about peace and quiet.','{}'),
 ('phrase','busk-grumble','goes by with a finger in each ear.','{}'),
 ('phrase','busk-grumble','looks over. “Some of us are trying to think.”','{}'),
 ('phrase','busk-tip','drops a coin in the case.','{}'),
 ('phrase','busk-tip','leaves a coin, and a nod.','{}'),
 ('phrase','busk-tip','stops, listens, and finds a coin for the music.','{}'),
 ('phrase','busk-over','You count what’s in the case:','{}'),
 ('phrase','busk-over','You tip the case out into your hand:','{}'),
 ('phrase','busk-over-none','The case is empty. They heard it, anyway.','{}'),
 ('phrase','busk-over-none','Nobody’s left anything this time.','{}');
