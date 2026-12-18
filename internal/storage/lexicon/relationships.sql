INSERT INTO pattern VALUES
 ('social-shake','{phrase:social-shake}'),
 ('social-hand','{phrase:social-hand}'),
 ('social-wave','{phrase:social-wave}'),
 ('social-salute','{phrase:social-salute}'),
 ('social-salute-back','{phrase:social-salute-back}'),
 ('social-grip','{phrase:social-grip}'),
 ('social-passing','{who} {phrase:social-passing}.');
INSERT INTO slot_word VALUES
 ('phrase','social-shake','Shall we shake hands?','{}'),
 ('phrase','social-shake','How about a handshake?','{}'),
 ('phrase','social-hand','Gladly.','{}'),
 ('phrase','social-hand','Of course. Good to see you.','{}'),
 ('phrase','social-wave','I’ll just wave, if that’s all right.','{}'),
 ('phrase','social-wave','Let’s leave it at a hello.','{}'),
 ('phrase','social-salute','I thought I knew that step.','{}'),
 ('phrase','social-salute','There you are. I was hoping to see you.','{}'),
 ('phrase','social-salute-back','Good to see you too.','{}'),
 ('phrase','social-salute-back','I’m glad we ran into each other.','{}'),
 ('phrase','social-grip','shakes your hand','{}'),
 ('phrase','social-grip','takes your hand briefly','{}'),
 ('phrase','social-passing','passes close by','{}'),
 ('phrase','social-passing','goes by within arm’s reach','{}'),
 ('phrase','social-salute','You’re a welcome sight.','{"nature":"warm"}'),
 ('phrase','social-salute','It’s good to see a familiar face.','{"mood":"lonely"}'),
 ('phrase','social-salute','I nearly walked straight past you.','{"place":"street"}');
INSERT INTO pattern VALUES
 ('social-listen-in','{phrase:social-listen-in}'),
 ('social-listening','{phrase:social-listening}'),
 ('social-gap','{phrase:social-gap}'),
 ('social-quiet','{phrase:social-quiet}');
INSERT INTO slot_word VALUES
 ('phrase','social-listen-in','Listen closely to the people at the table.','{}'),
 ('phrase','social-listen-in','Follow the talk at the table without joining in.','{}'),
 ('phrase','social-listening','You hold still to catch the words at the next table.','{}'),
 ('phrase','social-listening','You turn an ear to the talk at the table.','{}'),
 ('phrase','social-gap','Wait for a pause.','{}'),
 ('phrase','social-gap','Let the others finish first.','{}'),
 ('phrase','social-quiet','A quiet word with','{}'),
 ('phrase','social-quiet','Ask just','{}'),
 ('phrase','social-gap','Take a breath and wait for a gap.','{"nature":"introverted"}');
