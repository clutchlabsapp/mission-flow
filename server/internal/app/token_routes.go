package app

import (
	"encoding/json"
	"net/http"
	"strings"
	"time"

	"github.com/clutchlabsapp/mission-flow/server/internal/api"
	"github.com/clutchlabsapp/mission-flow/server/internal/auth"
	"github.com/clutchlabsapp/mission-flow/server/internal/meta"
	"github.com/clutchlabsapp/mission-flow/server/internal/store"
)

// API tokens, the bearer credentials integrations use, for administrators.
func (a *App) tokenRoutes(router *api.Router) {
	router.Handle("GET /api/admin/tokens", a.adminTokens)
	router.Handle("POST /api/admin/tokens", a.together((*App).createToken))
	router.Handle("PATCH /api/admin/tokens/{id}", a.together((*App).updateToken))
	router.Handle("DELETE /api/admin/tokens/{id}", a.revokeToken)
}

// tokenView is a token as the admin screen shows it: never its secret.
type tokenView struct {
	ID          string  `json:"id"`
	Name        string  `json:"name"`
	Prefix      string  `json:"prefix"`
	UserID      string  `json:"userId"`
	UserName    *string `json:"userName,omitempty"`
	UserIsAdmin bool    `json:"userIsAdmin"`
	// UserHoldsAdmin is a token whose user holds an admin permission type.
	UserHoldsAdmin bool      `json:"userHoldsAdmin,omitempty"`
	IsActive       bool      `json:"isActive"`
	ExpiresAt      *api.Time `json:"expiresAt,omitempty"`
	LastUsedAt     *api.Time `json:"lastUsedAt,omitempty"`
	CreatedAt      *api.Time `json:"createdAt,omitempty"`
}

func (a *App) tokenView(t store.APIToken, users map[string]store.User) tokenView {
	view := tokenView{ID: t.ID, Name: t.Name, Prefix: t.Prefix, UserID: t.UserID, IsActive: t.IsActive,
		ExpiresAt: api.TimeOf(t.ExpiresAt), LastUsedAt: api.TimeOf(t.LastUsedAt), CreatedAt: api.TimeOf(t.CreatedAt)}
	if user, ok := users[t.UserID]; ok {
		view.UserName, view.UserIsAdmin, view.UserHoldsAdmin = &user.Name, user.IsAdmin, user.HoldsAdmin()
	}
	return view
}

func (a *App) usersByID(r *http.Request) (map[string]store.User, error) {
	users, err := store.Users(r.Context(), a.DB)
	byID := map[string]store.User{}
	for _, u := range users {
		byID[u.ID] = u
	}
	return byID, err
}

func (a *App) adminTokens(r *http.Request) (any, error) {
	if _, err := auth.RequireType(r, meta.AdminUsers); err != nil {
		return nil, err
	}
	tokens, err := store.Tokens(r.Context(), a.DB)
	if err != nil {
		return nil, err
	}
	users, err := a.usersByID(r)
	if err != nil {
		return nil, err
	}
	list := make([]tokenView, len(tokens))
	for i, t := range tokens {
		list[i] = a.tokenView(t, users)
	}
	return list, nil
}

func checkExpiry(expires *time.Time) error {
	if expires != nil && !expires.After(time.Now()) {
		return api.Fail(http.StatusBadRequest, "The expiry must be in the future")
	}
	return nil
}

// createToken returns the plaintext once; only its hash is kept.
func (a *App) createToken(r *http.Request) (any, error) {
	caller, err := auth.RequireType(r, meta.AdminUsers)
	if err != nil {
		return nil, err
	}
	var input struct {
		Name      string     `json:"name"`
		UserID    string     `json:"userId"`
		ExpiresAt *time.Time `json:"expiresAt"`
	}
	if err := api.DecodeRequired(r, &input, "name", "userId"); err != nil {
		return nil, err
	}
	name := strings.TrimSpace(input.Name)
	if name == "" {
		return nil, api.Fail(http.StatusBadRequest, "Give the token a name so you can tell it apart later")
	}
	if err := checkExpiry(input.ExpiresAt); err != nil {
		return nil, err
	}
	user, err := store.UserByID(r.Context(), a.DB, input.UserID)
	if err != nil {
		return nil, err
	}
	if user == nil || user.IsPluginUser() {
		return nil, api.Fail(http.StatusBadRequest, "Unknown user")
	}
	if !user.IsActive {
		return nil, api.Fail(http.StatusBadRequest, "Cannot issue a token for a deactivated user")
	}
	if err := checkMayChange(caller, user); err != nil {
		return nil, err
	}
	plaintext, hash, prefix := auth.NewAPIToken()
	token := store.APIToken{Name: name, Prefix: prefix, UserID: user.ID, ExpiresAt: input.ExpiresAt, CreatedBy: &caller.UserID}
	if err := store.CreateToken(r.Context(), a.DB, &token, hash); err != nil {
		return nil, err
	}
	a.Audit(r, store.AuditTokenCreated, AuditOptions{Target: "apiToken", TargetID: token.ID,
		Detail: map[string]any{"name": token.Name, "actsAs": user.Email, "actsAsIsAdmin": user.IsAdmin}})
	return map[string]any{
		"token":     a.tokenView(token, map[string]store.User{user.ID: *user}),
		"plaintext": plaintext,
	}, nil
}

// findToken is the token in the path, if the caller may change whoever it
// acts as.
func (a *App) findToken(r *http.Request) (*store.APIToken, error) {
	caller, err := auth.RequireType(r, meta.AdminUsers)
	if err != nil {
		return nil, err
	}
	token, err := store.TokenByID(r.Context(), a.DB, r.PathValue("id"))
	if err != nil {
		return nil, err
	}
	if token == nil {
		return nil, api.Fail(http.StatusNotFound, "Token not found")
	}
	user, err := store.UserByID(r.Context(), a.DB, token.UserID)
	if err == nil && user != nil {
		err = checkMayChange(caller, user)
	}
	if err != nil {
		return nil, err
	}
	return token, nil
}

// updateToken renames, pauses or resumes a token, or changes its expiry;
// an expiry sent as null takes it away.
func (a *App) updateToken(r *http.Request) (any, error) {
	token, err := a.findToken(r)
	if err != nil {
		return nil, err
	}
	var input struct {
		Name      *string         `json:"name"`
		IsActive  *bool           `json:"isActive"`
		ExpiresAt json.RawMessage `json:"expiresAt"`
	}
	if err := api.Decode(r, &input); err != nil {
		return nil, err
	}
	if input.Name != nil && strings.TrimSpace(*input.Name) != "" {
		token.Name = strings.TrimSpace(*input.Name)
	}
	if input.IsActive != nil {
		token.IsActive = *input.IsActive
	}
	if input.ExpiresAt != nil {
		var expires *time.Time
		if err := json.Unmarshal(input.ExpiresAt, &expires); err != nil {
			return nil, api.Fail(http.StatusBadRequest, "'expiresAt' must be a date and time")
		}
		if err := checkExpiry(expires); err != nil {
			return nil, err
		}
		token.ExpiresAt = expires
	}
	if err := store.UpdateToken(r.Context(), a.DB, token); err != nil {
		return nil, err
	}
	a.Audit(r, store.AuditTokenUpdated, AuditOptions{Target: "apiToken", TargetID: token.ID,
		Detail: map[string]any{"name": token.Name, "isActive": token.IsActive}})
	users, err := a.usersByID(r)
	return a.tokenView(*token, users), err
}

func (a *App) revokeToken(r *http.Request) (any, error) {
	token, err := a.findToken(r)
	if err != nil {
		return nil, err
	}
	if err := store.DeleteToken(r.Context(), a.DB, token.ID); err != nil {
		return nil, err
	}
	a.Audit(r, store.AuditTokenRevoked, AuditOptions{Target: "apiToken", TargetID: token.ID,
		Detail: map[string]any{"name": token.Name}})
	return nil, nil
}
