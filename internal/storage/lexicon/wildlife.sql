-- SPDX-License-Identifier: GPL-3.0-or-later
-- Settings, active parts of the day, and the stages of a local animal's round.
-- A dash means the animal is out of sight.
INSERT INTO pattern VALUES
 ('wild-kinds','sparrow squirrel fox pigeon'),
 ('wild-sparrow','all|early morning,morning,around noon,afternoon,evening|A sparrow hops about on the ground.|A sparrow hops after a rolling seed.|A sparrow works a seed in its beak.|-'),
 ('wild-squirrel','present-day twenties fifties garden-town|early morning,morning,around noon,afternoon|A squirrel scampers along the road.|A squirrel digs with its front paws.|A squirrel pats the soil down with its paws.|-'),
 ('wild-fox','present-day twenties fifties garden-town after-the-floods|early morning,evening,late evening,night|A fox trots out into the open.|A fox stops to sniff the ground.|A fox stands with its ears pricked.|-'),
 ('wild-pigeon','all|early morning,morning,around noon,afternoon,evening|A grey pigeon struts along the pavement.|A pigeon pecks at a scattering of crumbs.|A pigeon preens its wing feathers.|-'),
 ('wild-inside','Go outside to look for wildlife.'),
 ('wild-miss','You watch for movement, but nothing catches your eye.'),
 ('wild-quiet','You look about for a moment. No wild animal comes into view.'),
 -- Following on (wildlife_watch.go): what it does next, losing it, its going
 -- and where it lives, and others seeing someone watch. Each kind has its
 -- own seeded lists.
 ('wild-next','The {kind} {next}.'),
 ('wild-lost','You look away for a moment, and the {kind} is gone.'),
 ('wild-leaves','The {kind} {leaves} {haunt}, and is gone.'),
 ('wild-back','It''s by {haunt} again, where it lives.'),
 ('wild-seen-by','{name} stops to watch a {kind}.'),
 ('wild-follows-by','{name} watches the {kind} go.'),
 -- Heard before seen: a kind with no sounds can't be heard.
 ('wild-heard','You hear {sound}, somewhere close by.'),
 ('wild-tracked','You follow the sound. It''s a {kind}.'),
 -- Telling someone where an animal lives, and their answer.
 ('wild-news','I saw a {kind} go into {haunt}, on {street}.'),
 ('words-wild_news_reply','Did you? I''ll keep an eye out.|Really? I''ve never noticed.|So that''s where it goes.|I thought I''d heard something there.|Oh, I''d love to see that.|Hm. Let''s hope it stays there.'),
 ('words-wild_sound_sparrow','a busy chirping|a sharp cheep-cheep|a flurry of twittering'),
 ('words-wild_sound_squirrel','a rustle and a scrabble of claws on bark|an angry chattering|something small scurrying over leaves'),
 ('words-wild_sound_fox','a short, hoarse bark|an eerie scream that makes you start|a soft rustle in the dark, then nothing'),
 ('words-wild_sound_pigeon','a soft, throaty cooing|a clatter of wings|a low burbling from somewhere above'),
 ('words-wild_next_sparrow','flutters up onto a sill and scolds the street|tugs at a scrap of string twice its length|is joined by another, and they squabble over a crumb|dips into a puddle and shakes itself all over|cocks its head at you, then carries on'),
 ('words-wild_leaves_sparrow','flits up and away into|darts off with a crumb into|whirrs off, low, into'),
 ('words-wild_haunt_sparrow','the ivy on the end wall|the hedge by the corner|a gap under the eaves|the gutter above the shop'),
 ('words-wild_next_squirrel','sits up on its haunches, nibbling something held in its paws|freezes, tail flicking, as a door bangs|races up a drainpipe and down again|buries something and looks round to see who''s watching'),
 ('words-wild_leaves_squirrel','bounds away and spirals up into|scampers along the fence and into|leaps for a branch and is up into'),
 ('words-wild_haunt_squirrel','the big plane tree|the oak at the end of the street|the old lime tree by the gate|the chestnut tree'),
 ('words-wild_next_fox','lifts its head and looks straight at you|noses at a bin lid until it rattles|scratches behind its ear with a hind foot|trots a few steps, stops, and looks back'),
 ('words-wild_leaves_fox','slips under a gate and through to|melts into the shadows by|trots off without hurry towards'),
 ('words-wild_haunt_fox','the gap in the garden wall|the overgrown yard behind the shops|the scrubby bank by the railway|the shed at the end of the gardens'),
 ('words-wild_next_pigeon','puffs itself up and turns in a circle, cooing|walks right past your feet, unbothered|squabbles with another over a crust|bobs along the kerb, head going like a clock'),
 ('words-wild_leaves_pigeon','clatters up and away to|flaps up heavily onto|glides off and settles on'),
 ('words-wild_haunt_pigeon','the ledge above the shop sign|the chimney pots across the road|the roof of the hall|the window ledges of the end house');
INSERT INTO command_hint(prefix,hint) VALUES
 ('look for wildlife','watch for wild animals on this street');
