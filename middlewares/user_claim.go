package middlewares

import "github.com/golang-jwt/jwt/v5"

type UserClaims struct {
	UserID     uint   `json:"user_id"`
	Email      string `json:"email"`
	Type       string `json:"type"`
	Permission []uint `json:"permission"`
	jwt.RegisteredClaims
}

func (u *UserClaims) GetExpirationTime() (*jwt.NumericDate, error) {
	//TODO implement me
	panic("implement me")
}

func (u *UserClaims) GetIssuedAt() (*jwt.NumericDate, error) {
	//TODO implement me
	panic("implement me")
}

func (u *UserClaims) GetNotBefore() (*jwt.NumericDate, error) {
	//TODO implement me
	panic("implement me")
}

func (u *UserClaims) GetIssuer() (string, error) {
	//TODO implement me
	panic("implement me")
}

func (u *UserClaims) GetSubject() (string, error) {
	//TODO implement me
	panic("implement me")
}

func (u *UserClaims) GetAudience() (jwt.ClaimStrings, error) {
	//TODO implement me
	panic("implement me")
}
