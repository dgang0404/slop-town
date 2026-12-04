// SPDX-License-Identifier: GPL-3.0-or-later
// Package lexicon reads the bundled offline content database.
package lexicon

import (
	"context"
	"database/sql"
	_ "embed"
	"fmt"
	"slices"
	"strings"
	"sync"

	"github.com/dgang0404/slop-town/internal/simulation/catalog"
	_ "modernc.org/sqlite"
)

//go:embed words.sqlite3
var database []byte

type wordIndex struct {
	words    map[string][]string
	patterns map[string]string
	staff    map[string][]catalog.StaffPost
}

var load = sync.OnceValues(func() (*wordIndex, error) {
	db, err := sql.Open("sqlite", ":memory:")
	if err != nil {
		return nil, err
	}
	defer db.Close()
	ctx := context.Background()
	conn, err := db.Conn(ctx)
	if err != nil {
		return nil, err
	}
	defer conn.Close()
	if err := conn.Raw(func(driver any) error { return driver.(interface{ Deserialize([]byte) error }).Deserialize(database) }); err != nil {
		return nil, err
	}
	c := &wordIndex{words: map[string][]string{}, patterns: map[string]string{}, staff: map[string][]catalog.StaffPost{}}
	rows, err := conn.QueryContext(ctx, "SELECT role, lemma FROM choice JOIN word USING(pos,lemma) ORDER BY role,lemma")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var role, word string
		if err := rows.Scan(&role, &word); err != nil {
			return nil, err
		}
		c.words[role] = append(c.words[role], word)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	patterns, err := conn.QueryContext(ctx, "SELECT id,body FROM pattern")
	if err != nil {
		return nil, err
	}
	defer patterns.Close()
	for patterns.Next() {
		var id, body string
		if err := patterns.Scan(&id, &body); err != nil {
			return nil, err
		}
		c.patterns[id] = body
	}
	if err := patterns.Err(); err != nil {
		return nil, err
	}
	jobs, err := conn.QueryContext(ctx, "SELECT workplace, role, station FROM workplace_staff ORDER BY workplace, shift_order")
	if err != nil {
		return nil, err
	}
	defer jobs.Close()
	for jobs.Next() {
		var kind string
		var post catalog.StaffPost
		if err := jobs.Scan(&kind, &post.Role, &post.Station); err != nil {
			return nil, err
		}
		c.staff[kind] = append(c.staff[kind], post)
	}
	return c, jobs.Err()
})

func Food(draw func(string) uint64) (source, food, detail string, err error) {
	c, err := load()
	if err != nil {
		return "", "", "", err
	}
	var parts []string
	for _, role := range []string{"material", "source", "food", "offer", "manner"} {
		words := c.words[role]
		if len(words) == 0 {
			return "", "", "", fmt.Errorf("missing food generation role %q", role)
		}
		word := words[draw(role)%uint64(len(words))]
		if role == "food" {
			food = word
		}
		if role == "offer" {
			word = strings.ToUpper(word[:1]) + word[1:]
		}
		parts = append(parts, "{"+role+"}", word)
	}
	fill := strings.NewReplacer(parts...)
	if c.patterns["source"] == "" || c.patterns["detail"] == "" {
		return "", "", "", fmt.Errorf("missing food generation pattern")
	}
	return fill.Replace(c.patterns["source"]), food, fill.Replace(c.patterns["detail"]), nil
}

func Furnishings(draw func(string) uint64) (container, utensil, containerDetail, utensilDetail string, err error) {
	c, err := load()
	if err != nil {
		return "", "", "", "", err
	}
	pick := func(role string) string {
		options := c.words[role]
		if len(options) == 0 {
			return ""
		}
		return options[draw(role)%uint64(len(options))]
	}
	container, utensil = pick("supply-container"), pick("utensil")
	containerDetail, utensilDetail = c.patterns["container-detail"], c.patterns["utensil-detail"]
	if container == "" || utensil == "" || containerDetail == "" || utensilDetail == "" {
		err = fmt.Errorf("incomplete furnishing catalog")
	}
	return
}

// Workplace describes a place compatible with the current baking routine.
func Workplace(draw func(string) uint64) (catalog.Workplace, error) {
	var work catalog.Workplace
	c, err := load()
	if err != nil {
		return work, err
	}
	parts := []string{}
	for _, role := range []string{"baking-workplace", "material", "entrance"} {
		words := c.words[role]
		if len(words) == 0 {
			return work, fmt.Errorf("missing workplace role %q", role)
		}
		word := words[draw(role)%uint64(len(words))]
		if role == "baking-workplace" {
			work.Kind = word
		} else {
			parts = append(parts, "{"+role+"}", word)
		}
	}
	pattern := c.patterns["workplace-entrance"]
	if pattern == "" {
		return work, fmt.Errorf("missing workplace entrance pattern")
	}
	work.Entrance = strings.NewReplacer(parts...).Replace(pattern)
	work.Staff = slices.Clone(c.staff[work.Kind])
	if len(work.Staff) == 0 {
		return work, fmt.Errorf("missing staff for workplace %q", work.Kind)
	}
	return work, nil
}
