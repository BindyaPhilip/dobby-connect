package auth

type TokenRequest struct {
	Token string `json:"token" validate:"required"`
	Realm string `json:"realm" validate:"required"`
}
