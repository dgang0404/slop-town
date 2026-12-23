-- Era words (owner, 21 December 2026, by the question tool): words in a slot
-- tagged by era, so a historical town says old-time words and a future one
-- futuristic ones; the lines stay single, only the slot's words change. These
-- fill the eras a slot's list left out. Ordinary words of their time only.
INSERT INTO slot_word(role,list,word,tags) VALUES
 ('noun','lamps','light panels','{"era":"future"}'),
 ('noun','railings','cart wheels','{"era":"historical"}'),
 ('noun','railings','solar panels','{"era":"future"}'),
 ('phrase','sound','a wireless','{"era":"historical"}'),
 ('phrase','sound','a screen','{"era":"future"}'),
 ('phrase','smell','car exhaust','{"era":"present"}'),
 ('phrase','smell','hot tar and diesel','{"era":"present"}'),
 ('phrase','smell','carbolic soap','{"era":"historical"}'),
 ('phrase','smell','warm solar glass','{"era":"future"}'),
 ('phrase','bathe-water','The water comes warm from the roof tanks.','{"era":"future"}'),
 ('phrase','closer-wear','A phone shows at the edge of a pocket.','{"era":"present"}'),
 ('phrase','closer-wear','A thin band glows faintly at one wrist.','{"era":"future"}'),
 ('phrase','closer-wear','A watch chain loops from a waistcoat pocket.','{"era":"historical"}'),
 ('phrase','street-sound','a bicycle bell','{}'),
 ('phrase','street-sound','a gate','{}'),
 ('phrase','street-sound','a horse''s hooves','{"era":"historical"}'),
 ('phrase','street-sound','a cart''s wheels','{"era":"historical"}'),
 ('phrase','street-sound','a car door','{"era":"present"}'),
 ('phrase','street-sound','a motorbike far off','{"era":"present"}'),
 ('phrase','street-sound','a delivery drone','{"era":"future"}'),
 ('phrase','street-sound','the hum of a charging post','{"era":"future"}');
