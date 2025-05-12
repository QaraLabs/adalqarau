package models

type User struct {
	Username string
	Password string
	Regions  []int32
	Name     string
}

type Token struct {
	AccessToken  string
	RefreshToken string
	ExpiresIn    int64
}
