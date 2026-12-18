-- Pass the sorted lists through the existing offline pattern provider.
INSERT INTO pattern SELECT 'word-bank',
 json_group_array(json_object('role',role,'list',list,'word',word,'tags',json(tags)))
 FROM (SELECT * FROM slot_word ORDER BY role,list,word,tags);
