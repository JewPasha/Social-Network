package notification

import (
	ws "backend-microservice/pkg/websocket"
)

type Notification struct {
	Id         int    `json:"id"`
	Sender     int    `json:"sender"`
	Receiver   int    `json:"receiver"`
	Type       string `json:"type"`
	Event_id   int    `json:"eventId"`
	Group_id   int    `json:"groupId"`
	Seen       bool   `json:"seen"`
	Username   string `json:"username"`
	GroupTitle string `json:"groupTitle"`
	EventTitle string `json:"eventTitle"`
}

type Notifications struct {
	Invite  []ws.GroupNotification         `json:"invite"`
	Request []ws.GroupNotification         `json:"request"`
	Event   []ws.EventNotification         `json:"event"`
	Follow  []ws.FollowRequestNotification `json:"follow"`
}

type NotificationResponse struct {
	Notification
	Response bool `json:"response"`
}
