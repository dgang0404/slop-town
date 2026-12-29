-- SPDX-License-Identifier: GPL-3.0-or-later
-- A band's evenings at pubs and cafés (internal/simulation/gigs.go).
INSERT INTO pattern VALUES
 ('gig-ask','You ask {name} for an evening here for {band}.'),
 ('gig-yes','“{phrase:gig-yes-a} It can be {when}, and there’s {fee} in it between you,” says {name}.'),
 ('gig-no','“{phrase:gig-no-a} Not this time,” says {name}.'),
 ('gig-paid','{phrase:gig-paid-a} {fee} each, after tax, besides the tips.'),
 ('gig-paid-none','That’s the evening done, though there’s nothing in the till to pay you.'),
 ('gig-missed','{phrase:gig-missed-a} They won’t have {band} back for a while.'),
 ('fail-gig-where','Ask somebody at work in a pub or a café.'),
 ('fail-gig-have','{band} have an evening booked already.'),
 ('fail-gig-music','You need music in parts that two of you can play away from home. A piano stays where it is.'),
 ('fail-gig-answer','You’ve had your answer from {name}. Give it a few days.'),
 ('fail-gig-busy','{Name} can’t find you an evening this week.');
INSERT INTO slot_word VALUES
 ('phrase','gig-yes-a','That’d liven the place up.','{}'),
 ('phrase','gig-yes-a','I like the sound of that.','{}'),
 ('phrase','gig-yes-a','Go on, we could do with some music.','{}'),
 ('phrase','gig-no-a','I’ve not heard of you.','{}'),
 ('phrase','gig-no-a','We like it quiet in here.','{}'),
 ('phrase','gig-no-a','Come back when a few more people know you.','{}'),
 ('phrase','gig-missed-a','Nobody played tonight.','{}'),
 ('phrase','gig-missed-a','The evening’s come and gone without a note.','{}'),
 ('phrase','gig-paid-a','That’s the evening done:','{}'),
 ('phrase','gig-paid-a','The last note’s gone, and here’s the money:','{}'),
 ('phrase','gig-paid-a','You’ve played your evening:','{}');
INSERT INTO command_hint(prefix,hint) VALUES
 ('ask * for a gig','an evening here for your band, for a fee and tips');
