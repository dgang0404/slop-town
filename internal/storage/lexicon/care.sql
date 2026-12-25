-- SPDX-License-Identifier: CC0-1.0
-- Original town services. Each pair names the village and larger ward.
INSERT INTO pattern VALUES
 ('hospital-names','twenties=cottage infirmary/town infirmary|fifties=cottage hospital/district hospital|colony=aid post/medical ward|garden-town=healing house/infirmary|after-the-floods=relief hut/relief hospital|*=health centre/general hospital'),
 ('hospital-bed','ward bed'),('hospital-porter','porter'),('hospital-nurse','nurse'),
 ('hospital-goods','bandages and medicines'),
 ('ward-unavailable','There is nobody here who needs {~wa_that} just now.'),
 ('ward-seen','You settle on a ward bed. There is no charge for {~wd_care}.'),
 ('ward-treat','You check the bedside notes and {~wd_see_to} the patient.'),
 ('ward-visit','You {~wd_draw_up} a chair and keep them company.'),
 ('ward-recovered','You feel {~wd_well} to leave the ward.'),
 ('ward-stay','You are resting on the ward. You can leave {~wd_leave}.'),
 ('ward-hours','The ward takes patients all day and night. Visiting is in the afternoon.'),
 ('ward-carry','You {~wd_help} them towards the ward.'),
 ('ward-ask','You ask after them and hear they are {~wd_on_ward}.'),
 ('round-thing','the ward'),
 ('round-game-start','You plan your round of the ward: {spots} beds, and the shortest way round is best.'),
 ('round-neat','You go round the beds, and everyone is seen to.'),
 ('round-muddled','You go round the beds, but lose track of who''s had what.');
INSERT INTO command_hint(prefix,hint) VALUES
 ('care','Ask to be seen, visit someone in the afternoon or tend a patient on shift.'),
 ('care treat','tend a patient on shift; add “game” to play it in the game window'),
 ('care round','go round every bed on the ward; add “game” to plan the way yourself'),
 ('care up','raise the patient''s comfort a notch'),
 ('care down','lower the patient''s comfort a notch'),
 ('care hold','leave the patient''s comfort as it is'),
 ('care undo','take back the last move (easy only)');
