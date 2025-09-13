package user

import "time"

type User struct {
	Email     string
	Username  string
	Password  string
	FirstName string
	LastName  string
	Birthday  time.Time
	Nickname  string
	AboutMe   string
	ImagePath string
}

type LoginData struct {
	Credentials string `json:"credentials"`
	Password    string `json:"password"`
}

type GetAllUsers struct {
	Id       int    `json:"id"`
	UserName string `json:"username"`
	Public   int    `json:"public"`
}
