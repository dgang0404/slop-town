-- SPDX-License-Identifier: GPL-3.0-or-later
-- The bandstand, the dance's band, and leaving a band (internal/simulation/bandstand.go,
-- band_leaving.go).
INSERT INTO pattern VALUES
 ('bandstand-detail','{phrase:bandstand-detail}'),
 ('stand-booked','You write {band} on the slate, for Sunday: {when}.'),
 ('stand-over','{phrase:stand-over} A few more people know {band} now.'),
 ('dance-offer','{phrase:dance-offer} would {band} play tomorrow’s dance? There’s {fee} in it between you.'),
 ('dance-accept','You tell the hall yes. {band} will play the dance {when}.'),
 ('dance-decline','You tell the hall that {band} can’t make it.'),
 ('fail-stand-near','Names go on the slate at the bandstand. You’d have to be beside it.'),
 ('fail-stand-taken','The next two Sundays are taken.'),
 ('fail-dance-offer','Nobody’s asked you to play a dance.'),
 ('band-warn-row','I can’t go on in {band} with things as they are between me and {who}.'),
 ('band-warn-idle','{phrase:band-warn-idle} If {band} doesn’t play soon, I’m off.'),
 ('band-warn-missing','We keep waiting for {who}. If it goes on, I’m leaving {band}.'),
 ('band-warn-note','There’s a note for you from {name}: “{line}”');
INSERT INTO slot_word VALUES
 ('phrase','bandstand-detail','a painted roof on iron posts, and a slate for the names of whoever’s playing','{}'),
 ('phrase','bandstand-detail','an eight-sided roof with peeling paint, and a slate hung on one post','{}'),
 ('phrase','bandstand-detail','wooden steps worn smooth, and a slate with the Sundays chalked on it','{}'),
 ('phrase','band-warn-idle','We never play any more.','{}'),
 ('phrase','band-warn-idle','It’s been weeks since we played a note.','{}'),
 ('phrase','band-warn-idle','A band that doesn’t play is only a name.','{}'),
 ('phrase','stand-over','That’s your Sunday at the bandstand done.','{}'),
 ('phrase','stand-over','The last of the Sunday crowd drifts off, humming.','{}'),
 ('phrase','dance-offer','Word comes from the village hall:','{}'),
 ('phrase','dance-offer','Somebody from the village hall has left word:','{}');
INSERT INTO command_hint(prefix,hint) VALUES
 ('take the bandstand','the next free Sunday afternoon; no fee, but a lot of people hear you'),
 ('play the dance','the village hall has asked your band'),
 ('turn down the dance','they''ll ask somebody else');
