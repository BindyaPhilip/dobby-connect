package user

type UserCreatedResponse struct {
	Success bool     `json:"success"`
	Type    string   `json:"type"`
	Message string   `json:"message"`
	Status  int      `json:"status"`
	Code    string   `json:"code"`
	Data    UserData `json:"data"`
}

type UserData struct {
	ID string `json:"id"`
}

type SignatureResponse struct {
	UserId    string `json:"userId" validate:"required"`
	FileName  string `json:"fileName" validate:"required"`
	CreatedAt string `json:"createdAt" validate:"required"`
}
