// SPDX-License-Identifier: GPL-3.0-or-later
package lexicon

import (
	"context"
	"database/sql"
	"fmt"
	"maps"
	"slices"

	"github.com/dgang0404/slop-town/internal/simulation/catalog"
)

// readVeganFood reads what a vegan-only town calls its food (vegan.sql). It
// follows readTaskWords, whose words it starts from.
func (c *wordIndex) readVeganFood(ctx context.Context, conn *sql.Conn) error {
	c.vegan = catalog.VeganFood{Names: map[string]string{}, Tasks: map[string]map[string]catalog.TaskWords{}}
	read := func(query string, row func(*sql.Rows) error) error {
		rows, err := conn.QueryContext(ctx, query)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			if err := row(rows); err != nil {
				return err
			}
		}
		return rows.Err()
	}
	if err := read("SELECT name,vegan FROM vegan_name", func(rows *sql.Rows) error {
		var name, vegan string
		err := rows.Scan(&name, &vegan)
		c.vegan.Names[name] = vegan
		return err
	}); err != nil {
		return err
	}
	if err := read("SELECT kind FROM vegan_no_place ORDER BY kind", func(rows *sql.Rows) error {
		var kind string
		err := rows.Scan(&kind)
		c.vegan.NoPlaces = append(c.vegan.NoPlaces, kind)
		return err
	}); err != nil {
		return err
	}
	return read("SELECT place,action,thing,rough,good FROM vegan_task", func(rows *sql.Rows) error {
		var place, action, thing, rough, good string
		if err := rows.Scan(&place, &action, &thing, &rough, &good); err != nil {
			return err
		}
		words, ok := c.taskWords[place][action]
		if !ok {
			return fmt.Errorf("vegan words for unknown task %q at %q", action, place)
		}
		words.Thing, words.Rough, words.Good = thing, rough, good
		if c.vegan.Tasks[place] == nil {
			c.vegan.Tasks[place] = map[string]catalog.TaskWords{}
		}
		c.vegan.Tasks[place][action] = words
		return nil
	})
}

// VeganFood is what food is called in a vegan-only town.
func VeganFood() (catalog.VeganFood, error) {
	c, err := load()
	if err != nil {
		return catalog.VeganFood{}, err
	}
	food := catalog.VeganFood{Names: maps.Clone(c.vegan.Names), Tasks: map[string]map[string]catalog.TaskWords{}, NoPlaces: slices.Clone(c.vegan.NoPlaces)}
	for place, tasks := range c.vegan.Tasks {
		food.Tasks[place] = maps.Clone(tasks)
	}
	return food, nil
}
