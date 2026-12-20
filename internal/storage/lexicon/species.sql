-- SPDX-License-Identifier: GPL-3.0-or-later
INSERT INTO pattern VALUES
 ('species-found','You spot {name}.'),
 ('species-record','{scientific} belongs to the genus {genus}. A specimen was recorded in {country} in {month}.'),
 ('species-insect','insect'),
 ('species-arachnid','arachnid'),
 ('species-canada','Canada'),
 ('species-costa-rica','Costa Rica'),
 ('species-months','January February March April May June July August September October November December');
INSERT INTO attribution(notice)
 SELECT 'Bug collector. Catalogue of Life 2026 Base, Bánki et al., doi:10.48580/dgzzv (CC BY 4.0). Selected and matched names. Wikidata contributors, Telfer 2019 doi:10.15468/mbwnw9 and Vargas 2016 doi:10.15468/mykn0u (CC0). See content/bug-collector/CREDITS.md.'
 WHERE NOT EXISTS (SELECT 1 FROM attribution WHERE notice LIKE 'Bug collector.%');
