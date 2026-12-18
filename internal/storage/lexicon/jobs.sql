INSERT INTO pattern VALUES ('job-peckish','{phrase:job-peckish}');
INSERT INTO slot_word VALUES
 ('phrase','job-peckish','You could do with something to eat.','{}'),
 ('phrase','job-peckish','You’re getting a bit peckish.','{}'),
 ('phrase','job-peckish','A bite to eat would be welcome.','{"mood":"weary"}'),
 ('phrase','job-peckish','You could use a quiet moment to eat.','{"nature":"introverted"}'),
 ('phrase','job-peckish','You could stop for a bite on the way.','{"place":"street"}'),
 ('phrase','job-peckish','A little bread would go down well.','{"era":"historical"}');

CREATE TABLE activity(id TEXT PRIMARY KEY, leave_at TEXT, cover INTEGER, far_food INTEGER, far_toilet INTEGER, exertion INTEGER);
INSERT INTO activity VALUES
 ('work','',1,0,0,55), ('water','',0,0,0,35), ('study','',0,0,0,0);
INSERT INTO pattern SELECT 'activity-data',json_group_object(id,json_object(
 'Leave',leave_at,'Cover',json(iif(cover,'true','false')),
 'FarFood',json(iif(far_food,'true','false')),'FarToilet',json(iif(far_toilet,'true','false')),
 'Exertion',exertion)) FROM activity;
