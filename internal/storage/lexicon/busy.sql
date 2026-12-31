-- SPDX-License-Identifier: GPL-3.0-or-later
-- What people in sight are busy with (busy.go; owner, 22 December 2026: "town
-- folk need to do more in general, I don't see them doing stuff"). One list
-- for each thing someone can be seen doing; the seed picks the words for each
-- person each day. No pronouns, so they fit anyone.
INSERT INTO pattern VALUES
 ('words-doing_rest','sitting down for a rest|taking the weight off|having a sit-down|resting a while'),
 ('words-doing_sit','sitting at a table|sitting quietly|sitting comfortably'),
 ('words-doing_visit','taking a look round|looking over what''s on offer|browsing|waiting to be served'),
 ('words-doing_work','busy at work|getting on with the work|hard at work|working steadily|busy with the day''s work'),
 ('words-doing_water','watering the plants|seeing to the plants|giving the plants a drink'),
 ('words-doing_study','reading|deep in a book|reading quietly|lost in a book'),
 ('words-doing_eat','eating|having something to eat|tucking into some food|having a bite'),
 ('words-doing_wash','washing up at the basin|giving hands a wash'),
 ('words-doing_bugs','looking for bugs|peering about for bugs|hunting for bugs|turning things over for bugs'),
 ('words-doing_wildlife','watching for wildlife|keeping an eye out for animals|watching for birds|looking out for creatures'),
 ('words-doing_garden','gardening|working in the garden|seeing to the garden|weeding'),
 ('words-doing_pet','fussing over a pet|making a fuss of a pet|playing with a pet'),
 ('words-doing_yo_yo','playing with a yo-yo|doing yo-yo tricks|spinning a yo-yo'),
 ('words-doing_music','playing music|playing a tune|making music'),
 ('words-doing_dancing','dancing|practising a few dance steps|trying out some steps'),
 ('words-doing_whittling','whittling a bit of wood|whittling|carving a bit of wood'),
 ('words-doing_painting','painting|working at a painting|dabbing at a canvas'),
 ('scene-doing','{name} is {doing}.'),
 ('scene-doing-many','{names} are {doing}.'),
 ('narr-person-doing','{person} is now {doing}.'),
 ('talk-group-asks','{who} asks the group, “{words}”'),
 ('talk-group-invite','{who} draws {other} into the group conversation. “{words}”'),
 ('talk-group-interrupt','{who} cuts in to ask the group, “{words}”'),
 ('talk-overheard','{who} says to {other}, “{words}”'),
 ('talk-overheard-quiet','{who} and {other} talk quietly a while.'),
 ('talk-overheard-reply','{other} answers, “{reply}”');
