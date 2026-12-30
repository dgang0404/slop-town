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
INSERT INTO pattern VALUES ('fail-job-here','{phrase:fail-job-here}');
INSERT INTO slot_word VALUES
 ('phrase','fail-job-here','You already work here.','{}'),
 ('phrase','fail-job-here','You already have a job here.','{}');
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
INSERT INTO pattern VALUES ('job-accept','{phrase:job-accept} The job is yours — {role}. Type shift to check your hours.”');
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
 ('phrase','job-end','Your shift is done for today.','{}'),
 ('phrase','job-end','Your time here is your own again.','{"mood":"weary"}');
INSERT INTO pattern VALUES ('job-early','{phrase:job-early} {start}.'),('job-elsewhere','{phrase:job-elsewhere}');
INSERT INTO slot_word VALUES
 ('phrase','job-early','You’re early. Your shift starts at','{}'),
 ('phrase','job-early','You aren’t due to start until','{}'),
 ('phrase','job-early','There’s time yet. You start at','{"mood":"cheerful"}'),
 ('phrase','job-elsewhere','You’re due at work, and this isn’t the place. Type go to work to set off.','{}'),
 ('phrase','job-elsewhere','Your shift has started without you. Type go to work to set off.','{}');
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
 ('phrase','job-slip','You’ll have to start that bit again.','{}'),('phrase','job-slip','Oops. You lose your place and start that bit again.','{}'),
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
INSERT INTO pattern VALUES ('job-ask','{phrase:job-ask} {subject}?');
INSERT INTO slot_word VALUES
 ('phrase','job-ask','Could you explain','{}'),
 ('phrase','job-ask','What should I know about','{}'),
 ('phrase','job-ask','Could you tell me a little about','{"nature":"introverted"}');
INSERT INTO pattern VALUES ('job-repeat','{phrase:job-repeat} about {subject}?');
INSERT INTO slot_word VALUES
 ('phrase','job-repeat','Could you go over that again','{}'),
 ('phrase','job-repeat','Remind me what you said','{}');
INSERT INTO pattern VALUES ('job-stranger','{phrase:job-stranger}');
INSERT INTO slot_word VALUES
 ('phrase','job-stranger','I’d rather we knew each other a bit better first.','{}'),
 ('phrase','job-stranger','I don’t usually teach people I barely know.','{}'),
 ('phrase','job-stranger','Ask someone else for now.','{"nature":"prickly"}');
INSERT INTO pattern VALUES ('job-busy','{phrase:job-busy}');
INSERT INTO slot_word VALUES
 ('phrase','job-busy','I’m busy just now. Catch me when I’m done.','{}'),
 ('phrase','job-busy','Could you come back a bit later?','{}'),
 ('phrase','job-busy','Give me a moment to finish up first.','{"mood":"weary"}');
INSERT INTO pattern VALUES ('job-limit','{phrase:job-limit}');
INSERT INTO slot_word VALUES
 ('phrase','job-limit','That’s as far as I’ve got myself.','{}'),
 ('phrase','job-limit','You’ll want someone more experienced for the next bit.','{}');
INSERT INTO pattern VALUES ('job-plain','{phrase:job-plain}');
INSERT INTO slot_word VALUES
 ('phrase','job-plain','Here’s how I do it.','{}'),
 ('phrase','job-plain','Let’s take it a step at a time.','{}');
INSERT INTO pattern VALUES ('job-warm','{phrase:job-warm}');
INSERT INTO slot_word VALUES
 ('phrase','job-warm','I’d be happy to help.','{}'),
 ('phrase','job-warm','Of course. Let’s go through it together.','{}'),
 ('phrase','job-warm','Glad you asked!','{"nature":"warm"}');
INSERT INTO pattern VALUES ('job-prickly','{phrase:job-prickly}');
INSERT INTO slot_word VALUES
 ('phrase','job-prickly','Pay attention.','{}'),
 ('phrase','job-prickly','All right, listen carefully.','{}'),
 ('phrase','job-prickly','I’ll keep it short.','{"nature":"prickly"}');

CREATE TABLE how_to(subject TEXT REFERENCES skill(id),step INTEGER,depth INTEGER,rule TEXT,words TEXT,PRIMARY KEY(subject,step));
CREATE TABLE how_to_voice(nature TEXT PRIMARY KEY,opener TEXT);
INSERT INTO how_to_voice VALUES ('plain','job-plain'),('warm','job-warm'),('prickly','job-prickly');
INSERT INTO pattern VALUES ('job-teach-making-station','{phrase:job-teach-making-station}');
INSERT INTO slot_word VALUES
 ('phrase','job-teach-making-station','Stand close to the equipment before you start.','{}'),
 ('phrase','job-teach-making-station','Come right up to the station first.','{}');
INSERT INTO how_to VALUES ('making',1,1,'station','job-teach-making-station');
INSERT INTO pattern VALUES ('job-teach-making-work','{phrase:job-teach-making-work}');
INSERT INTO slot_word VALUES
 ('phrase','job-teach-making-work','You can get on with the job by saying work.','{}'),
 ('phrase','job-teach-making-work','Say work and you’ll get started.','{}');
INSERT INTO how_to VALUES ('making',2,1,'work','job-teach-making-work');
INSERT INTO pattern VALUES ('job-teach-making-rest','{phrase:job-teach-making-rest}');
INSERT INTO slot_word VALUES
 ('phrase','job-teach-making-rest','Give your hands a rest between attempts.','{}'),
 ('phrase','job-teach-making-rest','Leave a gap before practising again.','{}');
INSERT INTO how_to VALUES ('making',3,3,'rest','job-teach-making-rest');
INSERT INTO pattern VALUES ('job-teach-making-effort','{phrase:job-teach-making-effort}');
INSERT INTO slot_word VALUES
 ('phrase','job-teach-making-effort','Extra effort can help, but it tires you out.','{}'),
 ('phrase','job-teach-making-effort','You can push harder if you have the energy.','{}');
INSERT INTO how_to VALUES ('making',4,3,'effort','job-teach-making-effort');
INSERT INTO pattern VALUES ('job-teach-making-practice','{phrase:job-teach-making-practice}');
INSERT INTO slot_word VALUES
 ('phrase','job-teach-making-practice','Keep coming back to it and your hands will learn.','{}'),
 ('phrase','job-teach-making-practice','Practise regularly and the work gets easier.','{}');
INSERT INTO how_to VALUES ('making',5,5,'practice','job-teach-making-practice');
INSERT INTO pattern VALUES ('job-teach-making-condition','{phrase:job-teach-making-condition}');
INSERT INTO slot_word VALUES
 ('phrase','job-teach-making-condition','Eat before a long stretch of work.','{}'),
 ('phrase','job-teach-making-condition','It’s harder to do fine work on an empty stomach.','{}');
INSERT INTO how_to VALUES ('making',6,5,'condition','job-teach-making-condition');
INSERT INTO pattern VALUES ('job-teach-serving-customer','{phrase:job-teach-serving-customer}');
INSERT INTO slot_word VALUES
 ('phrase','job-teach-serving-customer','Look for someone waiting at the counter.','{}'),
 ('phrase','job-teach-serving-customer','See who’s come in before you start.','{}');
INSERT INTO how_to VALUES ('serving',1,1,'customer','job-teach-serving-customer');
INSERT INTO pattern VALUES ('job-teach-serving-talk','{phrase:job-teach-serving-talk}');
INSERT INTO slot_word VALUES
 ('phrase','job-teach-serving-talk','Ask what they need and listen to their answer.','{}'),
 ('phrase','job-teach-serving-talk','Talk to them just as you would on the street.','{}');
INSERT INTO how_to VALUES ('serving',2,1,'talk','job-teach-serving-talk');
INSERT INTO pattern VALUES ('job-teach-carrying-load','{phrase:job-teach-carrying-load}');
INSERT INTO slot_word VALUES
 ('phrase','job-teach-carrying-load','Check you can lift the load.','{}'),
 ('phrase','job-teach-carrying-load','You need to be strong enough to carry it.','{}');
INSERT INTO how_to VALUES ('carrying',1,1,'load','job-teach-carrying-load');
INSERT INTO pattern VALUES ('job-teach-carrying-delivery','{phrase:job-teach-carrying-delivery}');
INSERT INTO slot_word VALUES
 ('phrase','job-teach-carrying-delivery','Take supplies to the place that needs them.','{}'),
 ('phrase','job-teach-carrying-delivery','Make sure the goods reach the right door.','{}');
INSERT INTO how_to VALUES ('carrying',2,1,'delivery','job-teach-carrying-delivery');
INSERT INTO pattern VALUES ('job-teach-watching-watch','{phrase:job-teach-watching-watch}');
INSERT INTO slot_word VALUES
 ('phrase','job-teach-watching-watch','Start by finding your post.','{}'),
 ('phrase','job-teach-watching-watch','Get to your station first.','{}');
INSERT INTO how_to VALUES ('watching',1,1,'watch','job-teach-watching-watch');
INSERT INTO pattern VALUES ('job-teach-watching-notice','{phrase:job-teach-watching-notice}');
INSERT INTO slot_word VALUES
 ('phrase','job-teach-watching-notice','Pay attention to what’s in sight.','{}'),
 ('phrase','job-teach-watching-notice','Keep an eye on what’s happening nearby.','{}');
INSERT INTO how_to VALUES ('watching',2,1,'notice','job-teach-watching-notice');
INSERT INTO pattern VALUES ('job-teach-keeping-desk','{phrase:job-teach-keeping-desk}');
INSERT INTO slot_word VALUES
 ('phrase','job-teach-keeping-desk','Do the paperwork at the desk.','{}'),
 ('phrase','job-teach-keeping-desk','Stand by the desk to begin.','{}');
INSERT INTO how_to VALUES ('keeping',1,1,'desk','job-teach-keeping-desk');
INSERT INTO pattern VALUES ('job-teach-keeping-sorting','{phrase:job-teach-keeping-sorting}');
INSERT INTO slot_word VALUES
 ('phrase','job-teach-keeping-sorting','Earlier tickets go to the left.','{}'),
 ('phrase','job-teach-keeping-sorting','Put a ticket on the right if it comes later.','{}');
INSERT INTO how_to VALUES ('keeping',2,1,'sorting','job-teach-keeping-sorting');
INSERT INTO pattern VALUES ('job-teach-tending-station','{phrase:job-teach-tending-station}');
INSERT INTO slot_word VALUES
 ('phrase','job-teach-tending-station','Start at your station.','{}'),
 ('phrase','job-teach-tending-station','Come close enough to see what needs doing.','{}');
INSERT INTO how_to VALUES ('tending',1,1,'station','job-teach-tending-station');
INSERT INTO pattern VALUES ('job-teach-tending-practice','{phrase:job-teach-tending-practice}');
INSERT INTO slot_word VALUES
 ('phrase','job-teach-tending-practice','Keep practising, with a rest between sessions.','{}'),
 ('phrase','job-teach-tending-practice','Take a breather before you practise again.','{}');
INSERT INTO how_to VALUES ('tending',2,1,'practice','job-teach-tending-practice');
INSERT INTO pattern VALUES ('job-teach-euchre-partners','{phrase:job-teach-euchre-partners}');
INSERT INTO slot_word VALUES
 ('phrase','job-teach-euchre-partners','Your partner sits opposite you.','{}'),
 ('phrase','job-teach-euchre-partners','You and the player across from you are a team.','{}');
INSERT INTO how_to VALUES ('euchre',1,1,'partners','job-teach-euchre-partners');
INSERT INTO pattern VALUES ('job-teach-euchre-trump','{phrase:job-teach-euchre-trump}');
INSERT INTO slot_word VALUES
 ('phrase','job-teach-euchre-trump','You can choose trump or pass.','{}'),
 ('phrase','job-teach-euchre-trump','When it’s your call, pick trump or pass.','{}');
INSERT INTO how_to VALUES ('euchre',2,1,'trump','job-teach-euchre-trump');
INSERT INTO pattern VALUES ('job-teach-euchre-follow','{phrase:job-teach-euchre-follow}');
INSERT INTO slot_word VALUES
 ('phrase','job-teach-euchre-follow','Follow the suit led if you can.','{}'),
 ('phrase','job-teach-euchre-follow','If you hold the suit that was led, play it.','{}');
INSERT INTO how_to VALUES ('euchre',3,3,'follow','job-teach-euchre-follow');
INSERT INTO pattern VALUES ('job-teach-euchre-right','{phrase:job-teach-euchre-right}');
INSERT INTO slot_word VALUES
 ('phrase','job-teach-euchre-right','The jack of trump beats everything.','{}'),
 ('phrase','job-teach-euchre-right','Nothing beats the jack of the trump suit.','{}');
INSERT INTO how_to VALUES ('euchre',4,3,'right','job-teach-euchre-right');
INSERT INTO pattern VALUES ('job-teach-euchre-left','{phrase:job-teach-euchre-left}');
INSERT INTO slot_word VALUES
 ('phrase','job-teach-euchre-left','The other jack of that colour counts as trump too.','{}'),
 ('phrase','job-teach-euchre-left','Treat the other jack of the same colour as trump.','{}');
INSERT INTO how_to VALUES ('euchre',5,5,'left','job-teach-euchre-left');
INSERT INTO pattern VALUES ('job-teach-euchre-alone','{phrase:job-teach-euchre-alone}');
INSERT INTO slot_word VALUES
 ('phrase','job-teach-euchre-alone','You can try a hand without your partner.','{}'),
 ('phrase','job-teach-euchre-alone','Going alone means your partner sits the hand out.','{}');
INSERT INTO how_to VALUES ('euchre',6,5,'alone','job-teach-euchre-alone');
INSERT INTO pattern VALUES ('job-teach-football-pitch','{phrase:job-teach-football-pitch}');
INSERT INTO slot_word VALUES
 ('phrase','job-teach-football-pitch','Find a pitch with room to play.','{}'),
 ('phrase','job-teach-football-pitch','Start where there’s space for a kickabout.','{}');
INSERT INTO how_to VALUES ('football',1,1,'pitch','job-teach-football-pitch');
INSERT INTO pattern VALUES ('job-teach-football-team','{phrase:job-teach-football-team}');
INSERT INTO slot_word VALUES
 ('phrase','job-teach-football-team','You’ll need other people willing to join you.','{}'),
 ('phrase','job-teach-football-team','Ask people nearby if they want a game.','{}');
INSERT INTO how_to VALUES ('football',2,1,'team','job-teach-football-team');
INSERT INTO pattern VALUES ('job-teach-football-passing','{phrase:job-teach-football-passing}');
INSERT INTO slot_word VALUES
 ('phrase','job-teach-football-passing','Pass to a teammate to keep the ball moving.','{}'),
 ('phrase','job-teach-football-passing','You can pass instead of trying a shot.','{}');
INSERT INTO how_to VALUES ('football',3,3,'passing','job-teach-football-passing');
INSERT INTO pattern VALUES ('job-teach-football-shot','{phrase:job-teach-football-shot}');
INSERT INTO slot_word VALUES
 ('phrase','job-teach-football-shot','A shot gives you a chance at goal.','{}'),
 ('phrase','job-teach-football-shot','Shoot when you’re ready to try for a goal.','{}');
INSERT INTO how_to VALUES ('football',4,3,'shot','job-teach-football-shot');
INSERT INTO pattern VALUES ('job-teach-football-practice','{phrase:job-teach-football-practice}');
INSERT INTO slot_word VALUES
 ('phrase','job-teach-football-practice','Finish games to improve your touch.','{}'),
 ('phrase','job-teach-football-practice','Playing games through gives you practice.','{}');
INSERT INTO how_to VALUES ('football',5,5,'practice','job-teach-football-practice');
INSERT INTO pattern VALUES ('job-teach-football-energy','{phrase:job-teach-football-energy}');
INSERT INTO slot_word VALUES
 ('phrase','job-teach-football-energy','Save some energy for later in the match.','{}'),
 ('phrase','job-teach-football-energy','You’ll play better if you’ve had some rest.','{}');
INSERT INTO how_to VALUES ('football',6,5,'energy','job-teach-football-energy');
INSERT INTO pattern VALUES ('job-teach-darts-aim','{phrase:job-teach-darts-aim}');
INSERT INTO slot_word VALUES
 ('phrase','job-teach-darts-aim','You get three darts in a visit.','{}'),
 ('phrase','job-teach-darts-aim','You can throw up to three times.','{}');
INSERT INTO how_to VALUES ('darts',1,1,'aim','job-teach-darts-aim');
INSERT INTO pattern VALUES ('job-teach-darts-finish','{phrase:job-teach-darts-finish}');
INSERT INTO slot_word VALUES
 ('phrase','job-teach-darts-finish','Aim to finish on exactly zero.','{}'),
 ('phrase','job-teach-darts-finish','Leave yourself a score you can hit exactly.','{}');
INSERT INTO how_to VALUES ('darts',2,1,'finish','job-teach-darts-finish');
INSERT INTO pattern VALUES ('job-teach-cricket-field','{phrase:job-teach-cricket-field}');
INSERT INTO slot_word VALUES
 ('phrase','job-teach-cricket-field','Go out to the field first.','{}'),
 ('phrase','job-teach-cricket-field','Start on the field.','{}');
INSERT INTO how_to VALUES ('cricket',1,1,'field','job-teach-cricket-field');
INSERT INTO pattern VALUES ('job-teach-cricket-sides','{phrase:job-teach-cricket-sides}');
INSERT INTO slot_word VALUES
 ('phrase','job-teach-cricket-sides','You need players on both sides.','{}'),
 ('phrase','job-teach-cricket-sides','Get two sides together to play.','{}');
INSERT INTO how_to VALUES ('cricket',2,1,'sides','job-teach-cricket-sides');
INSERT INTO pattern VALUES ('job-teach-bridge-partners','{phrase:job-teach-bridge-partners}');
INSERT INTO slot_word VALUES
 ('phrase','job-teach-bridge-partners','Your partner sits opposite you.','{}'),
 ('phrase','job-teach-bridge-partners','The player across the table is on your side.','{}');
INSERT INTO how_to VALUES ('bridge',1,1,'partners','job-teach-bridge-partners');
INSERT INTO pattern VALUES ('job-teach-bridge-bid','{phrase:job-teach-bridge-bid}');
INSERT INTO slot_word VALUES
 ('phrase','job-teach-bridge-bid','Bid for the contract or pass.','{}'),
 ('phrase','job-teach-bridge-bid','If you don’t want to bid, pass.','{}');
INSERT INTO how_to VALUES ('bridge',2,1,'bid','job-teach-bridge-bid');
INSERT INTO pattern VALUES ('job-teach-poker-stake','{phrase:job-teach-poker-stake}');
INSERT INTO slot_word VALUES
 ('phrase','job-teach-poker-stake','Only stake money you can afford to lose.','{}'),
 ('phrase','job-teach-poker-stake','You need money to put in the pot.','{}');
INSERT INTO how_to VALUES ('poker',1,1,'stake','job-teach-poker-stake');
INSERT INTO pattern VALUES ('job-teach-poker-fold','{phrase:job-teach-poker-fold}');
INSERT INTO slot_word VALUES
 ('phrase','job-teach-poker-fold','You can fold to leave the hand.','{}'),
 ('phrase','job-teach-poker-fold','Fold if you want to sit out the rest of this hand.','{}');
INSERT INTO how_to VALUES ('poker',2,1,'fold','job-teach-poker-fold');
INSERT INTO pattern VALUES ('job-teach-controls-walk','{phrase:job-teach-controls-walk}');
INSERT INTO slot_word VALUES
 ('phrase','job-teach-controls-walk','Type walk to followed by the name of a place or person.','{}'),
 ('phrase','job-teach-controls-walk','Use walk to and the name of the person or place you want.','{}');
INSERT INTO how_to VALUES ('controls',1,1,'walk','job-teach-controls-walk');
INSERT INTO pattern VALUES ('job-teach-controls-talk','{phrase:job-teach-controls-talk}');
INSERT INTO slot_word VALUES
 ('phrase','job-teach-controls-talk','Use talk to followed by their name.','{}'),
 ('phrase','job-teach-controls-talk','Say talk to and the person’s name to start a conversation.','{}');
INSERT INTO how_to VALUES ('controls',2,1,'talk','job-teach-controls-talk');
INSERT INTO pattern VALUES ('job-teach-controls-menu','{phrase:job-teach-controls-menu}');
INSERT INTO slot_word VALUES
 ('phrase','job-teach-controls-menu','Use the arrow keys to move through the choices.','{}'),
 ('phrase','job-teach-controls-menu','Move up or down the menu with the arrows.','{}');
INSERT INTO how_to VALUES ('controls',3,3,'menu','job-teach-controls-menu');
INSERT INTO pattern VALUES ('job-teach-controls-enter','{phrase:job-teach-controls-enter}');
INSERT INTO slot_word VALUES
 ('phrase','job-teach-controls-enter','Press Enter to choose.','{}'),
 ('phrase','job-teach-controls-enter','Enter takes the choice you’re on.','{}');
INSERT INTO how_to VALUES ('controls',4,3,'enter','job-teach-controls-enter');
INSERT INTO pattern VALUES ('job-teach-controls-work','{phrase:job-teach-controls-work}');
INSERT INTO slot_word VALUES
 ('phrase','job-teach-controls-work','At your station, type work.','{}'),
 ('phrase','job-teach-controls-work','Use work when you’re at your station.','{}');
INSERT INTO how_to VALUES ('controls',5,5,'work','job-teach-controls-work');
INSERT INTO pattern VALUES ('job-teach-controls-help','{phrase:job-teach-controls-help}');
INSERT INTO slot_word VALUES
 ('phrase','job-teach-controls-help','Type help to see more commands.','{}'),
 ('phrase','job-teach-controls-help','You can always type help for a reminder.','{}');
INSERT INTO how_to VALUES ('controls',6,5,'help','job-teach-controls-help');

INSERT INTO pattern SELECT 'teaching-data',json_group_object(subject,json(lessons)) FROM
 (SELECT subject,json_group_array(json_object('Line',words,'Depth',depth,'Rule',rule)) lessons FROM
 (SELECT * FROM how_to ORDER BY subject,step) GROUP BY subject);
INSERT INTO pattern SELECT 'teaching-voices',json_group_object(nature,opener) FROM how_to_voice;
INSERT INTO pattern VALUES ('job-show','{phrase:job-show} — {subject}?');
INSERT INTO slot_word VALUES
 ('phrase','job-show','Could you show me how it’s done','{}'),
 ('phrase','job-show','Can we try it together','{}');
INSERT INTO pattern VALUES ('job-watch','{phrase:job-watch}');
INSERT INTO slot_word VALUES
 ('phrase','job-watch','Watch my hands, then you try.','{}'),
 ('phrase','job-watch','Let me go first. You can have the next turn.','{}'),
 ('phrase','job-watch','Take your time. I’ll go through it with you.','{"nature":"warm"}');
INSERT INTO pattern VALUES ('job-hello','{who} says, {phrase:job-hello} Type “mentor” to be reminded who to ask.');
INSERT INTO slot_word VALUES
 ('phrase','job-hello','“Hello! If you want a hand, just ask.”','{}'),
 ('phrase','job-hello','“Good morning. I’m happy to show you round if you like.”','{}'),
 ('phrase','job-hello','“Glad you’re here. Ask me anything.”','{"nature":"warm"}');
INSERT INTO pattern VALUES ('job-earned','{who} {phrase:job-earned} {subject}.');
INSERT INTO slot_word VALUES
 ('phrase','job-earned','can help you practise','{}'),
 ('phrase','job-earned','has been teaching you about','{}');
INSERT INTO pattern VALUES ('job-no-guide','{phrase:job-no-guide}');
INSERT INTO slot_word VALUES
 ('phrase','job-no-guide','You haven’t found a mentor yet.','{}'),
 ('phrase','job-no-guide','Nobody’s taken you under their wing yet.','{}');
INSERT INTO pattern VALUES ('job-tip','{who} says, {phrase:job-tip}');
INSERT INTO slot_word VALUES
 ('phrase','job-tip','“Take it a step at a time. Check the first bit before you move on.”','{}'),
 ('phrase','job-tip','“Start with the part you know. You can check the rest as you go.”','{}');
INSERT INTO pattern VALUES ('job-praise','{who} says, {phrase:job-praise}');
INSERT INTO slot_word VALUES
 ('phrase','job-praise','“That’s nicely done!”','{}'),('phrase','job-praise','“Well done!”','{}'),('phrase','job-praise','“Well done, you. That was spot on.”','{}'),
 ('phrase','job-praise','“You’ve got the hang of it.”','{}'),
 ('phrase','job-praise','“That was a pleasure to watch.”','{"nature":"warm"}');
INSERT INTO pattern VALUES ('job-rusty','{who} says, {phrase:job-rusty}');
INSERT INTO slot_word VALUES
 ('phrase','job-rusty','“It’s been a while. Take your time.”','{}'),
 ('phrase','job-rusty','“A bit out of practice? Start slowly.”','{}');
INSERT INTO pattern VALUES ('job-refer','{phrase:job-refer} {who}.');
INSERT INTO slot_word VALUES
 ('phrase','job-refer','I’d ask','{}'),
 ('phrase','job-refer','I’m still learning that myself. Try asking','{}');
INSERT INTO pattern VALUES ('job-teach','{phrase:job-teach} {subject}.');
INSERT INTO slot_word VALUES
 ('phrase','job-teach','Let me explain','{}'),
 ('phrase','job-teach','Here’s what I know about','{}');
INSERT INTO pattern VALUES ('job-decline-lesson','{phrase:job-decline-lesson}');
INSERT INTO slot_word VALUES
 ('phrase','job-decline-lesson','I haven’t got time just now.','{}'),
 ('phrase','job-decline-lesson','Can we do that another day?','{}');
INSERT INTO pattern VALUES ('job-later','{phrase:job-later}');
INSERT INTO slot_word VALUES
 ('phrase','job-later','All right. Another time, then.','{}'),
 ('phrase','job-later','No hurry. Thanks anyway.','{}');
INSERT INTO pattern VALUES ('job-thanks','{phrase:job-thanks}');
INSERT INTO slot_word VALUES
 ('phrase','job-thanks','That makes sense. I’ll give it a try.','{}'),
 ('phrase','job-thanks','Thanks. That clears things up.','{}'),
 ('phrase','job-thanks','I’ll practise that. Thank you!','{"nature":"warm"}');
INSERT INTO pattern VALUES ('job-start','{phrase:job-start} {activity}.');
INSERT INTO slot_word VALUES
 ('phrase','job-start','You make a start on','{}'),
 ('phrase','job-start','You settle down to','{}');
INSERT INTO pattern VALUES ('job-carry','{phrase:job-carry}');
INSERT INTO slot_word VALUES
 ('phrase','job-carry','You keep at it.','{}'),
 ('phrase','job-carry','You carry on.','{}'),
 ('phrase','job-carry','You enjoy the quiet.','{"nature":"introverted"}');
INSERT INTO pattern VALUES ('job-finish','{phrase:job-finish}');
INSERT INTO slot_word VALUES
 ('phrase','job-finish','You finish up.','{}'),
 ('phrase','job-finish','That’s it for now.','{}');
INSERT INTO pattern VALUES ('job-roster','{phrase:job-roster} from {start} to {end} today — {role}.');
INSERT INTO slot_word VALUES
 ('phrase','job-roster','You’re due','{}'),
 ('phrase','job-roster','You’re on duty','{}'),
 ('phrase','job-roster','You’re on the rota','{"era":"present"}');
INSERT INTO pattern VALUES ('job-free-day','{phrase:job-free-day}');
INSERT INTO slot_word VALUES
 ('phrase','job-free-day','You’ve got today off.','{}'),
 ('phrase','job-free-day','There’s no shift for you today.','{}'),
 ('phrase','job-free-day','You’ve got a little time to yourself today.','{"nature":"introverted"}');
INSERT INTO pattern VALUES ('job-seeking','{phrase:job-seeking}');
INSERT INTO slot_word VALUES
 ('phrase','job-seeking','You’re between jobs. Try asking for work at a shop.','{}'),
 ('phrase','job-seeking','You have no shifts yet. You can apply for work at a workplace.','{}'),
 ('phrase','job-seeking','You’re free to ask around for work.','{"nature":"outgoing"}');
