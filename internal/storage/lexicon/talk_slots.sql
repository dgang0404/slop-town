-- SPDX-License-Identifier: GPL-3.0-or-later
-- Slots for lines that used to be fixed (richer words, rich talk items 2 and 3, 22 December 2026).
-- Some lists nest a slot of their own.
INSERT INTO pattern VALUES
 ('words-t_lately','lately|these days|this week|of late|recently|since I saw you last|this past while|the last few days|since we last spoke'),
 ('words-t_seen','seen|noticed|spotted|heard|come across|picked up|got wind of|caught'),
 ('words-t_about','around here|about the place|round here|in town|on your travels|out and about|in these parts|on your rounds|down your way|on the street|about town|lately, round here'),
 ('words-t_take_care','Take care|Mind how you go|Look after yourself|See you {~t_soon}|Go well|Don''t work too hard|Have a {~t_good} day|Look after yourself, now|Keep well|All the best|Mind the {~t_weather}|Enjoy the rest of your day|Cheerio for now|Keep your chin up'),
 ('words-t_soon','soon|later|around|tomorrow, I expect|before long|in a bit|next time|on the way back|again soon'),
 ('words-t_good','good|lovely|nice|quiet|grand|peaceful|calm|restful|pleasant|gentle'),
 ('words-t_happens','It happens to everyone|We all have {~t_days} like that|It''s not the end of the world|Anyone could have done the same|Tomorrow''s another day|You did your best|Nobody''s perfect|It''ll be forgotten by {~t_soon_day}|Worse things happen|We''ve all been there|Don''t let it weigh on you|It wasn''t your fault|Everyone slips up now and then'),
 ('words-t_days','days|weeks|mornings|moments'),
 ('words-t_busy','Keeping busy|Plenty to keep me going|Never a dull moment|Run off my feet, but {~t_happy}|Can''t grumble|Busy as ever|Up to my eyes, but {~t_happy}|Always something on|Never a minute to myself|Rushed off my feet|Plenty on my plate|Busy, but {~t_happy}|Barely sat down all day'),
 ('words-t_happy','happy|I don''t mind|it suits me|I like it that way|I''d not have it any other way|it keeps me out of mischief|it''s good for me'),
 ('words-t_thanks_ask','thanks for asking|thank you for asking|it''s kind of you to ask|all the better for seeing you|thanks for wondering|good of you to ask|nice of you to wonder|thanks for thinking of me|ta for asking'),
 ('words-t_movement','movement|a flicker of wings|anything stirring|a twitch in the hedges|a flash of fur or feather|any sign of life|a rustle in the leaves|something small darting about|a shape on the wall|a bird on a branch'),
 ('words-t_no_animal','No wild animal comes into view|Nothing stirs|Not a feather or a whisker|The street is still|Whatever lives here is keeping out of sight|Not a creature shows itself|Only the wind moves the leaves|You see nothing but a curious cat, and then not even that|Everything''s gone to ground|Not so much as a sparrow|Whatever was here has gone|It''s all quiet'),
 ('words-t_soon_day','tomorrow|next week|the weekend|Sunday|tea time'),
 ('words-t_weather','weather|wind|rain|cold|puddles');
