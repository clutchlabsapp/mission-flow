package records

import (
	"context"
	"encoding/json"
	"time"

	"github.com/clutchlabsapp/mission-flow/server-go/internal/db"
	"github.com/clutchlabsapp/mission-flow/server-go/internal/meta"
	"github.com/clutchlabsapp/mission-flow/server-go/internal/sqlq"
)

// Stored is a record row as read: data still sealed where fields are
// encrypted.
type Stored struct {
	ID        string
	Object    string
	OwnerID   *string
	CreatedAt *time.Time
	UpdatedAt *time.Time
	Data      meta.Data
}

// storedColumns are the columns scanStored reads, in order.
const storedColumns = "id, object_api_name, owner_id, created_at, updated_at, data"

// scanStored reads one row selected with storedColumns.
func scanStored(scan func(...any) error) (Stored, error) {
	var (
		id, owner        db.NullID
		created, updated db.NullTime
		raw              []byte
		record           Stored
	)
	if err := scan(&id, &record.Object, &owner, &created, &updated, &raw); err != nil {
		return Stored{}, err
	}
	record.ID, record.OwnerID = id.ID, owner.Ptr()
	record.CreatedAt, record.UpdatedAt = created.Ptr(), updated.Ptr()
	if err := json.Unmarshal(raw, &record.Data); err != nil {
		return Stored{}, err
	}
	if record.Data == nil {
		record.Data = meta.Data{}
	}
	return record, nil
}

// queryStored runs a query selecting storedColumns and reads every row.
func queryStored(ctx context.Context, q sqlq.Querier, query sqlq.Frag) ([]Stored, error) {
	rows, err := query.Query(ctx, q)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Stored
	for rows.Next() {
		record, err := scanStored(rows.Scan)
		if err != nil {
			return nil, err
		}
		out = append(out, record)
	}
	return out, rows.Err()
}

// liveByIDs reads the live records of an object with these ids.
func liveByIDs(ctx context.Context, q sqlq.Querier, flavor db.Flavor, object string, ids []string) ([]Stored, error) {
	if len(ids) == 0 {
		return nil, nil
	}
	args := make([]sqlq.Frag, len(ids))
	for i, id := range ids {
		args[i] = sqlq.Arg(flavor.ID(id))
	}
	return queryStored(ctx, q, sqlq.Q("SELECT "+storedColumns+" FROM records WHERE object_api_name = ",
		sqlq.Arg(object), " AND deleted_at IS NULL AND id IN (", sqlq.Join(", ", args), ")"))
}
