#!/bin/sh
# Tries a playtest download as someone new would: scripts/check-playtest.sh FILE
# It's unpacked in an empty folder with an empty home and no network, starts a
# game, plays a day, and goes on with the save. A .zip is tried through Wine.
set -eu
file=$(realpath "$1")
place=$(mktemp -d)
trap 'rm -rf "$place"' EXIT
mkdir "$place/home" "$place/elsewhere"
cd "$place"
case $file in
*.zip) unzip -q "$file"; run="wine" program=sloptown.exe ;;
*) tar -xzf "$file"; run="" program=sloptown ;;
esac
game=$(echo "$place"/slop-town-*)
cd elsewhere # Started from another folder, its packs and saves are still beside it.

play() { # play COMMANDS...: one line each, with nothing of this computer's but the programs.
	printf '%s\n' "$@" | env -i PATH=/usr/bin:/bin HOME="$place/home" WINEDEBUG=-all TERM=dumb \
		unshare -rn $run "$game/$program"
}
need() { # need TEXT FILE
	grep -q "$1" "$2" || { echo "missing: $1" >&2; tail -n 40 "$2" >&2; exit 1; }
}
if unshare -rn sh -c 'exec 3<>/dev/tcp/1.1.1.1/53' 2>/dev/null; then echo "the network is still on" >&2; exit 1; fi

play "look" "go out" "go out" "look" "wait until evening" "wait until evening" "wait until evening" "go home" "sleep" "sleep" "time" "quit" > first.txt
need "Slop Town, " first.txt
need "Enter one command per line" first.txt # The plain text a screen reader gets.
need "You wake" first.txt
play "" "time" "look" "quit" > second.txt
need "Town 1, last played" second.txt
grep -h "^It's \|o'clock\|day " first.txt second.txt | tail -n 4
if LC_ALL=C grep -q "$(printf '\033')" first.txt second.txt; then echo "terminal codes in the plain text" >&2; exit 1; fi
if grep -n "{[a-z_]*}" first.txt second.txt; then echo "an unfilled word" >&2; exit 1; fi
env -i PATH=/usr/bin:/bin HOME="$place/home" WINEDEBUG=-all $run "$game/$program" mods > mods.txt
need "murder-mystery" mods.txt
if grep -i "adult" mods.txt; then echo "an adult pack is in the download" >&2; exit 1; fi
for licence in Slop-Town-code Slop-Town-words-and-art WordNet SOURCE; do [ -s "$game/licences/$licence.txt" ]; done
ls "$game/saves"
echo "$(basename "$file"): started with no network, played into day two, reopened its save."
