-- Coming across the dead (docs/plans/murder-mystery.md, step 10).
INSERT INTO pattern VALUES
 ('death-mark','no breath, and the marks of a fight'),
 ('death-news','Word goes round: {name} has died.'),
 ('found-missed','Nobody had seen {name} all morning, until someone went to look.'),
 ('found-by','{who} found them, {when}.'),
 ('found-by-you','It was you who found them, {when}.'),
 ('found-when-night','late last night'),
 ('found-when-small-hours','in the small hours'),
 ('found-when-early','early this morning'),
 ('found-when-morning','this morning'),
 ('found-you-see','{name} is lying here, quite still. {phrase:found-you-see}'),
 ('observed-lying-still','{whom} lying still'),
 ('journal-saw-lying-still','I found {whom} lying still.');
INSERT INTO slot_word VALUES
 ('phrase','found-you-see','Somebody will have to be told.','{}'),
 ('phrase','found-you-see','You say their name. Nothing.','{}'),
 ('phrase','found-you-see','You stand there a moment before you can move.','{}');
