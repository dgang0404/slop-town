// SPDX-License-Identifier: GPL-3.0-or-later
// Package lexicon reads the bundled offline content database.
package lexicon

import (
	"context"
	"database/sql"
	_ "embed"
	"fmt"
	"maps"
	"slices"
	"strings"
	"sync"

	"github.com/dgang0404/slop-town/internal/simulation/catalog"
	_ "modernc.org/sqlite"
)

//go:embed words.sqlite3
var database []byte

type wordIndex struct {
	bugs             []catalog.Bug
	bugDetails       []string
	crops            []catalog.Crop
	businessEntrance catalog.Duty
	words            map[string][]string
	patterns         map[string]string
	workplaceKinds   []string
	duties           map[string]catalog.Duty                 // Every task, by action (work_task).
	goods            map[string]string                       // workplace kind → what its bench turns out
	inputs           map[string][]catalog.SupplyInput        // workplace kind → what it takes in
	customers        map[string][]string                     // workplace kind → who takes what it makes
	stock            map[string]catalog.Stock                // workplace kind → its stock
	vegan            catalog.VeganFood                       // vegan.go
	taskWords        map[string]map[string]catalog.TaskWords // workplace kind → action → its words there
	fixtures         map[string][]roomFixtureRow
	hints            map[string]string
	playerRoles      []catalog.PlayerRole
	playerReasons    []catalog.PlayerReason
	roleAbilities    map[string][]catalog.RoleAbilityDelta
	pronounSets      []catalog.PlayerProfile
	identities       []catalog.CastIdentity
	attractions      []string
	streetBusinesses []catalog.StreetBusiness
	settings         []catalog.Setting
	regionPlaces     map[string][]catalog.SettingPlace
	placeRoles       map[string][]catalog.PlaceRole
	wares            []catalog.Ware
	lawOffices       []catalog.LawOffice
	roleWork         map[string]map[string]roleWorkRow // kind → role ("" the keeper) → their work (role_work).
	roleExperience   map[string]map[string][]string    // kind → role → what a workplace's post starts good at.
}

type roomFixtureRow struct {
	id, entityKind, nounRole, detailPattern, namePattern, placement string
	subtlePattern                                                   string // Found only by looking closer, if any (version 199).
	quietPattern                                                    string // Caught only by listening closely, if any (version 200).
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
	c := &wordIndex{words: map[string][]string{}, patterns: map[string]string{}, fixtures: map[string][]roomFixtureRow{}, hints: map[string]string{}}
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
		c.words[role] = append(c.words[role], strings.ReplaceAll(word, "_", " ")) // WordNet's rolling_pin is a rolling pin.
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
	if err = c.readJobs(ctx, conn); err != nil {
		return nil, err
	}
	fixtures, err := conn.QueryContext(ctx, "SELECT location,fixture_id,entity_kind,noun_role,detail_pattern,name_pattern,placement,subtle_pattern,quiet_pattern FROM room_fixture ORDER BY location,fixture_order")
	if err != nil {
		return nil, err
	}
	defer fixtures.Close()
	for fixtures.Next() {
		var loc string
		var row roomFixtureRow
		if err := fixtures.Scan(&loc, &row.id, &row.entityKind, &row.nounRole, &row.detailPattern, &row.namePattern, &row.placement, &row.subtlePattern, &row.quietPattern); err != nil {
			return nil, err
		}
		c.fixtures[loc] = append(c.fixtures[loc], row)
	}
	if err := fixtures.Err(); err != nil {
		return nil, err
	}
	hints, err := conn.QueryContext(ctx, "SELECT prefix,hint FROM command_hint")
	if err != nil {
		return nil, err
	}
	defer hints.Close()
	for hints.Next() {
		var prefix, hint string
		if err := hints.Scan(&prefix, &hint); err != nil {
			return nil, err
		}
		c.hints[prefix] = hint
	}
	if err := hints.Err(); err != nil {
		return nil, err
	}
	reasons, err := conn.QueryContext(ctx, "SELECT id, label, line, told, local FROM player_reason ORDER BY id")
	if err != nil {
		return nil, err
	}
	defer reasons.Close()
	for reasons.Next() {
		var row catalog.PlayerReason
		if err := reasons.Scan(&row.ID, &row.Label, &row.Line, &row.Told, &row.Local); err != nil {
			return nil, err
		}
		c.playerReasons = append(c.playerReasons, row)
	}
	if err := reasons.Err(); err != nil {
		return nil, err
	}
	roles, err := conn.QueryContext(ctx, "SELECT id, label FROM player_role ORDER BY id")
	if err != nil {
		return nil, err
	}
	defer roles.Close()
	for roles.Next() {
		var row catalog.PlayerRole
		if err := roles.Scan(&row.ID, &row.Label); err != nil {
			return nil, err
		}
		c.playerRoles = append(c.playerRoles, row)
	}
	if err := roles.Err(); err != nil {
		return nil, err
	}
	abilities, err := conn.QueryContext(ctx, "SELECT role_id, ability, delta FROM player_role_ability ORDER BY role_id, ability")
	if err != nil {
		return nil, err
	}
	defer abilities.Close()
	c.roleAbilities = map[string][]catalog.RoleAbilityDelta{}
	for abilities.Next() {
		var roleID string
		var row catalog.RoleAbilityDelta
		if err := abilities.Scan(&roleID, &row.Name, &row.Delta); err != nil {
			return nil, err
		}
		c.roleAbilities[roleID] = append(c.roleAbilities[roleID], row)
	}
	if err := abilities.Err(); err != nil {
		return nil, err
	}
	pronouns, err := conn.QueryContext(ctx, "SELECT subject,object,possessive FROM pronoun_set ORDER BY id")
	if err != nil {
		return nil, err
	}
	defer pronouns.Close()
	for pronouns.Next() {
		var row catalog.PlayerProfile
		if err := pronouns.Scan(&row.Subject, &row.Object, &row.Possessive); err != nil {
			return nil, err
		}
		c.pronounSets = append(c.pronounSets, row)
	}
	if err := pronouns.Err(); err != nil {
		return nil, err
	}
	identities, err := conn.QueryContext(ctx, "SELECT label, phrase FROM person_identity ORDER BY id")
	if err != nil {
		return nil, err
	}
	defer identities.Close()
	for identities.Next() {
		var row catalog.CastIdentity
		if err := identities.Scan(&row.Label, &row.Phrase); err != nil {
			return nil, err
		}
		c.identities = append(c.identities, row)
	}
	if err := identities.Err(); err != nil {
		return nil, err
	}
	attractions, err := conn.QueryContext(ctx, "SELECT phrase FROM person_attraction ORDER BY id")
	if err != nil {
		return nil, err
	}
	defer attractions.Close()
	for attractions.Next() {
		var phrase string
		if err := attractions.Scan(&phrase); err != nil {
			return nil, err
		}
		c.attractions = append(c.attractions, phrase)
	}
	if err := attractions.Err(); err != nil {
		return nil, err
	}
	goods, err := conn.QueryContext(ctx, "SELECT workplace, goods FROM workplace_goods")
	if err != nil {
		return nil, err
	}
	defer goods.Close()
	c.goods = map[string]string{}
	for goods.Next() {
		var kind, made string
		if err := goods.Scan(&kind, &made); err != nil {
			return nil, err
		}
		c.goods[kind] = made
	}
	if err := goods.Err(); err != nil {
		return nil, err
	}
	if err := c.readTaskWords(ctx, conn); err != nil {
		return nil, err
	}
	if err := c.readVeganFood(ctx, conn); err != nil {
		return nil, err
	}
	if err := c.readWorkplaceSupply(ctx, conn); err != nil {
		return nil, err
	}
	if err := c.readLawOffices(ctx, conn); err != nil {
		return nil, err
	}
	if err := c.readStreetBusinesses(ctx, conn); err != nil {
		return nil, err
	}
	if err := c.placeWork(); err != nil {
		return nil, err
	}
	if err := c.readRoleWork(ctx, conn); err != nil {
		return nil, err
	}
	if err := c.readRoleExperience(ctx, conn); err != nil {
		return nil, err
	}
	if err := c.readWares(ctx, conn); err != nil {
		return nil, err
	}
	if err := c.readPlaceRoles(ctx, conn); err != nil {
		return nil, err
	}
	if err := c.readRegionPlaces(ctx, conn); err != nil {
		return nil, err
	}
	if err := c.readSettings(ctx, conn); err != nil {
		return nil, err
	}
	if err := c.readCrops(ctx, conn); err != nil {
		return nil, err
	}
	if err := c.readBugs(ctx, conn); err != nil {
		return nil, err
	}
	return c, nil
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

// Pronouns picks a seeded pronoun set.
func Pronouns(draw func(string) uint64) (subject, object, possessive string, err error) {
	c, err := load()
	if err != nil {
		return "", "", "", err
	}
	if len(c.pronounSets) == 0 {
		return "", "", "", fmt.Errorf("missing pronoun sets")
	}
	p := c.pronounSets[draw("pronouns")%uint64(len(c.pronounSets))]
	return p.Subject, p.Object, p.Possessive, nil
}

// PlayerProfile picks a seeded role label and pronouns.
func PlayerProfile(draw func(string) uint64) (catalog.PlayerProfile, error) {
	c, err := load()
	if err != nil {
		return catalog.PlayerProfile{}, err
	}
	if len(c.playerRoles) == 0 || len(c.pronounSets) == 0 {
		return catalog.PlayerProfile{}, fmt.Errorf("incomplete player identity catalog")
	}
	profile := c.pronounSets[draw("pronouns")%uint64(len(c.pronounSets))]
	role := c.playerRoles[draw("role")%uint64(len(c.playerRoles))]
	profile.RoleID, profile.Role = role.ID, role.Label
	return profile, nil
}

// PlayerRoles lists the backgrounds a player can have.
func PlayerRoles() ([]catalog.PlayerRole, error) {
	c, err := load()
	if err != nil {
		return nil, err
	}
	return slices.Clone(c.playerRoles), nil
}

// PlayerReasons lists why a player can be in town.
func PlayerReasons() ([]catalog.PlayerReason, error) {
	c, err := load()
	if err != nil {
		return nil, err
	}
	return slices.Clone(c.playerReasons), nil
}

// PlayerRoleAbilities returns starting ability nudges for a seeded role.
func PlayerRoleAbilities(roleID string) ([]catalog.RoleAbilityDelta, error) {
	c, err := load()
	if err != nil {
		return nil, err
	}
	return slices.Clone(c.roleAbilities[roleID]), nil
}

// CastIdentity picks a seeded identity and a seeded attraction. The draw
// names "identity" and "attraction" separately, so neither follows the other.
func CastIdentity(draw func(string) uint64) (catalog.CastIdentity, error) {
	c, err := load()
	if err != nil {
		return catalog.CastIdentity{}, err
	}
	if len(c.identities) == 0 || len(c.attractions) == 0 {
		return catalog.CastIdentity{}, fmt.Errorf("incomplete cast identity catalog")
	}
	identity := c.identities[draw("identity")%uint64(len(c.identities))]
	identity.Attraction = c.attractions[draw("attraction")%uint64(len(c.attractions))]
	return identity, nil
}

// Identities lists the identities and attractions a player can choose.
func Identities() ([]catalog.CastIdentity, []string, error) {
	c, err := load()
	if err != nil {
		return nil, nil, err
	}
	return slices.Clone(c.identities), slices.Clone(c.attractions), nil
}

// WorkplaceKinds returns the kinds a starting workplace can be.
func WorkplaceKinds() ([]string, error) {
	c, err := load()
	if err != nil {
		return nil, err
	}
	return slices.Clone(c.workplaceKinds), nil
}

// Pattern returns one saved phrase body.
func Pattern(id string) (string, error) {
	c, err := load()
	if err != nil {
		return "", err
	}
	body := c.patterns[id]
	if body == "" {
		return "", fmt.Errorf("missing pattern %q", id)
	}
	return body, nil
}

// CommandHints returns easy-mode command prefixes and their notes.
func CommandHints() (map[string]string, error) {
	c, err := load()
	if err != nil {
		return nil, err
	}
	return maps.Clone(c.hints), nil
}

// RoomFixtures returns catalog furnishings for a location key such as *workplace or *shop.
func RoomFixtures(location string, draw func(string) uint64) ([]catalog.RoomFixture, error) {
	c, err := load()
	if err != nil {
		return nil, err
	}
	rows := c.fixtures[location]
	if len(rows) == 0 && len(c.fixtures["*shop/"+location]) > 0 {
		rows = c.workplaceFixtures(location) // A kind with no workplace rows of its own.
	}
	if kind, ok := strings.CutPrefix(location, "*shop/"); ok { // A shop: the shared counter, then its kind's own things, if it has any.
		rows = append(slices.Clip(c.fixtures["*shop"]), c.fixtures["*shop/"+kind]...)
	}
	if len(rows) == 0 {
		return nil, fmt.Errorf("missing room fixtures for %q", location)
	}
	out := make([]catalog.RoomFixture, len(rows))
	for i, row := range rows {
		words := c.words[row.nounRole]
		if len(words) == 0 {
			return nil, fmt.Errorf("missing noun role %q", row.nounRole)
		}
		noun := words[draw("room/"+row.id+"/"+row.nounRole)%uint64(len(words))]
		namePat := c.patterns[row.namePattern]
		if namePat == "" {
			return nil, fmt.Errorf("missing fixture name pattern %q", row.namePattern)
		}
		detail := c.patterns[row.detailPattern]
		if detail == "" {
			return nil, fmt.Errorf("missing fixture detail pattern %q", row.detailPattern)
		}
		out[i] = catalog.RoomFixture{
			ID: row.id, EntityKind: row.entityKind, Placement: row.placement,
			Name: strings.NewReplacer("{noun}", noun).Replace(namePat), CloseDetail: detail,
		}
		if row.quietPattern != "" {
			quiet := c.patterns[row.quietPattern]
			if quiet == "" {
				return nil, fmt.Errorf("missing fixture quiet pattern %q", row.quietPattern)
			}
			out[i].Quiet = strings.NewReplacer("{noun}", noun).Replace(quiet)
		}
		if row.subtlePattern != "" {
			if out[i].Subtle = c.patterns[row.subtlePattern]; out[i].Subtle == "" {
				return nil, fmt.Errorf("missing fixture subtle pattern %q", row.subtlePattern)
			}
		}
	}
	return out, nil
}

// readJobs resolves catalog task and practice references once, before play.
func (c *wordIndex) readJobs(ctx context.Context, conn *sql.Conn) error {
	rows, err := conn.QueryContext(ctx, "SELECT t.action,t.equipment,t.kind,p.stat FROM work_task t LEFT JOIN task_practice p ON p.action=t.action ORDER BY t.action,p.stat")
	if err != nil {
		return err
	}
	defer rows.Close()
	tasks := map[string]catalog.Duty{}
	for rows.Next() {
		var action, equipment, kind string
		var stat sql.NullString
		if err := rows.Scan(&action, &equipment, &kind, &stat); err != nil {
			return err
		}
		duty := tasks[action]
		duty.Action, duty.Equipment, duty.Kind = action, equipment, kind
		if stat.Valid {
			duty.Practice = append(duty.Practice, stat.String)
		}
		tasks[action] = duty
	}
	if err := rows.Err(); err != nil {
		return err
	}
	c.duties = tasks
	var action string
	if err := conn.QueryRowContext(ctx, "SELECT action FROM business_task WHERE station='entrance'").Scan(&action); err != nil {
		return err
	}
	c.businessEntrance = tasks[action]
	return nil
}

func (c *wordIndex) readStreetBusinesses(ctx context.Context, conn *sql.Conn) error {
	rows, err := conn.QueryContext(ctx, `SELECT b.kind,b.name,b.job_name,b.opens,b.closes,COALESCE(s.equipment,'')
		FROM street_business b LEFT JOIN street_station s ON s.kind=b.kind ORDER BY b.list_order`)
	if err != nil {
		return err
	}
	defer rows.Close()
	for rows.Next() {
		var row catalog.StreetBusiness
		if err := rows.Scan(&row.ID, &row.Name, &row.Job, &row.Opens, &row.Closes, &row.Station); err != nil {
			return err
		}
		c.streetBusinesses = append(c.streetBusinesses, row)
	}
	return rows.Err()
}

func (c *wordIndex) readLawOffices(ctx context.Context, conn *sql.Conn) error {
	rows, err := conn.QueryContext(ctx, "SELECT kind,name,job_name,number,opens,closes FROM law_office ORDER BY list_order")
	if err != nil {
		return err
	}
	defer rows.Close()
	for rows.Next() {
		var row catalog.LawOffice
		if err := rows.Scan(&row.ID, &row.Name, &row.Job, &row.Number, &row.Opens, &row.Closes); err != nil {
			return err
		}
		c.lawOffices = append(c.lawOffices, row)
	}
	return rows.Err()
}

// LawOffices are the catalog's kinds of law a town may have.
func LawOffices() ([]catalog.LawOffice, error) {
	c, err := load()
	if err != nil {
		return nil, err
	}
	if len(c.lawOffices) == 0 {
		return nil, fmt.Errorf("missing law offices")
	}
	return slices.Clone(c.lawOffices), nil
}

func (c *wordIndex) readWares(ctx context.Context, conn *sql.Conn) error {
	rows, err := conn.QueryContext(ctx, "SELECT kind,name,least,most,food,drink,use,hobby FROM shop_ware ORDER BY kind,list_order")
	if err != nil {
		return err
	}
	defer rows.Close()
	for rows.Next() {
		var row catalog.Ware
		if err := rows.Scan(&row.Kind, &row.Name, &row.Least, &row.Most, &row.Food, &row.Drink, &row.Use, &row.Hobby); err != nil {
			return err
		}
		c.wares = append(c.wares, row)
	}
	return rows.Err()
}

func (c *wordIndex) readCrops(ctx context.Context, conn *sql.Conn) error {
	rows, err := conn.QueryContext(ctx, `SELECT id,kind,crop.name,yield,climates,sown,harvest,keeps,goes_to,rarity,
		COALESCE((SELECT group_concat(name,'|') FROM (SELECT name FROM crop_variety v WHERE v.crop=crop.id ORDER BY name)),''),
		COALESCE(d.name,''),COALESCE(d.least,0),COALESCE(d.most,0) FROM crop LEFT JOIN crop_dish d ON d.crop=crop.id ORDER BY id`)
	if err != nil {
		return err
	}
	defer rows.Close()
	for rows.Next() {
		var row catalog.Crop
		var varieties string
		if err := rows.Scan(&row.ID, &row.Kind, &row.Name, &row.Yield, &row.Climates, &row.Sown, &row.Harvest, &row.Keeps, &row.GoesTo, &row.Rarity, &varieties, &row.Dish.Name, &row.Dish.Least, &row.Dish.Most); err != nil {
			return err
		}
		if varieties != "" {
			row.Varieties = strings.Split(varieties, "|")
		}
		c.crops = append(c.crops, row)
	}
	return rows.Err()
}

// Crops are the real crops a town's farms may grow (crops.sql).
func Crops() ([]catalog.Crop, error) {
	c, err := load()
	if err != nil {
		return nil, err
	}
	out := slices.Clone(c.crops)
	for i := range out {
		out[i].Varieties = slices.Clone(out[i].Varieties)
	}
	return out, nil
}

func (c *wordIndex) readBugs(ctx context.Context, conn *sql.Conn) error {
	rows, err := conn.QueryContext(ctx, "SELECT id,kind,name,place,time,seasons,rarity,wet FROM bug ORDER BY id")
	if err != nil {
		return err
	}
	defer rows.Close()
	for rows.Next() {
		var row catalog.Bug
		if err := rows.Scan(&row.ID, &row.Kind, &row.Name, &row.Place, &row.Time, &row.Seasons, &row.Rarity, &row.Wet); err != nil {
			return err
		}
		c.bugs = append(c.bugs, row)
	}
	if err := rows.Err(); err != nil {
		return err
	}
	words, err := conn.QueryContext(ctx, "SELECT word FROM bug_detail ORDER BY list_order")
	if err != nil {
		return err
	}
	defer words.Close()
	for words.Next() {
		var w string
		if err := words.Scan(&w); err != nil {
			return err
		}
		c.bugDetails = append(c.bugDetails, w)
	}
	return words.Err()
}

// Bugs are the creatures a town may have, and the details that set a
// town's apart (docs/plans/bug-collecting.md).
func Bugs() ([]catalog.Bug, []string, error) {
	c, err := load()
	if err != nil {
		return nil, nil, err
	}
	return slices.Clone(c.bugs), slices.Clone(c.bugDetails), nil
}

// Wares are what each kind of street business sells.
func Wares() ([]catalog.Ware, error) {
	c, err := load()
	if err != nil {
		return nil, err
	}
	return slices.Clone(c.wares), nil
}

// StreetBusinesses are the catalog places a sized town may put on its street.
func StreetBusinesses() ([]catalog.StreetBusiness, error) {
	c, err := load()
	if err != nil {
		return nil, err
	}
	if len(c.streetBusinesses) == 0 {
		return nil, fmt.Errorf("missing street businesses")
	}
	out := slices.Clone(c.streetBusinesses)
	for i := range out {
		out[i].Work = slices.Clone(out[i].Work)
		for j := range out[i].Work {
			out[i].Work[j].Roles = slices.Clone(out[i].Work[j].Roles)
		}
	}
	return out, nil
}

// FrontWork says who does each of a kind of place's tasks by the door, as
// their second duty (role_work.front_action; "" is the keeper): a
// workplace's door watched by its porter, its customers served by its cook.
func FrontWork() (map[string]map[string][]string, error) {
	c, err := load()
	if err != nil {
		return nil, err
	}
	out := map[string]map[string][]string{}
	for kind, roles := range c.roleWork {
		for role, rw := range roles {
			if rw.front == "" || rw.front == rw.action {
				continue
			}
			if out[kind] == nil {
				out[kind] = map[string][]string{}
			}
			out[kind][rw.front] = append(out[kind][rw.front], role)
		}
	}
	for _, actions := range out {
		for action := range actions {
			slices.Sort(actions[action])
		}
	}
	return out, nil
}

func (c *wordIndex) readSettings(ctx context.Context, conn *sql.Conn) error {
	rows, err := conn.QueryContext(ctx, "SELECT id,era,name,oldest_least,oldest_most FROM setting ORDER BY id")
	if err != nil {
		return err
	}
	defer rows.Close()
	index := map[string]int{}
	for rows.Next() {
		var row catalog.Setting
		if err := rows.Scan(&row.ID, &row.Era, &row.Name, &row.OldestLeast, &row.OldestMost); err != nil {
			return err
		}
		index[row.ID] = len(c.settings)
		c.settings = append(c.settings, row)
	}
	if err := rows.Err(); err != nil {
		return err
	}
	places, err := conn.QueryContext(ctx, `SELECT p.setting,p.kind,COALESCE(p.name,''),COALESCE(p.job_name,'')
		FROM place_in_setting p JOIN street_business b ON b.kind=p.kind ORDER BY p.setting,b.list_order`)
	if err != nil {
		return err
	}
	defer places.Close()
	for places.Next() {
		var id string
		var p catalog.SettingPlace
		if err := places.Scan(&id, &p.Kind, &p.Name, &p.Job); err != nil {
			return err
		}
		i, ok := index[id]
		if !ok {
			return fmt.Errorf("place in unknown setting %q", id)
		}
		c.settings[i].Places = append(c.settings[i].Places, p)
	}
	if err := places.Err(); err != nil {
		return err
	}
	flavours, err := conn.QueryContext(ctx, `SELECT s.setting,f.id,f.name,COALESCE((SELECT group_concat(kind,' ') FROM
		(SELECT kind FROM flavour_place WHERE flavour=f.id ORDER BY list_order)),'')
		FROM flavour_setting s JOIN town_flavour f ON f.id=s.flavour ORDER BY s.setting,f.id`)
	if err != nil {
		return err
	}
	defer flavours.Close()
	for flavours.Next() {
		var id, kinds string
		var f catalog.Flavour
		if err := flavours.Scan(&id, &f.ID, &f.Name, &kinds); err != nil {
			return err
		}
		i, ok := index[id]
		if !ok {
			return fmt.Errorf("flavour in unknown setting %q", id)
		}
		f.Places = strings.Fields(kinds)
		c.settings[i].Flavours = append(c.settings[i].Flavours, f)
	}
	if err := flavours.Err(); err != nil {
		return err
	}
	closed, err := conn.QueryContext(ctx, `SELECT s.setting,c.id,c.name,c.edge,c.large_only,COALESCE((SELECT group_concat(kind,' ') FROM
		(SELECT x.kind FROM closed_in_site x JOIN street_business k ON k.kind=x.kind WHERE x.closed_in=c.id ORDER BY k.list_order)),'')
		FROM closed_in_setting s JOIN closed_in c ON c.id=s.closed_in ORDER BY s.setting,c.id`)
	if err != nil {
		return err
	}
	defer closed.Close()
	for closed.Next() {
		var id, sites string
		var r catalog.ClosedIn
		if err := closed.Scan(&id, &r.ID, &r.Name, &r.Edge, &r.Large, &sites); err != nil {
			return err
		}
		r.Sites = strings.Fields(sites)
		i, ok := index[id]
		if !ok {
			return fmt.Errorf("why nobody leaves, in unknown setting %q", id)
		}
		c.settings[i].ClosedIn = append(c.settings[i].ClosedIn, r)
	}
	if err := closed.Err(); err != nil {
		return err
	}
	roles, err := conn.QueryContext(ctx, `SELECT setting,kind,role,name FROM role_in_setting ORDER BY setting,kind,role`)
	if err != nil {
		return err
	}
	defer roles.Close()
	for roles.Next() {
		var id, kind, role, name string
		if err := roles.Scan(&id, &kind, &role, &name); err != nil {
			return err
		}
		i, ok := index[id]
		if !ok {
			return fmt.Errorf("role name in unknown setting %q", id)
		}
		if c.settings[i].Roles == nil {
			c.settings[i].Roles = map[string]map[string]string{}
		}
		if c.settings[i].Roles[kind] == nil {
			c.settings[i].Roles[kind] = map[string]string{}
		}
		c.settings[i].Roles[kind][role] = name
	}
	return roles.Err()
}

func (c *wordIndex) readRegionPlaces(ctx context.Context, conn *sql.Conn) error {
	rows, err := conn.QueryContext(ctx, `SELECT p.region,p.kind,COALESCE(p.name,''),COALESCE(p.job_name,'')
		FROM place_in_region p JOIN street_business b ON b.kind=p.kind ORDER BY p.region,b.list_order`)
	if err != nil {
		return err
	}
	defer rows.Close()
	c.regionPlaces = map[string][]catalog.SettingPlace{}
	for rows.Next() {
		var region string
		var p catalog.SettingPlace
		if err := rows.Scan(&region, &p.Kind, &p.Name, &p.Job); err != nil {
			return err
		}
		c.regionPlaces[region] = append(c.regionPlaces[region], p)
	}
	return rows.Err()
}

// RegionPlaces are the places' names in each region besides England's own:
// a Midwest town's diner and drugstore.
func RegionPlaces() (map[string][]catalog.SettingPlace, error) {
	c, err := load()
	if err != nil {
		return nil, err
	}
	return maps.Clone(c.regionPlaces), nil
}

// Settings lists the eras a new town can be set in.
func Settings() ([]catalog.Setting, error) {
	c, err := load()
	if err != nil {
		return nil, err
	}
	if len(c.settings) == 0 {
		return nil, fmt.Errorf("missing settings")
	}
	return slices.Clone(c.settings), nil
}

func (c *wordIndex) readPlaceRoles(ctx context.Context, conn *sql.Conn) error {
	rows, err := conn.QueryContext(ctx, "SELECT kind,role,least,most FROM place_role ORDER BY kind,list_order")
	if err != nil {
		return err
	}
	defer rows.Close()
	c.placeRoles = map[string][]catalog.PlaceRole{}
	for rows.Next() {
		var kind string
		var r catalog.PlaceRole
		if err := rows.Scan(&kind, &r.Role, &r.Least, &r.Most); err != nil {
			return err
		}
		c.placeRoles[kind] = append(c.placeRoles[kind], r)
	}
	return rows.Err()
}

// PlaceRoles lists the roles at each kind of place besides its keeper.
func PlaceRoles() (map[string][]catalog.PlaceRole, error) {
	c, err := load()
	if err != nil {
		return nil, err
	}
	roles := make(map[string][]catalog.PlaceRole, len(c.placeRoles))
	for k, v := range c.placeRoles {
		roles[k] = slices.Clone(v)
	}
	return roles, nil
}

// readWorkplaceSupply reads what each workplace kind takes in and who takes
// what it makes (full-town-cleanup.md, step 3, part 4, piece 3).
func (c *wordIndex) readWorkplaceSupply(ctx context.Context, conn *sql.Conn) error {
	rows, err := conn.QueryContext(ctx, "SELECT workplace,supplier,goods FROM workplace_input ORDER BY workplace,list_order")
	if err != nil {
		return err
	}
	defer rows.Close()
	c.inputs = map[string][]catalog.SupplyInput{}
	for rows.Next() {
		var kind string
		var in catalog.SupplyInput
		if err := rows.Scan(&kind, &in.Supplier, &in.Goods); err != nil {
			return err
		}
		c.inputs[kind] = append(c.inputs[kind], in)
	}
	if err := rows.Err(); err != nil {
		return err
	}
	takers, err := conn.QueryContext(ctx, "SELECT workplace,customer FROM workplace_customer ORDER BY workplace,customer")
	if err != nil {
		return err
	}
	defer takers.Close()
	c.customers = map[string][]string{}
	for takers.Next() {
		var kind, customer string
		if err := takers.Scan(&kind, &customer); err != nil {
			return err
		}
		c.customers[kind] = append(c.customers[kind], customer)
	}
	if err := takers.Err(); err != nil {
		return err
	}
	stock, err := conn.QueryContext(ctx, "SELECT workplace,name,weight_least,weight_most,days_least,days_most FROM workplace_stock")
	if err != nil {
		return err
	}
	defer stock.Close()
	c.stock = map[string]catalog.Stock{}
	for stock.Next() {
		var kind string
		var s catalog.Stock
		if err := stock.Scan(&kind, &s.Name, &s.WeightLeast, &s.WeightMost, &s.DaysLeast, &s.DaysMost); err != nil {
			return err
		}
		c.stock[kind] = s
	}
	c.workplaceKinds = slices.Sorted(maps.Keys(c.stock)) // Every kind can be the workplace (piece 6).
	return stock.Err()
}

// readTaskWords reads each task's words at each workplace kind
// (full-town-cleanup.md, step 3, part 4, piece 3).
func (c *wordIndex) readTaskWords(ctx context.Context, conn *sql.Conn) error {
	rows, err := conn.QueryContext(ctx, "SELECT place,action,verb,doing,done,thing,rough,good,minutes_least,minutes_most,rest_least,rest_most FROM task_words ORDER BY place,action")
	if err != nil {
		return err
	}
	defer rows.Close()
	c.taskWords = map[string]map[string]catalog.TaskWords{}
	for rows.Next() {
		var kind, action string
		var m catalog.TaskWords
		if err := rows.Scan(&kind, &action, &m.Verb, &m.Doing, &m.Done, &m.Thing, &m.Rough, &m.Good, &m.MinutesLeast, &m.MinutesMost, &m.RestLeast, &m.RestMost); err != nil {
			return err
		}
		if c.taskWords[kind] == nil {
			c.taskWords[kind] = map[string]catalog.TaskWords{}
		}
		c.taskWords[kind][action] = m
	}
	if err := rows.Err(); err != nil {
		return err
	}
	return c.readMoments(ctx, conn)
}

// readMoments gives each task the small moments in it, and marks the work
// that's really sorting (moments.sql). A place's own come first; any
// place's fill in where it has fewer than three.
func (c *wordIndex) readMoments(ctx context.Context, conn *sql.Conn) error {
	rows, err := conn.QueryContext(ctx, "SELECT place,action,said,better,worse,better_told,worse_told FROM task_moment ORDER BY place,action,number")
	if err != nil {
		return err
	}
	defer rows.Close()
	found := map[[2]string][]catalog.Moment{}
	for rows.Next() {
		var at [2]string
		var m catalog.Moment
		if err := rows.Scan(&at[0], &at[1], &m.Said, &m.Better, &m.Worse, &m.BetterTold, &m.WorseTold); err != nil {
			return err
		}
		if at[0] != "" && c.taskWords[at[0]][at[1]].Verb == "" {
			return fmt.Errorf("a moment in unknown work %q at %q", at[1], at[0])
		}
		found[at] = append(found[at], m)
	}
	if err := rows.Err(); err != nil {
		return err
	}
	sorts, err := conn.QueryContext(ctx, "SELECT place,action FROM task_sort")
	if err != nil {
		return err
	}
	defer sorts.Close()
	sorted := map[[2]string]bool{}
	for sorts.Next() {
		var at [2]string
		if err := sorts.Scan(&at[0], &at[1]); err != nil {
			return err
		}
		sorted[at] = true
	}
	for place, tasks := range c.taskWords {
		for action, m := range tasks {
			m.Moments = slices.Clone(found[[2]string{place, action}])
			if len(m.Moments) < 3 {
				m.Moments = append(m.Moments, found[[2]string{"", action}]...)
			}
			m.Sorting = sorted[[2]string{place, action}]
			tasks[action] = m
		}
	}
	return sorts.Err()
}

// TaskVerbs are the verbs of every task at every workplace kind, each with
// the things it works, for the terminal's parser: "knead" and "the dough",
// "fetch" and "the flour" or "the sugar". The simulation decides which of its
// own tasks a typed verb means.
func TaskVerbs() (map[string][]string, error) {
	c, err := load()
	if err != nil {
		return nil, err
	}
	out := map[string][]string{}
	for _, tasks := range slices.Concat(slices.Collect(maps.Values(c.taskWords)), slices.Collect(maps.Values(c.vegan.Tasks))) {
		for _, m := range tasks {
			if !slices.Contains(out[m.Verb], m.Thing) {
				out[m.Verb] = append(out[m.Verb], m.Thing)
			}
		}
	}
	return out, nil
}

// placeWork gives each street kind its tasks from task_words, each with its
// duty (full-town-cleanup.md, step 3, part 4, piece 4), and refuses words
// for a place that is neither a workplace kind nor a street kind.
func (c *wordIndex) placeWork() error {
	street := map[string]int{}
	for i, row := range c.streetBusinesses {
		street[row.ID] = i
	}
	for _, place := range slices.Sorted(maps.Keys(c.taskWords)) {
		i, onStreet := street[place]
		if !onStreet {
			if !slices.Contains(c.workplaceKinds, place) {
				return fmt.Errorf("task words for unknown place %q", place)
			}
			continue
		}
		for _, action := range slices.Sorted(maps.Keys(c.taskWords[place])) {
			duty, ok := c.duties[action]
			if !ok {
				return fmt.Errorf("unknown task %q at %q", action, place)
			}
			c.streetBusinesses[i].Work = append(c.streetBusinesses[i].Work, catalog.PlaceTask{Duty: duty, Words: c.taskWords[place][action]})
		}
	}
	return nil
}

// readRoleWork says which roles do each place's tasks (role_work; "" is the
// keeper), full-town-cleanup.md, step 3, part 4, piece 5.
func (c *wordIndex) readRoleWork(ctx context.Context, conn *sql.Conn) error {
	rows, err := conn.QueryContext(ctx, "SELECT kind,role,action,COALESCE(front_action,''),starting_skill FROM role_work ORDER BY kind,role")
	if err != nil {
		return err
	}
	defer rows.Close()
	street := map[string]int{}
	for i, row := range c.streetBusinesses {
		street[row.ID] = i
	}
	c.roleWork = map[string]map[string]roleWorkRow{}
	for rows.Next() {
		var kind, role, action, front, skill string
		if err := rows.Scan(&kind, &role, &action, &front, &skill); err != nil {
			return err
		}
		if c.roleWork[kind] == nil {
			c.roleWork[kind] = map[string]roleWorkRow{}
		}
		c.roleWork[kind][role] = roleWorkRow{action, front, skill}
		i, ok := street[kind]
		if !ok {
			return fmt.Errorf("role work for unknown place %q", kind)
		}
		work := c.streetBusinesses[i].Work
		j := slices.IndexFunc(work, func(t catalog.PlaceTask) bool { return t.Duty.Action == action })
		if j < 0 {
			return fmt.Errorf("no task %q at %q for %q", action, kind, role)
		}
		work[j].Roles = append(work[j].Roles, role)
	}
	return rows.Err()
}

// roleWorkRow is one role's work at a kind of place: their task, their task
// by the door when they're a workplace's post, and what they start knowing.
type roleWorkRow struct{ action, front, skill string }

func (c *wordIndex) readRoleExperience(ctx context.Context, conn *sql.Conn) error {
	rows, err := conn.QueryContext(ctx, "SELECT kind,role,stat FROM role_experience ORDER BY kind,role,stat")
	if err != nil {
		return err
	}
	defer rows.Close()
	c.roleExperience = map[string]map[string][]string{}
	for rows.Next() {
		var kind, role, stat string
		if err := rows.Scan(&kind, &role, &stat); err != nil {
			return err
		}
		if c.roleExperience[kind] == nil {
			c.roleExperience[kind] = map[string][]string{}
		}
		c.roleExperience[kind][role] = append(c.roleExperience[kind][role], stat)
	}
	return rows.Err()
}

// Workplace is a kind of place as the player's workplace, or for "" one of
// the catalog's choosing by the draw, built from the street's own data
// (full-town-cleanup.md, step 3, part 4, piece 6): its keeper and its first
// required roles are its posts, the keeper by the station and the rest by
// the door; each post's job is its role's work, on the place's hours; its
// other roles are a big town's hands, by the station when their work is
// making and by the door otherwise.
func Workplace(kind string, draw func(string) uint64) (catalog.Workplace, error) {
	var work catalog.Workplace
	c, err := load()
	if err != nil {
		return work, err
	}
	if kind == "" && len(c.workplaceKinds) > 0 {
		// The fallback draw follows the same independent choice as a town
		// with settings. Adding the herb shop leaves other trades in order.
		kinds := c.workplaceKinds
		arcade := slices.Contains(kinds, "arcade") // Added after the rest, with its own draw, so no other town's pick changes.
		kinds = slices.DeleteFunc(slices.Clone(kinds), func(k string) bool {
			return k == "arcade" || k == "allotments" || k == "greenhouse" || k == "goods-yard" || k == "dining-room" || k == "park-pavilion" || k == "music-shop" || slices.Contains(trailSites, k) // The edge of town's sites, the allotments, the greenhouse, the goods yard, the dining rooms and the music shop are never the workplace.
		})
		for _, later := range []string{"builders-yard", "fire-station", "herb-shop"} {
			if i := slices.Index(kinds, later); i >= 0 && len(kinds) > 1 {
				if draw(later)%uint64(len(kinds)) == 0 {
					kind = kinds[i]
					break
				} else {
					kinds = slices.Delete(slices.Clone(kinds), i, i+1)
				}
			}
		}
		if kind == "" && arcade && draw("arcade")%uint64(len(kinds)+1) == 0 {
			kind = "arcade"
		}
		if kind == "" {
			kind = kinds[draw("kind")%uint64(len(kinds))]
		}
	}
	i := slices.IndexFunc(c.streetBusinesses, func(k catalog.StreetBusiness) bool { return k.ID == kind })
	if i < 0 {
		return work, fmt.Errorf("unknown place %q", kind)
	}
	place := c.streetBusinesses[i]
	work.Kind = kind
	work.Goods = c.goods[kind]
	work.Inputs = slices.Clone(c.inputs[kind])
	work.Customers = slices.Clone(c.customers[kind])
	if work.Stock = c.stock[kind]; work.Stock.Name == "" {
		return work, fmt.Errorf("missing stock for workplace %q", kind)
	}
	work.Tasks = maps.Clone(c.taskWords[kind])
	parts := []string{}
	for _, role := range []string{"material", "entrance"} {
		words := c.words[role]
		if len(words) == 0 {
			return work, fmt.Errorf("missing workplace role %q", role)
		}
		parts = append(parts, "{"+role+"}", words[draw(role)%uint64(len(words))])
	}
	pattern := c.patterns["workplace-entrance"]
	if pattern == "" {
		return work, fmt.Errorf("missing workplace entrance pattern")
	}
	work.Entrance = strings.NewReplacer(parts...).Replace(pattern)
	work.BusinessEntrance = c.businessEntrance
	work.BusinessEntrance.Practice = slices.Clone(c.businessEntrance.Practice)

	duty := func(action string) catalog.Duty {
		d := c.duties[action]
		d.Practice = slices.Clone(d.Practice)
		return d
	}
	job := func(role string) (catalog.Job, error) {
		rw, ok := c.roleWork[kind][role]
		if !ok {
			return catalog.Job{}, fmt.Errorf("no work for %q at %q", role, kind)
		}
		front := rw.front
		if front == "" {
			front = rw.action
			if _, ok := work.Tasks["serve"]; ok {
				front = "serve"
			}
		}
		for _, action := range []string{rw.action, front} {
			if _, ok := work.Tasks[action]; !ok {
				return catalog.Job{}, fmt.Errorf("missing words for %q's task %q at %q", role, action, kind)
			}
		}
		return catalog.Job{Start: int64(place.Opens) * 60, End: int64(place.Closes) * 60, Skill: rw.skill,
			Prep: duty(rw.action), Front: duty(front), Experience: slices.Clone(c.roleExperience[kind][role])}, nil
	}
	work.Jobs = map[string]catalog.Job{}
	keeper, err := job("")
	if err != nil {
		return work, err
	}
	work.Jobs[place.Job] = keeper
	work.Staff = []catalog.StaffPost{{Role: place.Job, Station: "prep"}}
	for _, r := range c.placeRoles[kind] {
		if r.Least < 1 {
			rw := c.roleWork[kind][r.Role]
			d := duty(rw.action)
			hand := catalog.HandRole{Job: r.Role, Station: "front", Duty: &d}
			if c.duties[rw.action].Kind == "making" {
				hand.Station = "prep"
			}
			work.Hands = append(work.Hands, hand)
			continue
		}
		if _, ok := work.Jobs[r.Role]; !ok { // A barber's barber shares the keeper's job.
			j, err := job(r.Role)
			if err != nil {
				return work, err
			}
			work.Jobs[r.Role] = j
		}
		work.Staff = append(work.Staff, catalog.StaffPost{Role: r.Role, Station: "front"})
	}
	slices.SortFunc(work.Hands, func(a, b catalog.HandRole) int { return strings.Compare(a.Job, b.Job) })
	return work, nil
}

// workplaceFixtures are a kind's things as the player's workplace, from its
// own station rows (piece 6): its station in the bench's slot, its supplies,
// its tool inside them, and the workplace's phone.
func (c *wordIndex) workplaceFixtures(kind string) []roomFixtureRow {
	slots := map[string]string{"station": "bench", "shop-supplies": "supplies", "shop-tool": "tool"}
	var rows []roomFixtureRow
	for _, row := range c.fixtures["*shop/"+kind] {
		if slot, ok := slots[row.placement]; ok {
			row.id, row.placement = slot, slot
			rows = append(rows, row)
		}
	}
	for _, k := range c.workplaceKinds { // The first kind with a phone of its own: the bakery's.
		i := slices.IndexFunc(c.fixtures[k], func(r roomFixtureRow) bool { return r.placement == "phone" })
		if i >= 0 {
			return append(rows, c.fixtures[k][i])
		}
	}
	return rows
}

// Choices returns a copy of the ordered WordNet choices for a catalog role.
func Choices(role string) []string {
	c, err := load()
	if err != nil {
		return nil
	}
	return slices.Clone(c.words[role])
}

// trailSites are the kinds of place at the edge of town, along the trail
// (edge_sites.sql), never the player's workplace.
var trailSites = []string{"wood", "quarry", "mine", "clay-pit"}
