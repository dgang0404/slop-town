// SPDX-License-Identifier: GPL-3.0-or-later
package listen

import (
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/dgang0404/slop-town/internal/music"
	"github.com/dgang0404/slop-town/internal/sound"
)

func TestTheListeningPage(t *testing.T) {
	h := Handler()
	get := func(path string) *httptest.ResponseRecorder {
		w := httptest.NewRecorder()
		h.ServeHTTP(w, httptest.NewRequest("GET", path, nil))
		return w
	}
	page := get("/").Body.String()
	for _, p := range music.Pieces {
		if !strings.Contains(page, `data-from="/music/`+p.ID+`"`) {
			t.Error(p.ID)
		}
	}
	for _, k := range sound.Kinds {
		if !strings.Contains(page, `data-from="/sound/`+k.ID+`"`) {
			t.Error(k.ID)
		}
	}
	for path, want := range map[string]int{"/music/blue-danube?seed=42": 200, "/sound/bell?seed=42": 200, "/music/no": 404, "/sound/no?seed=1": 404, "/sound/bell?seed=x": 404} {
		if w := get(path); w.Code != want || want == 200 && w.Header().Get("Content-Type") != "audio/wav" {
			t.Error(path, w.Code)
		}
	}
}
