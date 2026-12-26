-- SPDX-License-Identifier: CC0-1.0
-- Hiking (owner, 24 December 2026; hiking.go, travel.md "Hiking"): out along
-- the trail to the town's edge, with the weather as it is out there.
INSERT INTO pattern VALUES
 ('hike-head','You {~hike_set_off} for {trail}.'),
 ('hike-on','You {~hike_walk_on} along {trail}.'),
 ('hike-arrive','You reach the end of {trail}. {~hike_end}'),
 ('hike-spent','{~hike_spent}'),
 ('fail-hike-none','There''s no path out of town to walk.'),
 ('fail-hike-there','You''re already at the end of the path.'),
 ('fail-hike-tired','You haven''t a hike in you. Rest first.'),
 ('trail-weather-clear','{~trail_clear}'),
 ('trail-weather-cloud','{~trail_cloud}'),
 ('trail-weather-rain','{~trail_rain}'),
 ('trail-weather-wind','{~trail_wind}'),
 ('trail-weather-fog','{~trail_fog}'),
 ('trail-weather-snow','{~trail_snow}'),
 ('trail-weather-frost','{~trail_frost}'),
 ('words-hike_set_off','set off|head out|strike out'),
 ('words-hike_walk_on','walk on|keep on|go on|tramp on'),
 ('words-hike_end','You stand a while and get your breath.|Nobody else is out here.|It''s very quiet this far out.'),
 ('words-hike_spent','Your legs have had enough. You stop to get your breath back.|You''re puffed. You stop where you are and catch your breath.|Your legs are done for now. You stand and get your wind back.'),
 ('words-trail_clear','The path is dry and firm underfoot.|The sun is warm on the back of your neck.|It''s good walking weather.'),
 ('words-trail_cloud','The sky hangs low and grey over the path.|It''s cool out here under the cloud.|The light is flat and even, and the path runs on.'),
 ('words-trail_rain','The path is churned to mud, and every step sucks at your boots.|Rain drips off everything, and the path is slick.|Puddles stand in the ruts, and you pick your way round them.'),
 ('words-trail_wind','The wind pushes at you, and the grass beside the path lies flat.|The wind is loud out here, with nothing to stop it.|Gusts catch you side on, and you lean into them.'),
 ('words-trail_fog','Fog closes in, and the path ahead fades after a few steps.|You can barely see the path for the fog.|Fog hangs over everything, and sounds come out of it strangely.'),
 ('words-trail_snow','Snow lies over the path, and each step crunches.|The snow has filled the ruts, and you walk carefully.|Your boots sink into the snow, and the going is slow.'),
 ('words-trail_frost','Frost has set the ruts hard, and the path is slippery.|The path is white with frost, and your breath smokes.|Ice glazes the puddles on the path.'),
 ('hike-command-note','walk out along the path out of town to its end');
INSERT INTO command_hint(prefix,hint) SELECT 'hike',body FROM pattern WHERE id='hike-command-note';
INSERT INTO pattern VALUES
 ('hike-lost','{~hike_lost}'),
 ('hike-searching','{~hike_searching}'),
 ('hike-found','{~hike_found}'),
 ('words-hike_lost','Somewhere back there you''ve wandered off the path. You stop and look about you.|The path isn''t under your feet any more. You stop, and can''t see where it went.|You''ve lost the path. Everything round you looks the same.'),
 ('words-hike_searching','You still can''t see the path. You pick your way about, looking for it.|You cast about for the path, going a few steps one way and then the other.|You stop and listen, and look for a worn patch of ground.'),
 ('words-hike_found','There it is: you find the path again, and go on.|Your foot finds the worn ground of the path. You go on.|You come back onto the path, a little further on than you thought.');
-- Hiking together (hiking.go): asking, the answers, and setting off.
INSERT INTO pattern VALUES
 ('walk-hike-ask','{phrase:walk-hike-ask}'),
 ('walk-hike-yes','{phrase:walk-hike-yes}'),
 ('walk-hike-no','{phrase:walk-hike-no}'),
 ('walk-hike-off','You {~hike_set_off} together along {trail}. Walk with {who} to keep up.');
INSERT INTO slot_word VALUES
 ('phrase','walk-hike-ask','Will you come for a hike with me, out of town?','{}'),
 ('phrase','walk-hike-ask','I''m going out along the path out of town. Will you come?','{}'),
 ('phrase','walk-hike-ask','Fancy a proper walk? Out of town, to the end of the path.','{"nature":"outgoing"}'),
 ('phrase','walk-hike-ask','I''m walking out of town for a bit. You could come, if you like.','{"nature":"introverted"}'),
 ('phrase','walk-hike-yes','Yes, let''s go for a hike.','{}'),
 ('phrase','walk-hike-yes','Go on, then. I''ll get my boots muddy.','{}'),
 ('phrase','walk-hike-yes','I''d like that. It''s quiet out there.','{"nature":"introverted"}'),
 ('phrase','walk-hike-yes','Yes! I haven''t been out that way for ages.','{"nature":"outgoing"}'),
 ('phrase','walk-hike-no','Not a hike, not today.','{}'),
 ('phrase','walk-hike-no','That''s too far for me just now.','{}'),
 ('phrase','walk-hike-no','My legs wouldn''t thank me. Another time.','{}');
INSERT INTO pattern VALUES ('hike-with-command-note','ask someone along on a hike out of town; they answer for themselves');
INSERT INTO command_hint(prefix,hint) SELECT 'hike with',body FROM pattern WHERE id='hike-with-command-note';
