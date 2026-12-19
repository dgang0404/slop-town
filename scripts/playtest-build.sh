#!/bin/sh
# Makes the playtest downloads: scripts/playtest-build.sh [VERSION] [FOLDER]
# One file each for Linux, Windows and macOS in dist/, holding the game, the
# packs it comes with, how to play, and every licence. It's built from the
# last commit, not the working files, so a version always names one source.
set -eu
cd "$(dirname "$0")/.."
version=${1:-playtest-1}
out=${2:-dist}
case $version in *[!a-zA-Z0-9.-]*) echo "a version is letters, digits, dots and dashes" >&2; exit 2 ;; esac
mkdir -p "$out"
out=$(cd "$out" && pwd)
work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT

commit=$(git rev-parse HEAD)
when=$(git log -1 --format=%ct)
mkdir "$work/source"
git archive HEAD | tar -x -C "$work/source"
cd "$work/source"
export CGO_ENABLED=0 GOFLAGS=-mod=readonly GOWORK=off

# The packs that come with the game. Adult packs are refused.
packs="example-lists hedge-magic murder-mystery"
for pack in $packs; do
	go run ./cmd/packcheck -release "content/$pack"
done

# What every copy holds besides the game itself.
common=$work/common
mkdir -p "$common/content" "$common/mods" "$common/licences"
for pack in $packs; do cp -r "content/$pack" "$common/content/"; done
echo "Put packs of your own here, each in its own folder." > "$common/mods/README.txt"
cp docs/playtest/PLAYTEST.txt "$common/"
cp LICENSE-CODE "$common/licences/Slop-Town-code.txt"
cp LICENSE "$common/licences/Slop-Town-words-and-art.txt"
cp internal/storage/lexicon/LICENSE-WordNet "$common/licences/WordNet.txt"
cp internal/view/assets/credits.txt "$common/licences/art-and-fonts.txt"
cp internal/view/assets/tiles/kenney-1bit/License.txt "$common/licences/Kenney-1-bit-pack.txt"
for font in internal/view/assets/fonts/*/OFL.txt; do
	cp "$font" "$common/licences/font-$(basename "$(dirname "$font")").txt"
done
cp "$(go env GOROOT)/LICENSE" "$common/licences/Go.txt"
for system in linux windows darwin; do
	GOOS=$system go list -deps -f '{{with .Module}}{{if not .Main}}{{.Path}} {{.Dir}}{{end}}{{end}}' ./cmd/sloptown
done | sort -u | while read -r module dir; do
	licence=$(find "$dir" -maxdepth 1 -iname 'LICEN[SC]E*' | sort | head -n 1)
	[ -n "$licence" ] || { echo "no licence found for $module" >&2; exit 1; }
	cp "$licence" "$common/licences/$(echo "$module" | tr / -).txt"
done
cat > "$common/licences/SOURCE.txt" <<END
Slop Town $version was made from https://github.com/dgang0404/slop-town
at commit $commit. The code is under the GNU General Public License,
version 3 or later, and the words and art under Creative Commons
Attribution-ShareAlike 4.0, except where another file here says otherwise.
END

for target in linux/amd64 windows/amd64 darwin/arm64 darwin/amd64; do
	system=${target%/*} chip=${target#*/}
	name=slop-town-$version-$system-$chip
	case $system in darwin) name=slop-town-$version-mac-$chip ;; esac
	dir=$work/$name
	cp -r "$common" "$dir"
	program=sloptown
	if [ "$system" = windows ]; then
		program=sloptown.exe
		sed -i 's/$/\r/' "$dir/PLAYTEST.txt" # Older editors there want it.
	fi
	GOOS=$system GOARCH=$chip go build -trimpath -buildvcs=false -ldflags "-s -w -X main.version=$version" -o "$dir/$program" ./cmd/sloptown
	find "$dir" -exec touch -d "@$when" {} + # The same source makes the same files.
	if [ "$system" = windows ]; then
		rm -f "$out/$name.zip"
		(cd "$work" && find "$name" | LC_ALL=C sort | TZ=UTC zip -qX "$out/$name.zip" -@)
	else
		tar -C "$work" --sort=name --owner=0 --group=0 --numeric-owner --mtime="@$when" --mode=u+rw,go+r -cf - "$name" | gzip -n > "$out/$name.tar.gz"
	fi
done
cd "$out"
sha256sum slop-town-"$version"-* > "slop-town-$version-sha256.txt"
ls -l slop-town-"$version"-*
