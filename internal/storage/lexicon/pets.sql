-- SPDX-License-Identifier: GPL-3.0-or-later
-- The shops that would stock it. A street with none of them has it at another
-- shop (stockSundries, shops.go).
INSERT INTO shop_ware(kind,list_order,name,least,most)
 SELECT kind,max(list_order)+1,'pet food pouch',2,4 FROM shop_ware
 WHERE kind IN ('vet','greengrocer','butcher','fishmonger','hardware-shop','newsagent') GROUP BY kind;
INSERT INTO pattern VALUES
 ('pet-kinds','dog cat rabbit canary tortoise fish glider'),
 ('pet-kind-dog','all|walk|dog|paws at the lead|leans against your leg|tucks its tail in|barks at a passing shadow'),
 ('pet-kind-cat','all|roam|cat|washes one ear|purrs against your hand|flattens its ears|rattles the latch'),
 ('pet-kind-rabbit','all|roam|rabbit|rubs its nose|nudges your wrist|thumps and darts away|nibbles a loose thread'),
 ('pet-kind-canary','historical present|inside|canary|hops between perches|sings a little run of notes|flutters to the far perch|scatters husks'),
 ('pet-kind-tortoise','present future|inside|tortoise|stretches its neck|ambles towards you|pulls its head in|pushes at its dish'),
 ('pet-kind-fish','present future|inside|fish|hovers among the stems|rises to the surface|slips behind a stone|flicks gravel about'),
 ('pet-kind-glider','future|roam|moon glider|hangs by one foot|settles on your sleeve|folds itself into a ball|swings from a light fitting'),
 ('pet-names','Button Bramble Flint Ripple Fig Juniper Sorrel Pickle Clover Moss Dusk Rusty Pip Patch Cedar Pipkin Smudge Nettle Garnet Plum Maple Ash Mint Fennel Olive Dusty Thimble Quince Poppy Otter Basil Fern Midge Bean Cricket Rowan Twig Brisk Amber Chalk Pearl Cinder Hazel Nutmeg Sage Lark'),
 ('pet-beds','by the window|near the warm wall|in a sheltered corner|by the low shelf'),
 ('pet-look','{name}, the {kind}, {does}.'),
 ('pet-hungry','{name} keeps looking for food.'),
 ('pet-thin','{name} looks thin and keeps well back.'),
 ('pet-sleep','{name} is asleep {bed}.'),
 ('pet-fed','You set out food for {name}.'),
 ('pet-bed','You make a comfortable spot for {name} {bed}.'),
 ('pet-walk','{name} is ready to walk with you. Head outside together.'),
 ('pet-back','You settle {name} back at home.'),
 ('pet-wary','{name} {away}. You give the {kind} room.'),
 ('pet-kind','{name} {close}.'),
 ('pet-allergy','Your eyes {~pa_itch} when you get close.'),
 ('pet-miss','You fumble with the food. {name} draws back.'),
 ('pet-adopt','You take {name}, the {kind}, into your care.'),
 ('pet-stray','A stray {kind} lingers here.'),
 ('pet-lost','A {kind} with a name tag is here alone. The tag reads “{name}”.'),
 ('pet-return','You set off with {name}. Take the {kind} to the door on its tag.'),
 ('pet-reunite','You bring {name} back to the right door.'),
 ('pet-word','You pass on where you saw {name}.'),
 ('pet-litter','“There’s a little {kind} that needs a home. Would you like to take {name}?”'),
 ('pet-no','“No, thank you. I can’t {~pt_take} a pet.”'),
 ('pet-yes','“Yes, I’d like to give {name} a home.”'),
 ('pet-talk','“How’s {name} getting on?” “Settling in. Just now the {kind} {does}.”'),
 ('pet-quiet','“Can we talk about {name}?” “Another time, perhaps.”'),
 ('pet-row','“Do keep an eye on {name}. That {kind} {mischief}.” “I’ll see to it.”'),
 ('pet-failed','That pet needs something else {~wa_now}.'),
 ('pet-seen-feed','Someone sets out food for a {kind}.'),
 ('pet-seen-walk','A {kind} walks beside someone nearby.'),
 ('pet-seen-care','Someone nearby tends to a {kind}.'),
 ('pet-seen-adopt','Someone takes a {kind} into their care.'),
 ('pet-seen-return','Someone brings a wandering {kind} home.');
INSERT INTO pattern VALUES
 ('pet-list','You let people know that {name} needs a home.'),
 ('pet-guide','You follow the address on the tag with {name}.'),
 ('pet-report-heard','Word reaches you that somebody has seen {name} out alone.');

INSERT INTO command_hint(prefix,hint) VALUES
 ('pet','spend a moment with this animal'),
 ('pet watch','notice what the animal is doing'),
 ('pet care by roll','let your character try to feed the animal'),
 ('pet feed','give the animal a meal from your supplies'),
 ('pet walk','get ready to go outside together'),
 ('pet lead home','let a lost pet follow you to its own door'),
 ('pet follow tag','walk another step towards the address on the tag'),
 ('pet adopt','give this animal a home'),
 ('pet seek home for','offer a young animal for adoption'),
 ('pet settle','end a walk at home'),
 ('pet report','pass on a sighting of a missing pet');
