package meta

import (
	"encoding/json"
	"testing"
)

func TestPermissionsDefaultToNothingButFieldsToEdit(t *testing.T) {
	var set PermissionSet
	if err := json.Unmarshal([]byte(`{"objects":{"person":{"read":true}},"fields":{"person.salary":"hidden"}}`), &set); err != nil {
		t.Fatal(err)
	}
	if !set.Object("person").Read || set.Object("person").Edit || set.Object("group").Read {
		t.Errorf("objects: %+v", set.Objects)
	}
	if set.FieldAccessFor("person", "salary") != FieldHidden || set.FieldAccessFor("person", "name") != FieldEdit {
		t.Error("fields")
	}
	var empty PermissionSet
	if err := json.Unmarshal([]byte(`{}`), &empty); err != nil || empty.Objects == nil || empty.Fields == nil {
		t.Errorf("an empty set: %+v %v", empty, err)
	}
}
