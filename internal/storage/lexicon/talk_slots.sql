-- SPDX-License-Identifier: GPL-3.0-or-later
-- Slots for lines that used to be fixed (richer words, rich talk items 2 and 3, 22 December 2026).
-- Some lists nest a slot of their own.
INSERT INTO pattern VALUES
 ('words-t_lately','lately|these days|this week|of late|recently|since I saw you last|this past while|the last few days|since we last spoke|this month|in a while|the last week or so|just lately|all week|the past day or two|since Sunday|these last weeks|since spring|this past fortnight|over the last few days|since then|this past week|in recent days|these last few days|this spring|this winter|this summer|this autumn|in the past month|the last little while|since last week'),
 ('words-t_seen','seen|noticed|spotted|heard|come across|picked up|got wind of|caught|spied|glimpsed|happened on|met|run into|bumped into|laid eyes on|clocked|chanced on|found|stumbled on|noticed lately|heard of|come upon|met with|run across|picked out|seen today|heard tell of'),
 ('words-t_about','around here|about the place|round here|in town|on your travels|out and about|in these parts|on your rounds|down your way|on the street|about town|on your way|in the square|near the market|at work|on the green|this side of town|down by the water|on the way here|by the shops|up the road|at the end of the street|round the corner|round the square|up the lane|down the street|near the river|about town today'),
 ('words-t_take_care','Take care|Mind how you go|Look after yourself|See you {~t_soon}|Go well|Don''t work too hard|Have a {~t_good} day|Look after yourself, now|Keep well|All the best|Mind the {~t_weather}|Enjoy the rest of your day|Cheerio for now|Keep your chin up|Stay well|Take it easy|Mind yourself|Be good|Keep warm|Look after you|Safe home|Go carefully|Mind the step|Have a {~t_good} evening|Chin up|Take care, now|Be well|Mind yourself out there'),
 ('words-t_soon','soon|later|around|tomorrow, I expect|before long|in a bit|next time|on the way back|again soon|before you know it|soon enough|shortly|in a while|another day|at the market|by and by|in the morning|next week|this evening|later on|round the way|soon, I hope|before too long|in a day or so|next time round|later today|by the weekend|some day soon|another time'),
 ('words-t_good','good|lovely|nice|quiet|grand|peaceful|calm|restful|pleasant|gentle|bright|merry|cosy|fine|sunny|cheerful|lucky|splendid|happy|smashing|grand old|lovely, sunny|peaceful, quiet|relaxing|glorious|nice, easy|good, long|jolly|calm, gentle|wonderful'),
 ('words-t_happens','It happens to everyone|We all have {~t_days} like that|It''s not the end of the world|Anyone could have done the same|Tomorrow''s another day|You did your best|Nobody''s perfect|It''ll be forgotten by {~t_soon_day}|Worse things happen|We''ve all been there|Don''t let it weigh on you|It wasn''t your fault|Everyone slips up now and then|These things happen|It''s only natural|It''s how we learn|Don''t be so hard on yourself|No harm done|Happens to the best of us|Shake it off|Let it go|It''ll come right|We all slip|Plenty of time to put it right|Nobody will remember it|It''s all right|Don''t worry about it|Easily done|Never mind|No one''s counting|You''ll do better next time|We all do it|It''s nothing|Forget about it'),
 ('words-t_days','days|weeks|mornings|moments|evenings|afternoons|times|spells|nights|stretches|seasons|patches|turns|hours|bits|bad spells|bad days|rough spells|off days|grey days|odd days|long days|tough weeks|dark days|dull days|slow days|bad weeks|ups and downs|off moments|rainy days|heavy days'),
 ('words-t_busy','Keeping busy|Plenty to keep me going|Never a dull moment|Run off my feet, but {~t_happy}|Can''t grumble|Busy as ever|Up to my eyes, but {~t_happy}|Always something on|Never a minute to myself|Rushed off my feet|Plenty on my plate|Busy, but {~t_happy}|Barely sat down all day|Busy, busy|Plenty to do|Work never stops|On the go all day|Lots on, but {~t_happy}|No rest for the wicked|Up and down all day|Keeping my hands full|Busier than I''d like|Can''t sit still|Always on the move|Never stopped, but {~t_happy}|Up to my neck in it|Run ragged|On the go|Never a moment|Plenty to do, but {~t_happy}'),
 ('words-t_happy','happy|I don''t mind|it suits me|I like it that way|I''d not have it any other way|it keeps me out of mischief|it''s good for me|glad of it|quite content|it keeps me well|I''m grateful|I''d be lost without it|I enjoy it|no complaints|it''s good for the soul|pleased as punch|it passes the time|happy enough|it keeps me young|I''m quite happy|it suits me fine|I wouldn''t change it|I''m content|I love it|that''s how I like it|it''s all good|I can''t complain|I''m glad|it''s the way I like it|I''m fine with it|it keeps me busy'),
 ('words-t_thanks_ask','thanks for asking|thank you for asking|it''s kind of you to ask|all the better for seeing you|thanks for wondering|good of you to ask|nice of you to wonder|thanks for thinking of me|ta for asking|kind of you|thanks for asking, really|lovely of you to ask|sweet of you to ask|thank you kindly|good of you to wonder|you''re kind to ask|thanks for that|nice of you|ta very much|much obliged|cheers for asking|thank you for that|kind of you, really|thanks ever so|lovely of you|that''s kind|thank you, love|thanks, truly|cheers, love|ta for that'),
 ('words-t_movement','movement|a flicker of wings|anything stirring|a twitch in the hedges|a flash of fur or feather|any sign of life|a rustle in the leaves|something small darting about|a shape on the wall|a bird on a branch|a quick hop in the grass|wings overhead|something scurrying|a tail vanishing round the corner|eyes in the hedge|a shiver of leaves|a shadow on the path|a ripple in the puddle|a small shape on the fence|something rummaging|a feather drifting down|footprints in the mud|a whisker|a twitch|a tail|a beak|a scuttle|a hop|a wing|a scurry|a flutter|a rustle|a dart'),
 ('words-t_no_animal','No wild animal comes into view|Nothing stirs|Not a feather or a whisker|The street is still|Whatever lives here is keeping out of sight|Not a creature shows itself|Only the wind moves the leaves|You see nothing but a curious cat, and then not even that|Everything''s gone to ground|Not so much as a sparrow|Whatever was here has gone|It''s all quiet|Nothing comes|The hedge stays still|Not a bird sings|No creature stirs|The lane is empty|It''s all quiet for now|Only the leaves move|You wait, but nothing comes|The air is still|No paw, no wing|Everything is hiding|Silence, except the wind|Nothing at all|All is still|Not a thing|Quiet as a mouse|Nothing moves|No sign of life|Empty and still|Nothing shows|Still nothing'),
 ('words-t_soon_day','tomorrow|next week|the weekend|Sunday|tea time|Monday|Friday|the end of the week|morning|supper|next month|the market day|the next fair|lunchtime|bedtime|Saturday|the weekend after|Tuesday|Wednesday|Thursday|Saturday morning|next Sunday|the end of the month|tomorrow night|the holidays|the spring|the summer|the fair|the next full moon|harvest time|the new year|dinnertime'),
 ('words-t_weather','weather|wind|rain|cold|puddles|frost|ice|mud|fog|sun|wet|drizzle|heat|chill|snow|gale|damp|wind today|cold out there|rain later|ice on the path|puddles out there|weather out there|storm|slush|hail|black ice|thaw|sleet|breeze|heatwave'),
 -- Keeping back what you know of someone, asked (talk_topics.go, rich talk step 2).
 ('words-answer_refuse','I''d rather not say.|That''s not mine to tell.|I''ll keep that to myself, if it''s all the same.|Best you ask {name} yourself.'),
 ('words-answer_dodge','I couldn''t really say.|Can''t say I know much.|I wouldn''t know, honestly.|Oh, I couldn''t tell you.'),
 ('words-answer_ask_back','Why do you want to know?|What''s it to you?|Why, what have you heard?|Why do you ask?'),
 ('words-answer_change','Never mind {name}. How are you keeping?|Oh, let''s not. Have you been busy?|Never mind all that. What brings you out?|Let''s talk about something nicer.'),
 -- A question kept in mind and come back to (follow_ups.go, rich talk step 3).
 ('words-ask_again','Did you ever hear any more about {name}?|Any news of {name} since?|Did you find out anything about {name}?|I asked you about {name} the other day. Anything since?|Heard anything about {name} yet?'),
 ('words-follow_back','You asked me about {name}.|You were asking about {name}, weren''t you?|About {name}, since you asked:|I''ve heard something about {name}, since you asked.|Remember you asked about {name}?'),
 ('words-follow_thanks','Thanks for telling me.|Oh, good to know.|Thank you, I''d wondered.|So that''s how it is. Thanks.|I''m glad you remembered.'),
 -- A meeting promised (promises.go, rich talk step 3).
 ('words-promise_meet','I''ll meet you back here at {when}.|Meet me here again at {when}?|I''ll be back here at {when}. Will you?|Let''s meet here at {when}. I promise I''ll come.|Same spot at {when}? I''ll be here.'),
 ('words-promise_yes','All right. I''ll be here.|Yes, I''ll come.|I''ll be here, then.|Go on, then. I''ll see you here.|You''re on.'),
 ('words-promise_no','Not today, I''m afraid.|I can''t promise that.|Better not. I don''t know where I''ll be.|Another time, perhaps.|I''d only let you down.'),
 ('promise-kept','{who} is here, as promised.'),
 ('promise-broken','You waited, but {who} didn''t come.'),
 -- A made-up sighting, and catching it (lies_told.go, rich talk step 4).
 ('words-lie_claim','drop their shopping|argue with the post|talk to a pigeon|fall asleep on a bench|sing to themselves in the street|take two buns and pay for one|walk into a lamp post|cry outside the pub|hide behind a hedge|count their money twice|kick a bucket over|dance on their own|give a stranger a parcel|leave a shop in a hurry|lose their hat in the wind'),
 ('words-lie_caught','That''s not true, and you know it.|No, you didn''t.|I don''t believe a word of that.|Now why would you say a thing like that?|That never happened.'),
 ('words-lie_believed','Really? Fancy that.|No! Did they?|Well, I never.|Are you sure? Goodness.|Huh. You don''t say.'),
 ('words-lie_found','You told me you saw {name} {claim}. That wasn''t true.|{name} never did {claim}, did they? You made that up.|I asked about what you told me. It wasn''t so.|You lied to me about {name}. Why?'),
 -- A secret confided (confidences.go, rich talk step 4).
 ('words-secret_fond','Between us, I''m fond of {name}.|Don''t tell anyone, but I''m rather fond of {name}.|Can I tell you something? I like {name} more than I let on.|Keep this to yourself: I think the world of {name}.'),
 ('words-secret_row','Between us, I''ve fallen out with {name}, and it still rankles.|Don''t repeat this, but {name} and I aren''t speaking.|Keep it quiet: I can''t forgive {name}.|Between you and me, {name} and I had words, and I''m still sore.'),
 ('words-secret_kept','I won''t tell a soul.|That stays with me.|Your secret''s safe.|I''ll keep it to myself.|Thank you for trusting me.'),
 -- A secret told on, or let slip to its owner (confidences.go, rich talk step 4).
 ('words-secret_told_fond','{from} told me, between us, that they''re fond of {name}.|Don''t say I said, but {from} is sweet on {name}.|Keep this quiet: {from} likes {name} more than they let on.'),
 ('words-secret_told_row','{from} told me, between us, that they''ve fallen out with {name}.|Don''t say I said, but {from} and {name} aren''t speaking.|Keep this quiet: {from} can''t forgive {name}.'),
 ('words-secret_heard','Did they now?|Well, well.|I''d never have guessed.|You didn''t hear it from me, then.|Goodness. I''ll say nothing.'),
 ('words-secret_slip_fond','{by} told me you''re fond of {name}.|I hear from {by} you''re sweet on {name}.|{by} says you like {name}. Is it true?'),
 ('words-secret_slip_row','{by} told me you''ve fallen out with {name}.|I hear from {by} you and {name} aren''t speaking.|{by} says you can''t forgive {name}. Is it true?'),
 -- A denial found out (lies_told.go, rich talk step 4).
 ('words-lie_found_denied','You told me you didn''t know anything about {name}. You did.|You said you knew nothing about {name}. I heard you talking about them.|"I don''t know much about {name}," you said. Funny, that.|Why did you tell me you didn''t know about {name}?'),
 -- A lie believed, passed on (lies_told.go, rich talk step 4).
 ('words-lie_pass','{liar} told me they saw {name} {claim}.|Have you heard? {liar} saw {name} {claim}.|According to {liar}, {name} was seen to {claim}.|{liar} says {name} went and did {claim}, of all things.'),
 ('words-lie_found_passed','I hear you''ve been saying you saw {name} {claim}. It isn''t true.|You told people {name} did {claim}. They didn''t.|That story about {name} going round? It started with you, and it isn''t true.'),
 -- A thing promised (promises.go, rich talk step 3).
 ('words-promise_bring','I''ll bring you a little something by tomorrow evening.|I''ll have something for you by tomorrow night. You''ll see.|Leave it with me. I''ll bring you something tomorrow.|I owe you a little something. You''ll have it by tomorrow evening.'),
 ('words-promise_bring_reply','Oh, you don''t have to.|I''ll hold you to that.|Go on, then. I''ll look forward to it.|You needn''t, but thank you.'),
 -- Paying back promised (promises.go, rich talk step 3).
 ('words-promise_repay','I''ll pay you back {when}, I promise.|You''ll have your money {when}. I promise.|I haven''t forgotten what I owe you. {when}, I promise.|I''ll settle up {when}, on my word.'),
 -- A hand promised at someone's work (promises.go, rich talk step 3).
 ('words-promise_help','I''ll come and give you a hand at work tomorrow.|Save me a job tomorrow. I''ll come and help.|I''ll lend you a hand at work tomorrow, I promise.|Tomorrow I''ll come by and help with the work.'),
 -- A missed meeting brought up (follow_ups.go, rich talk step 3).
 ('words-missed_open','You never came, the other day. I waited.|I waited for you, you know. You didn''t come.|What happened to you the other day? I stood there like a lemon.|You said you''d meet me. I waited a good while.'),
 ('words-missed_sorry','I''m sorry. I should have come.|You''re right, and I''m sorry. It won''t happen again.|I know. I let you down. I''m sorry.'),
 ('words-missed_excuse','Something came up. I couldn''t get away.|I got held up. These things happen.|Did we say that day? I must have muddled it.|I meant to, honestly. The day ran away with me.'),
 ('words-missed_ask','Why didn''t you come, the other day?|I waited for you. What happened?|You said you''d meet me. Where were you?'),
 -- A warning, and how it turned out (warnings.go, rich talk step 3).
 ('words-warn_about','Watch yourself around {name}.|I''d keep an eye on {name}, if I were you.|Be careful with {name}. That''s all I''ll say.|Don''t let {name} take you in.'),
 ('words-warn_taken','Thanks. I''ll bear it in mind.|Oh? I''ll watch out, then.|Good to know. Thank you.'),
 ('words-warn_shrug','I''ll make up my own mind, thanks.|That''s your view.|I''d rather judge for myself.'),
 ('words-warn_right','You were right about {name}.|You warned me about {name}. I should have listened.|I see what you meant about {name} now.'),
 ('words-warn_wrong','You were wrong about {name}. They''ve been nothing but kind.|I don''t know why you warned me off {name}. They''re lovely.|{name}''s been good to me. You had them wrong.'),
 -- Teasing about a topic, and in-jokes brought back (humour.go, rich talk step 5).
 ('words-tease_work','Still at {place}? They''ll be putting your name over the door.|Do they ever let you out of {place}, or is this a day off?|I hear {place} would fall down without you. Is that true, or did you say it?|Off to {place} again? You must love it there.'),
 ('words-tease_rain','Did you swim here?|You look like you walked here through the river.|Is it raining, or have you just washed?|Lovely weather for ducks, and here you are.'),
 ('words-in_joke','I still laugh about the other day, you know.|Every time I think of the other day, I start again.|You know what you said the other day? I can''t get it out of my head.|I told myself I wouldn''t bring up the other day. I lied.'),
 -- Free lines: the words townsfolk pick out, and how they answer (free_lines.go, rich talk step 6).
 ('words-scan_thanks','thanks|thank|cheers|grateful|ta'),
 ('words-scan_sorry','sorry|apologise|apologize|forgive|apologies'),
 ('words-scan_warm','love|lovely|glad|happy|kind|great|wonderful|nice|good|friend|lucky|beautiful'),
 ('words-scan_cross','hate|stupid|idiot|angry|annoying|rubbish|awful|shut|useless|fool'),
 ('words-free_lost_quiet','Mm.|Oh. Right.|I see.|Yes. Well.'),
 ('words-free_lost_outgoing','Sorry, what was that?|You''ve lost me there.|Come again?|I didn''t quite follow you.'),
 ('words-free_thanks_back','You''re welcome.|Any time.|Oh, it was nothing.|Don''t mention it.'),
 ('words-free_sorry_back','Thank you for saying so.|That''s all right.|Let''s say no more about it.'),
 ('words-free_warm_back','That''s kind of you.|Oh, you''re sweet.|Well, that''s nice to hear.|You''ve made my day.'),
 ('words-free_cross_back','There''s no call for that.|Steady on.|I don''t think I deserved that.|Well. Charming.'),
 ('words-free_heard','Is that so?|Really?|Well I never.|You don''t say.'),
 ('words-free_heard_about','About {name}? Is that so?|{name}? Well I never.|I didn''t know that about {name}.');
