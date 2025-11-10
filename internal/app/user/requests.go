package user

type CreateUserRequest struct {
	Username string      `json:"username" validate:"required"`
	Phone    string      `json:"phone" validate:"required"`
	Profile  UserProfile `json:"profile" validate:"required"`
}

type UserProfile struct {
	FirstName   string `json:"firstName" validate:"required"`
	LastName    string `json:"lastName" validate:"required"`
	DateOfBirth string `json:"dateOfBirth" validate:"required"`
	Bio         string `json:"bio" validate:"required"`
	AvatarUrl   string `json:"avatarUrl" validate:"required"`
}

type SignatureRequest struct {
	UserId   string `json:"userId" validate:"required"`
	FileName string `json:"fileName" validate:"required"`
}
