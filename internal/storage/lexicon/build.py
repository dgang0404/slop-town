"""Build the embedded lexicon from Princeton's wn3.1.dict.tar.gz (offline)."""
from pathlib import Path
import sqlite3
import sys
import tarfile

root = Path(__file__).resolve().parent

# The game's own tables, in the order they're made: a later file may refer to
# an earlier one's rows. rebuild.py runs the same list.
SQL_FILES = ['food.sql', 'furnishings.sql', 'workplaces.sql', 'room_contents.sql', 'action_wording.sql',
             'player_identity.sql', 'identity.sql', 'bugs.sql', 'settings.sql', 'roles.sql', 'word_lists.sql', 'wordnet_sets.sql', 'descriptions.sql', 'tone.sql', 'shadow.sql', 'richer_words.sql', 'relationships.sql', 'body_found.sql', 'graveside.sql', 'old_days.sql', 'toilet.sql', 'comforts.sql', 'vegan.sql', 'jobs.sql', 'moments.sql', 'closer.sql', 'walking.sql', 'about_self.sql', 'washing.sql', 'telling.sql', 'scenery.sql', 'slang.sql', 'midwest_words.sql', 'era_words.sql', 'table_games.sql', 'field_games.sql', 'court_sports.sql', 'baseball.sql', 'gridiron.sql', 'more_court_sports.sql', 'bug_catches.sql', 'species.sql', 'pets.sql', 'gardens.sql', 'wildlife.sql', 'look_flips.sql', 'word_feels.sql', 'flower_shop.sql', 'herb_shop.sql', 'council.sql', 'services.sql', 'work_together.sql', 'threads.sql', 'feel_back.sql', 'heart.sql', 'friendship.sql', 'loops.sql', 'look_back.sql', 'dish_back.sql', 'worry.sql', 'care.sql', 'job_centre.sql','shelter.sql', 'undertaker.sql', 'names.sql', 'talk_slots.sql', 'busy.sql', 'regions.sql', 'role_names.sql', 'job_games.sql', 'shift_extras.sql', 'bank.sql', 'ware_use.sql', 'talk_acts.sql', 'edge_sites.sql', 'hiking.sql', 'crime_talk.sql', 'crops.sql', 'farms.sql', 'allotments.sql', 'greenhouse.sql', 'goods_yard.sql', 'teaching_places.sql', 'village_hall.sql', 'swimming_baths.sql', 'observatory.sql', 'ice_cream.sql', 'presents.sql', 'glasses.sql', 'body_art.sql', 'songs.sql', 'playing_music.sql', 'playing_together.sql', 'meet_to_play.sql', 'door_knock.sql', 'bands.sql', 'music_passed.sql', 'carried_music.sql', 'music_orders.sql', 'singing.sql', 'gigs.sql', 'bandstand.sql', 'music_shop.sql', 'busking.sql', 'music_noticed.sql', 'spectacles.sql', 'inn.sql', 'fireside.sql', 'market.sql', 'laundry.sql', 'dentist.sql', 'materials.sql', 'condition.sql', 'gathering.sql', 'crafting.sql', 'building.sql', 'chain_parts.sql', 'building_plots.sql', 'building_site.sql', 'building_home.sql', 'building_day.sql', 'day_blocks.sql', 'building_talk.sql', 'time_off.sql', 'shift_trade.sql', 'switching.sql', 'dining_room.sql',
             'word_bank.sql']  # Last: the bank holds every file's slot words.

# The tables that come from WordNet rather than from the SQL files.
WORDNET_TABLES = {'word', 'attribution'}


def add_game_tables(db):
    for name in SQL_FILES:
        db.executescript((root / name).read_text())


def main(source_path, out_path):
    with tarfile.open(source_path) as source, sqlite3.connect(out_path) as db:
        db.execute("PRAGMA foreign_keys=ON")
        db.execute("CREATE TABLE word(pos TEXT, lemma TEXT, PRIMARY KEY(pos,lemma)) WITHOUT ROWID")
        for suffix, pos in [('noun','noun'), ('verb','verb'), ('adj','adjective'), ('adv','adverb')]:
            lines = source.extractfile('dict/index.' + suffix)
            db.executemany("INSERT INTO word VALUES (?,?)",
                           ((pos, line.split()[0].decode('ascii')) for line in lines if not line.startswith(b' ')))
        db.execute("CREATE TABLE attribution(notice TEXT)")
        db.execute("INSERT INTO attribution VALUES (?)", ((root/'LICENSE-WordNet').read_text(),))
        add_game_tables(db)


if __name__ == '__main__':
    main(sys.argv[1], sys.argv[2])
