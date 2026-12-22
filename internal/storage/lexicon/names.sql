-- SPDX-License-Identifier: CC0-1.0
-- The townsfolk's names: first names, then family names. A town draws each
-- resident's from these; a pack's given_names and family_names add to,
-- change or replace them (docs/content-packs.md). Plain one-word names from
-- many places, chosen by hand; a name is not a trademark or copyrighted work.
-- When the word store isn't there, the town uses the shorter lists in
-- internal/simulation/town.go.
INSERT INTO pattern VALUES
 ('words-given_names','Maya|Daniel|Amara|Luis|Priya|Samuel|Mei|Omar|Hana|Kofi|Sofia|Arjun|Leila|Mateo|Grace|Tomas|Aisha|Kenji|Nadia'||'|'||
  'Diego|Fatima|Ivan|Zara|Elena|Malik|Rosa|Wei|Ingrid|Tariq|Lucia|Noah|Yuki|Sara|Ravi|Anya|Marcus|Imani|Felipe'||'|'||
  'Nora|Hassan|Lina|Jonas|Ama|Kai|Esther|Ahmed|Clara|Rahul|Julia|Emeka|Mira|Pablo|Ruth|Sven|Leah|Dev|Alma|Kwame'||'|'||
  'Ana|Oskar|Thaddeus|Ottilie|Isolde|Caspian|Anouk|Oluwaseun|Xiomara|Leopold|Saffron|Wren|Bartholomew|Soraya'||'|'||
  'Abebe|Ada|Adaeze|Adele|Adrian|Agnes|Aiko|Akira|Alana|Albert|Alejandro|Alessia|Alfie|Alice|Alina|Alonso|Amani'||'|'||
  'Amina|Anders|Andrea|Angus|Anil|Annika|Antoine|Aoife|Ari|Arlo|Arturo|Asha|Astrid|Aurelio|Ayaan|Ayesha|Azadeh'||'|'||
  'Bao|Basil|Beatrix|Benedikt|Bettina|Bjorn|Blessing|Bo|Bridget|Bruno|Calla|Camille|Carmen|Cassius|Cecilia|Chiara'||'|'||
  'Chidi|Chinwe|Ciaran|Colette|Cora|Cosmo|Dagny|Dalia|Damien|Dara|Darius|Delphine|Desmond|Dilnoza|Dmitri|Dolores'||'|'||
  'Dorothea|Duc|Eamon|Edgar|Edith|Efua|Eitan|Eleni|Elif|Eliza|Emil|Emre|Enzo|Esme|Ezra|Fahad|Farida|Felix|Femi'||'|'||
  'Fern|Fiona|Florian|Frida|Gabriel|Gemma|Georgia|Gideon|Gisela|Greta|Gulnara|Gustav|Hamid|Hannelore|Harriet'||'|'||
  'Hector|Heidi|Helga|Hiroshi|Hugo|Ida|Ifeoma|Ignacio|Ilse|Inaya|Irene|Isaac|Isabel|Itzel|Jabari|Jamal|Jarrah'||'|'||
  'Jasper|Javier|Jiho|Joaquin|Jorge|Josefina|Jude|Junaid|Juno|Kalani|Kamal|Kamila|Karin|Kasia|Keanu|Keziah'||'|'||
  'Khadija|Kiri|Klaus|Lachlan|Lakshmi|Lars|Laszlo|Leandro|Lena|Leon|Liesel|Lior|Lorenzo|Lotte|Luca|Ludmila|Lwazi'||'|'||
  'Mabel|Magnus|Mahala|Mairead|Manon|Mara|Marisol|Matilda|Maxim|Meera|Mehmet|Milan|Milo|Miriam|Moana|Mohan'||'|'||
  'Montserrat|Murali|Nalani|Naoko|Nasrin|Nathaniel|Neha|Niamh|Nikolai|Nils|Nkechi|Noor|Odette|Ofelia|Olamide|Olga'||'|'||
  'Olusegun|Orla|Osman|Otis|Paloma|Parisa|Pascal|Penelope|Petra|Philippa|Pilar|Quentin|Quinn|Rafael|Rania|Rashid'||'|'||
  'Reza|Rhiannon|Rhys|Rohan|Roisin|Rory|Rosalind|Rufus|Rumi|Sabine|Sadia|Salma|Santiago|Seamus|Selin|Seren|Shira'||'|'||
  'Siddharth|Signe|Silas|Simone|Sina|Siobhan|Solveig|Soren|Stellan|Sunita|Suzu|Tadeo|Tamsin|Tatiana|Teodor'||'|'||
  'Thandiwe|Theo|Tilda|Timur|Tobias|Tove|Ulla|Umar|Una|Usha|Valentina|Vera|Viggo|Vikram|Viola|Wanjiru|Wilhelmina'||'|'||
  'Xavier|Yara|Yasmin|Yohannes|Yusuf|Zainab|Zelda|Zeynep|Zofia|Zoltan'),
 ('words-family_names','Garcia|Nguyen|Okafor|Patel|Kim|Silva|Haddad|Novak|Mensah|Rossi|Tanaka|Kowalski|Fischer|Rahman|Murphy|Johansson'||'|'||
  'Mendoza|Chowdhury|Adeyemi|Petrov|Santos|Moreau|Yilmaz|Sato|Lopez|Ali|Cohen|Brown|Osei|Kaur|Dubois|Bianchi'||'|'||
  'Reyes|Nakamura|Jensen|Abebe|Shah|Morales|Walsh|Wong|Hughes|Castillo|Lindqvist|Farah|Torres|Popescu|Thistlewood'||'|'||
  'Okonkwo|Vasquez|Achterberg|Featherstone|Delacroix|Blackwood|Zielinski|Abara|Acosta|Adler|Aguilar|Ahn|Akhtar'||'|'||
  'Alves|Amato|Andersen|Antonelli|Appiah|Arslan|Asante|Ashworth|Bach|Bakshi|Banda|Barros|Basu|Becker|Bello'||'|'||
  'Bergstrom|Bhatt|Bose|Boateng|Brennan|Calloway|Campos|Carvalho|Chandra|Chen|Choi|Ciobanu|Clarke|Cruz|Dahl|Danso'||'|'||
  'Das|Dalton|Demir|Diallo|Diaz|Dimitrov|Doyle|Dunmore|Eriksen|Esposito|Evans|Falk|Fernandes|Ferreira|Fitzgerald'||'|'||
  'Fonseca|Fraser|Fuentes|Gallagher|Gashi|Gomez|Gonzaga|Greenhalgh|Gupta|Hakimi|Halvorsen|Hamid|Hansen|Hartmann'||'|'||
  'Hashemi|Herrera|Hoang|Hoffmann|Horvath|Hosseini|Huang|Ibrahim|Ikeda|Iyer|Jaber|Jakobsen|Jovanovic|Kamara'||'|'||
  'Kaplan|Karimi|Kato|Keller|Kenyatta|Khalil|Khan|Kiplagat|Klein|Kovac|Kowalczyk|Krause|Kumar|Lambert|Larsen'||'|'||
  'Lebedev|Lee|Leung|Lindgren|Ling|Lombardi|Lund|Macek|Madsen|Mahlangu|Maldonado|Mancini|Markovic|Martel'||'|'||
  'Matsumoto|Mbeki|Medina|Meier|Mendes|Meyer|Mihailov|Molina|Moretti|Mukherjee|Muller|Murray|Nair|Navarro|Ndlovu'||'|'||
  'Nielsen|Nkosi|Nolan|Novakova|Nwosu|Obi|Ogunleye|Oliveira|Olsen|Ortega|Owusu|Ozturk|Pace|Park|Pereira|Perez'||'|'||
  'Phan|Pham|Pillai|Quinlan|Ramirez|Rao|Rasmussen|Reddy|Ricci|Richter|Rivera|Rocha|Romano|Rosen|Ruiz|Saito'||'|'||
  'Salazar|Sandoval|Schmidt|Schneider|Sen|Serrano|Shapiro|Sharma|Sokolov|Soto|Stewart|Suarez|Sullivan|Suzuki|Tan'||'|'||
  'Tembo|Teixeira|Thorne|Tran|Trujillo|Tshabalala|Uchenna|Valdez|Varga|Vega|Vogel|Volkov|Wagner|Wang|Weber'||'|'||
  'Whitlock|Wilde|Wojcik|Wu|Yamada|Yang|Yeboah|Yildiz|Zamora|Zhang|Zuniga|Ashdown|Bramble|Copperfield|Dunwiddie'||'|'||
  'Elderberry|Fairweather|Greenaway|Hollyhock|Kettlewell|Larkspur|Merriweather|Nettlefold|Oakhurst|Pennywhistle'||'|'||
  'Quickthorn|Rosewater|Sorrel|Tumbleweed|Underhill|Wintergreen');
