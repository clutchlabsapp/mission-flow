package auth

// ActorKind is who made a change. Only signed-in users exist today; the
// others are for forms and background work, so logs can say "a guest
// submitted this" rather than leave the actor blank.
type ActorKind string

const (
	// ActorUser is a signed-in person, or an API token acting as one.
	ActorUser ActorKind = "user"
	// ActorGuest is someone filling in a public form.
	ActorGuest ActorKind = "guest"
	// ActorLink is someone holding a private link to one record.
	ActorLink ActorKind = "link"
	// ActorSystem is the server itself: a job, an import, a cascade.
	ActorSystem ActorKind = "system"
)

// Actor is who made a change. ID is the user's id for ActorUser, and may
// be empty for the rest.
type Actor struct {
	Kind ActorKind
	ID   *string
}

// Actor is the signed-in caller as the maker of a change.
func (c *Context) Actor() Actor {
	id := c.UserID
	return Actor{Kind: ActorUser, ID: &id}
}
