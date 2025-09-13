package websocket

import (
	"time"

	"github.com/gorilla/websocket"
)

type GroupNotification struct {
	Id       int    `json:"id"`
	From     int    `json:"from"`
	Username string `json:"username"`
	GroupId  int    `json:"groupId"`
	Title    string `json:"title"`
	Type     string `json:"type"`
	Seen     bool   `json:"seen"`
}

type EventNotification struct {
	Id       int    `json:"id"`
	From     int    `json:"from"`
	Username string `json:"username"`
	EventId  int    `json:"eventId"`
	Title    string `json:"title"`
	GroupId  int    `json:"groupId"`
	Type     string `json:"type"`
	Seen     bool   `json:"seen"`
}

type FollowRequestNotification struct {
	Id       int    `json:"id"`
	From     int    `json:"from"`
	Username string `json:"username"`
	Type     string `json:"type"`
	Seen     bool   `json:"seen"`
}

type FollowResponseNotification struct {
	From     int    `json:"from"`
	Accepted bool   `json:"accepted"`
	Type     string `json:"type"`
}

type MessageNotification struct {
	Type         string    `json:"type"` // "messagePrivate", "messageGroup"
	FromID       int       `json:"fromID"`
	FromUsername string    `json:"from"`
	ToID         int       `json:"toID"`
	ToName       string    `json:"to"`
	Time         time.Time `json:"time"`
	Message      string    `json:"message"`
}

type OnlineNotification struct {
	Type   string `json:"type"`
	Id     int    `json:"id"`
	Online bool   `json:"online"`
}

func SendNotification(data interface{}, userId int) {

	if v, ok := Clients.Load(userId); !ok {
		return
	} else {
		conn := v.(*websocket.Conn)
		writeJSON(data, conn, userId)
	}
}
