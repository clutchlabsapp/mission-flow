package records

import (
	"context"
	"errors"
	"testing"

	"github.com/clutchlabsapp/mission-flow/server/internal/api"
	"github.com/clutchlabsapp/mission-flow/server/internal/auth"
	"github.com/clutchlabsapp/mission-flow/server/internal/meta"
)

func TestBeforeSaveMayChangeOrStopASave(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()
	s := f.as(meID, nil)
	var seen []string
	s.BeforeSave = func(_ context.Context, caller *auth.Context, schema meta.ObjectSchema, id string, before, after meta.Data) (meta.Data, error) {
		seen = append(seen, schema.APIName+":"+id+":"+caller.UserID)
		switch after["name"] {
		case "shout":
			return meta.Data{"name": "SHOUT"}, nil
		case "blank":
			return meta.Data{"name": ""}, nil // required: checked again, so refused
		case "stop":
			return nil, api.ValidationFailure{Errors: []api.FieldError{{Message: "Not today"}}}
		}
		if before != nil && before["name"] != "Acme" {
			return nil, errors.New("before should be the stored values")
		}
		return nil, nil
	}

	created, err := s.Create(ctx, f.schemas["account"], meta.Data{"name": "shout", "tier": "gold"}, nil)
	if err != nil || created.Data["name"] != "SHOUT" {
		t.Fatalf("created %+v, %v", created.Data, err)
	}
	if seen[0] != "account::"+meID {
		t.Errorf("a new record is passed with no id: %v", seen)
	}
	if _, err := s.Create(ctx, f.schemas["account"], meta.Data{"name": "blank"}, nil); !invalid(err) {
		t.Errorf("a change that breaks a rule = %v", err)
	}
	if _, err := s.Create(ctx, f.schemas["account"], meta.Data{"name": "stop"}, nil); !invalid(err) {
		t.Errorf("stopped = %v", err)
	}
	updated, err := s.Update(ctx, f.schemas["account"], f.mine, meta.Data{"name": "shout"}, nil)
	if err != nil || updated.Data["name"] != "SHOUT" {
		t.Fatalf("updated %+v, %v", updated.Data, err)
	}
	if _, err := s.Update(ctx, f.schemas["account"], updated.ID, meta.Data{"name": "stop"}, nil); !invalid(err) {
		t.Errorf("a stopped update = %v", err)
	}
	if got, _ := s.Get(ctx, f.schemas["account"], updated.ID); got.Data["name"] != "SHOUT" {
		t.Errorf("a stopped update was saved: %v", got.Data)
	}
}

func invalid(err error) bool {
	var failure api.ValidationFailure
	return errors.As(err, &failure)
}
