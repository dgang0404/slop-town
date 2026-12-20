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
 ('flower-busy','This is a bad moment for flowers.'),
 ('flower-love','{who} takes the {item} with both hands. “My favourite!”'),
 ('flower-yes','{who} smiles and takes the {item}.'),
 ('flower-plain','{who} takes the {item} with a nod.'),
 ('flower-no','{who} shakes their head. “Please keep the {item}.”'),
 ('flower-row','{who} pushes the {item} back. “I cannot stand those.”'),
 ('flower-received','{who} gives you a {item}.');
INSERT INTO pattern VALUES
 ('flower-posy','You tie the stems with ribbon for a little posy.'),
 ('flower-sorry','You tuck a note among the stems. “I am sorry.”'),
 ('flower-wreath','You lay a wreath with the other tributes.'),
 ('flower-birthday','“You remembered my birthday!”'),
 ('flower-festival','“A posy for the town celebrations!”'),
 ('flower-apology','“Thank you for saying sorry.”');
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
