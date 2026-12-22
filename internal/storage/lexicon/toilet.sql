-- Needing the toilet (docs/plans/food-and-sleep.md): kept gentle, only that
-- someone needs to go, and goes. A town has one word for it, fitting its era.
INSERT INTO pattern VALUES
 ('toilet-word','{noun:toilet}'),
 ('toilet-need','You need the {toilet}.'),
 ('toilet-need-badly','{phrase:toilet-badly} the {toilet}.'),
 ('toilet-go','You go to the {toilet}. {phrase:toilet-better}'),
 ('toilet-fidget','{Name} {phrase:toilet-fidget}.'),
 ('conveniences-name','public conveniences'),
 ('conveniences-detail','two {adjective:conveniences} doors, and a brass slot for a penny nobody asks for'),
 ('fail-toilet-none','There''s no {toilet} for you here. There''s one at home, one at work, and one for customers wherever you can sit down to eat or drink.'),
 ('fail-toilet-none-public','There''s no {toilet} for you here. There''s one at home, one at work, one for customers wherever you can sit down to eat or drink, and the public conveniences on the main street.'),
 ('fail-toilet-not-needed','You don''t need the {toilet} just now.'),
 ('fail-toilet-taken','Someone''s in there. You''ll have to wait a minute.'),
 ('fail-toilet-args','Going to the {noun:toilet} takes no arguments.'),
 ('drink-done','You drink the {name}.');
INSERT INTO slot_word(role,list,word) VALUES
 ('noun','toilet','toilet'),('noun','toilet','lavatory'),
 ('phrase','toilet-badly','You badly need'),('phrase','toilet-badly','You can''t think of much but'),('phrase','toilet-badly','You really can''t put off'),
 ('phrase','toilet-better','That''s better.'),('phrase','toilet-better','Much better.'),('phrase','toilet-better','What a relief.'),('phrase','toilet-better','You can think again.'),('phrase','toilet-better','Phew.'),
 ('phrase','toilet-fidget','can''t seem to stand still'),('phrase','toilet-fidget','keeps shifting from foot to foot'),('phrase','toilet-fidget','is only half listening, and keeps glancing about'),
 ('adjective','conveniences','green'),('adjective','conveniences','blue'),('adjective','conveniences','freshly painted'),('adjective','conveniences','well-scrubbed');
INSERT INTO slot_word VALUES
 ('noun','toilet','loo','{"era":"present"}'),
 ('noun','toilet','WC','{"era":"historical"}'),('noun','toilet','privy','{"era":"historical"}'),
 ('noun','toilet','washroom','{"era":"future"}');
