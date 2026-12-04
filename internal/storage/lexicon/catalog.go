// SPDX-License-Identifier: GPL-3.0-or-later
// Package lexicon reads the bundled offline content database.
package lexicon

import (
	"context"
	"database/sql"
	_ "embed"
	"fmt"
	"strings"
	"sync"

	_ "modernc.org/sqlite"
)

//go:embed words.sqlite3
var database []byte

type catalog struct {
	words    map[string][]string
	patterns map[string]string
}

var load = sync.OnceValues(func() (*catalog, error) {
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
	c := &catalog{map[string][]string{}, map[string]string{}}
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
	return c, patterns.Err()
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
func Workplace(draw func(string) uint64) (kind, entrance string, err error) {
	c, err := load()
	if err != nil {
		return "", "", err
	}
	parts := []string{}
	for _, role := range []string{"baking-workplace", "material", "entrance"} {
		words := c.words[role]
		if len(words) == 0 {
			return "", "", fmt.Errorf("missing workplace role %q", role)
		}
		word := words[draw(role)%uint64(len(words))]
		if role == "baking-workplace" {
			kind = word
		} else {
			parts = append(parts, "{"+role+"}", word)
		}
	}
	pattern := c.patterns["workplace-entrance"]
	if pattern == "" {
		return "", "", fmt.Errorf("missing workplace entrance pattern")
	}
	return kind, strings.NewReplacer(parts...).Replace(pattern), nil
}
