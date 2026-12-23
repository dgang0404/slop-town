-- SPDX-License-Identifier: GPL-3.0-or-later
INSERT INTO shop_ware(kind,list_order,name,least,most)
 SELECT kind,max(list_order)+1,'bug net',4,9 FROM shop_ware
 WHERE kind IN ('toyshop','hardware-shop','haberdasher','stationer','bookshop','post-office','pawnshop') GROUP BY kind;
INSERT INTO shop_ware(kind,list_order,name,least,most)
 SELECT kind,max(list_order)+1,'bug jar',2,5 FROM shop_ware
 WHERE kind IN ('toyshop','hardware-shop','haberdasher','stationer','bookshop','post-office','pawnshop') GROUP BY kind;
INSERT INTO pattern VALUES
 ('bug-caught','You catch the {bug}. You can let it go, keep it for a while or add it to your collection at home.'),
 ('bug-escaped','The {bug} slips away before you can catch it.'),
 ('bug-released','You let the {bug} go.'),
 ('bug-held','You keep the {bug} in the jar for a closer look.'),
 ('bug-saved','You make a place for the {bug} in your collection at home.'),
 ('bug-collection','In your collection at home you have {list}.'),
 ('bug-gone','You can’t do that with a bug just now.'),
 ('bug-witness-look','Someone nearby {~bw_bend} to look for bugs.'),
 ('bug-witness-catch','Someone nearby makes a {~bw_grab} for a bug.'),
 ('observed-bug-catch','{who} catch a bug'),
 ('bug-witness-release','Someone nearby lets a little creature {~bw_go}.'),
 ('bug-witness-hold','Someone nearby {~bw_peer} a bug jar.'),
 -- Each bug jar is a little different (ware_names.go): whatever someone keeps bugs in.
 ('ware-bug-jar','{~bug_keep_age} {~bug_keep}'),
 ('words-bug_keep_age','old|battered|dented|chipped|little|trusty|faded|well-used|scuffed|scratched'),
 ('words-bug_keep','jam jar|biscuit tin|matchbox|shoebox|tobacco tin|cigar box|pickle jar|sweet tin|tea caddy|honey jar|mustard jar|button box|pencil tin|lunch tin|pill box|coffee jar|bottle with a cork|tin with holes in the lid|wooden box|cardboard box|tobacco box|little wooden crate|trinket box|wooden box with a sliding lid');

INSERT INTO command_hint(prefix,hint) VALUES
 ('bugs','choose what to do with a find'),
 ('bugs catch','try with a net or a jar before the creature moves away'),
 ('bugs let go','release the creature'),
 ('bugs keep for a while','hold the creature in a jar until you decide'),
 ('bugs keep for good','add the creature to your collection at home'),
 ('bugs collection','see what you have kept');
