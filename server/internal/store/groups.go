package store

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"sort"
	"strings"
	"time"

	"github.com/clutchlabsapp/mission-flow/server/internal/db"
	"github.com/clutchlabsapp/mission-flow/server/internal/must"
)

// Group is a named set of people, and of other groups, that access rules
// share private records with. Being in a group inside a group puts someone
// in both.
type Group struct {
	ID          string  `json:"id"`
	Name        string  `json:"name"`
	Description *string `json:"description,omitempty"`
	// Users are the ids of the people directly in the group.
	Users []string `json:"users"`
	// Groups are the ids of the groups directly inside it.
	Groups []string `json:"groups"`
}

const groupQuery = `SELECT id, name, description, users, subgroups FROM user_groups `

// Groups is every group, by name.
func Groups(ctx context.Context, d *db.DB) ([]Group, error) {
	rows, err := d.Read.QueryContext(ctx, groupQuery+`ORDER BY name`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	list := []Group{}
	for rows.Next() {
		g, err := scanGroup(rows)
		if err != nil {
			return nil, err
		}
		list = append(list, *g)
	}
	return list, rows.Err()
}

// GroupByID finds a group. Nil if none.
func GroupByID(ctx context.Context, d *db.DB, id string) (*Group, error) {
	if !db.ValidID(id) {
		return nil, nil
	}
	g, err := scanGroup(d.Read.QueryRowContext(ctx, groupQuery+`WHERE id = $1`, d.ID(id)))
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	return g, err
}

func scanGroup(row interface{ Scan(...any) error }) (*Group, error) {
	var g Group
	var id db.NullID
	var description sql.NullString
	var users, groups []byte
	if err := row.Scan(&id, &g.Name, &description, &users, &groups); err != nil {
		return nil, err
	}
	g.ID = id.ID
	if description.Valid {
		g.Description = &description.String
	}
	if err := json.Unmarshal(users, &g.Users); err != nil {
		return nil, err
	}
	return &g, json.Unmarshal(groups, &g.Groups)
}

var (
	// ErrGroupNameTaken is a second group with a name already in use.
	ErrGroupNameTaken = errors.New("a group with that name already exists")
	// ErrGroupLoop is a group that would end up inside itself.
	ErrGroupLoop = errors.New("a group can't be inside itself, even through other groups")
	// ErrGroupUnknownMember is a person or group that doesn't exist.
	ErrGroupUnknownMember = errors.New("a group can only hold people and groups that exist")
)

// SaveGroup creates a group, when it has no id, or replaces one. It refuses
// a name in use, members that don't exist, and a group that would end up
// inside itself.
func SaveGroup(ctx context.Context, d *db.DB, g *Group) error {
	g.Users = cleanIDs(g.Users)
	g.Groups = cleanIDs(g.Groups)
	all, err := Groups(ctx, d)
	if err != nil {
		return err
	}
	inside := map[string][]string{}
	for _, other := range all {
		if other.ID == g.ID {
			continue
		}
		if strings.EqualFold(other.Name, g.Name) {
			return ErrGroupNameTaken
		}
		inside[other.ID] = other.Groups
	}
	for _, id := range g.Groups {
		if _, ok := inside[id]; !ok {
			if id == g.ID {
				return ErrGroupLoop
			}
			return ErrGroupUnknownMember
		}
	}
	if g.ID != "" && reaches(inside, g.Groups, g.ID) {
		return ErrGroupLoop
	}
	if err := usersExist(ctx, d, g.Users); err != nil {
		return err
	}
	users := must.Get(json.Marshal(g.Users))
	groups := must.Get(json.Marshal(g.Groups))
	now := d.Time(time.Now())
	if g.ID == "" {
		g.ID = db.NewID()
		_, err = d.Write.ExecContext(ctx, `INSERT INTO user_groups (id, name, description, users, subgroups, created_at, updated_at)
			VALUES ($1, $2, $3, $4, $5, $6, $6)`, d.ID(g.ID), g.Name, g.Description, string(users), string(groups), now)
		return err
	}
	_, err = d.Write.ExecContext(ctx, `UPDATE user_groups SET name = $1, description = $2, users = $3, subgroups = $4, updated_at = $5
		WHERE id = $6`, g.Name, g.Description, string(users), string(groups), now, d.ID(g.ID))
	return err
}

// reaches is whether target is among start or any group inside them.
func reaches(inside map[string][]string, start []string, target string) bool {
	seen := map[string]bool{}
	queue := append([]string(nil), start...)
	for len(queue) > 0 {
		id := queue[0]
		queue = queue[1:]
		if id == target {
			return true
		}
		if seen[id] {
			continue
		}
		seen[id] = true
		queue = append(queue, inside[id]...)
	}
	return false
}

func usersExist(ctx context.Context, d *db.DB, ids []string) error {
	for _, id := range ids {
		var n int
		if err := d.Read.QueryRowContext(ctx, `SELECT COUNT(*) FROM users WHERE id = $1`, d.ID(id)).Scan(&n); err != nil {
			return err
		}
		if n == 0 {
			return ErrGroupUnknownMember
		}
	}
	return nil
}

// cleanIDs uppercases ids, drops repeats and invalid ones, and sorts them.
func cleanIDs(ids []string) []string {
	seen := map[string]bool{}
	out := []string{}
	for _, id := range ids {
		id = strings.ToUpper(strings.TrimSpace(id))
		if db.ValidID(id) && !seen[id] {
			seen[id] = true
			out = append(out, id)
		}
	}
	sort.Strings(out)
	return out
}

// DeleteGroup removes a group and takes it out of the groups it was in.
func DeleteGroup(ctx context.Context, d *db.DB, id string) error {
	id = strings.ToUpper(id)
	all, err := Groups(ctx, d)
	if err != nil {
		return err
	}
	tx, err := d.Write.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	for _, other := range all {
		kept := other.Groups[:0:0]
		for _, inner := range other.Groups {
			if inner != id {
				kept = append(kept, inner)
			}
		}
		if len(kept) == len(other.Groups) {
			continue
		}
		raw := must.Get(json.Marshal(kept))
		if _, err := tx.ExecContext(ctx, `UPDATE user_groups SET subgroups = $1 WHERE id = $2`, string(raw), d.ID(other.ID)); err != nil {
			return err
		}
	}
	if _, err := tx.ExecContext(ctx, `DELETE FROM user_groups WHERE id = $1`, d.ID(id)); err != nil {
		return err
	}
	return tx.Commit()
}

// UserGroups is the ids of every group a person is in: the groups that
// list them, and every group those are inside, however deep.
func UserGroups(ctx context.Context, d *db.DB, userID string) ([]string, error) {
	all, err := Groups(ctx, d)
	if err != nil {
		return nil, err
	}
	return MemberOf(all, userID), nil
}

// MemberOf is the ids of the groups, out of all, that a person is in,
// directly or through groups inside groups. Sorted.
func MemberOf(all []Group, userID string) []string {
	userID = strings.ToUpper(userID)
	parents := map[string][]string{}
	var queue []string
	for _, g := range all {
		for _, inner := range g.Groups {
			parents[inner] = append(parents[inner], g.ID)
		}
		for _, u := range g.Users {
			if u == userID {
				queue = append(queue, g.ID)
				break
			}
		}
	}
	seen := map[string]bool{}
	out := []string{}
	for len(queue) > 0 {
		id := queue[0]
		queue = queue[1:]
		if seen[id] {
			continue
		}
		seen[id] = true
		out = append(out, id)
		queue = append(queue, parents[id]...)
	}
	sort.Strings(out)
	return out
}
