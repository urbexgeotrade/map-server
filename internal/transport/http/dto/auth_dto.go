package dto

type RegisterRequest struct {
	Email    *string `json:"email"`
	Phone    *string `json:"phone"`
	Name     string  `json:"name"`
	Password string  `json:"password"`
}

type LoginRequest struct {
	Identifier string `json:"identifier"` // email OR phone
	Password   string `json:"password"`
}

type RefreshRequest struct {
	RefreshToken string `json:"refreshToken"`
}

type LogoutRequest struct {
	RefreshToken string `json:"refreshToken"`
}

type TokensResponse struct {
	AccessToken  string `json:"accessToken"`
	RefreshToken string `json:"refreshToken"`
}
