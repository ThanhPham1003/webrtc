package dtos

type RegisterRequest struct {
	UserEmail string `json:"user_email"`
	Password  string `json:"password"`
}

type RegisterResponse struct {
	Message string `json:"message"`
}
