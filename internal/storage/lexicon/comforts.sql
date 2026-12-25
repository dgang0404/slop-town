-- A toilet and a table that can be seen, and what people sit down on
-- (internal/simulation/room_comforts.go). A table's name has “table” in it:
-- that's how cards find one.
INSERT INTO pattern VALUES
 ('toilet-detail','{phrase:toilet-room}, with {phrase:toilet-touch}'),
 ('toilet-walk','You head for the {toilet}.'),
 ('toilet-public','door to the {toilet}'),
 ('sitting-table-name','{noun:sitting-table}'),
 ('sitting-table-detail','{phrase:table-top}, with {phrase:table-chairs}'),
 ('rest-in-seat','You sit down {on} the {seat} to rest.'),
 ('rest-at-table','You pull out a chair and sit down at the {table}.'),
 ('rest-on-bed','You sit down on the edge of the {bed}.'),
 ('rest-in-home','You sit down {phrase:perch-home} to rest.'),
 ('rest-indoors','You sit down {phrase:perch-indoors} to rest.'),
 ('rest-outdoors','You sit down {phrase:perch-outdoors} to rest.');
INSERT INTO slot_word(role,list,word) VALUES
 ('phrase','toilet-room','behind a narrow door with a bolt'),('phrase','toilet-room','a small room with a high window'),('phrase','toilet-room','a whitewashed corner with a door of its own'),('phrase','toilet-room','hardly wider than its own door'),
 ('phrase','toilet-touch','a sprig of lavender on the sill'),('phrase','toilet-touch','a clean towel on a nail'),('phrase','toilet-touch','a draught under the door'),('phrase','toilet-touch','a candle stub on the ledge'),('phrase','toilet-touch','a picture of a boat, hung too high'),
 ('noun','sitting-table','round table'),('noun','sitting-table','long table'),('noun','sitting-table','corner table'),('noun','sitting-table','oak table'),('noun','sitting-table','scrubbed table'),('noun','sitting-table','folding table'),
 ('phrase','table-top','the top ringed by old cups'),('phrase','table-top','one leg propped on a folded card'),('phrase','table-top','initials cut small along the edge'),('phrase','table-top','the grain worn smooth by elbows'),
 ('phrase','table-chairs','chairs pulled up all round'),('phrase','table-chairs','four chairs, no two alike'),('phrase','table-chairs','a bench on one side and chairs on the other'),('phrase','table-chairs','a chair left a little way out'),
 ('phrase','perch-home','on the rug, with your back to the wall'),('phrase','perch-home','on a cushion on the floor'),('phrase','perch-home','on an old trunk'),('phrase','perch-home','on a low stool'),
 ('phrase','perch-indoors','on a chair by the wall'),('phrase','perch-indoors','on a spare stool'),('phrase','perch-indoors','on an upturned crate'),('phrase','perch-indoors','on the window ledge'),
 ('phrase','perch-outdoors','on a low wall'),('phrase','perch-outdoors','on the kerb'),('phrase','perch-outdoors','on a doorstep'),('phrase','perch-outdoors','on the flat top of a bollard');

-- Examining someone known, and how work tells its choices (work_choices.go).
INSERT INTO pattern VALUES
 ('examine-known-tie','{Name} is {tie}.'),
 ('job-trays','{phrase:job-trays}: numbers below {split} on the left, numbers above it on the right. This one is {ticket}. Work left or work right? ({step} of {total})'),
 ('job-trays-right','{phrase:job-trays-right}'),
 ('job-trays-wrong','{phrase:job-trays-wrong}'),
 ('job-choice-right','{phrase:job-choice-right}'),
 ('job-choice-wrong','{phrase:job-choice-wrong}'),
 ('job-browse','{phrase:job-browse}');
INSERT INTO slot_word(role,list,word) VALUES
 ('phrase','job-trays','Orders go in two trays'),('phrase','job-trays','There are two trays for the tickets'),('phrase','job-trays','The slips go into two piles'),
 ('phrase','job-trays-right','That’s where it goes.'),('phrase','job-trays-right','In it goes.'),('phrase','job-trays-right','Right first time.'),
 ('phrase','job-trays-wrong','Wrong side. You fish it out again.'),('phrase','job-trays-wrong','Oops. Wrong side. You fish it out again.'),('phrase','job-trays-wrong','It belonged on the other side.'),('phrase','job-trays-wrong','That one will turn up in the wrong place later.'),
 ('phrase','job-choice-right','Good call.'),('phrase','job-choice-right','Well done.'),('phrase','job-choice-right','Nicely done.'),('phrase','job-choice-right','That was what it needed.'),('phrase','job-choice-right','Just as well you did.'),
 ('phrase','job-choice-wrong','That wasn’t what it needed.'),('phrase','job-choice-wrong','It would have gone better the other way.'),
 ('phrase','job-browse','You leave them to look round, and say where you’ll be.'),('phrase','job-browse','You let them browse, and straighten what’s on the counter.'),('phrase','job-browse','You nod, and find something to tidy while they look.');
