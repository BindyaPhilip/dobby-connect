package auth

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/kod2ulz/gostart/api"
	"github.com/kod2ulz/gostart/collections"
	"github.com/pkg/errors"
)

type UserData struct {
	UID         uuid.UUID         `json:"id"`
	Email       string            `json:"email"`
	Password    string            `json:"-"`
	Realm       string            `json:"type"`
	Phone       *string           `json:"phone,omitempty"`
	Accounts    map[string]string `json:"accounts,omitempty"`
	Roles       []string          `json:"roles,omitempty"`
	Groups      []string          `json:"groups,omitempty"`
	Permissions []string          `json:"permissions,omitempty"`
	FirstName   string            `json:"firstName,omitempty"`
	LastName    string            `json:"lastName,omitempty"`
	Name        string            `json:"name,omitempty"`
	SessionID   *uuid.UUID        `json:"ssid,omitempty"`
	CreatedAt   *time.Time        `json:"createdAt,omitempty"`
	DisabledAt  *time.Time        `json:"disabledAt,omitempty"`

	accountID uuid.UUID
}

func (r UserData) GetAccountID() uuid.UUID {
	return r.accountID
}

// ID implements auth.User
func (u UserData) ID() uuid.UUID {
	return u.UID
}

// GetID implements SessionUser
func (u UserData) GetID() uuid.UUID {
	return u.UID
}

// GetRoles implements SessionUser
func (u UserData) GetRoles() []string {
	return u.Roles
}

// GetRoles implements SessionUser
func (u UserData) GetGroups() []string {
	return u.Groups
}

// GetRoles implements SessionUser
func (u UserData) GetPermissions() []string {
	return u.Permissions
}

// GetFirstName implements SessionUser
func (u UserData) GetFirstName() string {
	return u.FirstName
}

// GetPassword implements SessionUser
func (u UserData) GetPassword() string {
	return u.Password
}

// GetUsername implements SessionUser
func (u UserData) GetUsername() string {
	return u.Email
}

// GetPhone implements SessionUser
func (u UserData) GetPhone() string {
	if u.Phone != nil {
		return *u.Phone
	}
	return ""
}

// IsDisabled implements SessionUser
func (u UserData) IsDisabled() bool {
	return u.DisabledAt != nil && !u.DisabledAt.IsZero()
}

func (u *UserData) HasRole(roles ...string) (yes bool) {
	if len(roles) == 0 {
		return
	}
	userRoles := collections.SetOf(u.Roles...)
	for i := range roles {
		if userRoles.Has(roles[i]) {
			return true
		}
	}
	return
}

func (u *UserData) HasPermission(perms ...string) (yes bool) {
	if len(perms) == 0 {
		return
	}
	userPerms := collections.SetOf(u.Permissions...)
	return collections.List[string](perms).Any(func(p string) bool { return userPerms.Has(p) }) != nil
}

func (u *UserData) HasRealm(realms ...string) (yes bool) {
	if len(realms) == 0 {
		return
	}
	return collections.List[string](realms).Any(func(realm string) bool {
		return realm == u.Realm
	}) != nil
}

type User struct {
	*UserData
	Claims *Claims
}

func (u *User) GetName() string {
	return u.Name
}

func (u *User) GetLastName() string {
	return u.FirstName
}

func (u *User) GetFullName() string {

	if u.GetName() != "" {
		return u.GetName()
	}

	return u.GetLastName() + " " + u.GetFirstName()
}

func (u *User) ContextKey() any {
	return User{}
}

func (u *User) InContext(ctx context.Context) context.Context {
	return context.WithValue(ctx, u.ContextKey(), u)
}

func (u *User) ContextLoad(ctx context.Context) error {
	var o = User{}
	if val := ctx.Value(o.ContextKey()); val == nil {
		return errors.Errorf("context missing vlue with key %T", &o)
	} else if v, ok := val.(*User); !ok {
		return errors.Errorf("context value was %T. expected %T", v, &o)
	} else {
		u.Claims, u.UserData = v.Claims, v.UserData
	}
	return nil
}

type SessionUser interface {
	ID() uuid.UUID
	GetID() uuid.UUID
	GetAccountID() uuid.UUID
	GetRoles() []string
	GetGroups() []string
	GetPermissions() []string
	GetFirstName() string
	GetLastName() string
	GetName() string
	GetUsername() string
	GetPhone() string
	GetFullName() string
}

func GetSessionUser(ctx context.Context) (user SessionUser, err error) {
	var ok bool
	if val := ctx.Value(api.ContextAuthUserKey); val == nil {
		return nil, errors.Errorf("invalid context. unauthorised")
	} else if user, ok = val.(*User); !ok {
		return nil, errors.Errorf("invalid context. expected %T, got %T. unauthorised", new(User), user)
	}
	return
}
