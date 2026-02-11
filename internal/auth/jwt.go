package auth

// JWT implementation placeholder for future
// You can implement JWT validation here later

type JWTValidator struct {
	secret string
}

func NewJWTValidator(secret string) *JWTValidator {
	return &JWTValidator{
		secret: secret,
	}
}