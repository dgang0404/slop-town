-- SPDX-License-Identifier: CC0-1.0
-- Asking the council for a plot, with the building pack (internal/simulation/building_plots.go), in our own words.
INSERT INTO pattern(id, body) VALUES
 ('build-designs','There are drawings pinned up by the door: {designs}. “council plot 1” asks for a plot to put the first on.'),
 ('build-design','{a} {walls} house with {rooms}{porch}'),
 ('build-porch',' and a porch'),
 ('build-asked','You ask for {place}, to put up {design}. The clerk writes it down for the next meeting.'),
 ('build-given','{place} is yours to build on.'),
 ('build-plan','You rub out a line and draw another. Now it''s {design}.'),
 ('build-plan-now','For {place}, you''ve planned {design}.'),
 ('build-raise','a plot for {name} at {place}, for {design}'),
 ('build-carried','{place} is {name}''s to build on.'),
 ('build-lost','There''ll be no plot for {name} this time. They can ask again.'),
 ('fail-build-where','Plots are asked for at the hall, while it''s open.'),
 ('fail-build-none','There isn''t a free plot left in town, for now.'),
 ('fail-build-asked','You''ve asked for a plot already.'),
 ('fail-build-which','Ask by a drawing''s number, such as “council plot 1”.'),
 ('fail-build-plan','You can plan it bigger or smaller, with a porch or without, or of something else.'),
 ('fail-build-again','They''ve only just said no. Ask again another day.'),
 ('fail-build-own','You''ve no plot of your own to plan for. They''re asked for at the hall.');
INSERT INTO command_hint(prefix,hint) VALUES
 ('council plot','ask for ground to build on: the next meeting decides, and it costs nothing'),
 ('council plan','change what you''ll build, as often as you like until it''s begun');
