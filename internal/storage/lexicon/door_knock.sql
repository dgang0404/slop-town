-- SPDX-License-Identifier: GPL-3.0-or-later
-- A knock on the player's own door (internal/simulation/door_knock.go).
INSERT INTO pattern VALUES
 ('door-knock','{phrase:door-knock} It''s {name}.'),
 ('door-knock-stranger','{phrase:door-knock} It''s nobody you know.'),
 ('door-let-in','You open the door, and {name} {phrase:door-let-in}'),
 ('door-leave','{phrase:door-leave}'),
 ('door-gave-up','{Name} {phrase:door-gave-up}'),
 ('fail-door-nobody','There''s nobody at the door.');
INSERT INTO slot_word VALUES
 ('phrase','door-knock','There’s a knock at the door.','{}'),
 ('phrase','door-knock','Somebody’s knocking at your door.','{}'),
 ('phrase','door-knock','Three knocks, and a pause.','{}'),
 ('phrase','door-let-in','comes in.','{}'),
 ('phrase','door-let-in','steps inside, out of the weather.','{}'),
 ('phrase','door-let-in','comes in, looking pleased you’re home.','{}'),
 ('phrase','door-leave','You keep quiet, and don’t answer it.','{}'),
 ('phrase','door-leave','You stay where you are until the knocking stops.','{}'),
 ('phrase','door-gave-up','gives up, and goes away.','{}'),
 ('phrase','door-gave-up','waits a little longer, then goes.','{}');
INSERT INTO command_hint(prefix,hint) VALUES
 ('let them in','whoever''s at your door'),
 ('leave the door','they''ll go away, and might mind');
