INSERT INTO pattern VALUES ('job-peckish','{phrase:job-peckish}');
INSERT INTO slot_word VALUES
 ('phrase','job-peckish','You could do with something to eat.','{}'),
 ('phrase','job-peckish','You’re getting a bit peckish.','{}'),
 ('phrase','job-peckish','A bite to eat would be welcome.','{"mood":"weary"}'),
 ('phrase','job-peckish','You could use a quiet moment to eat.','{"nature":"introverted"}'),
 ('phrase','job-peckish','You could stop for a bite on the way.','{"place":"street"}'),
 ('phrase','job-peckish','A little bread would go down well.','{"era":"historical"}');

CREATE TABLE activity(id TEXT PRIMARY KEY, leave_at TEXT, cover INTEGER, far_food INTEGER, far_toilet INTEGER, exertion INTEGER);
INSERT INTO activity VALUES
 ('work','',1,0,0,55), ('water','',0,0,0,35), ('study','',0,0,0,0),('practice','',0,0,0,65),('train','',0,0,0,25),
 ('cards','turn',0,0,0,0),('poker','turn',0,0,0,0),('bridge','turn',0,0,0,0),
 ('chess','turn',0,0,0,0),('draughts','turn',0,0,0,0),('darts','turn',0,0,0,40),
 ('skittles','turn',0,0,0,35),('football','turn',1,0,0,14),('cricket','turn',1,0,0,18),
 ('athletics','turn',0,0,0,12),('rugby','turn',1,0,0,13),('sport','turn',0,0,0,22),
 ('skipping','turn',0,0,0,14),('hopscotch','turn',0,0,0,18),('tag','turn',0,0,0,12),
 ('hide-and-seek','turn',0,0,0,21),('marbles','turn',0,0,0,35),('look_for_bugs','risk',0,0,0,45);
INSERT INTO pattern SELECT 'activity-data',json_group_object(id,json_object(
 'Leave',leave_at,'Cover',json(iif(cover,'true','false')),
 'FarFood',json(iif(far_food,'true','false')),'FarToilet',json(iif(far_toilet,'true','false')),
 'Exertion',exertion)) FROM activity;
INSERT INTO pattern VALUES ('job-pause-eat','{phrase:job-pause-eat} or carry on?');
INSERT INTO slot_word VALUES
 ('phrase','job-pause-eat','Stop for a bite to eat','{}'),
 ('phrase','job-pause-eat','Eat something','{}'),
 ('phrase','job-pause-eat','Take a quiet meal break','{"nature":"introverted"}');
INSERT INTO pattern VALUES ('job-pause-go','{phrase:job-pause-go} {toilet}. Go now or carry on?');
INSERT INTO slot_word VALUES
 ('phrase','job-pause-go','You need the','{}'),
 ('phrase','job-pause-go','It might be time to go to the','{}'),
 ('phrase','job-pause-go','You could do with a trip to the','{"mood":"weary"}');
INSERT INTO pattern VALUES ('job-pause-rest','{phrase:job-pause-rest} or carry on?');
INSERT INTO slot_word VALUES
 ('phrase','job-pause-rest','Stop for a rest','{}'),
 ('phrase','job-pause-rest','Take a breather','{}'),
 ('phrase','job-pause-rest','Put your feet up for a moment','{"era":"historical"}');
INSERT INTO pattern VALUES ('job-away','{phrase:job-away}');
INSERT INTO slot_word VALUES
 ('phrase','job-away','You take a few minutes away.','{}'),
 ('phrase','job-away','You’re still on your break.','{}'),
 ('phrase','job-away','You enjoy a moment of peace.','{"nature":"introverted"}');
INSERT INTO pattern VALUES ('job-back','{phrase:job-back}');
INSERT INTO slot_word VALUES
 ('phrase','job-back','You’re back.','{}'),
 ('phrase','job-back','You’re ready to pick up where you left off.','{}'),
 ('phrase','job-back','You return to your post.','{"place":"shop"}');
INSERT INTO pattern VALUES ('job-apply-where','{phrase:job-apply-where}');
INSERT INTO slot_word VALUES
 ('phrase','job-apply-where','Go to the place where you want to work and ask there.','{}'),
 ('phrase','job-apply-where','Ask for work inside a shop.','{}');
INSERT INTO pattern VALUES ('job-apply-away','{phrase:job-apply-away}');
INSERT INTO slot_word VALUES
 ('phrase','job-apply-away','There’s nobody here who can hire you.','{}'),
 ('phrase','job-apply-away','Try again when the person in charge is here.','{}');
INSERT INTO pattern VALUES ('job-full','{phrase:job-full}');
INSERT INTO slot_word VALUES
 ('phrase','job-full','“We have all the help we need just now.”','{}'),
 ('phrase','job-full','“I’ve no more shifts to give out.”','{}'),
 ('phrase','job-full','“I’m sorry, every post is taken.”','{"nature":"warm"}');
INSERT INTO pattern VALUES ('job-accept','{phrase:job-accept} The job is yours if you want it — {role}.”');
INSERT INTO slot_word VALUES
 ('phrase','job-accept','“Yes, we could use you.','{}'),
 ('phrase','job-accept','“You can start here.','{}'),
 ('phrase','job-accept','“I’d be glad of the help.','{"nature":"warm"}');
INSERT INTO pattern VALUES ('job-decline','{phrase:job-decline}');
INSERT INTO slot_word VALUES
 ('phrase','job-decline','“I need someone with a little more practice.”','{}'),
 ('phrase','job-decline','“I don’t think this job would suit you.”','{}'),
 ('phrase','job-decline','“Sorry, I can’t offer you work today.”','{"mood":"weary"}');
INSERT INTO pattern VALUES ('job-end','{phrase:job-end}');
INSERT INTO slot_word VALUES
 ('phrase','job-end','You’re off shift now.','{}'),
 ('phrase','job-end','You’re not due at this post now.','{}'),
 ('phrase','job-end','Your time here is your own again.','{"mood":"weary"}');
INSERT INTO pattern VALUES ('job-customer','{phrase:job-customer}');
INSERT INTO slot_word VALUES
 ('phrase','job-customer','There’s someone here to serve.','{}'),
 ('phrase','job-customer','A customer is waiting.','{}'),
 ('phrase','job-customer','Someone’s waiting for a word with you.','{"nature":"outgoing"}');
INSERT INTO pattern VALUES ('job-fine','{phrase:job-fine}');
INSERT INTO slot_word VALUES
 ('phrase','job-fine','You finish with time to spare.','{}'),
 ('phrase','job-fine','You can take pride in that.','{}'),
 ('phrase','job-fine','It all comes together beautifully.','{"mood":"cheerful"}');
INSERT INTO pattern VALUES ('job-partial','{phrase:job-partial}');
INSERT INTO slot_word VALUES
 ('phrase','job-partial','You get most of it right. One part needs another go.','{}'),
 ('phrase','job-partial','It’ll do for now, though there’s a little left to put right.','{}'),
 ('phrase','job-partial','You spot a loose end just as you finish.','{"nature":"introverted"}');
INSERT INTO pattern VALUES ('job-slip','{phrase:job-slip}');
INSERT INTO slot_word VALUES
 ('phrase','job-slip','You’ll have to start that bit again.','{}'),
 ('phrase','job-slip','It takes a while to put things right.','{}'),
 ('phrase','job-slip','You lose the thread and have to go back.','{"mood":"weary"}');
INSERT INTO pattern VALUES ('job-saw','{phrase:job-saw} {who}.');
INSERT INTO slot_word VALUES
 ('phrase','job-saw','I saw a mistake at work today. It was','{}'),
 ('phrase','job-saw','I saw someone having a rough time at work. It was','{}');
INSERT INTO pattern VALUES ('job-heard','{phrase:job-heard}');
INSERT INTO slot_word VALUES
 ('phrase','job-heard','It happens. I hope it was easy to put right.','{}'),
 ('phrase','job-heard','I know what that’s like.','{}'),
 ('phrase','job-heard','I hope someone lent a hand.','{"nature":"warm"}');
INSERT INTO pattern VALUES ('job-sort','{phrase:job-sort} {ticket}. Before {split}, work left. After it, work right.');
INSERT INTO slot_word VALUES
 ('phrase','job-sort','Sort ticket','{}'),
 ('phrase','job-sort','Put away ticket','{}'),
 ('phrase','job-sort','File ticket','{"era":"present"}');
INSERT INTO pattern VALUES ('job-check','{phrase:job-check} Work check or work press?');
INSERT INTO slot_word VALUES
 ('phrase','job-check','Two labels look alike. A second look might help.','{}'),
 ('phrase','job-check','One detail doesn’t match the instructions.','{}'),
 ('phrase','job-check','There’s a mark you don’t recognise.','{"nature":"introverted"}');
INSERT INTO pattern VALUES ('job-press','{phrase:job-press} Work check or work press?');
INSERT INTO slot_word VALUES
 ('phrase','job-press','You’ve checked it twice already and time is short.','{}'),
 ('phrase','job-press','Everything matches. There’s more waiting behind you.','{}');
INSERT INTO pattern VALUES ('job-auto','{phrase:job-auto}');
INSERT INTO slot_word VALUES
 ('phrase','job-auto','You can always choose “let my character do it”.','{}'),
 ('phrase','job-auto','To leave the rest to your own judgement, type “let my character do it”.','{}');
INSERT INTO pattern VALUES ('job-serve','{phrase:job-serve}');
INSERT INTO slot_word VALUES
 ('phrase','job-serve','What can I help you find?','{}'),
 ('phrase','job-serve','What can I get you today?','{}'),
 ('phrase','job-serve','Good to see you. What do you need?','{"nature":"warm"}');
INSERT INTO pattern VALUES ('job-order','{phrase:job-order}');
INSERT INTO slot_word VALUES
 ('phrase','job-order','I’d like to see what you’ve got today.','{}'),
 ('phrase','job-order','I’m just looking, thanks.','{}'),
 ('phrase','job-order','I’m in a hurry. What’s ready now?','{"mood":"weary"}');
INSERT INTO pattern VALUES ('job-review','{phrase:job-review}');
INSERT INTO slot_word VALUES
 ('phrase','job-review','How am I getting on here?','{}'),
 ('phrase','job-review','What do you make of my work?','{}');
INSERT INTO pattern VALUES ('job-warn','{phrase:job-warn}');
INSERT INTO slot_word VALUES
 ('phrase','job-warn','I need you to take more care. Stick to the routine jobs for now.','{}'),
 ('phrase','job-warn','You’ve given me a few worries lately. Let’s get the basics right.','{}');
INSERT INTO pattern VALUES ('job-steady','{phrase:job-steady}');
INSERT INTO slot_word VALUES
 ('phrase','job-steady','You’re doing your share. Keep it up.','{}'),
 ('phrase','job-steady','I can count on you to get the day’s work done.','{}'),
 ('phrase','job-steady','I’m glad you’re here.','{"nature":"warm"}');
INSERT INTO pattern VALUES ('job-trusted','{phrase:job-trusted}');
INSERT INTO slot_word VALUES
 ('phrase','job-trusted','I trust you with the keys now. There’ll be a little extra in your pay.','{}'),
 ('phrase','job-trusted','You’ve earned a raise. I’ll leave the till in your hands.','{}'),
 ('phrase','job-trusted','I’ll pay you more from now on. You’ve earned my trust.','{"era":"historical"}');
INSERT INTO pattern VALUES ('job-refuse','{phrase:job-refuse}');
INSERT INTO slot_word VALUES
 ('phrase','job-refuse','“I remember what happened last time. I won’t serve you today.”','{}'),
 ('phrase','job-refuse','“You’ll have to take your business elsewhere for a while.”','{}'),
 ('phrase','job-refuse','“Out. I’ve had enough trouble here.”','{"nature":"prickly"}');
INSERT INTO pattern VALUES ('job-table-wait','{phrase:job-table-wait}');
INSERT INTO slot_word VALUES
 ('phrase','job-table-wait','The others are taking a break. Your place is safe.','{}'),
 ('phrase','job-table-wait','There’s a pause in play. You can pick up where you left off.','{}');

CREATE TABLE skill(id TEXT PRIMARY KEY,subject TEXT NOT NULL,stats TEXT NOT NULL CHECK(json_valid(stats)));
INSERT INTO skill VALUES
 ('making','making things','["coordination","strength"]'), ('serving','serving customers','["charm"]'),
 ('keeping','keeping records','["intellect"]'), ('carrying','carrying supplies','["strength"]'),
 ('watching','keeping watch','["perception"]'), ('tending','tending things','["coordination"]'),
 ('euchre','euchre','["intellect"]'), ('bridge','bridge','["intellect"]'), ('poker','poker','["intellect"]'),
 ('football','football','["coordination","strength"]'), ('cricket','cricket','["coordination","strength"]'),
 ('fighting','training','["strength"]'), ('bugs','finding bugs','["perception"]'),
 ('hide-and-seek','hide-and-seek','["perception","intellect"]'), ('marbles','marbles','["coordination"]'),
 ('skipping','skipping','["coordination"]'), ('hopscotch','hopscotch','["perception"]'),
 ('darts','darts','["coordination","perception"]'), ('skittles','skittles','["coordination"]'),
 ('chess','chess','["intellect"]'), ('draughts','draughts','["intellect"]'), ('tag','tag','["perception"]'),
 ('athletics','athletics','["strength"]'), ('rugby','rugby','["strength"]'),
 ('yo-yo','yo-yo tricks','["coordination"]'), ('music','music','["coordination"]'),
 ('dancing','dancing','["coordination"]'), ('whittling','whittling','["coordination"]'),
 ('painting','painting','["coordination"]'), ('controls','getting around town','["intellect"]');
INSERT INTO pattern SELECT 'skill-data',json_group_object(id,json_object('Subject',subject,'Stats',json(stats))) FROM skill;
