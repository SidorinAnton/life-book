package model

type RegistrationResult struct {
	User  *User
	Token *RefreshToken
}
