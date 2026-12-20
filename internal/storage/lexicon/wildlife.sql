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
 ('wild-quiet','You look about for a moment. No wild animal comes into view.');
INSERT INTO command_hint(prefix,hint) VALUES
 ('look for wildlife','watch for wild animals on this street');
