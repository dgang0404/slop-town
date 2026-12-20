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
