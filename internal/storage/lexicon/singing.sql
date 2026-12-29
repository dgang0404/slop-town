-- SPDX-License-Identifier: CC0-1.0
-- Singing anywhere, and what people make of it (internal/simulation/singing.go).
INSERT INTO pattern(id, body) VALUES
 ('sing-begin','You sing {title}, by {composer}.'),
 ('sing-along','You sing along with {name}: {title}.'),
 ('sing-well','{phrase:sing-well}'),
 ('sing-fair','{phrase:sing-fair}'),
 ('sing-badly','{phrase:sing-badly}'),
 ('sing-stop','You leave off singing.'),
 ('sing-like','“{phrase:sing-like}” says {name}.'),
 ('sing-tip','“{phrase:sing-like}” says {name}, and gives you something for it.'),
 ('sing-mind','“{phrase:sing-mind}” says {name}.'),
 ('sing-mind-late','“{phrase:sing-mind-late}” says {name}.'),
 ('sing-with-you','{Name} starts singing along.'),
 ('fail-sing-quiet','You aren’t singing.'),
 ('fail-sing-unknown','You don’t know how that one goes.'),
 ('fail-sing-none','You can’t think of a single tune.'),
 ('fail-sing-with','There’s nothing to sing to: {name} isn’t playing.'),
 ('fail-sing-playing','You’ve got your hands full playing.');
INSERT INTO slot_word VALUES
 ('phrase','sing-well','It comes out just as you meant it.','{}'),
 ('phrase','sing-well','Every note lands where it should.','{}'),
 ('phrase','sing-well','You didn’t know you had it in you.','{}'),
 ('phrase','sing-fair','You lose it on the high notes, and find it again.','{}'),
 ('phrase','sing-fair','You go wrong in the middle, and nobody seems to notice.','{}'),
 ('phrase','sing-fair','It’s a bit wobbly, but it gets there.','{}'),
 ('phrase','sing-badly','It’s roughly the right tune.','{}'),
 ('phrase','sing-badly','Somewhere, a dog answers.','{}'),
 ('phrase','sing-badly','You start too high, and there’s no going back.','{}'),
 ('phrase','sing-like','That’s lovely,','{}'),
 ('phrase','sing-like','I haven’t heard that in years!','{}'),
 ('phrase','sing-like','You’ve a nice voice,','{}'),
 ('phrase','sing-like','Don’t stop on my account,','{}'),
 ('phrase','sing-mind','Must you?','{}'),
 ('phrase','sing-mind','That’ll be in my head all day now,','{}'),
 ('phrase','sing-mind','Do you know any quiet ones?','{}'),
 ('phrase','sing-mind-late','Not at this hour!','{}'),
 ('phrase','sing-mind-late','Some of us have to be up in the morning!','{}');
INSERT INTO command_hint(prefix,hint) VALUES
 ('sing','any tune you know, while you carry on with what you''re doing'),
 ('sing along with','to whatever they''re playing'),
 ('stop singing','leave off');
