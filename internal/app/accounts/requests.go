package accounts

import (
	"strings"

	"github.com/govnet-pdpo/pdpo-core-api/internal/store/sql/db"
	"github.com/pkg/errors"
)

type AccountRequest struct {
	Type      db.RegistrationType `json:"type"`
	Name      string              `json:"name"`
	FirstName string              `json:"firstName"`
	LastName  string              `json:"lastName"`
	Email     string              `json:"email"`
	Phone     string              `json:"phone"`
	IsUgandan bool                `json:"isUgandan"`
}

func (r AccountRequest) Validate() error {
	if r.Type != db.RegistrationTypeENTITY && r.Type != db.RegistrationTypeINDIVIDUAL {
		return errors.New("invalid type")
	}
	if r.Type == db.RegistrationTypeENTITY && strings.TrimSpace(r.Name) == "" {
		return errors.New("Name is required for type entity")
	} else if r.Type == db.RegistrationTypeINDIVIDUAL && (r.FirstName == "" || r.LastName == "") {
		return errors.New("Firstname and last name is required for type individual")
	}
	return nil
}
