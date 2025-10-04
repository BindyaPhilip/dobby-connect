package auth

import (
	"context"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/kod2ulz/gostart/utils"
	"github.com/o1egl/paseto"
	"github.com/pkg/errors"
)

type Claims struct {
	paseto.JSONToken
	Footer map[string]any
}

type ClaimValidator func(*Claims) error

func WithClaimIssuer(issuer string) ClaimValidator {
	return func(c *Claims) error {
		if c.Issuer != issuer {
			return errors.Errorf("iss invalid")
		}
		return nil
	}
}

func WithClaimClientID(clientId string) ClaimValidator {
	return func(c *Claims) error {
		if c.Get("clientId") != clientId {
			return errors.Errorf("clientId invalid")
		}
		return nil
	}
}

func (c Claims) Validate(validators ...ClaimValidator) (err error) {
	if c.Expiration.Before(time.Now()) {
		return errors.Errorf("token expired")
	} else if c.NotBefore.After(time.Now()) {
		return errors.Errorf("issued before nbf")
	} else if c.IssuedAt.Before(c.NotBefore) {
		return errors.Errorf("iat before nbf")
	} else if c.IssuedAt.After(time.Now()) {
		return errors.Errorf("iat invalid")
	} else if _, err = uuid.Parse(c.Subject); err != nil {
		return errors.Errorf("sub invalid")
	}

	if len(validators) == 0 {
		return utils.Validate.Struct(c)
	}

	for _, v := range validators {
		if err := v(&c); err != nil {
			return err
		}
	}

	return utils.Validate.Struct(c)
}

func (c Claims) User() *UserData {
	return &UserData{
		UID:   uuid.MustParse(c.Subject),
		Email: c.Get("username"),
		Realm: c.Get("realm"),
	}
}

func (c Claims) ID() uuid.UUID {
	return uuid.MustParse(c.Subject)
}

func (c Claims) SessionID() *uuid.UUID {
	if sid := c.Get("sessionId"); sid == "" {
		return nil
	} else if sessionId, err := uuid.Parse(sid); err == nil && sessionId != uuid.Nil {
		return &sessionId
	}
	return nil
}

func (c *Claims) AuthUser(ctx context.Context) (out *User) {
	out = &User{
		UserData: &UserData{
			UID:       c.ID(),
			Email:     c.Get("username"),
			FirstName: c.Get("firstname"),
			Realm:     c.Get("realm"),
			SessionID: c.SessionID(),
		},
		Claims: c,
	}
	if accountIds := c.Get("accounts"); accountIds != "" {
		out.Accounts = make(map[string]string)
		for _, id := range strings.Split(accountIds, ",") {
			if len(id) >= 9 {
				out.Accounts[id] = id[0:8]
			}
		}
	}
	if phone := c.Get("phone"); phone != "" {
		out.UserData.Phone = &phone
	}
	if roles := strings.Split(c.Get("roles"), ","); len(roles) > 0 {
		out.UserData.Roles = roles
	}
	if permissions := strings.Split(c.Get("permissions"), ","); len(permissions) > 0 {
		out.UserData.Permissions = permissions
	}
	return
}
