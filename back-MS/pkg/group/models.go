package group

type Group struct {
	Id          int    `json:"id"`
	Title       string `json:"title"`
	Description string `json:"description"`
	Image_path  string `json:"imagePath"`
	Creator     int    `json:"creator"`
}

type GroupInfo struct {
	Group
	Member bool `json:"member"`
}
type GroupUserList struct {
	Id       int    `json:"id"`
	Username string `json:"username"`
}

type GetAllGroups struct {
	Id    int    `json:"id"`
	Title string `json:"title"`
}

type ShortUser struct {
	Id       int    `json:"id"`
	Username string `json:"username"`
}
