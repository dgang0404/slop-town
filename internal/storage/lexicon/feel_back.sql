-- SPDX-License-Identifier: GPL-3.0-or-later
-- Asking after someone who said they were low or worn out (feel_back.go).
-- {when} is earlier or yesterday.
INSERT INTO pattern VALUES
 ('feel-back-earlier','earlier'),
 ('feel-back-yesterday','yesterday'),
 ('words-feel_back_shaken','You seemed to be having a hard time {when}. Any better?|I''ve been thinking about you since {when}. How are you holding up?|You weren''t yourself {when}. Feeling any better?'),
 ('words-feel_back_worn','You looked worn out {when}. Did you get a rest?|You were dead on your feet {when}. Better now?'),
 ('words-feel_back_better','A bit, thanks for asking.|Much better, yes.|I''m getting there.|Better than I was. It''s kind of you to ask.'),
 ('words-feel_back_still','Not really, but thank you.|Still the same, I''m afraid.|It comes and goes.'),
 ('words-feel_back_glad','Glad to hear it.|Good. Look after yourself.|That''s good.'),
 ('words-feel_back_offer','If you need anything, say.|Go easy on yourself.|I''m around, if it helps.');
