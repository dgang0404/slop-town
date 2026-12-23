-- SPDX-License-Identifier: CC0-1.0
-- Original town customs and growing seasons for the game.
INSERT INTO pattern VALUES
 ('flower-crops','tulips fern rose heather'),
 ('garden-tulips','spring|bunch of tulips'),
 ('garden-fern','spring summer autumn winter|potted fern'),
 ('garden-rose','spring summer autumn|single rose'),
 ('garden-heather','autumn winter|spray of heather');
INSERT INTO shop_ware(kind,list_order,name,least,most) VALUES
 ('florist',4,'spray of heather',3,6);
INSERT INTO pattern VALUES
 ('flower-busy','This is {~fl_bad_moment} for flowers.'),
 ('flower-love','{who} takes the {item} with both hands. “My favourite!”'),
 ('flower-yes','{who} smiles and takes the {item}.'),
 ('flower-plain','{who} takes the {item} with a nod.'),
 ('flower-no','{who} shakes their head. “Please keep the {item}.”'),
 ('flower-row','{who} pushes the {item} back. “I cannot stand those.”'),
 ('flower-received','{who} gives you a {item}.');
INSERT INTO pattern VALUES
 ('flower-posy','You tie the stems with {~fl_tie} for a little posy.'),
 ('flower-sorry','You tuck a note among the stems. “{~fs_sorry}”'),
 ('flower-wreath','You lay a wreath {~fl_lay}.'),
 ('flower-birthday','“You remembered my birthday{~fl_bday}”'),
 ('flower-festival','“A posy for the town {~fl_fest}!”'),
 ('flower-apology','“Thank you for {~fl_sorry}.”');
INSERT INTO command_hint(prefix,hint) VALUES
 ('flowers','arrange or care for flowers you carry'),
 ('flowers posy','tie a posy for a celebration'),
 ('flowers sorry','add an apology to your flowers'),
 ('flowers wreath','lay flowers at the funeral');
INSERT INTO pattern VALUES
 ('flower-water','You stand the {item} in water.'),
 ('flower-dry','You press the {item} between sheets of paper to keep it.'),
 ('flower-fade','Your {item} has faded.');
INSERT INTO command_hint(prefix,hint) VALUES
 ('flowers water','give the stems water to keep them fresh longer'),
 ('flowers dry','preserve flowers by pressing them');
-- These are fictional local meanings, not historical claims.
INSERT INTO pattern VALUES
 ('meaning-tulips','“Tulips {~fm_say} I have been looking forward to seeing you.”'),
 ('meaning-fern','“A fern {~fm_says} there will always be room for you here.”'),
 ('meaning-heather','“Heather {~fm_says} I am thinking of you through the cold days.”'),
 ('meaning-rose','“One rose {~fm_says} there is something I would like to ask you.”'),
 ('flower-sale','“I sold the last one I remember to {buyer}.”'),
 ('flower-seller','{who} says, {meaning}');
INSERT INTO command_hint(prefix,hint) VALUES ('flowers ask','ask someone serving what a flower means');
-- A greengrocer with a carrier can gather the street's cuttings on the round.
INSERT INTO pattern VALUES
 ('plant-route-florist','greengrocer|bucket of garden flowers'),
 ('plant-route-herb-shop','greengrocer|basket of local herbs');
