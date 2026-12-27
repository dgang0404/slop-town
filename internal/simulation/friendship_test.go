// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"slices"
	"strings"
	"testing"
)

// Friendship has five levels: each takes more liking, trust and history of
// both, small talk alone doesn't get there, and it slips back.
func TestFiveLevelsOfFriendship(t *testing.T) {
	t.Parallel()
	b := townWith(t, 42, TownTown, 0, -1, nil).town
	b.now = 40 * minutesPerDay
	var pair []string
	for _, id := range b.townsfolkIDs() {
		if !b.isChild(id) && b.Entities[id].Partner == "" && (len(pair) == 0 || !b.kin(pair[0], id)) {
			if pair = append(pair, id); len(pair) == 2 {
				break
			}
		}
	}
	a, z := pair[0], pair[1]
	set := func(fond, trust, seen int, r Bond) int {
		for _, p := range [][2]string{{a, z}, {z, a}} {
			withTraits(b, p[0], func(e *SpatialEntity) {
				e.Affection, e.Trust = setLevel(e.Affection, p[1], fond), setLevel(e.Trust, p[1], trust)
				e.SeenDays, e.SeenLast = nil, nil
				if seen > 0 {
					e.SeenDays, e.SeenLast = map[string]int{p[1]: seen}, map[string]int64{p[1]: townDay(b.now)}
				}
				e.Mood, e.MoodFade = 2, 60
			})
			b.changeBond(p[0], p[1], func(x *Bond) { *x = r })
		}
		return b.friendship(a, z)
	}
	long := Bond{Deep: 5, DeepSince: townDay(b.now) - 20, Support: 1}
	for _, tc := range []struct {
		what              string
		fond, trust, seen int
		bond              Bond
		want              int
	}{
		{"a face", 2, 10, 4, long, notFriends},
		{"liked", 3, 0, 0, Bond{}, aFriend},
		{"trusted a little", 5, 1, 0, Bond{}, goodFriend},
		{"no trust", 10, 0, 4, long, aFriend},
		{"trusted", 6, 3, 4, Bond{}, closeFriend},
		{"hardly met", 6, 3, 1, Bond{}, goodFriend},
		{"small talk only", 10, 10, 4, Bond{}, closeFriend},
		{"deep talks and help", 8, 5, 4, Bond{Deep: 2, DeepSince: 1, Support: 1}, superClose},
		{"not yet long", 10, 10, 4, Bond{Deep: 5, DeepSince: townDay(b.now) - 3, Support: 1}, superClose},
		{"all of it", 9, 7, 4, long, closestFriend},
		{"drifted", 7, 7, 4, long, closeFriend},
		{"quarrelled", 10, 10, 4, Bond{Deep: 5, DeepSince: 1, Support: 1, AtOdds: true}, notFriends},
	} {
		if got := set(tc.fond, tc.trust, tc.seen, tc.bond); got != tc.want {
			t.Error(tc.what, "is", got, "not", tc.want)
		}
	}
	set(10, 10, 4, long)
	withTraits(b, z, func(e *SpatialEntity) { e.Affection = setLevel(e.Affection, a, 3) })
	if b.friendship(a, z) != aFriend || b.friendship(z, a) != aFriend {
		t.Error("it isn't the lower of the two")
	}

	// Each level opens its own talk, and the words are whole.
	opens := func() (kinds []string) {
		for _, c := range b.loopChoices(a, z) {
			kind, move, _ := strings.Cut(strings.TrimPrefix(c.Line.Topic, loopTopic), "/")
			if deepTalks[kind] > 0 && move == "open" {
				kinds = append(kinds, kind)
			}
		}
		slices.Sort(kinds)
		return kinds
	}
	set(5, 5, 4, long)
	if got := opens(); len(got) != 0 {
		t.Error("good friends are offered", got)
	}
	set(6, 3, 4, long)
	if got := opens(); !slices.Equal(got, []string{"past"}) {
		t.Error("close friends are offered", got)
	}
	set(10, 10, 4, long)
	if got := opens(); !slices.Equal(got, []string{"fear", "mean", "past"}) {
		t.Error("the closest are offered", got)
	}
	went := map[string]int{}
	for day := range 40 {
		b.now = int64(60+day)*minutesPerDay + 600
		for kind := range deepTalks {
			set(9, 8, 4, Bond{Deep: 5, DeepSince: 1, Support: 1})
			before := b.Entities[a].Bonds[z].Deep
			x := b.loopTalk(a, z, DialogueChoice{Line: SpeechLine{Topic: loopTopic + kind + "/open", Intent: "personal"}}).payload.Dialogue
			all := x.Words + x.Reply + strings.Join(x.Loop[:], " ")
			if strings.ContainsAny(all, "{}_~") || x.Words == "" || x.Reply == "" {
				t.Fatal(kind, "isn't whole:", all)
			}
			if r := b.Entities[a].Bonds[z]; r.Deep > before {
				went[kind]++
				if r.Deep != before+1 || r.DeepDay != townDay(b.now) || b.Entities[z].Trust[a] != 9 {
					t.Error("a deep talk left", r.Deep, r.DeepDay, b.Entities[z].Trust[a])
				}
			}
			if day < 2 {
				t.Log(kind+":", x.Words, "/", x.Reply, "/", strings.Join(x.Loop[:], " / "))
			}
		}
	}
	if len(went) != len(deepTalks) {
		t.Error("only these ever went deep:", went)
	}
	if err := b.Validate(); err != nil {
		t.Error(err)
	}
	if set(10, 10, 4, long); !slices.Contains(b.friendsOf(a), "closest friends with "+b.theName(z)) {
		t.Error("the Creep Sheet says", b.friendsOf(a))
	}
}
