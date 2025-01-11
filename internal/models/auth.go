package models

type User struct {
	Username string
	Password string
	Regions  []int32
}

type Token struct {
	AccessToken  string
	RefreshToken string
	ExpiresIn    int64
}
