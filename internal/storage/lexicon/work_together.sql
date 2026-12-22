-- SPDX-License-Identifier: GPL-3.0-or-later
-- Working together on a shift (docs/plans/follow-ups.md, part 1; owner, 20
-- December 2026: "work places need more collaboration … it should be
-- fun"). Read by shift_moments.go. {a} started it, {b} is the other; the
-- -you-a and -you-b lines are told to whichever one the player is.
INSERT INTO pattern VALUES
 ('shift-asked','{a} asks {b} for a hand with {~shift_hand}.'),
 ('shift-asked-you','{a} asks you for a hand with {~shift_hand}. (Type pitch in to help.)'),
 ('shift-lapsed-you','{a} gives up waiting for you, and manages alone.'),
 ('shift-hand-yes','{a} asks {b} for a hand with {~shift_hand}, and between them it''s done in no time.'),
 ('shift-hand-no','{a} asks {b} for a hand, but {b} can''t just now, and {a} manages alone.'),
 ('shift-hand-no-you-a','{b} can''t just now, so you manage alone.'),
 ('shift-hand-yes-you-a','{b} gives you a hand, and between you it''s done in no time.'),
 ('shift-hand-yes-you-b','You give {a} a hand, and between you it''s done in no time. {a} thanks you.'),
 ('shift-hand-returned','{b} gives {a} a hand, a favour returned.'),
 ('shift-hand-returned-you-b','You give {a} a hand, and that''s the favour returned.'),
 ('shift-slip-caught','{a} makes a small slip, {~shift_slip}, and {b} catches it before it goes any further.'),
 ('shift-slip-caught-you-a','You make a small slip, {~shift_slip}, and {b} catches it before it goes any further.'),
 ('shift-slip-caught-you-b','{a} makes a small slip, {~shift_slip}, and you catch it before it goes any further. {a} looks relieved.'),
 ('shift-slip-missed-you-a','You make a small slip, {~shift_slip}, and nobody notices. You put it right a little later.'),
 ('shift-joke-first','{a} makes a joke about {topic}, and {b} laughs.'),
 ('shift-joke-again','{a} brings up {topic} again, and {b} laughs all the same.'),
 ('shift-joke-old','{a} only has to mention {topic} and {b} is laughing.'),
 ('shift-joke-first-you-a','You make a joke about {topic}, and {b} laughs.'),
 ('shift-joke-again-you-a','You bring up {topic} again, and {b} laughs all the same.'),
 ('shift-joke-old-you-a','You only have to mention {topic} and {b} is laughing.'),
 ('shift-joke-first-you-b','{a} makes a joke about {topic}, and you laugh.'),
 ('shift-joke-again-you-b','{a} brings up {topic} again, and you laugh all the same.'),
 ('shift-joke-old-you-b','{a} only has to mention {topic} and you''re laughing.'),
 ('shift-rush','A rush comes in, and {a} and {b} work side by side until it''s done.'),
 ('shift-rush-you','A rush comes in, and you and {other} work side by side until it''s done.'),
 ('fail-shift-hand','You can ask someone on shift with you for a hand.'),
 ('fail-shift-pitch','Nobody''s asked you for a hand just now.'),
 ('pitch-command-note','pitch in: give a hand to a coworker who asked for one'),
 ('words-shift_hand','a heavy load|the lifting|a tangle of orders|the counting|a stubborn lid|the far shelves|a ladder that needs holding|the sorting|the last of the tidying|a job that needs two pairs of hands|the boxes by the door|a jammed drawer|the top shelf|a stack of crates|the windows|the floor|a stuck window|the deliveries|a knotted rope|the heavy end|the till roll|the bins'),
 ('words-shift_slip','a number written down wrong|something put back in the wrong place|a lid left loose|an order mixed up with another|a tally that doesn''t add up|a label stuck on upside down|a door left on the latch|a sum carried wrong|a name spelled wrong on a ticket|two boxes swapped|a tap left running|the wrong change given|a page missed in the book|a delivery note filed under the wrong day|a {~shift_item} put on the wrong shelf|a {~shift_item} left out in the rain|a {~shift_item} counted twice|a {~shift_item} sent to the wrong street|a date written wrong|a lamp left burning|a gate left open|a till drawer left open|a step missed|a list read out of order|two orders mixed together|the wrong key in the wrong lock'),
 ('words-shift_item','crate|parcel|jar|ledger|box of nails|tin of polish|bundle of letters|sack of flour|spare key|tray of cups|roll of string|stack of forms|bag of sugar|box of candles|basket of laundry|coil of rope|pile of invoices|bucket|box of chalk|pot of glue|ream of paper|case of bottles|sheaf of receipts|tray of seedlings'),
 ('words-shift_joke','the squeaky door|the clock that runs five minutes fast|the regular who always wants the same thing|the chair nobody sits in|the draught under the window|the kettle that takes an age|a sign nobody reads|the drawer that sticks|the cat that wanders in|the umbrella nobody claims');
INSERT INTO command_hint(prefix,hint) SELECT 'pitch',body FROM pattern WHERE id='pitch-command-note';
