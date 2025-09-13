package post

import "time"

type PostsRequest struct {
	ParentID int `json:"parent"`
	GroupID  int `json:"group"`
	//Start     int  `json:"start"`
	//Limit     int  `json:"limit"`
	Ascending bool `json:"asc"`
}

type Post struct {
	ID         int
	ParentID   int
	AuthorID   int
	Text       string
	ImagePath  string
	Visibility string
	CreatedAt  time.Time
	GroupID    int
	Access     []string
}

type ResponsePost struct {
	ID          int       `json:"id"`
	ParentID    int       `json:"parent_id"`
	AuthorID    int       `json:"author_id"`
	Author      string    `json:"author"`
	Text        string    `json:"text"`
	ImagePath   string    `json:"image"`
	Visibility  string    `json:"visibility"`
	CreatedAt   time.Time `json:"created"`
	GroupID     int       `json:"group_id"`
	GroupName   string    `json:"group"`
	HasChildren bool      `json:"hasChildren"`
}

type ResponsePosts struct {
	Posts []ResponsePost `json:"posts"`
}

type UserListEntry struct {
	ID       int    `json:"id"`
	Username string `json:"username"`
}
