package profile

import "time"

type ProfilePublic struct {
	ID        int       `json:"id"`
	Email     string    `json:"email"`
	Username  string    `json:"username"`
	FirstName string    `json:"first_name"`
	LastName  string    `json:"last_name"`
	Birthday  time.Time `json:"birthday"`
	Nickname  string    `json:"nickname"`
	AboutMe   string    `json:"about_me"`
	ImagePath string    `json:"image_path"`
	Public    int       `json:"public"`
}

type ProfileRestricted struct {
	ID        int    `json:"id"`
	Username  string `json:"username"`
	ImagePath string `json:"image_path"`
	Public    int    `json:"public"`
}
