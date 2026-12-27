-- SPDX-License-Identifier: CC0-1.0
-- Presents, and presents on a birthday (presents.go), in our own words.
INSERT INTO pattern VALUES
 ('words-present_given','“I have something for you.” {Name} turns the {item} over twice. “For me? What have I done?”|“I have something for you.” {Name} takes the {item}, and looks pleased, and then looks at you.|“I have something for you.” “Oh,” says {name}, holding the {item}. “Oh, that''s kind.”'),
 ('words-present_birthday','“I have something for you. Happy birthday.” {Name} holds the {item} as if it might get away. “You remembered!”|“I have something for you.” {Name} looks at the {item}, and it takes a moment. “It''s my birthday,” {name} says. “You knew.”|“Happy birthday. I have something for you.” {Name} laughs out loud at the {item}, and shows it to nobody in particular.'),
 ('present-glow','You did that well, and it''ll show on you all week.'),
 ('present-birthday-received','{who} gives you a {item}. “Happy birthday!”'),
 ('present-which','Which: the {things}? Say gift, and the one you mean, to {name}.'),
 ('fail-present-none','You aren''t carrying anything to give.'),
 ('fail-present-stranger','You don''t know {name} yet.'),
 ('fail-present-again','You''ve given {name} something today.');
