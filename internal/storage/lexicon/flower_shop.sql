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
