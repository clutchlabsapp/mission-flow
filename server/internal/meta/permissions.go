package meta

// ObjectPermission is what a profile may do with one object's records.
type ObjectPermission struct {
	Create bool `json:"create"`
	Read   bool `json:"read"`
	Edit   bool `json:"edit"`
	Delete bool `json:"delete"`
	// ViewAll sees every record regardless of owner or sharing model.
	ViewAll bool `json:"viewAll"`
	// ModifyAll edits and deletes every record.
	ModifyAll bool `json:"modifyAll"`
}

// FullAccess is everything, which is what an administrator has.
var FullAccess = ObjectPermission{Create: true, Read: true, Edit: true, Delete: true, ViewAll: true, ModifyAll: true}

// FieldAccess is how much of one field a profile may see.
type FieldAccess string

const (
	FieldHidden FieldAccess = "hidden"
	FieldRead   FieldAccess = "read"
	FieldEdit   FieldAccess = "edit"
)

func (a *FieldAccess) UnmarshalJSON(data []byte) error {
	return decodeEnum(data, a, FieldHidden, FieldRead, FieldEdit)
}

// PermissionSet is everything a profile may do. Administrators bypass it.
type PermissionSet struct {
	// Objects is keyed by object API name.
	Objects map[string]ObjectPermission `json:"objects"`
	// Fields is keyed by "object.field"; a missing entry means edit.
	Fields map[string]FieldAccess `json:"fields"`
	// RefundPayments lets people give back payments made on forms whose
	// entries they can see.
	RefundPayments bool `json:"refundPayments,omitempty"`
	// AdminTypes are the parts of Setup the profile opens; see AdminType.
	AdminTypes []AdminType `json:"adminTypes,omitempty"`
}

func (p *PermissionSet) UnmarshalJSON(data []byte) error {
	type plain PermissionSet
	value := plain{}
	if err := decodeWith(data, &value); err != nil {
		return err
	}
	*p = PermissionSet(value)
	p.normalize()
	return nil
}

func (p *PermissionSet) normalize() {
	if p.Objects == nil {
		p.Objects = map[string]ObjectPermission{}
	}
	if p.Fields == nil {
		p.Fields = map[string]FieldAccess{}
	}
}

// Object is the profile's access to one object; none if it is not listed.
func (p PermissionSet) Object(apiName string) ObjectPermission {
	return p.Objects[apiName]
}

// FieldAccessFor is the profile's access to one field; edit unless limited.
func (p PermissionSet) FieldAccessFor(object, field string) FieldAccess {
	if access, ok := p.Fields[object+"."+field]; ok {
		return access
	}
	return FieldEdit
}
